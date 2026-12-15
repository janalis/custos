package lsp

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/janalis/custos/internal/inspection/rules/untrustedshellcommand"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/project/config"
	"github.com/janalis/custos/internal/semantic/flow"
	"github.com/janalis/custos/internal/semantic/index"
)

// Every configuration field is either read by a summary build, and then
// tells two configurations apart for sameSummaryInputs, or not read by
// one. A field added must be listed here, on the side it belongs to.
func TestSummaryInputsClassifyEveryField(t *testing.T) {
	read := map[string]func(*config.Config){
		"Flow":         func(c *config.Config) { c.Flow.Assertions = !c.Flow.Assertions },
		"FlowOrder":    func(c *config.Config) { c.FlowOrder = !c.FlowOrder },
		"Root":         func(c *config.Config) { c.Root += "/other" },
		"PHP":          func(c *config.Config) { c.PHP++ },
		"ShortOpenTag": func(c *config.Config) { c.ShortOpenTag = !c.ShortOpenTag },
		"Paths":        func(c *config.Config) { c.Paths = append(c.Paths, "lib") },
		"Exclude":      func(c *config.Config) { c.Exclude = append(c.Exclude, "tmp") },
	}
	// Not read by a summary build: what reports, formats or parses once
	// for the analysis, where the PHP version came from, rules.
	unread := []string{
		"ParseOnce", "PHPSource", "PHPUnit", "ComparisonStyle", "TypeCheck",
		"Baseline", "Rules", "Custom", "Definitions", "CustomRuleFiles",
		"CustomRuleTests", "Format", "Warnings",
	}
	classified := map[string]bool{}
	for _, name := range unread {
		classified[name] = true
	}
	for name := range read {
		classified[name] = true
	}
	for field := range reflect.TypeFor[config.Config]().Fields() {
		if !classified[field.Name] {
			t.Errorf("config field %s is not classified as read or not by a summary build", field.Name)
		}
	}
	base := func() *config.Config {
		return &config.Config{Root: "/p", PHP: 803, Paths: []string{"src"}, Exclude: []string{"vendor"}}
	}
	if !sameSummaryInputs(base(), base()) {
		t.Fatal("equal configurations told apart")
	}
	for name, change := range read {
		c := base()
		change(c)
		if sameSummaryInputs(base(), c) {
			t.Errorf("%s changed, the summaries kept", name)
		}
	}
	c := base()
	c.PHPSource, c.PHPUnit, c.Baseline, c.ParseOnce = "composer", 11, "b.json", true
	if !sameSummaryInputs(base(), c) {
		t.Error("settings the summaries do not read told them apart")
	}
}

// A setting the summaries do not read changed: the build in use stays,
// and the next edit updates it rather than building them all again.
func TestSeverityChangeKeepsTheSummaryBuild(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	s.initialized = true
	path := filepath.Join(root, "wrapper.php")
	src := "<?php function invoke($arg) { system($arg); }"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + path
	s.mu.Lock()
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(src)}
	s.mu.Unlock()
	s.reindexDoc(uri)
	waitFor(t, s, "no summaries built", func() bool { return s.flowBuild != nil })
	var builds atomic.Int32
	defer s.setFlowBuilder(nil)
	s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		builds.Add(1)
		return project.BuildFlowRecorded(ctx, files, srcs, opt, ix, options, order)
	})
	for _, settings := range []string{
		`{"rules": {"UntrustedShellCommand": {"severity": "error"}}}`,
		`{"rules": {"UntrustedShellCommand": {"severity": "error"}}, "flow": {"order": true}}`,
	} {
		s.mu.Lock()
		kept := s.flowBuild
		s.initOpts = []byte(settings)
		s.mu.Unlock()
		if reflow, err := s.reconfigure(); err != nil || reflow {
			t.Fatalf("%s: summaries owed %v (%v)", settings, reflow, err)
		}
		s.mu.Lock()
		same := s.flowBuild == kept
		s.mu.Unlock()
		if want := settings == `{"rules": {"UntrustedShellCommand": {"severity": "error"}}}`; same != want {
			t.Fatalf("%s: build in use kept %v, want %v", settings, same, want)
		}
	}
	// The flow order changed: the next edit builds them all.
	s.reindexDoc(uri)
	waitFor(t, s, "the summaries not built again", func() bool { return s.flowBuild != nil })
	if builds.Load() != 1 {
		t.Fatalf("%d full builds after the flow order changed, want 1", builds.Load())
	}
	builds.Store(0)
	s.mu.Lock()
	s.initOpts = []byte(`{"rules": {"UntrustedShellCommand": {"severity": "warning"}}, "flow": {"order": true}}`)
	s.mu.Unlock()
	if _, err := s.reconfigure(); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	before := s.flowBuild
	s.docs[uri].text = []byte("<?php function invoke($arg) { exec($arg); }")
	s.mu.Unlock()
	s.reindexDoc(uri)
	s.mu.Lock()
	updated := s.flowBuild != nil && s.flowBuild != before
	s.mu.Unlock()
	if builds.Load() != 0 || !updated {
		t.Fatalf("%d full builds after a severity change, updated %v: want an update", builds.Load(), updated)
	}
	// No rule reads the summaries any more: the build is let go.
	s.mu.Lock()
	s.initOpts = []byte(`{"rules": {"UntrustedShellCommand": {"enabled": false}}, "flow": {"order": true}}`)
	s.mu.Unlock()
	if _, err := s.reconfigure(); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.flowBuild != nil {
		t.Fatal("the summary build kept with no rule reading it")
	}
}
