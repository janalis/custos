package lsp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/project/baseline"
	"github.com/janalis/custos/internal/project/config"
	"github.com/janalis/custos/internal/semantic/flow"
	"github.com/janalis/custos/internal/semantic/index"
)

// debounce is the delay between the last edit and re-analysis.
var debounce = 150 * time.Millisecond

// flowDelay is the pause in editing after which the cross-file flow
// summaries of the edited documents are updated (see reflowLater).
var flowDelay = time.Second

const (
	cmdFixFile = "custos.fixFile"
	cmdFixRule = "custos.fixRule"
	kindFixAll = "source.fixAll.custos"
)

type document struct {
	analysisStatus string
	analysisEngine *analysis.Engine
	snapshot       uint64
	// begun numbers when the analysis published began (see analyzeNow).
	begun    uint64
	revision uint64
	// touched and opened order the views of one path (see preferred):
	// touched is set when it is edited, or opened on a path no other view
	// holds (0 for a view opened beside another and never edited), opened
	// when it is opened; a view opened again with no close keeps both (its
	// text changed is an edit).
	touched, opened uint64
	uri             string
	path            string
	version         int
	text            []byte
	lines           *syntax.LineIndex
	findings        []diagnostic.Finding // for analyzedVersion
	analyzed        int                  // version the findings belong to (-1 = none)
	timer           *pendingTimer
}

// typedState is declarations the index held for a buffer between two
// pauses, and whether a flow update or build ran meanwhile, which read them.
type typedState struct {
	fs   *index.FileSymbols
	seen bool
	// seq orders the states recorded (see Server.flowStates); print is the
	// fingerprint of fs.
	seq   uint64
	print [32]byte
}

// typedSince is when the index took a buffer's declarations: the runs
// started then, and whether one was running.
type typedSince struct {
	runs    uint64
	running bool
}

// Server is the custos language server.
type Server struct {
	// ctx ends when the server stops: background builds stop with it.
	ctx context.Context
	// rules are the rules served: the catalogue and those a program adds
	// (see ServeWith); the configuration adds its own.
	rules []analysis.Rule
	// version is reported in serverInfo.
	version string
	// indexCancel stops the index build in progress, flowCancel the flow
	// build or update in progress (flowCtx): a later one supersedes it.
	indexCtx    context.Context
	indexCancel context.CancelFunc
	flowCtx     context.Context
	flowCancel  context.CancelFunc
	flowBuilder flowBuilder
	flowUpdater flowUpdater
	// flowEpoch counts the changes of the index no flow update is told
	// (files changed on disk, the index replaced); flowBuildEpoch is the
	// epoch the build in use started at, 0 when no build could tell the
	// project's files. Only a build of the current epoch is updated, and an
	// update or build is published only while the epoch it started at is
	// current.
	flowEpoch      uint64
	flowBuildEpoch uint64
	// flowTyped counts the pauses after which declarations typed into a
	// buffer had replaced others in the index: the dependency answers of the
	// build in use forget what they reach (see reindexDoc), but those of a
	// build with a provider of its own, in progress meanwhile, do not, so it
	// is not published. flowTypedStates holds, by path, the declarations
	// indexDoc replaced since the last pause.
	flowTyped       uint64
	flowTypedStates map[string][]typedState
	// flowRuns counts the flow updates and builds started; flowSince holds,
	// by path, its value when the index took the declarations it holds for
	// it, and whether one ran then: a run meanwhile read them.
	flowRuns  uint64
	flowSince map[string]typedSince
	// flowStates counts the typed states recorded; installMu makes taking
	// a buffer's declarations into the index and recording those replaced
	// one step (see installBuffer).
	flowStates uint64
	installMu  sync.Mutex
	// diskMu is held while file changes are applied: by the worker for one
	// batch of watched-file events, and by an index build while it takes
	// and replays the changes queued during it, so they apply in the order
	// they arrived. diskQueue holds the batches the worker has yet to apply.
	diskMu      sync.Mutex
	diskQueueMu sync.Mutex
	diskQueue   [][]fileChange
	// diskRefresh and diskReflow ask the worker to analyze every document
	// again, and to build the flow summaries first, after the batch it
	// takes (see queueRefresh); diskEarly, to analyze them before that
	// build too (see refreshAfter).
	diskRefresh, diskReflow, diskEarly bool
	diskWorking                        bool
	// diskFresh is the analysis of an edited document a refresh queued only
	// after edits (see queueRefreshAfter) may leave as it is: the one of
	// the latest plain install any refresh asked for, diskFreshSeq;
	// diskStale is set when any other refresh is queued.
	diskFresh    *freshAnalysis
	diskFreshSeq uint64
	diskStale    bool
	// diskReconfigure asks the worker to configure again first (see
	// queueReconfigure).
	diskReconfigure bool
	// diskForce: one asked for configures even with no stale record left
	// (a format change taken after an index build).
	diskForce bool
	// plainInstalls numbers the buffers indexPlain installs, under
	// installMu.
	plainInstalls uint64
	// flowRefreshing is the epoch of the full build in progress, 0 for
	// none; flowAfter holds the documents edited meanwhile, whose pause it
	// did not restart: they are updated once it ends.
	flowRefreshing uint64
	// flowRefreshRead is what that build read and publishes over only
	// while still in use: the configuration, the index, the build before.
	flowRefreshRead flowInputs
	// flowOwed: a configuration owes the summaries (a flow rule enabled,
	// or a full build of them replaced), none begun since and a rule still
	// reading them (see reconfigure).
	flowOwed bool
	// indexFlowPending is the flow epoch of the index an index build
	// published and is to begin the summary build over, none begun since
	// (see buildIndex); 0 for none.
	indexFlowPending uint64
	flowAfter        map[string]bool
	c                *conn
	mu               sync.Mutex
	docs             map[string]*document
	// touches counts the edits and first opens of documents (see touch),
	// opens the opens.
	touches, opens uint64
	engine         *analysis.Engine
	cfg            *config.Config
	// baseline hides the project's known findings, nil without one.
	baseline *baseline.Baseline
	initOpts json.RawMessage
	root     string
	resolve  bool // client supports codeAction/resolve
	// plainEdits: the client does not take edits of a document version.
	plainEdits bool
	// hoverMarkdown is set when the client renders Markdown hovers.
	hoverMarkdown bool
	// watchDynamic: client supports dynamic registration of file watchers.
	watchDynamic bool
	// watched holds the names watchedBases gave when the watchers were
	// registered, nil before.
	watched []string
	// watchMu serializes registerWatchers.
	watchMu sync.Mutex
	// indexing is true while the initial project index is being built;
	// file changes arriving meanwhile are queued in pending and replayed.
	indexing        bool
	indexGeneration uint64
	indexStarts     uint64 // the builds begun (see beginIndexing)
	// initialized: the client sent initialized, which begins the first index
	// build (a configuration that failed then begins none).
	initialized bool
	// unread holds the file changes that began the index build running:
	// it reads them from disk, so they replay only if it fails.
	unread []fileChange
	// indexFailed: the last index build was abandoned, and none began
	// since; a change of the project paths, or one created, builds again.
	indexFailed bool
	// formatRead holds the folders whose .editorconfig the format settings
	// resolved since the configuration was built may have read: those above
	// the documents opened, each true when it may hold one (looked in and
	// holding one, or not looked in yet; a folder deleted can no longer tell),
	// false when looked in and holding none or with .editorconfig files not
	// read. formatStale holds those of them changed (an .editorconfig, or the
	// folder created or deleted) while no document open read them, and those
	// deleted above open documents holding none (a file closed since may have
	// read one below): a document opened below one takes the configuration
	// again (the settings of a path resolve once a configuration, and each
	// folder's file is read once).
	formatRead, formatStale map[string]bool
	// roots finds the project roots of the engine's project paths (see
	// projectRootsMoved).
	roots *project.ProjectRoots
	// formatEpoch counts the configurations' resets of formatRead and the
	// file events that may change what a look in a folder finds (an
	// .editorconfig changed, or a folder created; see changesALook): a look
	// begun before one records nothing, its folders held until looked in
	// again (see lookAbove, lookHeld).
	formatEpoch uint64
	// reconfigureLater: a configuration a stale open asked for waits for
	// the index build running (configuring would start it again).
	reconfigureLater bool
	// shownFailure is the last configuration error shown (see
	// configurationFailed).
	shownFailure string
	// shownIndexFailure is the index error last shown (see listingFailed).
	shownIndexFailure string
	// shownWarnings are the configuration warnings last shown (see
	// configurationWarned).
	shownWarnings string
	// symbols lists the declarations of the index revision last searched
	// by workspace/symbol (see symbolEntries).
	symbols *symbolList
	// formatLater: the configuring put off is forced, for a format change
	// put off by a build (applyChanges; it recorded nothing stale) or a
	// forced configuring met by another build (reconfigureStale). One a
	// configuration since made needless still runs: a rare extra cost.
	formatLater bool
	// watchID numbers the watcher registrations (see registerWatchers),
	// under watchMu.
	watchID      int
	nextSnapshot uint64
	// analyses numbers the analyses as they begin reading.
	analyses uint64
	pending  []fileChange
	index    *index.Index
	// worldKey summarizes the composer.json the index world was built
	// from (see project.ComposerWorldKey).
	worldKey string
	// worldStamp is installedStamp of the installed.json it read.
	worldStamp string
	// buildStamp and buildKey are installedStamp and the world key as the
	// index build running began.
	buildStamp, buildKey string
	flow                 *flow.Snapshot
	// flowBuild is the build flow was published from, and flowSymbols the
	// symbols of each open buffer it was built with: an edit keeping a
	// buffer's declarations updates the build instead of redoing it.
	flowBuild   *project.FlowBuild
	flowSymbols map[string]*index.FileSymbols
	// flowEdited holds the declarations of the last buffer of each document
	// handed to a flow update not published since: an update published
	// later may do that edit too (see project.FlowBuild.Settles).
	flowEdited map[string]*index.FileSymbols
	// complexityBuilt is what the published complexity scope was built
	// from; diskGeneration counts the file changes the client reported.
	// complexityUnseen is set while documents other than the one it was
	// published for have not been analyzed with that scope.
	complexityBuilt *complexityInputs
	diskGeneration  uint64
	// diskTouched maps each PHP file changed on disk to the disk generation
	// that counted it.
	diskTouched      map[string]uint64
	complexityUnseen bool
	// reflowing is true while reflow updates the summaries of the documents
	// queued in reflowQueue.
	reflowing   bool
	reflowQueue map[string]bool
	// flowPending holds the documents edited since flowTimer was set.
	flowPending map[string]bool
	flowTimer   *pendingTimer
	// timers counts the timers armed (see afterFunc), until each one's
	// function returns or it is stopped.
	timers atomic.Int64
	// configured: initialize was answered; shutdown: that was too. Both are
	// read and set on the goroutine reading messages.
	configured, shutdown bool
	// sem bounds concurrent analyses.
	sem chan struct{}
	// requests are the requests being answered (see prepare).
	requests *requests
}

// ErrNoShutdown is returned when the client sends exit without shutdown
// before: the protocol asks the process to report a failure.
var ErrNoShutdown = errors.New("lsp: exit without shutdown")

// ServeWith runs the server on r/w until exit, serving rules (the
// catalogue and those a program adds, see cli.RunWith) and reporting
// version in serverInfo.
func ServeWith(ctx context.Context, r io.Reader, w io.Writer, version string, rules []analysis.Rule) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	s := &Server{ctx: ctx, c: newConn(r, w), docs: map[string]*document{}, sem: make(chan struct{}, runtime.GOMAXPROCS(0)), rules: rules, version: version, requests: newRequests()}
	(*served.Load())(s, r)
	// Requests in flight at the end of the stream are still answered;
	// `exit` cancels them first.
	defer s.requests.running.Wait()
	for {
		m, err := s.c.read()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			var rerr *rpcError
			if errors.As(err, &rerr) {
				unknown := json.RawMessage("null")
				_ = s.c.reply(&unknown, nil, rerr)
				continue
			}
			return err
		}
		if m.Method == "" {
			continue // response to one of our requests
		}
		if m.Method == "exit" {
			stop()
			if !s.shutdown {
				return ErrNoShutdown
			}
			return nil
		}
		if rerr := s.admit(m); rerr != nil {
			if m.ID == nil {
				continue
			}
			if err := s.c.reply(m.ID, nil, rerr); err != nil {
				return err
			}
			continue
		}
		if slot, run := s.prepare(m); run != nil {
			s.start(ctx, m, slot, run)
			continue
		}
		result, rerr := s.handle(m)
		if m.ID != nil {
			if err := s.c.reply(m.ID, result, rerr); err != nil {
				return err
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
}

// admit refuses the messages that come outside the session's life: requests
// before initialize, a second initialize, and anything after shutdown.
// Notifications sent early are applied: a document opened then is analyzed
// once the configuration is known.
func (s *Server) admit(m *message) *rpcError {
	switch {
	case s.shutdown:
		return &rpcError{Code: codeInvalidRequest, Message: "the server is shut down"}
	case m.Method == "initialize" && s.configured:
		return &rpcError{Code: codeInvalidRequest, Message: "already initialized"}
	case !s.configured && m.ID != nil && m.Method != "initialize" && m.Method != "shutdown":
		return &rpcError{Code: codeNotInitialized, Message: "initialize the server first"}
	}
	return nil
}

// served receives each server Serve runs, with the reader it serves (a
// test seam: a test ends the background work of the one reading its
// stream; atomic, a server another test left may start late).
var served = func() *atomic.Pointer[func(*Server, io.Reader)] {
	var p atomic.Pointer[func(*Server, io.Reader)]
	none := func(*Server, io.Reader) {}
	p.Store(&none)
	return &p
}()

// lifetime returns the context background work runs under; s.mu held.
func (s *Server) lifetime() context.Context {
	if s.ctx == nil {
		return context.Background()
	}
	return s.ctx
}

// guard, deferred, recovers a panic: it is logged and onPanic (if any) runs.
func (s *Server) guard(what string, onPanic func()) {
	if r := recover(); r != nil {
		s.logf("%s panicked: %v", what, r)
		if onPanic != nil {
			onPanic()
		}
	}
}

func (s *Server) logf(format string, args ...any) {
	_ = s.c.notify("window/logMessage", map[string]any{"type": 3, "message": "custos: " + fmt.Sprintf(format, args...)})
}

// pendingTimer is a timer counted in Server.timers until its function
// returns or it is stopped.
type pendingTimer struct {
	t      *time.Timer
	timers *atomic.Int64
}

// afterFunc runs f after d, counted in s.timers from now until f returns:
// a timer fired whose function still runs counts.
func (s *Server) afterFunc(d time.Duration, f func()) *pendingTimer {
	s.timers.Add(1)
	return &pendingTimer{t: time.AfterFunc(d, func() {
		defer s.timers.Add(-1)
		f()
	}), timers: &s.timers}
}

// Stop stops the timer, and reports whether it did before it fired.
func (p *pendingTimer) Stop() bool {
	if p.t.Stop() {
		p.timers.Add(-1)
		return true
	}
	return false
}

// freshAnalysis is an analysis published of a document after its buffer
// was installed (see analyzeNow).
type freshAnalysis struct {
	uri      string
	doc      *document
	snapshot uint64
	baseline *baseline.Baseline
}
