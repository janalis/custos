package safeio

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// replaceFixture writes a.php holding old and returns its path, a reader of
// its content and a check that no temporary file is left.
func replaceFixture(t *testing.T) (path string, content func() string) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "a.php")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		beforeReplace, sameOwner = nil, ownersMatch
		entries, _ := os.ReadDir(filepath.Dir(path))
		for _, e := range entries {
			if filepath.Ext(e.Name()) == ".tmp" {
				t.Errorf("temporary file left: %s", e.Name())
			}
		}
	})
	return path, func() string {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
}

func perm(t *testing.T, path string) os.FileMode {
	t.Helper()
	st, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return st.Mode().Perm()
}

func replaceOld(t *testing.T, path, replacement string) error {
	t.Helper()
	return ReplaceFile(path, []byte("old"), []byte(replacement), perm(t, path))
}

func TestReplaceFile(t *testing.T) {
	path, content := replaceFixture(t)
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	before, _ := os.Stat(path)
	mode := perm(t, path)
	if err := replaceOld(t, path, "replacement"); err != nil || content() != "replacement" || perm(t, path) != mode {
		t.Fatal(err, content(), perm(t, path))
	}
	// Replaced in one step: another file took the name.
	if after, _ := os.Stat(path); os.SameFile(before, after) {
		t.Fatal("written in place")
	}
	if err := ReplaceFile(filepath.Join(filepath.Dir(path), "none", "a.php"), nil, nil, 0o644); err == nil {
		t.Fatal("missing directory")
	}
	if err := ReplaceFile(filepath.Join(filepath.Dir(path), "none.php"), nil, nil, 0o644); err == nil {
		t.Fatal("missing file")
	}
}

// A file edited since it was read keeps the edit, whenever it came.
func TestReplaceFileKeepsConcurrentEdits(t *testing.T) {
	path, content := replaceFixture(t)
	edit := func(text string) {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, text := range []string{"new", "a longer text", ""} { // same size, longer, shorter
		edit(text)
		if err := replaceOld(t, path, "replacement"); !errors.Is(err, ErrChanged) || content() != text {
			t.Fatal(text, err, content())
		}
	}
	edit("old")
	beforeReplace = func(*os.Root, string) { edit("late") }
	if err := replaceOld(t, path, "replacement"); !errors.Is(err, ErrChanged) || content() != "late" {
		t.Fatal(err, content())
	}
	beforeReplace = nil
	if err := ReplaceFile(path, []byte("late"), nil, perm(t, path)^0o200); err == nil || content() != "late" {
		t.Fatal("changed permissions", err)
	}
}

// What a rename would lose is written in place, still compared first.
func TestReplaceFileInPlace(t *testing.T) {
	path, content := replaceFixture(t)
	restore := func() {
		if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	same := func(name string, want string) {
		t.Helper()
		before, _ := os.Stat(path)
		err := replaceOld(t, path, want)
		after, _ := os.Stat(path)
		if err != nil || content() != want || !os.SameFile(before, after) {
			t.Fatal(name, err, content(), os.SameFile(before, after))
		}
	}
	sameOwner = func(os.FileInfo, os.FileInfo) bool { return false }
	same("another owner", "x")
	sameOwner = ownersMatch
	restore()
	beforeReplace = func(parent *os.Root, _ string) {
		entries, _ := os.ReadDir(parent.Name())
		for _, e := range entries {
			if filepath.Ext(e.Name()) == ".tmp" {
				_ = parent.Remove(e.Name())
			}
		}
	}
	same("failed rename", "a longer replacement")
	beforeReplace = nil
	restore()
	link := filepath.Join(filepath.Dir(path), "b.php")
	if err := os.Link(path, link); err != nil {
		t.Fatal(err)
	}
	same("hard link", "")
	if b, err := os.ReadFile(link); err != nil || len(b) != 0 {
		t.Fatal("the other link kept the old content", string(b), err)
	}
	if err := ReplaceFile(path, []byte("old"), []byte("x"), perm(t, path)); !errors.Is(err, ErrChanged) || content() != "" {
		t.Fatal(err, content())
	}
}

func TestRewriteRefusesLinks(t *testing.T) {
	path, content := replaceFixture(t)
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := rewrite(root, "none.php", nil, nil); err == nil {
		t.Fatal("missing file")
	}
	if err := os.Symlink("a.php", filepath.Join(filepath.Dir(path), "link.php")); err != nil {
		t.Skip(err)
	}
	if err := rewrite(root, "link.php", []byte("old"), []byte("x")); !errors.Is(err, ErrChanged) || content() != "old" {
		t.Fatal(err, content())
	}
}

func TestReplaceFaults(t *testing.T) {
	path, content := replaceFixture(t)
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	r := Replacement{Name: "a.php", Old: []byte("old"), New: []byte("x"), Perm: perm(t, path), Temp: "t.tmp", Sync: true, Open: CreateTemporary}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Replace(canceled, root, r); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	active, cancel := context.WithCancel(t.Context())
	late := r
	late.BeforeCommit = func(*os.Root, string) { cancel() }
	if err := Replace(active, root, late); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	missing := r
	missing.Name = "none.php"
	if err := Replace(t.Context(), root, missing); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	closed := r
	closed.Open = func(parent *os.Root, name string, perm os.FileMode) (*os.File, error) {
		f, err := CreateTemporary(parent, name, perm)
		_ = f.Close()
		return f, err
	}
	if err := Replace(t.Context(), root, closed); !errors.Is(err, os.ErrClosed) {
		t.Fatal(err)
	}
	// Without KeepOwner, a file of another owner is replaced too.
	sameOwner = func(os.FileInfo, os.FileInfo) bool { return false }
	kept := r
	kept.KeepOwner = true
	if err := Replace(t.Context(), root, kept); !errors.Is(err, errInPlace) {
		t.Fatal(err)
	}
	if content() != "old" {
		t.Fatal(content())
	}
	if err := Replace(t.Context(), root, r); err != nil || content() != "x" {
		t.Fatal(err, content())
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if _, err := linkCount(f); err == nil {
		t.Fatal("links of a closed file")
	}
}

// A file that cannot be read has not changed: the error says what it is.
func TestReplaceReportsReadErrors(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs Unix permissions")
	}
	path, _ := replaceFixture(t)
	if err := os.Chmod(path, 0o200); err != nil {
		t.Fatal(err)
	}
	if err := replaceOld(t, path, "x"); !errors.Is(err, os.ErrPermission) || errors.Is(err, ErrChanged) {
		t.Fatal(err)
	}
}

// A file its permissions protect is refused, though a rename would replace
// it; a directory taking no new file does not stop a file that is writable.
func TestReplaceFileFollowsPermissions(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs Unix permissions")
	}
	path, content := replaceFixture(t)
	if err := os.Chmod(path, 0o444); err != nil {
		t.Fatal(err)
	}
	if err := replaceOld(t, path, "x"); !errors.Is(err, os.ErrPermission) || content() != "old" {
		t.Fatal(err, content())
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(path)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	if err := replaceOld(t, path, "x"); err != nil || content() != "x" {
		t.Fatal(err, content())
	}
}
