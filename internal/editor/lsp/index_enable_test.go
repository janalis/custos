package lsp

import (
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/janalis/custos/internal/inspection/rules/unescapedhtmloutput"
	"github.com/janalis/custos/internal/testing/testbudget"
)

// A rule reading the project index enabled in custos.json, none needed
// before: the index is built.
func TestEnablingAnIndexRuleBuildsTheIndex(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnnecessarySemicolon": {"enabled": false}}}`})
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if s.needsIndex() {
		t.Fatal("the rule disabled, an index needed: not the case tested")
	}
	writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnnecessarySemicolon": {"enabled": true}}}`})
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 2}})
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.mu.Lock()
		busy, ix, starts := s.indexing, s.index, s.indexStarts
		s.mu.Unlock()
		if !busy && ix != nil {
			if starts != 1 {
				t.Fatalf("%d builds begun", starts)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d builds begun, index %v: none built", starts, ix != nil)
		}
		time.Sleep(time.Millisecond)
	}
}

// waitFor polls cond until it holds, failing with what past the deadline.
func waitFor(t *testing.T, s *Server, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.mu.Lock()
		ok := cond()
		s.mu.Unlock()
		if ok {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal(what)
		}
		time.Sleep(time.Millisecond)
	}
}

// A rule reading flow summaries enabled while the index is built already:
// the summaries are built.
func TestEnablingAFlowRuleBuildsTheSummaries(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": false}}}`,
		"a.php":       "<?php function f($x) { return $x; }",
	})
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	if s.engine.NeedsFlow() || s.flow != nil {
		t.Fatal("summaries without a flow rule: not the case tested")
	}
	writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": true}}}`})
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 2}})
	waitFor(t, s, "flow rule enabled: no summaries built", func() bool { return s.flow != nil })
}

// The first configuration failed (custos.json invalid as the editor
// started), then fixed: the index initialized could not begin is built.
func TestFixedConfigurationBuildsTheIndex(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	s.mu.Lock()
	s.engine, s.cfg, s.initialized = nil, nil, true // as after a failed configuration
	s.mu.Unlock()
	writeTree(t, dir, map[string]string{"custos.json": `{}`})
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 2}})
	waitFor(t, s, "configuration fixed: no index built", func() bool { return !s.indexing && s.index != nil })
}

// Before initialized, a configuration begins no build: initialized does.
func TestConfigurationBeforeInitializedBuildsNothing(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	s.mu.Lock()
	s.engine, s.cfg = nil, nil
	s.mu.Unlock()
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.indexStarts != 0 {
		t.Fatal("a build begun before initialized")
	}
}
