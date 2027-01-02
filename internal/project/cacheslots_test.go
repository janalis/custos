package project

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/untrustedshellcommand"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/infer"
)

// A run over one file, as a pre-commit hook makes, leaves the caches of the
// run over the whole project warm, and the reverse.
func TestNarrowRunKeepsTheProjectWarm(t *testing.T) {
	root, cache := t.TempDir(), t.TempDir()
	src := filepath.Join(root, "src")
	files := []string{filepath.Join(src, "a.php"), filepath.Join(src, "b.php"), filepath.Join(src, "c.php")}
	writeFile(t, files[0], "<?php function a($x) { return b($x); }")
	writeFile(t, files[1], "<?php function b($x) { return $x; }")
	writeFile(t, files[2], "<?php system(a($_GET['x']));")
	backdate(t, files...)
	run := func(paths ...string) (taken int64, made int64) {
		t.Helper()
		oldReported, oldPrepared := reported, preparedFlow
		defer func() { reported, preparedFlow = oldReported, oldPrepared }()
		reported = func(c *findingsCache) { taken = c.kept.Load() }
		preparedFlow = func(b *FlowBuild) { made = b.made.Load() }
		p, err := Open([]analysis.Rule{untrustedshellcommand.New()}, Options{Root: root, Paths: paths, Scope: []string{src}, Cache: cache, Analysis: analysis.Config{EnableAll: true, PHP: phpversion.Default}, Parse: syntax.Options{Version: phpversion.Default}})
		if err != nil {
			t.Fatal(err)
		}
		p.AnalyzeReport()
		return taken, made
	}
	run(src)
	if taken, made := run(src); taken != 3 || made != 0 {
		t.Fatalf("unchanged: %d findings taken, %d summaries made", taken, made)
	}
	run(files[1])
	extracted := countExtractions(t)
	if taken, made := run(src); taken != 3 || made != 0 || extracted() != 0 {
		t.Errorf("after a narrow run: %d findings taken, %d summaries made", taken, made)
	}
	if taken, made := run(files[1]); taken != 1 || made != 0 || extracted() != 0 {
		t.Errorf("the narrow run again: %d findings taken, %d summaries made", taken, made)
	}
}

// A write deletes the files the cache wrote and did not use for a week, and
// nothing else the directory holds.
func TestCacheFilesExpire(t *testing.T) {
	dir := t.TempDir()
	const own, other = "symbols-00000000000000aa", "symbols-00000000000000bb"
	old, recent := 8*24*time.Hour, 6*24*time.Hour
	ages := map[string]time.Duration{
		other + ".gob":                            old,
		other + "-order.gob":                      old,
		other + "-flow.bin":                       old, // as named before slots
		other + "-0123456789abcdef-findings.bin":  old,
		"format-00000000000000bb.bin":             old,
		other + "-0123456789abcdef-flow.bin":      recent,
		"format-00000000000000cc.bin":             recent,
		own + "-0123456789abcdef-flow.bin":        old, // the run may read it next
		own + ".gob.4242":                         old,
		own + "-order.gob.4242":                   recent,
		"update-check.json":                       old,
		"symbols-notes.gob":                       old,
		"my-" + other + ".gob":                    old,
		"symbols-00000000000000dd.gob/folder.txt": old,
	}
	for name, age := range ages {
		path := filepath.Join(dir, name)
		writeFile(t, path, "x")
		used := time.Now().Add(-age)
		if err := os.Chtimes(path, used, used); err != nil {
			t.Fatal(err)
		}
	}
	folder := filepath.Join(dir, "symbols-00000000000000dd.gob")
	if err := os.Chtimes(folder, time.Now().Add(-old), time.Now().Add(-old)); err != nil {
		t.Fatal(err)
	}
	if err := writeCacheBytes(filepath.Join(dir, own+".gob"), []byte("new")); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"format-00000000000000cc.bin",
		"my-" + other + ".gob",
		own + "-0123456789abcdef-flow.bin",
		own + "-order.gob.4242",
		own + ".gob",
		other + "-0123456789abcdef-flow.bin",
		"symbols-00000000000000dd.gob",
		"symbols-notes.gob",
		"update-check.json",
	}
	if got := cacheNames(t, dir); !slices.Equal(got, want) {
		t.Errorf("left: %q", got)
	}
	// A file the cache did not name tidies nothing.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	tidyCache(dir, "other.bin", entries)
	if got := cacheNames(t, dir); !slices.Equal(got, want) {
		t.Errorf("left: %q", got)
	}
}

// A file another run deletes once the directory is listed does not stop the
// cleanup of the next ones.
func TestCacheFileDeletedMeanwhile(t *testing.T) {
	dir := t.TempDir()
	gone, expired := filepath.Join(dir, "symbols-00000000000000bb.gob"), filepath.Join(dir, "symbols-00000000000000cc.gob")
	used := time.Now().Add(-cacheExpiry - time.Hour)
	for _, path := range []string{gone, expired} {
		writeFile(t, path, "x")
		if err := os.Chtimes(path, used, used); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	tidyCache(dir, "symbols-00000000000000aa.gob", entries)
	if got := cacheNames(t, dir); len(got) != 0 {
		t.Errorf("left: %q", got)
	}
}

func cacheNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	slices.Sort(out)
	return out
}

// A project keeps its last slots of each kind and the largest one, which a
// series of narrow runs must not push out.
func TestCacheSlotsAreBounded(t *testing.T) {
	dir := t.TempDir()
	c := &SymbolCache{path: filepath.Join(dir, "symbols-00000000000000aa.gob")}
	full := c.slotPath("-flow", "a.php", "b.php")
	if full == c.slotPath("-flow", "a.phpb.php") || full == c.slotPath("-findings", "a.php", "b.php") {
		t.Fatal("slots share a name")
	}
	write := func(path, body string, hour int) {
		t.Helper()
		if err := writeCacheBytes(path, []byte(body)); err != nil {
			t.Fatal(err)
		}
		used := time.Now().Add(time.Duration(hour-100) * time.Hour)
		if err := os.Chtimes(path, used, used); err != nil {
			t.Fatal(err)
		}
	}
	findings := c.slotPath("-findings", "a.php")
	write(findings, "f", 0)
	write(full, strings.Repeat("x", 100), 1)
	var narrow []string
	for i := range 7 {
		path := c.slotPath("-flow", fmt.Sprint(i))
		write(path, "x", 2+i)
		narrow = append(narrow, filepath.Base(path))
	}
	want := append([]string{filepath.Base(findings), filepath.Base(full)}, narrow[3:]...)
	slices.Sort(want)
	if got := cacheNames(t, dir); !slices.Equal(got, want) {
		t.Errorf("left: %q\nwant: %q", got, want)
	}
	// Reading a slot is using it.
	if _, err := readCacheFile(filepath.Join(dir, narrow[3]), 10); err != nil {
		t.Fatal(err)
	}
	write(c.slotPath("-flow", "more"), "x", 50)
	if got := cacheNames(t, dir); !slices.Contains(got, narrow[3]) || slices.Contains(got, narrow[4]) {
		t.Errorf("left after a read: %q", got)
	}
}

// Files deleted from a project leave behind a larger slot no run reads any
// more: it must neither push out the slot of the whole project as it is now
// nor outlive its expiry.
func TestObsoleteSlotsLeave(t *testing.T) {
	dir := t.TempDir()
	c := &SymbolCache{path: filepath.Join(dir, "symbols-00000000000000aa.gob")}
	write := func(size int, age time.Duration, parts ...string) string {
		t.Helper()
		path := c.slotPath("-flow", parts...)
		if err := writeCacheBytes(path, make([]byte, size)); err != nil {
			t.Fatal(err)
		}
		used := time.Now().Add(-age)
		if err := os.Chtimes(path, used, used); err != nil {
			t.Fatal(err)
		}
		return filepath.Base(path)
	}
	obsolete := write(1000, 50*time.Hour, "a", "b", "c")
	full := write(900, 40*time.Hour, "a", "b")
	for i := range 6 {
		write(1, time.Duration(20-i)*time.Hour, fmt.Sprint(i))
	}
	if got := cacheNames(t, dir); !slices.Contains(got, full) || slices.Contains(got, obsolete) {
		t.Errorf("left: %q, want %s and not %s", got, full, obsolete)
	}
	old := write(1000, cacheExpiry+time.Hour, "d", "e", "f")
	write(1, 0, "last")
	if got := cacheNames(t, dir); slices.Contains(got, old) {
		t.Errorf("kept %s, unused for more than its expiry", old)
	}
}

// Declarations a run did not read are kept while their file is as it was;
// those of changed and deleted files drop out.
func TestUnreadDeclarationsCarriedOver(t *testing.T) {
	root, dir := t.TempDir(), t.TempDir()
	opt := syntax.Options{Version: phpversion.Default}
	path := func(name string) string { return filepath.Join(root, name+".php") }
	var all []string
	for _, name := range []string{"analyzed", "gone", "analyzedgone", "changed", "kept", "new"} {
		writeFile(t, path(name), "<?php function "+name+"_fn() {}")
		backdate(t, path(name))
		all = append(all, path(name))
	}
	open := func() *SymbolCache { return OpenSymbolCache(dir, root, opt, infer.Options{}) }
	BuildIndexCached([]string{path("analyzed"), path("analyzedgone"), path("gone"), path("changed"), path("kept")}, 2, opt, infer.Options{}, open())
	for _, name := range []string{"gone", "analyzedgone"} {
		if err := os.Remove(path(name)); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, path("changed"), "<?php function changed_twice_fn() {}")
	BuildIndexCached([]string{path("new")}, 0, opt, infer.Options{}, open())
	c := open()
	for _, p := range all {
		name := strings.TrimSuffix(filepath.Base(p), ".php")
		_, file := c.old[p]
		_, source := c.oldSources[p]
		if file != (name == "kept" || name == "new") || source != (name == "analyzed") {
			t.Errorf("%s: indexed %t, analyzed %t", name, file, source)
		}
	}
}
