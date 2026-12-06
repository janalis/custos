package lsp

import (
	"fmt"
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

// An .editorconfig under the project paths, the event spelling the root
// or a project path in another case, nothing open below.
func TestFormatEventsUnderProjectPathsInAnotherCase(t *testing.T) {
	base := t.TempDir()
	cfg := testConfig(filepath.Join(base, "Proj"), "src")
	for _, rel := range []string{"proj/src/.editorconfig", "Proj/SRC/lib/.editorconfig", "PROJ/.editorconfig"} {
		uri := "file://" + filepath.Join(base, filepath.FromSlash(rel))
		if changed, _, _ := formatConfigChanged(cfg, nil, nil, []fileChange{{URI: uri, Type: 2}}); !changed {
			t.Errorf("%s: settings kept", rel)
		}
	}
	if changed, _, _ := formatConfigChanged(cfg, nil, nil, []fileChange{{URI: "file://" + filepath.Join(base, "proj", "src", ".hidden", ".editorconfig"), Type: 2}}); changed {
		t.Error("a hidden folder's .editorconfig, in another case: settings changed")
	}
}

// A folder read under two spellings: a change records both.
func TestMarkUnreadRecordsEverySpelling(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "w")
	a, b := filepath.Join(root, "pkg"), filepath.Join(root, "Pkg")
	s := &Server{docs: map[string]*document{}, formatRead: map[string]bool{a: true, b: true}}
	if s.markUnread([]string{filepath.Join(root, "PKG")}, nil) || !s.formatStale[a] || !s.formatStale[b] {
		t.Errorf("an .editorconfig changed: %v", s.formatStale)
	}
	s.formatStale = nil
	if s.markUnread(nil, []string{filepath.Join(root, "PKG")}) || !s.formatStale[a] || !s.formatStale[b] {
		t.Errorf("a folder gone: %v", s.formatStale)
	}
}

// foldHash gives two paths one hash exactly when sameFolder holds (no
// collision among these).
func TestFoldHashAgreesWithSameFolder(t *testing.T) {
	paths := []string{
		"/w/pkg", "/w/Pkg", "/W/PKG", "/w/pk", "/w/é", "/w/É", "/w/k", "/w/K", "/w/K",
		"/w/s", "/w/ſ", "/w/σ", "/w/ς", "/w/Σ", "/w/\xff", "/w/\u00ff", "/w/\xfe", "/w/�", "/",
	}
	for _, a := range paths {
		for _, b := range paths {
			a, b := filepath.FromSlash(a), filepath.FromSlash(b)
			if (foldHash(a) == foldHash(b)) != sameFolder(a, b) {
				t.Errorf("%q, %q: hashes %x, %x; same folder %v", a, b, foldHash(a), foldHash(b), sameFolder(a, b))
			}
		}
	}
}

// markUnread over a batch of a thousand files created outside every folder
// read, three hundred of them.
func BenchmarkMarkUnread(b *testing.B) {
	root := filepath.Join(string(filepath.Separator), "Users", "Dev", "Project")
	read := map[string]bool{}
	for i := range 300 {
		read[filepath.Join(root, "src", fmt.Sprintf("Module%d", i))] = true
	}
	unread := make([]string, 1000)
	for i := range unread {
		unread[i] = filepath.Join(root, "var", "log", fmt.Sprintf("app%d.log", i))
	}
	s := &Server{docs: map[string]*document{}, formatRead: read}
	b.ReportAllocs()
	for b.Loop() {
		s.markUnread(unread, nil)
	}
}

// No folder read: no index built.
func TestMarkUnreadWithNothingRead(t *testing.T) {
	s := &Server{docs: map[string]*document{}}
	if s.markUnread([]string{filepath.FromSlash("/w/pkg")}, []string{filepath.FromSlash("/w/gone")}) || s.formatStale != nil {
		t.Errorf("records with nothing read: %v", s.formatStale)
	}
}

// Hashes colliding, a change records only the folders it names.
func TestMarkUnreadThroughCollisions(t *testing.T) {
	defer func(h func(string) uint64) { foldHashOf = h }(foldHashOf)
	foldHashOf = func(string) uint64 { return 0 }
	root := filepath.Join(string(filepath.Separator), "w")
	a, b := filepath.Join(root, "pkg"), filepath.Join(root, "other")
	s := &Server{docs: map[string]*document{}, formatRead: map[string]bool{a: true, b: true}}
	if s.markUnread([]string{filepath.Join(root, "PKG")}, nil) || !s.formatStale[a] || s.formatStale[b] {
		t.Errorf("an .editorconfig changed: %v", s.formatStale)
	}
	s.formatStale = nil
	if s.markUnread(nil, []string{filepath.Join(root, "Pkg")}) || !s.formatStale[a] || s.formatStale[b] {
		t.Errorf("a folder gone: %v", s.formatStale)
	}
}
