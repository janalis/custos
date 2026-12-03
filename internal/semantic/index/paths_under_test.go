package index

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestPathsUnder(t *testing.T) {
	base := New(nil)
	base.Add(&FileSymbols{Path: filepath.FromSlash("/p/legacy/base.php")})
	ix := New(base)
	for _, p := range []string{"/p/legacy/b.php", "/p/legacy/a.php", "/p/legacy/deep/c.php", "/p/legacyx/d.php", "/p/other.php"} {
		ix.Add(&FileSymbols{Path: filepath.FromSlash(p)})
	}
	want := []string{filepath.FromSlash("/p/legacy/a.php"), filepath.FromSlash("/p/legacy/b.php"), filepath.FromSlash("/p/legacy/deep/c.php")}
	for _, dir := range []string{"/p/legacy", "/p/legacy/"} {
		if got := ix.PathsUnder(filepath.FromSlash(dir)); !slices.Equal(got, want) {
			t.Errorf("PathsUnder(%q) = %v, want %v", dir, got, want)
		}
	}
	ix.Freeze()
	if got := ix.PathsUnder(filepath.FromSlash("/p/none")); got != nil {
		t.Errorf("PathsUnder of a folder no file is under = %v", got)
	}
}
