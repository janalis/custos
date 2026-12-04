package lsp

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/janalis/custos/internal/inspection/rules/abstractclassinstantiation"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/catalogue"
	"github.com/janalis/custos/internal/inspection/rules/untrustedshellcommand"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/testing/testbudget"
)

// percentiles returns the median and 95th percentile of d (sorted in place).
func percentiles(d []time.Duration) (time.Duration, time.Duration) {
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	return d[len(d)/2], d[len(d)*95/100]
}

// publishClock records when the first diagnostics written after a reset
// reach the client.
type publishClock struct {
	mu sync.Mutex
	at time.Time
}

func (c *publishClock) Write(p []byte) (int, error) {
	c.mu.Lock()
	if c.at.IsZero() && bytes.Contains(p, []byte("textDocument/publishDiagnostics")) {
		c.at = time.Now()
	}
	c.mu.Unlock()
	return len(p), nil
}

func (c *publishClock) reset() {
	c.mu.Lock()
	c.at = time.Time{}
	c.mu.Unlock()
}

// timingMeaningful skips performance tests where timings mean nothing.
func timingMeaningful(t *testing.T) {
	t.Helper()
	if testing.Short() || raceEnabled || testing.CoverMode() != "" {
		t.Skip("short mode, race detector or coverage (timing not meaningful)")
	}
}

// TestEditLatency measures the per-keystroke re-analysis cost (parse +
// all enabled-by-default rules) on a large real file (CUSTOS_BENCH_FILE,
// e.g. symfony/console's Application.php); budget p95 < 30ms.
// Wall-clock budgets fail spuriously on a loaded machine, so the budget is
// only enforced with CUSTOS_PERF=1 (`make bench`); otherwise it is logged.
// The CPU time of each analysis, which a loaded machine does not inflate,
// is logged next to it.
func TestEditLatency(t *testing.T) {
	timingMeaningful(t)
	path := os.Getenv("CUSTOS_BENCH_FILE")
	if path == "" {
		t.Skip("set CUSTOS_BENCH_FILE")
	}
	src, err := os.ReadFile(path)
	if err != nil {
		t.Skip(err)
	}
	// The server samples no heap allocations (see cli.Run).
	defer func(rate int) { runtime.MemProfileRate = rate }(runtime.MemProfileRate)
	runtime.MemProfileRate = 0
	e, err := analysis.NewEngine(catalogue.All(), analysis.Config{PHP: phpversion.PHP84})
	if err != nil {
		t.Fatal(err)
	}
	var wall, cpu []time.Duration
	trace := os.Getenv("CUSTOS_PERF_TRACE") == "1"
	type editSample struct {
		wall, cpu, parse, analyze, parseCPU, analyzeCPU time.Duration
		collections                                     uint32
		pause                                           uint64
	}
	var samples []editSample
	for i := 0; i < 40; i++ {
		var before, after runtime.MemStats
		if trace {
			runtime.ReadMemStats(&before)
		}
		start, startCPU := time.Now(), testbudget.CPU()
		f := syntax.ParseBest(path, src, syntax.Options{Version: phpversion.PHP84})
		var parsed time.Time
		var parsedCPU time.Duration
		if trace {
			parsed = time.Now()
			parsedCPU = testbudget.CPU()
		}
		e.Analyze(f)
		ended, endedCPU := time.Now(), testbudget.CPU()
		wall, cpu = append(wall, ended.Sub(start)), append(cpu, endedCPU-startCPU)
		if trace {
			runtime.ReadMemStats(&after)
			samples = append(samples, editSample{ended.Sub(start), endedCPU - startCPU, parsed.Sub(start), ended.Sub(parsed), parsedCPU - startCPU, endedCPU - parsedCPU, after.NumGC - before.NumGC, after.PauseTotalNs - before.PauseTotalNs})
		}
	}
	for i, sample := range samples {
		t.Logf("edit=%d wall=%v cpu=%v parse=%v analyze=%v parseCPU=%v analyzeCPU=%v gc=%d pause_ns=%d", i, sample.wall, sample.cpu, sample.parse, sample.analyze, sample.parseCPU, sample.analyzeCPU, sample.collections, sample.pause)
	}
	p50, p95 := percentiles(wall)
	c50, c95 := percentiles(cpu)
	t.Logf("%d KB file: p50 %v, p95 %v; CPU p50 %v, p95 %v (%d rules)", len(src)/1024, p50, p95, c50, c95, len(e.Rules()))
	if p95 > 30*time.Millisecond && os.Getenv("CUSTOS_PERF") == "1" {
		t.Errorf("p95 %v exceeds the 30ms budget", p95)
	}
}

// TestWorkspaceEditLatency measures what an edit costs the server in a
// project (CUSTOS_BENCH_ROOT, holding CUSTOS_BENCH_FILE): every rule, the
// project index and flow snapshot, and a body-only change to the open
// file analyzed as the debounce timer would (without the delay). It logs
// the wall-clock time until the file's diagnostics are published and until
// its flow summaries are updated too, and the CPU time of both; no budget is
// enforced.
func TestWorkspaceEditLatency(t *testing.T) {
	timingMeaningful(t)
	root, path := os.Getenv("CUSTOS_BENCH_ROOT"), os.Getenv("CUSTOS_BENCH_FILE")
	if root == "" || path == "" {
		t.Skip("set CUSTOS_BENCH_ROOT and CUSTOS_BENCH_FILE")
	}
	src, err := os.ReadFile(path)
	if err != nil {
		t.Skip(err)
	}
	// CUSTOS_BENCH_SAVE saves the file after each edit, as editors do on save
	// (it is then rewritten: point CUSTOS_BENCH_FILE at a copy).
	save := os.Getenv("CUSTOS_BENCH_SAVE") != ""
	// CUSTOS_BENCH_DECL declares a function of another name at each edit.
	edit := "\n// edit "
	if os.Getenv("CUSTOS_BENCH_DECL") != "" {
		edit = "\nfunction custos_bench_edit_"
	}
	defer func(d time.Duration) { FlowDelay = d }(FlowDelay)
	FlowDelay = time.Hour
	clock := &publishClock{}
	s := whiteBox(t, root, clock, catalogue.All()...)
	if s.beginIndexing() {
		s.buildIndex()
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	uri := "file://" + abs
	s.docs[uri] = &document{uri: uri, path: abs, text: src, lines: syntax.NewLineIndex(src), analyzed: -1}
	var published, wall, cpu []time.Duration
	for i := 0; i < 20; i++ {
		// A trailing comment changes the text, not the declarations; a
		// trailing function declares a name the last edit did not.
		s.mu.Lock()
		d := s.docs[uri]
		d.text = append(append([]byte(nil), src...), []byte(edit+string(rune('a'+i%26)))...)
		if strings.HasPrefix(edit, "\nfunction") {
			d.text = append(d.text, "(){}"...)
			// A file ending in inline HTML would declare nothing.
			if fs := index.Extract(syntax.ParseBest(abs, d.text, syntax.Options{})); len(fs.Functions) == 0 || !strings.Contains(fs.Functions[len(fs.Functions)-1].FQN, "custos_bench_edit_") {
				t.Fatal("the edit declares no function: CUSTOS_BENCH_DECL needs a file ending in PHP code")
			}
		}
		d.revision++
		d.version++
		d.lines = syntax.NewLineIndex(d.text)
		s.mu.Unlock()
		clock.reset()
		start, startCPU := time.Now(), testbudget.CPU()
		s.analyzeChanged(uri)
		if save {
			// Saving writes the buffer and the client reports the file.
			if err := os.WriteFile(abs, d.text, 0o644); err != nil {
				t.Fatal(err)
			}
			s.watchedFilesChanged([]fileChange{{URI: uri, Type: 2}})
		}
		s.reflowPending() // as once editing pauses
		wall, cpu = append(wall, time.Since(start)), append(cpu, testbudget.CPU()-startCPU)
		published = append(published, clock.at.Sub(start))
	}
	d50, d95 := percentiles(published)
	p50, p95 := percentiles(wall)
	c50, c95 := percentiles(cpu)
	t.Logf("edit in %s: diagnostics p50 %v, p95 %v; with the flow update p50 %v, p95 %v, CPU p50 %v, p95 %v (flow %v)", filepath.Base(path), d50, d95, p50, p95, c50, c95, s.flowEnabled())
}

// labeled runs a rule under a pprof goroutine label naming it, so that a
// CPU profile of TestRuleCost splits the analysis by rule
// (`go tool pprof -tags`). The time a rule spends building semantic state
// it is the first to ask for (types, flow) is charged to it.
type labeled struct {
	analysis.Rule
	ctx context.Context
}

func (l labeled) Check(ctx *analysis.Context, n syntax.Node) {
	pprof.SetGoroutineLabels(l.ctx)
	l.Rule.Check(ctx, n)
	pprof.SetGoroutineLabels(context.Background())
}

// labeledFile is labeled for a rule that also checks whole files.
type labeledFile struct{ labeled }

func (l labeledFile) CheckFile(ctx *analysis.Context) {
	pprof.SetGoroutineLabels(l.ctx)
	l.Rule.(analysis.FileRule).CheckFile(ctx)
	pprof.SetGoroutineLabels(context.Background())
}

// TestRuleCost analyses CUSTOS_BENCH_FILE repeatedly with every rule
// labeled, for a CPU profile (-cpuprofile) to attribute by rule:
//
//	go test -run TestRuleCost -cpuprofile cpu.out ./internal/editor/lsp
//	go tool pprof -tags cpu.out
func TestRuleCost(t *testing.T) {
	timingMeaningful(t)
	path := os.Getenv("CUSTOS_BENCH_FILE")
	if path == "" {
		t.Skip("set CUSTOS_BENCH_FILE")
	}
	src, err := os.ReadFile(path)
	if err != nil {
		t.Skip(err)
	}
	var rules []analysis.Rule
	for _, r := range catalogue.All() {
		l := labeled{r, pprof.WithLabels(context.Background(), pprof.Labels("rule", r.ID()))}
		if _, ok := r.(analysis.FileRule); ok {
			rules = append(rules, labeledFile{l})
		} else {
			rules = append(rules, l)
		}
	}
	e, err := analysis.NewEngine(rules, analysis.Config{PHP: phpversion.PHP84})
	if err != nil {
		t.Fatal(err)
	}
	for range 40 {
		e.Analyze(syntax.ParseBest(path, src, syntax.Options{Version: phpversion.PHP84}))
	}
}

// BenchmarkEditAnalysis is TestEditLatency as a benchmark (parse and every
// default rule on CUSTOS_BENCH_FILE), for allocation counts, which do not
// depend on the machine's load.
func BenchmarkEditAnalysis(b *testing.B) {
	path := os.Getenv("CUSTOS_BENCH_FILE")
	if path == "" {
		b.Skip("set CUSTOS_BENCH_FILE")
	}
	src, err := os.ReadFile(path)
	if err != nil {
		b.Skip(err)
	}
	e, err := analysis.NewEngine(catalogue.All(), analysis.Config{PHP: phpversion.PHP84})
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(syntax.ParseBest(path, src, syntax.Options{Version: phpversion.PHP84}))
	}
}

// BenchmarkSignatureEditFlow edits the signature of a function other files
// call, in an open buffer, and brings the flow summaries up to date: the
// full rebuild an edit to declarations takes.
func BenchmarkSignatureEditFlow(b *testing.B) {
	root := b.TempDir()
	for i := range 100 {
		src := fmt.Sprintf("<?php function f%d($x) { return f%d($x) . trim($x); }\n", i, (i+1)%100)
		if i == 0 {
			src = "<?php function f0($x) { system($x); }\n"
		}
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("f%d.php", i)), []byte(src), 0o644); err != nil {
			b.Fatal(err)
		}
	}
	s := whiteBox(b, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		b.Fatal("index not requested")
	}
	s.buildIndex()
	path := filepath.Join(root, "f0.php")
	uri := "file://" + path
	s.docs[uri] = &document{path: path}
	b.ReportAllocs()
	n := 0
	for b.Loop() {
		n++
		s.mu.Lock()
		s.docs[uri].text = []byte(strings.Repeat(" ", n%2) + fmt.Sprintf("<?php function f0($x, $y%d = null) { system($x); }\n", n))
		s.mu.Unlock()
		s.reindexDoc(uri)
	}
}

// BenchmarkEditPauseWithoutFlow is the pause after an edit with semantic
// rules only: the buffer installed in the index, then analyzed.
func BenchmarkEditPauseWithoutFlow(b *testing.B) {
	root := b.TempDir()
	for i := range 100 {
		src := fmt.Sprintf("<?php class C%d { public function m%d($x) { return new C%d(); } }\n", i, i, (i+1)%100)
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("c%d.php", i)), []byte(src), 0o644); err != nil {
			b.Fatal(err)
		}
	}
	s := whiteBox(b, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		b.Fatal("index not requested")
	}
	s.buildIndex()
	path := filepath.Join(root, "c0.php")
	uri := "file://" + path
	body := strings.Repeat("$y = $x . 'a'; ", 400)
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: "<?php class C0 { public function m0($x) { " + body + " } }"}})
	texts := [][]byte{
		[]byte("<?php class C0 { public function m0($x) { " + body + " } }"),
		[]byte("<?php class C0 { public function m0($x) { " + body + " /* edit */ } }"),
	}
	waitFileChanges(b, s) // the open queued the others' analysis
	lines := []*syntax.LineIndex{syntax.NewLineIndex(texts[0]), syntax.NewLineIndex(texts[1])}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		s.mu.Lock()
		d := s.docs[uri]
		d.text, d.lines, d.revision, d.version = texts[i%2], lines[i%2], uint64(i+2), i+2
		s.mu.Unlock()
		s.analyzeChanged(uri)
		i++
	}
}
