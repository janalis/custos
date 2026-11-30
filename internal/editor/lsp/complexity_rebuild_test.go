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
	original := buildScanCosts
	t.Cleanup(func() { buildScanCosts = original })
	buildScanCosts = func(scope, exclude []string, sources map[string][]byte, opt syntax.Options, ix *index.Index, php phpversion.Version) *complexity.ScanSnapshot {
		builds++
		return original(scope, exclude, sources, opt, ix, php)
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
	builds = 0
	s.reflow(uri, otherURI)
	if builds != 1 {
		t.Fatalf("two edited documents built the scope %d times, want 1", builds)
	}
	builds = 0
	s.reanalyzeAll()
	if builds != 0 {
		t.Fatalf("unchanged inputs rebuilt the scope %d times", builds)
	}
	if err := os.WriteFile(filepath.Join(root, "helper.php"), []byte(`<?php function helper(){}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(root, "helper.php"), Type: 1}})
	if builds == 0 {
		t.Fatal("an on-disk change kept the old scope")
	}
}
