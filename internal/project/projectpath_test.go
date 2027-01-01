package project

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/janalis/custos/internal/testing/testbudget"
)

// Project paths do not depend on the working directory or on directories
// above the project.
func TestDiskProjectPaths(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{
		"tests/app/custos.json", "tests/app/src/Db.php", "tests/app/tests/DbTest.php",
		"tests/app/tests/pkg/composer.json", "tests/app/tests/pkg/src/Db.php",
		"lib/src/Db.php", "lib/tests/fixture/composer.json", "lib/tests/fixture/src/Db.php",
		"lib/composer.json", "lib/pkg/composer.json", "lib/pkg/src/Db.php", "lib/pkg/testdata/Db.php",
		"plain/tests/Db.php", "plain/src/Db.php",
	} {
		full := filepath.Join(base, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, full, "{}")
	}
	for _, tc := range []struct {
		name, cwd, path, want string
	}{
		{"below an outer tests directory, absolute", "", "tests/app/src/Db.php", "src/Db.php"},
		{"below an outer tests directory, relative", "tests/app", "src/Db.php", "src/Db.php"},
		{"from inside the project", "tests/app/tests", "DbTest.php", "tests/DbTest.php"},
		{"custos.json outranks a nested composer.json", "tests/app/tests/pkg/src", "Db.php", "tests/pkg/src/Db.php"},
		{"outermost composer.json", "lib/pkg/src", "Db.php", "pkg/src/Db.php"},
		{"fixture application with its own composer.json", "lib/tests/fixture/src", "Db.php", "tests/fixture/src/Db.php"},
		{"no marker: relative to the fallback", "plain", "tests/Db.php", "tests/Db.php"},
		{"no marker: outside the fallback", "plain/src", "../tests/Db.php", filepath.ToSlash(filepath.Join(base, "plain/tests/Db.php"))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.FromSlash(tc.path)
			if tc.cwd == "" {
				path = filepath.Join(base, path)
			} else {
				t.Chdir(filepath.Join(base, filepath.FromSlash(tc.cwd)))
			}
			if got := DiskProjectPaths(".")(path); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestProjectPathsKeepsWhatItCannotRelate(t *testing.T) {
	paths := ProjectPaths(func(string) bool { return false }, "/root")
	if got := paths("relative/a.php"); got != "relative/a.php" {
		t.Fatal(got)
	}
	// Answers are cached per directory.
	asked := 0
	paths = ProjectPaths(func(name string) bool { asked++; return filepath.ToSlash(name) == "src/custos.json" }, ".")
	if paths("src/a.php") != "a.php" || paths("src/b.php") != "b.php" || asked != 1 {
		t.Fatal(asked)
	}
}

// A root found is remembered until Forget: a custos.json created below it
// then moves the root of the files below.
func TestProjectRootsForgetAll(t *testing.T) {
	files := map[string]bool{"/p/composer.json": true}
	r := NewProjectRoots(func(name string) bool { return files[filepath.ToSlash(name)] }, "/p")
	path := filepath.FromSlash("/p/packages/x/src/A.php")
	if got := r.Path(path); got != "packages/x/src/A.php" {
		t.Fatalf("before: %q", got)
	}
	files["/p/packages/x/custos.json"] = true
	if got := r.Path(path); got != "packages/x/src/A.php" {
		t.Fatalf("remembered: %q", got)
	}
	r.Forget(filepath.FromSlash("/p"))
	if got := r.Path(path); got != "src/A.php" {
		t.Errorf("reset: %q, want src/A.php", got)
	}
}

// A Forget while a walk runs waits for it: the walk stores no root found
// before the Forget.
func TestProjectRootsForgetDuringAWalk(t *testing.T) {
	var mu sync.Mutex
	files := map[string]bool{"/p/composer.json": true}
	entered, release := make(chan struct{}), make(chan struct{})
	first := true
	r := NewProjectRoots(func(name string) bool {
		mu.Lock()
		wait := first
		first = false
		found := files[filepath.ToSlash(name)]
		mu.Unlock()
		if wait {
			close(entered)
			<-release
		}
		return found
	}, "/p")
	path := filepath.FromSlash("/p/x/src/A.php")
	walked := make(chan string)
	go func() { walked <- r.Path(path) }()
	<-entered // the walk read no custos.json in x/src
	mu.Lock()
	files["/p/x/src/custos.json"] = true
	mu.Unlock()
	reset := make(chan struct{})
	go func() { r.Forget(filepath.FromSlash("/p")); close(reset) }()
	select {
	case <-reset: // a Forget not waiting: the walk then stores a stale root
	case <-time.After(testbudget.Of(50 * time.Millisecond)):
	}
	close(release)
	<-walked
	<-reset
	if got := r.Path(path); got != "A.php" {
		t.Errorf("after the reset: %q, want A.php", got)
	}
}

// Forget drops the roots of the folders at or below a path deleted, and
// those found there; the others stay remembered.
func TestProjectRootsForget(t *testing.T) {
	files := map[string]bool{"/p/composer.json": true, "/p/x/custos.json": true}
	asked := 0
	r := NewProjectRoots(func(name string) bool { asked++; return files[filepath.ToSlash(name)] }, "/p")
	a, b, c := filepath.FromSlash("/p/x/src/A.php"), filepath.FromSlash("/p/y/B.php"), filepath.FromSlash("/p/x/C.php")
	r.Path(a)
	r.Path(b)
	r.Path(c)
	delete(files, "/p/x/custos.json")
	r.Forget(filepath.FromSlash("/p/x")) // deleted with its custos.json, created again without
	n := asked
	if got := r.Path(b); got != "y/B.php" || asked != n {
		t.Errorf("kept: %q, %d looks", got, asked-n)
	}
	if got := r.Path(a); got != "x/src/A.php" {
		t.Errorf("forgotten: %q", got)
	}
	if got := r.Path(c); got != "x/C.php" {
		t.Errorf("forgotten: %q", got)
	}
}

// Forget takes a batch of paths.
func TestProjectRootsForgetBatch(t *testing.T) {
	r := NewProjectRoots(func(string) bool { return false }, "/p")
	a, b, c := filepath.FromSlash("/p/a/A.php"), filepath.FromSlash("/p/b/B.php"), filepath.FromSlash("/p/c/C.php")
	asked := 0
	r.exists = func(string) bool { asked++; return false }
	r.Path(a)
	r.Path(b)
	r.Path(c)
	r.Forget(filepath.FromSlash("/p/a"), filepath.FromSlash("/p/b"))
	n := asked
	r.Path(c)
	if asked != n {
		t.Error("a root kept was looked for again")
	}
	for _, path := range []string{a, b} {
		n = asked
		r.Path(path)
		if asked == n {
			t.Errorf("%s: its root forgotten was not looked for again", path)
		}
	}
}

// A path outside the workspace (spelled otherwise: a link resolved)
// forgets every root.
func TestProjectRootsForgetOutside(t *testing.T) {
	asked := 0
	r := NewProjectRoots(func(string) bool { asked++; return false }, filepath.FromSlash("/p"))
	a := filepath.FromSlash("/p/a/A.php")
	r.Path(a)
	r.Forget(filepath.FromSlash("/real/p/b"))
	n := asked
	r.Path(a)
	if asked == n {
		t.Error("a path outside the workspace kept the roots")
	}
}

// A path spelled in another case (a filesystem ignoring it, as macOS's and
// Windows' do by default) forgets the roots below it: forgetting too much
// on one that does not costs a look only.
func TestProjectRootsForgetIgnoresCase(t *testing.T) {
	for _, c := range []struct{ doc, gone string }{
		{"/P/Packages/X/src/A.php", "/P/packages/x"},
		{"/P/packages/x/src/A.php", "/P/Packages/X"},
	} {
		asked := 0
		r := NewProjectRoots(func(string) bool { asked++; return false }, filepath.FromSlash("/P"))
		a, b := filepath.FromSlash(c.doc), filepath.FromSlash("/P/other/B.php")
		r.Path(a)
		r.Path(b)
		r.Forget(filepath.FromSlash(c.gone))
		n := asked
		r.Path(b)
		if asked != n {
			t.Errorf("%s: a root elsewhere was forgotten", c.gone)
		}
		r.Path(a)
		if asked == n {
			t.Errorf("%s: the root below it, spelled %s, was kept", c.gone, c.doc)
		}
	}
}

func TestAtOrBelow(t *testing.T) {
	for _, c := range []struct {
		path, dir string
		want      bool
	}{
		{"/p/a", "/p", true},
		{"/p", "/p", true},
		{"/P/A/b", "/p/a", true},
		{"/pa", "/p", false},
		{"/p", "/p/a", false},
		{"/q/a", "/p", false},
		{"/p/a", "/", true},
		{"/w/Σx/src", "/w/ςx", true}, // σ, ς and Σ fold together
		{"/w/ſrc", "/w/SRC", true},   // as do ſ and s
		{"/w/x", "/w/y", false},
		{"/w/\u00e9", "/w/\u00fc", false},  // é and ü
		{"/w/A\u00e9", "/w/a\u00e9", true}, // é met after a fold
		{"/w/\u00e9/a", "/w/\u00c9", true}, // é and É share a first byte
		{"/w/k", "/w/\u212a", true},        // the Kelvin sign folds to k
		{"/w/ab", "/w/a", false},
		{"/w/a/b", "/w/A/", true},
		{"/wa/b", "/wA/", true},       // the separator met after a fold
		{"/w/\xfe", "/w/\xff", false}, // not UTF-8: byte for byte
		{"/w/\xff/a", "/w/\xff", true},
		{"/w/\xff", "/w/\xef\xbf\xbd", false}, // nor the replacement rune
		{"/w/\xef\xbf\xbd", "/w/\xff", false},
		{"/w/\xef", "/w/\xef\xbf\xbd", false}, // a lead byte cut short
		{"a/b", ".", true},                    // relative roots
		{".", ".", true},
		{"..", ".", false},
		{"../a", ".", false},
		{"..a", ".", true},
		{"/a", ".", false},
		{"A/b", "a", true},
	} {
		path, dir := filepath.FromSlash(c.path), filepath.FromSlash(c.dir)
		if got := AtOrBelow(path, dir); got != c.want {
			t.Errorf("AtOrBelow(%q, %q) = %v, want %v", path, dir, got, c.want)
		}
	}
}

// Forget over the roots of a large workspace's open folders: no copy of
// a folder name under the lock.
func BenchmarkProjectRootsForget(b *testing.B) {
	r := NewProjectRoots(func(string) bool { return false }, filepath.FromSlash("/Users/Dev/Project"))
	for i := range 1000 {
		r.Path(filepath.FromSlash(fmt.Sprintf("/Users/Dev/Project/Src/Module%d/Sub/A.php", i)))
	}
	gone := filepath.FromSlash("/Users/Dev/Project/var/cache/x")
	b.ReportAllocs()
	for b.Loop() {
		r.Forget(gone)
	}
}

// Forget cleans the paths it is given (a trailing separator).
func TestProjectRootsForgetCleans(t *testing.T) {
	asked := 0
	r := NewProjectRoots(func(string) bool { asked++; return false }, filepath.FromSlash("/w/./"))
	a := filepath.FromSlash("/w/p/x/A.php")
	r.Path(a)
	r.Forget(filepath.FromSlash("/w/p/x/"))
	n := asked
	r.Path(a)
	if asked == n {
		t.Error("a path with a trailing separator kept the roots below it")
	}
	b := filepath.FromSlash("/w/q/B.php")
	r.Path(b)
	r.Forget(filepath.FromSlash("/w/p/"))
	n = asked
	r.Path(b)
	if asked != n {
		t.Error("a fallback not clean forgot every root")
	}
}

// Relative roots (a snapshot's): a path forgets the roots below it only.
func TestProjectRootsForgetRelative(t *testing.T) {
	asked := 0
	r := NewProjectRoots(func(string) bool { asked++; return false }, "")
	a, b := filepath.FromSlash("a/b/A.php"), filepath.FromSlash("c/B.php")
	r.Path(a)
	r.Path(b)
	r.Forget(filepath.FromSlash("a/b"))
	n := asked
	r.Path(b)
	if asked != n {
		t.Error("a relative path forgot every root")
	}
	r.Path(a)
	if asked == n {
		t.Error("a relative path kept the roots below it")
	}
}

func TestTrimFolder(t *testing.T) {
	for _, c := range []struct{ path, dir, rest string }{
		{"/p/a/b", "/p", "a/b"},
		{"/P/A/b", "/p/a", "b"},
		{"/p", "/p", ""},
		{"/p/a", "/", "p/a"},
		{"/wa/b", "/wA/", "b"},
		{"a/b", ".", "a/b"},
		{".", ".", ""},
		{"..a", ".", "..a"},
	} {
		path, dir := filepath.FromSlash(c.path), filepath.FromSlash(c.dir)
		if rest, ok := trimFolder(path, dir); !ok || rest != filepath.FromSlash(c.rest) {
			t.Errorf("trimFolder(%q, %q) = %q, %v, want %q", path, dir, rest, ok, c.rest)
		}
	}
	for _, c := range [][2]string{{"/q", "/p"}, {"../x", "."}} {
		if rest, ok := trimFolder(filepath.FromSlash(c[0]), filepath.FromSlash(c[1])); ok || rest != "" {
			t.Errorf("outside: %q, %v", rest, ok)
		}
	}
}

// A project path that is a link holds its own settings; the walk enters
// no folder below it, in any case.
func TestScopeFormatsBelowALinkedPath(t *testing.T) {
	root, target := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(target, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, "lib")); err != nil {
		t.Skip("no symbolic links:", err)
	}
	sc := IndexScope(root, []string{filepath.Join(root, "lib")}, nil)
	if !sc.Formats(filepath.Join(root, "lib")) {
		t.Error("the linked project path itself")
	}
	for _, dir := range []string{filepath.Join(root, "lib", "sub"), filepath.Join(root, "LIB", "sub")} {
		if sc.Formats(dir) {
			t.Errorf("%s: below a linked project path", dir)
		}
	}
}
