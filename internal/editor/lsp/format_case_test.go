package lsp

import (
	"path/filepath"
	"testing"
)

// Folders spelled in another letter case than the open documents (a
// filesystem ignoring it, as macOS's does) still change their settings.
func TestFormatEventsInAnotherCase(t *testing.T) {
	root := t.TempDir()
	cfg := testConfig(root)
	cfg.Paths = []string{"src"}
	doc := filepath.Join(root, "pkg", "src", "A.php")
	open := []string{doc}
	for _, c := range []struct {
		name   string
		held   []string
		change fileChange
	}{
		{"an .editorconfig changed", nil, fileChange{URI: "file://" + filepath.Join(root, "Pkg", ".editorconfig"), Type: 2}},
		{"a folder deleted holding one", []string{filepath.Join(root, "pkg")}, fileChange{URI: "file://" + filepath.Join(root, "Pkg"), Type: 3}},
		{"its name in another case", nil, fileChange{URI: "file://" + filepath.Join(root, "pkg", ".EditorConfig"), Type: 2}},
	} {
		if changed, _, _ := formatConfigChanged(cfg, open, c.held, []fileChange{c.change}); !changed {
			t.Errorf("%s: settings kept", c.name)
		}
	}
}

// A change in a folder read, spelled in another case, is recorded as the
// documents spell it: a document opened below later finds it.
func TestMarkUnreadInAnotherCase(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "w")
	read := filepath.Join(root, "pkg")
	s := &Server{docs: map[string]*document{}, formatRead: map[string]bool{read: true}}
	if s.markUnread([]string{filepath.Join(root, "Pkg")}, nil) || !s.formatStale[read] {
		t.Errorf("an .editorconfig changed in another case: %v", s.formatStale)
	}
	s.formatStale = nil
	if s.markUnread(nil, []string{filepath.Join(root, "PKG")}) || !s.formatStale[read] {
		t.Errorf("a folder gone in another case: %v", s.formatStale)
	}
	s.formatStale = nil
	if s.markUnread([]string{filepath.Join(root, "other")}, nil) || s.formatStale != nil {
		t.Errorf("a folder never read: %v", s.formatStale)
	}
	s.markUnread([]string{filepath.Join(root, "PKG")}, nil)
	if !s.formatStaleAbove(filepath.Join(read, "A.php")) {
		t.Error("a document opened below does not find the record")
	}
}

// Other formatters' files at the root, in any case.
func TestOtherFormatterInAnotherCase(t *testing.T) {
	root := t.TempDir()
	cfg := testConfig(root)
	if changed, _, _ := formatConfigChanged(cfg, nil, nil, []fileChange{{URI: "file://" + filepath.Join(root, "Pint.JSON"), Type: 2}}); !changed {
		t.Error("Pint.JSON at the root: settings kept")
	}
}

// The configuration root spelled in another case than the event.
func TestOtherFormatterAtTheRootInAnotherCase(t *testing.T) {
	base := t.TempDir()
	cfg := testConfig(filepath.Join(base, "Proj"))
	if changed, _, _ := formatConfigChanged(cfg, nil, nil, []fileChange{{URI: "file://" + filepath.Join(base, "proj", "pint.json"), Type: 2}}); !changed {
		t.Error("pint.json at the root in another case: settings kept")
	}
}
