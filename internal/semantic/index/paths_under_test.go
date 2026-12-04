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
	f := filepath.FromSlash
	under := ix.PathsUnder([]string{f("/p/legacy/"), f("/p/legacy/deep"), f("/p/none")})
	want := map[string][]string{
		f("/p/legacy"):      {f("/p/legacy/a.php"), f("/p/legacy/b.php"), f("/p/legacy/deep/c.php")},
		f("/p/legacy/deep"): {f("/p/legacy/deep/c.php")},
	}
	if len(under) != len(want) {
		t.Fatalf("PathsUnder = %v, want %v", under, want)
	}
	for dir, paths := range want {
		if !slices.Equal(under[dir], paths) {
			t.Errorf("under %s: %v, want %v", dir, under[dir], paths)
		}
	}
	ix.Freeze()
	if got := ix.PathsUnder([]string{f("/p/none")}); got != nil {
		t.Errorf("PathsUnder of a folder no file is under = %v", got)
	}
}
