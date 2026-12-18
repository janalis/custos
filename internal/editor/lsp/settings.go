package lsp

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/catalogue"
	"github.com/janalis/custos/internal/platform/safeio"
	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/project/baseline"
	"github.com/janalis/custos/internal/project/config"
)

func (s *Server) initialize(raw json.RawMessage) (any, *rpcError) {
	var p initializeParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, &rpcError{Code: codeInvalidParams, Message: err.Error()}
	}
	s.root = "."
	switch {
	case len(p.WorkspaceFolders) > 0:
		s.root = uriToPath(p.WorkspaceFolders[0].URI)
	case p.RootURI != "":
		s.root = uriToPath(p.RootURI)
	case p.RootPath != "":
		s.root = p.RootPath
	}
	s.initOpts = p.InitializationOptions
	s.resolve = p.Capabilities.TextDocument.CodeAction.ResolveSupport != nil
	s.watchDynamic = p.Capabilities.Workspace.DidChangeWatchedFiles.DynamicRegistration
	s.hoverMarkdown = slices.Contains(p.Capabilities.TextDocument.Hover.ContentFormat, "markdown")
	if err := s.configure(); err != nil {
		// Started all the same, analyzing nothing: a client following the
		// protocol would stop on a failed initialize, and the configuration
		// fixed (any watched file changed, settings come) takes effect.
		s.configurationFailed(err)
	}
	return map[string]any{
		"capabilities": map[string]any{
			"positionEncoding": "utf-16",
			"textDocumentSync": map[string]any{"openClose": true, "change": 2, "save": map[string]any{"includeText": false}},
			"codeActionProvider": map[string]any{
				"codeActionKinds": []string{"quickfix", kindFixAll},
				"resolveProvider": true,
			},
			"executeCommandProvider":          map[string]any{"commands": []string{cmdFixFile, cmdFixRule}},
			"documentFormattingProvider":      true,
			"documentRangeFormattingProvider": true,
			"hoverProvider":                   true,
			"definitionProvider":              true,
			"workspaceSymbolProvider":         true,
		},
		"serverInfo": map[string]any{"name": "custos", "version": s.version},
	}, nil
}

// configurationWarned shows the warnings of a configuration loaded (see
// config.Config.Warnings), logged, once until they change.
func (s *Server) configurationWarned(warnings []string) {
	text := strings.Join(warnings, "; ")
	s.mu.Lock()
	show := text != "" && text != s.shownWarnings
	s.shownWarnings = text
	s.mu.Unlock()
	if show {
		s.logf("configuration: %s", text)
		_ = s.c.notify("window/showMessage", map[string]any{"type": 2, "message": "custos: " + text})
	}
}

// configurationFailed reports a configuration that could not be loaded:
// logged, and shown while none is (nothing is analyzed until one is), once
// per error (any file change tries again, see applyInputs) until the
// workspace's custos.json or the editor settings change.
func (s *Server) configurationFailed(err error) {
	s.logf("configuration: %v", err)
	s.mu.Lock()
	show := s.engine == nil && s.shownFailure != err.Error()
	if show {
		s.shownFailure = err.Error()
	}
	s.mu.Unlock()
	if show {
		_ = s.c.notify("window/showMessage", map[string]any{"type": 1, "message": "custos: " + err.Error()})
	}
}

// listingFailed reports the workspace files that could not be listed (a
// configured path that does not exist): logged, and shown once per error
// until a build lists them. Nothing is indexed meanwhile, so findings that
// need other files are missing. A nil err clears it.
func (s *Server) listingFailed(err error) {
	s.mu.Lock()
	text := ""
	if err != nil {
		text = err.Error()
	}
	show := text != "" && text != s.shownIndexFailure
	s.shownIndexFailure = text
	s.mu.Unlock()
	if err != nil {
		s.logf("index: %v", err)
	}
	if show {
		_ = s.c.notify("window/showMessage", map[string]any{"type": 1, "message": "custos: workspace not indexed: " + text})
	}
}

// registry returns the rules served (overridable in tests).
var registry = catalogue.All

// loadConfig loads custos.json and the editor settings over it.
func (s *Server) loadConfig() (*config.Config, error) {
	cfg, err := config.Load(s.root, s.extra...)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	opts := s.initOpts // didChangeConfiguration writes it as the worker configures
	s.mu.Unlock()
	if len(opts) > 0 && string(opts) != "null" {
		var over config.File
		if err := json.Unmarshal(opts, &over); err != nil {
			return nil, config.DecodeError("initializationOptions", err)
		}
		if cfg, err = config.Overlay(cfg, over, s.extra...); err != nil {
			return nil, err
		}
	}
	return cfg, nil
}

// versionsMoved reports whether the root, or the PHP or PHPUnit version, cfg
// read from the version files (see config.VersionFiles) is no longer theirs:
// only then do their edits configure again (dropping the summaries the next
// edit builds from). cfg is loaded: with none, any change configures (see
// applyInputs).
func (s *Server) versionsMoved(cfg *config.Config, changes []fileChange) bool {
	// The version files the batch changed: composer.json files saved half
	// edited alone are held until the save completing them (configuring
	// for them builds the index twice for nothing: they set no version).
	touched := slices.DeleteFunc(versionInputs(cfg, s.root), func(name string) bool { return !touches([]string{name}, changes) })
	held := len(touched) > 0 && !slices.ContainsFunc(touched, func(name string) bool {
		return filepath.Base(name) != "composer.json" || !halfWritten(name)
	})
	now, err := s.loadConfig()
	if err != nil || held {
		return false
	}
	// cfg is set: with none loaded, any change configures (see applyInputs).
	return now.Root != cfg.Root || now.PHP != cfg.PHP || now.PHPSource != cfg.PHPSource || now.PHPUnit != cfg.PHPUnit
}

// halfWritten reports whether the JSON file name exists but does not parse
// (one too large to read, which the configuration skips, aside).
func halfWritten(name string) bool {
	b, err := safeio.ReadFile(name, config.MaxFileSize)
	return err == nil && !json.Valid(b)
}

// sameSummaryInputs reports whether the flow summaries built under a are
// those b builds: the same flow options and order, files and parsing (see
// refreshFlow). A test classifies every configuration field: one added is
// listed as read here or not.
func sameSummaryInputs(a, b *config.Config) bool {
	return a.Root == b.Root && a.Flow == b.Flow && a.FlowOrder == b.FlowOrder && a.Parse() == b.Parse() &&
		slices.Equal(a.Paths, b.Paths) && slices.Equal(a.Exclude, b.Exclude)
}

// configure (re)builds the engine from custos.json + initializationOptions,
// as initialize does; summaries owed (a build of them running, replaced)
// are built off this goroutine.
func (s *Server) configure() error {
	owed, err := s.reconfigure()
	if owed {
		s.queueConfiguredRefresh()
	}
	return err
}

// reconfigure is configure, reporting instead whether the flow summaries
// are owed (a flow rule enabled now, or a full build of them running,
// replaced) with no index build begun to build them: the caller builds
// them and analyzes the open documents again before and after.
func (s *Server) reconfigure() (reflow bool, err error) {
	begun := false
	cfg, err := s.loadConfig()
	if err != nil {
		return false, err
	}
	acfg := cfg.Analysis()
	roots := project.DiskProjectRoots(cfg.Root)
	acfg.ProjectPath = roots.Path
	base := registry()
	e, err := analysis.NewEngine(cfg.Registry(append(base[:len(base):len(base)], s.extra...)), acfg)
	if err != nil {
		return false, err
	}
	s.configurationWarned(cfg.Warnings)
	bl := s.loadBaseline(cfg)
	// The folders above the open documents are looked in before the engine
	// reading their .editorconfig files is installed (see readAbove).
	// A file event or another configuration meanwhile (see formatEpoch)
	// leaves them held until looked in again.
	var looked map[string]bool
	var lookedEpoch uint64
	if cfg.ReadsEditorConfig() {
		s.mu.Lock()
		lookedEpoch = s.formatEpoch
		paths := make([]string, 0, len(s.docs))
		for _, d := range s.docs {
			paths = append(paths, d.path)
		}
		s.mu.Unlock()
		looked = lookFolders(foldersAbove(paths, func(string) bool { return false }))
	}
	s.mu.Lock()
	if s.formatEpoch != lookedEpoch {
		looked = nil
	}
	// The flow options, or how files parse (the PHP version, short open
	// tags), changed: the index and the summaries read the old way.
	modeChanged := s.cfg != nil && (s.cfg.Flow != cfg.Flow || s.cfg.Parse() != cfg.Parse())
	// The files the index build reads changed (the root moving moves
	// them): built again.
	rootMoved := s.cfg != nil && s.cfg.Root != cfg.Root
	scopeChanged := s.cfg != nil && (s.index != nil || s.indexFailed) && (rootMoved || !slices.Equal(s.cfg.Paths, cfg.Paths) || !slices.Equal(s.cfg.Exclude, cfg.Exclude))
	// A rule reading the index enabled, none before: built (again, if one
	// was kept, unread while none needed it), once initialized (which
	// begins the first build) came; with no engine before (the
	// configuration failed then, or had not come: initialized sent before
	// initialize), it began none.
	indexed := s.engine != nil && s.engine.NeedsIndex()
	enabled := e.NeedsIndex() && !indexed && s.initialized
	// A flow rule enabled, none before: the summaries are built (by the
	// index build, if one begins).
	flowEnabled := s.engine != nil && !s.engine.NeedsFlow() && e.NeedsFlow()
	restart := modeChanged || scopeChanged || enabled || s.indexing
	// What the summaries read unchanged (a severity or format setting
	// changed, say): those built, and the build running, still hold.
	flowKept := s.cfg != nil && !restart && !flowEnabled && e.NeedsFlow() && sameSummaryInputs(s.cfg, cfg)
	if restart {
		s.indexGeneration++
		// With an index needed, the build begun below holds the file
		// changes coming until then, after those held already: applied
		// meanwhile, before those, a deletion replayed later would undo a
		// creation (see installChange).
		s.indexing = e.NeedsIndex()
		if !e.NeedsIndex() {
			s.pending, s.unread = nil, nil
			if s.indexCancel != nil {
				s.indexCancel() // none begins after: the build stops now
				s.indexCancel = nil
			}
		}
	}
	if modeChanged || enabled || rootMoved {
		// Read another way, kept unread (its world not followed) while no
		// rule needed it, or another project's: none read until built
		// again.
		s.index, s.symbols = nil, nil
		s.flow = nil
	}
	if flowEnabled {
		s.flow = nil // kept unread while no rule needed it: stale until built
	}
	// A flow rule enabled now, or a full build running (of the
	// configuration replaced, it publishes nothing): built over the index
	// (by the index build, if one begins). None running (its files could
	// not be discovered, or none since the last), none owed.
	owes := e.NeedsFlow() && s.index != nil && (flowEnabled || s.flowRefreshing != 0 && !flowKept)
	// The index build that published the index begins them next, reading
	// this configuration: owed, but not built twice.
	owed := owes && s.indexFlowPending == 0
	var parked []string
	if (!e.NeedsFlow() || owed) && s.flowCancel != nil {
		// No rule reads the summaries a build makes now, or that build
		// publishes nothing (see owed): stopped, and ended here (its own
		// end sees another context and leaves it). The documents edited
		// meanwhile are updated later, unless the build owed reads them.
		s.flowCancel()
		s.flowCtx, s.flowCancel, s.flowRefreshing, s.flowRefreshRead = nil, nil, 0, flowInputs{}
		if !owed {
			parked = slices.Sorted(maps.Keys(s.flowAfter))
		}
		s.flowAfter = nil
	}
	// Owed until a build begins: by the caller, or the index build begun
	// below, or, if that fails, its recovery (see abandonIndex).
	s.flowOwed = (s.flowOwed || owes) && e.NeedsFlow()
	if flowKept {
		// The build running, of the configuration replaced, publishes over
		// this one (one of an earlier configuration publishes nothing).
		if s.flowRefreshing != 0 && s.flowRefreshRead.cfg == s.cfg {
			s.flowRefreshRead.cfg = cfg
		}
	} else {
		// Flow options may have changed: the next edit rebuilds the
		// summaries.
		s.flowBuild, s.flowSymbols = nil, nil
	}
	if s.index != nil {
		e = e.WithIndex(s.index)
		if s.flow != nil {
			e = e.WithFlow(s.flow)
		}
	}
	s.cfg, s.engine, s.baseline, s.roots = cfg, e, bl, roots
	// A new configuration reads every .editorconfig again: the open
	// documents', analyzed again with it, first.
	s.formatStale, s.formatRead, s.reconfigureLater, s.formatLater = nil, nil, false, false
	s.formatEpoch++
	epoch := s.formatEpoch
	var fresh []string
	for _, d := range s.docs {
		fresh = append(fresh, s.readAbove(d.path, looked)...) // opened since: looked in after
	}
	registered := s.watched != nil
	s.mu.Unlock()
	if restart {
		// Begun whatever happens until then: a panic leaving indexing set
		// with no build would hold every file change for good.
		defer func() {
			if !begun && s.beginIndexing() {
				go s.buildIndex()
			}
		}()
	}
	configured()
	for _, uri := range parked {
		s.reflowLater(uri) // as refreshEnded does
	}
	s.lookHeld(fresh, epoch)
	if registered {
		s.registerWatchers() // the names watched may have changed
	}
	if restart {
		started := s.beginIndexing()
		begun = true
		if started {
			go s.buildIndex()
			return false, nil // the build builds the summaries
		}
	}
	return owed, nil
}

// configInputs returns the files the configuration reads: custos.json at
// the root of cfg (root while none loaded), its custom rule files, the
// version files and the workspace's root markers (see ownInputs,
// versionInputs).
func configInputs(cfg *config.Config, root string) []string {
	return append(ownInputs(cfg, root), versionInputs(cfg, root)...)
}

// versionInputs returns the files at the root of cfg (root while none
// loaded) the configuration reads the PHP and PHPUnit versions from, and
// the workspace's composer.json when the root lies above the workspace: it
// moves the root down (see workspaceBelow).
func versionInputs(cfg *config.Config, root string) []string {
	workspace := root
	if cfg != nil {
		root = cfg.Root
	}
	out := make([]string, 0, len(config.VersionFiles)+1)
	for _, name := range config.VersionFiles {
		out = append(out, filepath.Join(root, name))
	}
	if below := workspaceBelow(cfg, workspace); below != "" {
		out = append(out, filepath.Join(below, "composer.json")) // moves the root down
	}
	return out
}

// ownInputs returns custos.json at the root of cfg (root while none
// loaded), its custom rule files, and the workspace's custos.json when the
// root lies above the workspace (see workspaceBelow).
func ownInputs(cfg *config.Config, root string) []string {
	workspace := root
	if cfg != nil {
		root = cfg.Root
	}
	out := []string{filepath.Join(root, config.FileName)}
	if cfg == nil {
		return out
	}
	for _, name := range cfg.CustomRuleFiles {
		out = append(out, filepath.Join(root, filepath.FromSlash(name)))
	}
	if below := workspaceBelow(cfg, workspace); below != "" {
		out = append(out, filepath.Join(below, config.FileName))
	}
	return out
}

// workspaceBelow returns the workspace folder when cfg's root lies above it
// (found there walking up), else "": a root marker created in it moves the
// root down to it. (The folders between lie outside the workspace, whose
// events clients do not report.)
func workspaceBelow(cfg *config.Config, workspace string) string {
	dir, err := filepath.Abs(workspace)
	if err != nil || cfg == nil || dir == cfg.Root || !project.AtOrBelow(dir, cfg.Root) {
		return ""
	}
	return dir
}

// registerWatchers asks the client to report the files the server reads
// as they change (again when the names watched changed since, see
// configure): PHP files, so the project index follows edits made outside
// open buffers (git checkout, codegen…); JSON, which covers Composer's
// metadata, custos.json and the custom rule files, including those the
// configuration lists later; the files watchedBases names. Folders come and
// go as one event each, which no glob of files matches: every creation and
// deletion is reported (kind 1|4), and those naming none of these files nor
// a folder are ignored (see applyChanges).
func (s *Server) registerWatchers() {
	// One registration at a time, from the dispatch goroutine or the file
	// event worker: the names sent last are those recorded.
	s.watchMu.Lock()
	defer s.watchMu.Unlock()
	var bases, previous []string
	for {
		s.mu.Lock()
		cfg, root := s.cfg, s.root
		s.mu.Unlock()
		bases = watchedNames(cfg, root) // stats the project paths: no lock held
		s.mu.Lock()
		// A configuration stored meanwhile: its names, not these. Once
		// watched is set, configure registers again on its own.
		current := s.cfg == cfg
		if current {
			previous, s.watched = s.watched, bases
		}
		s.mu.Unlock()
		if current {
			break
		}
	}
	if previous != nil && slices.Equal(previous, bases) {
		return
	}
	// The new watchers are registered before the old ones go, so that no
	// change goes unreported meanwhile (one reported by both is applied
	// twice at worst).
	const method = "workspace/didChangeWatchedFiles"
	s.watchID++
	id, old := fmt.Sprintf("custos-watch-%d", s.watchID), fmt.Sprintf("custos-watch-%d", s.watchID-1)
	watchers := []any{map[string]any{"globPattern": "**/*.php"}, map[string]any{"globPattern": "**/*.json"}, map[string]any{"globPattern": "**/*", "kind": 5}}
	for _, base := range bases {
		watchers = append(watchers, map[string]any{"globPattern": "**/" + base})
	}
	_ = s.c.request("client/registerCapability", map[string]any{"registrations": []any{map[string]any{
		"id": id, "method": method, "registerOptions": map[string]any{"watchers": watchers},
	}}})
	if previous != nil {
		_ = s.c.request("client/unregisterCapability", map[string]any{"unregisterations": []any{map[string]any{"id": old, "method": method}}})
	}
}

// watchedNames is watchedBases (a test seam).
var watchedNames = watchedBases

// watchedBases returns the base names, besides PHP and JSON files, of the
// files the client is asked to report: the format settings, the baseline
// and the configuration's other inputs.
func watchedBases(cfg *config.Config, root string) []string {
	// pint.json is a JSON file, which the client reports anyway.
	bases := []string{".editorconfig"}
	for _, name := range config.ToolFiles {
		if !strings.HasSuffix(name, ".json") {
			bases = append(bases, name)
		}
	}
	if p := baselinePath(cfg); p != "" {
		bases = append(bases, filepath.Base(p))
	}
	for _, p := range configInputs(cfg, root) {
		if !strings.HasSuffix(p, ".json") {
			bases = append(bases, filepath.Base(p))
		}
	}
	// A file a project path names, which the index build reads as such,
	// whether it exists yet or not.
	if cfg != nil {
		for _, p := range cfg.Paths {
			path := filepath.Join(cfg.Root, p)
			if info, err := os.Stat(path); (err != nil || info.Mode().IsRegular()) && !strings.HasSuffix(path, ".php") && !strings.HasSuffix(path, ".json") {
				bases = append(bases, filepath.Base(path))
			}
		}
	}
	return bases
}

// watchedName reports whether path names a file the client is asked to
// report besides PHP files, bases being watchedBases.
func watchedName(bases []string, path string) bool {
	return strings.HasSuffix(path, ".json") || slices.Contains(bases, filepath.Base(path))
}

// baselinePath returns the absolute path of cfg's baseline, "" without one
// (or without a configuration, when the project's failed to load).
func baselinePath(cfg *config.Config) string {
	if cfg == nil || cfg.Baseline == "" {
		return ""
	}
	return filepath.Join(cfg.Root, cfg.Baseline)
}

// loadBaseline reads cfg's baseline. An unreadable one is shown to the
// user and ignored, so the editor still shows every finding rather than
// none (`custos analyse` fails on it instead).
func (s *Server) loadBaseline(cfg *config.Config) *baseline.Baseline {
	path := baselinePath(cfg)
	if path == "" {
		return nil
	}
	bl, err := loadBaselineFile(path)
	if err != nil {
		s.logf("baseline: %v", err)
		_ = s.c.notify("window/showMessage", map[string]any{"type": 2, "message": "custos: baseline ignored: " + err.Error()})
		return nil
	}
	return bl
}

// withBaseline returns the engine analyzing with baseline bl: a copy of e
// whose checks see the findings bl hides as silenced, e itself without a
// baseline. The diagnostics and the check of a suppression go through it,
// so that both find the same findings. The server keeps e itself: a
// baseline reloaded while the index or the flow summaries build must not
// discard them.
func withBaseline(e *analysis.Engine, bl *baseline.Baseline) *analysis.Engine {
	if bl == nil {
		return e
	}
	return e.WithRecorded(bl.Recorder)
}

// loadBaselineFile reads a baseline file (a test seam).
var loadBaselineFile = baseline.LoadConfigured

// reloadBaseline rereads the baseline after its file changed on disk.
func (s *Server) reloadBaseline() {
	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()
	// Read without the lock (a baseline may be large); a reconfiguration
	// meanwhile already installed its own baseline.
	bl := s.loadBaseline(cfg)
	s.mu.Lock()
	stale := s.cfg != cfg
	if !stale {
		s.baseline = bl
	}
	s.mu.Unlock()
	if !stale {
		s.reanalyzeAll()
	}
}
