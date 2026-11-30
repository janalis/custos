package lsp

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/complexity"
	"github.com/janalis/custos/internal/semantic/index"

	"github.com/janalis/custos/internal/inspection/rules/repeatedunicodeprefixscan"
)

func TestQuadraticRegressionUnsavedDependencyBodyRefreshesCaller(t *testing.T) {
	root := t.TempDir()
	helper := filepath.Join(root, "helper.php")
	caller := filepath.Join(root, "caller.php")
	const dependency = `<?php namespace Review; function decode(string $text){return \mb_strlen($text);}`
	const source = `<?php namespace Review; function walk(string $text){for($cursor=0;$cursor<strlen($text);$cursor++){echo decode(substr($text,0,$cursor));}}`
	for path, text := range map[string]string{filepath.Join(root, "custos.json"): `{"php":"8.4","rules":{"RepeatedUnicodePrefixScan":{"enabled":true}}}`, helper: dependency, caller: source} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	useRules(t, repeatedunicodeprefixscan.New())
	cl := startServer(t)
	cl.initialize(map[string]any{"rootUri": "file://" + root})
	callerURI, helperURI := "file://"+caller, "file://"+helper
	cl.open(helperURI, dependency)
	cl.open(callerURI, source)
	cl.diagsAt(callerURI, 1, 1)
	cl.change(helperURI, 2, `<?php namespace Review; function decode(string $text){return \strlen($text);}`)
	cl.diagsAt(callerURI, 1, 0)
	if disk, err := os.ReadFile(helper); err != nil || string(disk) != dependency {
		t.Fatal("LSP overlay wrote source", err, string(disk))
	}
}

func TestQuadraticRegressionRejectsStaleCostPublication(t *testing.T) {
	for _, mutation := range []string{"engine", "config", "count", "path", "text", "disk"} {
		t.Run(mutation, func(t *testing.T) {
			root := t.TempDir()
			s := whiteBox(t, root, io.Discard, repeatedunicodeprefixscan.New())
			s.cfg.Rules = map[string]analysis.RuleConfig{"RepeatedUnicodePrefixScan": {Enabled: func() *bool { v := true; return &v }()}}
			e, err := analysis.NewEngine([]analysis.Rule{repeatedunicodeprefixscan.New()}, analysis.Config{Only: []string{"RepeatedUnicodePrefixScan"}})
			if err != nil {
				t.Fatal(err)
			}
			s.engine = e
			path := filepath.Join(root, "caller.php")
			s.docs["file://"+path] = &document{path: path, text: []byte("<?php function f(){}")}
			original := buildScanCosts
			t.Cleanup(func() { buildScanCosts = original })
			buildScanCosts = func(prev *complexity.ScanSnapshot, scope, exclude []string, sources map[string][]byte, opt syntax.Options, ix *index.Index, php phpversion.Version) *complexity.ScanSnapshot {
				snapshot := original(prev, scope, exclude, sources, opt, ix, php)
				s.mu.Lock()
				defer s.mu.Unlock()
				switch mutation {
				case "engine":
					s.engine = nil
				case "config":
					s.cfg = nil
				case "count":
					delete(s.docs, "file://"+path)
				case "path":
					s.docs["file://"+path].path = filepath.Join(root, "other.php")
				case "text":
					s.docs["file://"+path].text = []byte("<?php function changed(){}")
				case "disk":
					s.diskGeneration++
				}
				return snapshot
			}
			if s.refreshComplexity() {
				t.Fatal("published costs after inputs changed")
			}
		})
	}
}

func TestQuadraticRegressionWatchedDependencyBodyRefreshesCaller(t *testing.T) {
	root := t.TempDir()
	helper := filepath.Join(root, "helper.php")
	caller := filepath.Join(root, "caller.php")
	const source = `<?php namespace Review; function walk(string $text){for($cursor=0;$cursor<strlen($text);$cursor++){echo decode(substr($text,0,$cursor));}}`
	for path, text := range map[string]string{filepath.Join(root, "custos.json"): `{"php":"8.4","rules":{"RepeatedUnicodePrefixScan":{"enabled":true}}}`, helper: `<?php namespace Review; function decode(string $text){return \mb_strlen($text);}`, caller: source} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	useRules(t, repeatedunicodeprefixscan.New())
	cl := startServer(t)
	cl.initialize(map[string]any{"rootUri": "file://" + root, "capabilities": map[string]any{"workspace": map[string]any{"didChangeWatchedFiles": map[string]any{"dynamicRegistration": true}}}})
	uri := "file://" + caller
	cl.open(uri, source)
	cl.diagsAt(uri, 1, 1)
	result := cl.call(20, "textDocument/codeAction", map[string]any{"textDocument": map[string]any{"uri": uri}, "range": map[string]any{"start": map[string]any{"line": 0, "character": 0}, "end": map[string]any{"line": 0, "character": len(source)}}, "context": map[string]any{"diagnostics": []any{}, "only": []string{"quickfix"}}})
	var actions []codeAction
	if err := json.Unmarshal(result.Result, &actions); err != nil || len(actions) > 0 {
		t.Fatalf("cost finding offered actions: %s %v", result.Result, err)
	}
	if err := os.WriteFile(helper, []byte(`<?php namespace Review; function decode(string $text){return \strlen($text);}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cl.c.notify("workspace/didChangeWatchedFiles", map[string]any{"changes": []any{map[string]any{"uri": "file://" + helper, "type": 2}}}); err != nil {
		t.Fatal(err)
	}
	cl.diagsAt(uri, 1, 0)
}

// A flow publication landing while costs are built must not discard them,
// nor the costs discard it: both layer onto the same index and config.
func TestQuadraticRegressionCostsSurviveConcurrentFlowPublication(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, repeatedunicodeprefixscan.New())
	s.cfg.Rules = map[string]analysis.RuleConfig{"RepeatedUnicodePrefixScan": {Enabled: func() *bool { v := true; return &v }()}}
	e, err := analysis.NewEngine([]analysis.Rule{repeatedunicodeprefixscan.New()}, analysis.Config{Only: []string{"RepeatedUnicodePrefixScan"}})
	if err != nil {
		t.Fatal(err)
	}
	s.engine = e
	path := filepath.Join(root, "caller.php")
	s.docs["file://"+path] = &document{path: path, text: []byte("<?php function f(){}")}
	original := buildScanCosts
	t.Cleanup(func() { buildScanCosts = original })
	var flowed *analysis.Engine
	buildScanCosts = func(prev *complexity.ScanSnapshot, scope, exclude []string, sources map[string][]byte, opt syntax.Options, ix *index.Index, php phpversion.Version) *complexity.ScanSnapshot {
		snapshot := original(prev, scope, exclude, sources, opt, ix, php)
		s.mu.Lock()
		defer s.mu.Unlock()
		flowed = s.engine.WithFlow(nil)
		s.engine = flowed
		return snapshot
	}
	if !s.refreshComplexity() {
		t.Fatal("costs discarded by a concurrent flow publication")
	}
	if s.engine == flowed || s.engine.ComplexityDigest() == "" {
		t.Fatal("costs not layered onto the current engine")
	}
}
