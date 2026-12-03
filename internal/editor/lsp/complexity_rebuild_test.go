package lsp

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/janalis/custos/internal/inspection/rules/repeatedunicodeprefixscan"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/complexity"
	"github.com/janalis/custos/internal/semantic/index"
)

// An edit rebuilds the complexity scope once, after the flow update
// re-indexed the buffer: the edited document is analyzed first, from its own
// text. Analyzing the other documents afterwards reuses that scope.
func TestComplexityScopeRebuiltOnlyWhenInputsChange(t *testing.T) {
	defer func(d time.Duration) { FlowDelay = d }(FlowDelay)
	FlowDelay = time.Hour
	root := t.TempDir()
	caller := filepath.Join(root, "caller.php")
	const source = `<?php function walk(string $text){for($cursor=0;$cursor<strlen($text);$cursor++){echo mb_strlen(substr($text,0,$cursor));}}`
	for path, text := range map[string]string{filepath.Join(root, "custos.json"): `{"php":"8.4","rules":{"RepeatedUnicodePrefixScan":{"enabled":true}}}`, caller: source} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, repeatedunicodeprefixscan.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	builds := 0
	var reused []bool
	original := buildScanCosts
	t.Cleanup(func() { buildScanCosts = original })
	buildScanCosts = func(prev *complexity.ScanSnapshot, scope, exclude []string, sources map[string][]byte, opt syntax.Options, ix *index.Index, php phpversion.Version) *complexity.ScanSnapshot {
		builds++
		reused = append(reused, prev != nil)
		return original(prev, scope, exclude, sources, opt, ix, php)
	}
	uri := "file://" + caller
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: source}})
	s.reflow(uri)
	if builds != 1 {
		t.Fatalf("an opened document built the scope %d times, want 1", builds)
	}
	// Documents edited before one pause share one rebuild.
	other := filepath.Join(root, "other.php")
	otherURI := "file://" + other
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: otherURI, LanguageID: "php", Version: 1, Text: `<?php function other(){}`}})
	for _, u := range []string{uri, otherURI} {
		s.mu.Lock()
		s.docs[u].text = append(append([]byte(nil), s.docs[u].text...), "\n// edit"...)
		s.mu.Unlock()
		s.indexDoc(u)
	}
	builds, reused = 0, nil
	s.reflow(uri, otherURI)
	if builds != 1 {
		t.Fatalf("two edited documents built the scope %d times, want 1", builds)
	}
	// Opening a document changes the scope's files: built in full. Editing
	// buffers updates the view built before.
	if len(reused) != 1 || !reused[0] {
		t.Fatalf("buffer edits did not update the earlier view: %v", reused)
	}
	builds = 0
	s.reanalyzeAll()
	if builds != 0 {
		t.Fatalf("unchanged inputs rebuilt the scope %d times", builds)
	}
	if err := os.WriteFile(filepath.Join(root, "helper.php"), []byte(`<?php function helper(){}`), 0o600); err != nil {
		t.Fatal(err)
	}
	reused = nil
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(root, "helper.php"), Type: 1}})
	if builds == 0 || reused[0] {
		t.Fatal("an on-disk change kept the old scope", reused)
	}
}

// Saving an open document reports its file as changed on disk: the buffer,
// not the disk, already feeds the view, which keeps updating incrementally.
func TestSavedDocumentKeepsIncrementalView(t *testing.T) {
	defer func(d time.Duration) { FlowDelay = d }(FlowDelay)
	FlowDelay = time.Hour
	root := t.TempDir()
	caller := filepath.Join(root, "caller.php")
	const source = `<?php function walk(string $text){for($cursor=0;$cursor<strlen($text);$cursor++){echo mb_strlen(substr($text,0,$cursor));}}`
	for path, text := range map[string]string{filepath.Join(root, "custos.json"): `{"php":"8.4","rules":{"RepeatedUnicodePrefixScan":{"enabled":true}}}`, caller: source} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, repeatedunicodeprefixscan.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	var reused []bool
	original := buildScanCosts
	t.Cleanup(func() { buildScanCosts = original })
	buildScanCosts = func(prev *complexity.ScanSnapshot, scope, exclude []string, sources map[string][]byte, opt syntax.Options, ix *index.Index, php phpversion.Version) *complexity.ScanSnapshot {
		reused = append(reused, prev != nil)
		return original(prev, scope, exclude, sources, opt, ix, php)
	}
	uri := "file://" + caller
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: source}})
	s.reflow(uri)
	edit := func(text string) {
		s.mu.Lock()
		s.docs[uri].text = []byte(text)
		s.mu.Unlock()
		s.indexDoc(uri)
		s.reflow(uri)
	}
	edit(source + "\n// one")
	if err := os.WriteFile(caller, []byte(source+"\n// one"), 0o600); err != nil {
		t.Fatal(err)
	}
	s.watchedFilesChanged([]fileChange{{URI: uri, Type: 2}})
	edit(source + "\n// two")
	if len(reused) < 3 || !reused[len(reused)-1] {
		t.Fatalf("an edit after saving rebuilt the view in full: %v", reused)
	}
}

// A body changed on disk in a file of the view, or a saved document closed,
// updates the view; a file the view does not hold builds it in full.
func TestDiskChangesWithinTheViewUpdateIt(t *testing.T) {
	defer func(d time.Duration) { FlowDelay = d }(FlowDelay)
	FlowDelay = time.Hour
	root := t.TempDir()
	caller, helper := filepath.Join(root, "caller.php"), filepath.Join(root, "helper.php")
	const source = `<?php function walk(string $text){for($cursor=0;$cursor<strlen($text);$cursor++){echo decode(substr($text,0,$cursor));}}`
	const decode = `<?php function decode(string $text){return \mb_strlen($text);}`
	for path, text := range map[string]string{filepath.Join(root, "custos.json"): `{"php":"8.4","rules":{"RepeatedUnicodePrefixScan":{"enabled":true}}}`, caller: source, helper: decode} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, repeatedunicodeprefixscan.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	var reused []bool
	original := buildScanCosts
	t.Cleanup(func() { buildScanCosts = original })
	buildScanCosts = func(prev *complexity.ScanSnapshot, scope, exclude []string, sources map[string][]byte, opt syntax.Options, ix *index.Index, php phpversion.Version) *complexity.ScanSnapshot {
		reused = append(reused, prev != nil)
		return original(prev, scope, exclude, sources, opt, ix, php)
	}
	uri := "file://" + caller
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: source}})
	s.reflow(uri)
	last := func() bool { return len(reused) > 0 && reused[len(reused)-1] }
	write := func(path, text string) {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		s.watchedFilesChanged([]fileChange{{URI: "file://" + path, Type: 2}})
	}
	write(helper, `<?php function decode(string $text){ /* edited */ return \mb_strlen($text);}`)
	if !last() {
		t.Fatalf("a body changed on disk rebuilt the view: %v", reused)
	}
	s.close(uri)
	waitFileChanges(t, s)
	if !last() {
		t.Fatalf("closing a saved document rebuilt the view: %v", reused)
	}
	// A file outside the project, which the index build never reads,
	// changes nothing.
	builds := len(reused)
	write(filepath.Join(t.TempDir(), "outside.php"), `<?php function outside(){}`)
	if len(reused) != builds {
		t.Fatalf("a file outside the project rebuilt the view: %v", reused)
	}
	write(filepath.Join(root, "created.php"), `<?php function created(){}`)
	if last() {
		t.Fatalf("a new file updated the view: %v", reused)
	}
	if len(s.diskTouched) != 0 {
		t.Fatalf("changes a published view covers are still recorded: %v", s.diskTouched)
	}
	// A folder removed is one event, for the folder: counted when it held
	// files of the index.
	legacy := filepath.Join(root, "legacy")
	if err := os.MkdirAll(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(legacy, "old.php"), `<?php function old(){}`)
	if err := os.RemoveAll(legacy); err != nil {
		t.Fatal(err)
	}
	generation := s.diskGeneration
	s.watchedFilesChanged([]fileChange{{URI: "file://" + legacy, Type: 3}})
	if s.diskGeneration == generation {
		t.Fatal("a folder event was not counted")
	}
}
