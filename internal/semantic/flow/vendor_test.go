package flow

import (
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/infer"
	"github.com/janalis/custos/internal/semantic/names"
	"github.com/janalis/custos/internal/semantic/stubs"
)

// vendorEnvironment analyzes the project source with the given dependency
// files indexed under vendor/ and summarized on demand.
func vendorEnvironment(t testing.TB, project string, files map[string]string) (*Env, *syntax.File, *Vendor, *int) {
	t.Helper()
	opt := syntax.Options{Version: phpversion.Max}
	ix := index.New(stubs.Index())
	for path, src := range files {
		ix.Add(index.Extract(syntax.Parse(path, []byte("<?php "+src), opt)))
	}
	f := syntax.Parse("src/app.php", []byte("<?php "+project), opt)
	if len(f.Errors) > 0 {
		t.Fatalf("parse: %v", f.Errors)
	}
	ix.Add(index.Extract(f))
	reads := new(int)
	var mu sync.Mutex
	read := func(path string) ([]byte, error) {
		mu.Lock()
		*reads++
		mu.Unlock()
		src, ok := files[path]
		if !ok {
			return nil, errors.New("missing")
		}
		return []byte("<?php " + src), nil
	}
	vendor := NewVendor(ix, opt, false, func(path string) bool { return strings.HasPrefix(path, "vendor/") }, read)
	options := Options{Vendor: vendor}
	types := infer.NewEnv(f, names.New(f), ix, phpversion.Max, infer.Options{})
	own := Extract(f, ix, phpversion.Max, nil, options)
	return New(f, types, NewSnapshotWithOptions(options, own), options), f, vendor, reads
}

func TestVendorContracts(t *testing.T) {
	for _, tc := range []struct {
		name, project     string
		files             map[string]string
		resolved, tainted bool
	}{
		{"function", `probe(\Lib\pass($_GET['x']));`, map[string]string{"vendor/lib/f.php": `namespace Lib; function pass($x) { return $x; }`}, true, true},
		{"escaping", `probe(\Lib\clean($_GET['x']));`, map[string]string{"vendor/lib/f.php": `namespace Lib; function clean($x) { return htmlspecialchars($x); }`}, true, false},
		{"final method", `function f(\Lib\Box $b) { probe($b->get($_GET['x'])); }`, map[string]string{"vendor/lib/Box.php": `namespace Lib; final class Box { public function get($x) { return $x; } }`}, true, true},
		{"open method", `function f(\Lib\Box $b) { probe($b->get($_GET['x'])); }`, map[string]string{"vendor/lib/Box.php": `namespace Lib; class Box { public function get($x) { return $x; } }`}, true, true},
		{"ambiguous", `probe(\Lib\pass($_GET['x']));`, map[string]string{"vendor/a/f.php": `namespace Lib; function pass($x) { return $x; }`, "vendor/b/f.php": `namespace Lib; function pass($x) { return $x; }`}, false, false},
		{"outside vendor", `probe(\Lib\pass($_GET['x']));`, map[string]string{"lib/f.php": `namespace Lib; function pass($x) { return $x; }`}, false, false},
		{"unreadable", `probe(\Lib\pass($_GET['x']));`, map[string]string{"vendor/lib/f.php": `namespace Lib; function pass($x) { return $x; }` + strings.Repeat(" ", MaxVendorBytes)}, false, false},
		{"unknown", `probe(\Lib\missing($_GET['x']));`, map[string]string{}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, f, _, _ := vendorEnvironment(t, `function probe($x) {} `+tc.project, tc.files)
			x := argument(callsNamed(f, "probe")[0])
			e.Value(x)
			resolved := true
			for _, gap := range e.Gaps() {
				resolved = resolved && gap.Reason != "unresolved-dispatch"
			}
			if resolved != tc.resolved || e.Tainted(x, HTML) != tc.tainted {
				t.Fatalf("resolved=%v tainted=%v gaps=%v", resolved, e.Tainted(x, HTML), e.Gaps())
			}
		})
	}
}

// A project declaration of the same callable is the project's contract; the
// dependency copy makes it ambiguous rather than replacing it.
func TestVendorNeverAnswersProjectNames(t *testing.T) {
	e, f, vendor, reads := vendorEnvironment(t, `function probe($x) {} probe(\Lib\pass($_GET['x']));`, map[string]string{"vendor/lib/f.php": `namespace Lib; function pass($x) { return $x; }`})
	file := Extract(f, e.types.Index, phpversion.Max, nil, Options{Vendor: vendor})
	project := `namespace Lib; function pass($x) { return 'fixed'; }`
	pf := syntax.Parse("src/lib.php", []byte("<?php "+project), syntax.Options{Version: phpversion.Max})
	own := Extract(pf, e.types.Index, phpversion.Max, nil, Options{Vendor: vendor})
	snapshot := NewSnapshotWithOptions(Options{Vendor: vendor}, file, own)
	if summary, ok := snapshot.lookup(`lib\pass`); !ok || len(summary.Return.Sources) != 0 {
		t.Fatalf("project declaration not preferred: %+v %v", summary.Return, ok)
	}
	if *reads != 0 {
		t.Fatal("dependency read for a project name")
	}
	if _, ok := snapshot.WithFile(own).lookup(`lib\other`); ok {
		t.Fatal("unknown name answered")
	}
}

func TestVendorSummarizesEachFileOnce(t *testing.T) {
	files := map[string]string{"vendor/lib/f.php": `namespace Lib; function a($x) { return $x; } function b($x) { return a($x); } final class C { function m() {} }`}
	_, _, vendor, reads := vendorEnvironment(t, ``, files)
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			key := []string{`lib\a`, `lib\b`, `lib\c::m`}[i%3]
			if _, ok := vendor.lookup(key); !ok {
				t.Errorf("%s unanswered", key)
			}
		}()
	}
	wg.Wait()
	if *reads != 1 {
		t.Fatalf("reads=%d", *reads)
	}
	// Within the file, b composes a: its summary was made with the file's own.
	if summary, _ := vendor.lookup(`lib\b`); summary.Return.Complete != true {
		t.Fatalf("intra-file composition lost: %+v", summary.Return)
	}
	if _, ok := vendor.lookup(sinkClassKey(`Lib\C`)); !ok {
		t.Fatal("class metadata unanswered")
	}
	for _, key := range []string{`lib\c::`, `lib\missing::m`, `lib\c::missing`, sinkClassKey(`Lib\Missing`)} {
		if _, ok := vendor.lookup(key); ok {
			t.Fatalf("%s answered", key)
		}
	}
}

func TestOptionsPrintWithoutProvider(t *testing.T) {
	vendor := NewVendor(index.New(nil), syntax.Options{}, true, nil, nil)
	if got := (Options{Assertions: true, Vendor: vendor}).String(); got != "{true}" {
		t.Fatal(got)
	}
	if (*Snapshot)(nil).Options() != (Options{}) {
		t.Fatal("snapshot options")
	}
}

// changeOf replaces the declarations of the file at path in ix and returns
// the change.
func changeOf(t *testing.T, ix *index.Index, path, src string) *index.Change {
	t.Helper()
	was := ix.Symbols(path)
	now := index.Extract(syntax.Parse(path, []byte("<?php "+src), syntax.Options{Version: phpversion.Max}))
	ix.Add(now)
	return ix.Change(was, now)
}

// A recording provider forgets the answers that asked what a declaration
// change reaches (through the file declaring them, or their file's
// summaries), and those alone.
func TestVendorDrop(t *testing.T) {
	files := map[string]string{
		"vendor/lib/f.php": `namespace Lib; function pass($x) { return (new \Proj)->m($x); } function same($x) { return $x; }`,
		"vendor/lib/g.php": `namespace Lib; function apart($x) { return $x; }`,
	}
	e, _, vendor, _ := vendorEnvironment(t, `class Proj { function m($x) { return $x; } }`, files)
	ix := e.types.Index
	changeOf(t, ix, "src/more.php", `namespace Lib;`)
	rec := vendor.Recording()
	if vendor.Records() || !rec.Records() {
		t.Fatal("recording")
	}
	for _, key := range []string{`lib\pass`, `lib\same`, `lib\apart`, `lib\missing`} {
		rec.lookup(key)
	}
	pendingKeys := func() []string {
		keys := slices.Collect(maps.Keys(rec.Pending()))
		slices.Sort(keys)
		return keys
	}
	rec.Drop(changeOf(t, ix, "src/app.php", `class Proj { function m($x) { return 1; } function n() {} }`))
	if got := pendingKeys(); !slices.Equal(got, []string{`lib\pass`, `lib\same`}) {
		t.Fatalf("pending %v", got)
	}
	if _, ok := rec.lookup(`lib\pass`); !ok {
		t.Fatal("a dropped answer is not answered again")
	}
	// Settling what Pending told settles but the keys forgotten since.
	pending := rec.Pending()
	rec.Drop(changeOf(t, ix, "src/app.php", `class Proj { function m($x) { return 1; } function n() {} function o() {} }`))
	rec.Settle(pending)
	if got := pendingKeys(); !slices.Equal(got, []string{`lib\pass`}) {
		t.Fatalf("pending after settling %v", got)
	}
	rec.Settle(rec.Pending())
	// Declaring the missing function changes where it is declared.
	rec.Drop(changeOf(t, ix, "src/more.php", `namespace Lib; function missing() {}`))
	if got := pendingKeys(); !slices.Equal(got, []string{`lib\missing`}) {
		t.Fatalf("pending %v", got)
	}
	// A provider that does not record forgets every answer, none pending:
	// its builds summarize every file again.
	vendor.lookup(`lib\apart`)
	vendor.Drop(changeOf(t, ix, "src/more.php", `namespace Lib;`))
	if vendor.answers.Len() != 0 || len(vendor.Pending()) != 0 {
		t.Fatalf("answers %d, pending %v", vendor.answers.Len(), vendor.Pending())
	}
}

// An answer computed across a Drop may rest on what it forgot: it is
// computed again.
func TestVendorAnswerAcrossDrop(t *testing.T) {
	ix := index.New(stubs.Index())
	ix.Add(index.Extract(syntax.Parse("vendor/lib/f.php", []byte(`<?php namespace Lib; function pass($x) { return $x; }`), syntax.Options{Version: phpversion.Max})))
	changeOf(t, ix, "src/app.php", `function one() {}`)
	var rec *Vendor
	reads := 0
	read := func(string) ([]byte, error) {
		if reads++; reads == 1 {
			rec.Drop(changeOf(t, ix, "src/app.php", `function other() {}`))
		}
		return []byte(`<?php namespace Lib; function pass($x) { return \one($x); }`), nil
	}
	rec = NewVendor(ix, syntax.Options{Version: phpversion.Max}, false, func(path string) bool { return strings.HasPrefix(path, "vendor/") }, read).Recording()
	if _, ok := rec.lookup(`lib\pass`); !ok {
		t.Fatal("unanswered")
	}
	// The file was summarized after the Drop: computed again, the answer
	// takes it as it is, and is kept.
	if reads != 1 || rec.answers.Len() != 1 {
		t.Fatalf("reads %d, answers %d", reads, rec.answers.Len())
	}
}

// An answer computed across a Drop at every try is given, not kept.
func TestVendorAnswerAcrossEveryDrop(t *testing.T) {
	ix := index.New(stubs.Index())
	ix.Add(index.Extract(syntax.Parse("vendor/lib/f.php", []byte(`<?php namespace Lib; function pass($x) { return $x; }`), syntax.Options{Version: phpversion.Max})))
	var rec *Vendor
	tries := 0
	within := func(path string) bool {
		tries++
		rec.Drop(changeOf(t, ix, "src/app.php", []string{`function other() {}`, `function one() {}`}[tries%2]))
		return strings.HasPrefix(path, "vendor/")
	}
	read := func(string) ([]byte, error) {
		return []byte(`<?php namespace Lib; function pass($x) { return $x; }`), nil
	}
	rec = NewVendor(ix, syntax.Options{Version: phpversion.Max}, false, within, read).Recording()
	if _, ok := rec.lookup(`lib\pass`); !ok {
		t.Fatal("unanswered")
	}
	if tries != lookupTries || rec.answers.Len() != 0 {
		t.Fatalf("tries %d, answers %d", tries, rec.answers.Len())
	}
}

// Lookups and Drops run side by side.
func TestVendorDropConcurrently(t *testing.T) {
	files := map[string]string{"vendor/lib/f.php": `namespace Lib; function a($x) { return $x; } function b($x) { return a($x); }`}
	e, _, vendor, _ := vendorEnvironment(t, ``, files)
	rec := vendor.Recording()
	change := e.types.Index.Change(nil, nil)
	var wg sync.WaitGroup
	for i := range 32 {
		wg.Go(func() {
			if i%4 == 0 {
				rec.Drop(change)
			} else {
				rec.lookup([]string{`lib\a`, `lib\b`}[i%2])
			}
		})
	}
	wg.Wait()
}

// BenchmarkVendorLookup times a dependency answer found (hit) and computed
// (miss: a new provider each time), by a provider that records what its
// answers ask and by one that does not (go test -bench VendorLookup
// -benchmem).
func BenchmarkVendorLookup(b *testing.B) {
	files := map[string]string{"vendor/lib/f.php": `namespace Lib; function pass($x) { return $x; }`}
	_, _, vendor, _ := vendorEnvironment(b, ``, files)
	for _, tc := range []struct {
		name string
		make func() *Vendor
	}{{"plain", func() *Vendor { return vendor.Recording().plain() }}, {"recording", vendor.Recording}} {
		b.Run(tc.name+"/hit", func(b *testing.B) {
			v := tc.make()
			v.lookup(`lib\pass`)
			for b.Loop() {
				v.lookup(`lib\pass`)
			}
		})
		b.Run(tc.name+"/miss", func(b *testing.B) {
			for b.Loop() {
				tc.make().lookup(`lib\pass`)
			}
		})
	}
}

// plain returns a provider answering as v that records nothing.
func (v *Vendor) plain() *Vendor {
	return NewVendor(v.index, v.parse, v.assert, v.within, v.read)
}

// ConsultedKeys yields what Consulted returns, and stops when told.
func TestConsultedKeys(t *testing.T) {
	f := &File{held: []string{"a", "b"}, served: map[string]bool{"c": true}}
	got := slices.Sorted(f.ConsultedKeys)
	if want := slices.Sorted(slices.Values(f.Consulted())); !slices.Equal(got, want) {
		t.Fatalf("keys %v, want %v", got, want)
	}
	for _, stop := range []string{"a", "c"} {
		var seen []string
		for key := range f.ConsultedKeys {
			seen = append(seen, key)
			if key == stop {
				break
			}
		}
		if seen[len(seen)-1] != stop {
			t.Fatalf("did not stop at %s: %v", stop, seen)
		}
	}
}

func TestPendingWithoutProvider(t *testing.T) {
	if (*Vendor)(nil).Pending() != nil {
		t.Fatal("no provider has pending answers")
	}
}

// Misses are keyed by whatever the code calls: past the bound they are
// forgotten, while answers naming a dependency file stay.
func TestVendorBoundsMisses(t *testing.T) {
	files := map[string]string{"vendor/lib/f.php": `namespace Lib; function a($x) { return $x; }`}
	_, _, vendor, reads := vendorEnvironment(t, ``, files)
	if _, ok := vendor.lookup(`lib\a`); !ok {
		t.Fatal(`lib\a unanswered`)
	}
	for i := range maxVendorAnswers {
		vendor.lookup(`lib\missing` + strconv.Itoa(i))
	}
	if n := vendor.answers.Len(); n > maxVendorAnswers {
		t.Fatalf("answers=%d", n)
	}
	if _, ok := vendor.answers.Load(`lib\a`); !ok {
		t.Fatal("hit forgotten")
	}
	if _, ok := vendor.lookup(`lib\a`); !ok || *reads != 1 {
		t.Fatalf("hit read again: %d", *reads)
	}
}

// When answers naming a file fill the bound, every answer is forgotten; the
// file is not read again.
func TestVendorBoundsHits(t *testing.T) {
	files := map[string]string{"vendor/lib/f.php": `namespace Lib; function a($x) { return $x; }`}
	_, _, vendor, reads := vendorEnvironment(t, ``, files)
	if _, ok := vendor.lookup(`lib\a`); !ok {
		t.Fatal(`lib\a unanswered`)
	}
	hit, _ := vendor.answers.Load(`lib\a`)
	for i := range maxVendorAnswers {
		vendor.answers.Store(`lib\hit`+strconv.Itoa(i), hit)
	}
	vendor.lookup(`lib\missing`)
	if n := vendor.answers.Len(); n != 1 {
		t.Fatalf("answers=%d", n)
	}
	if _, ok := vendor.lookup(`lib\a`); !ok || *reads != 1 {
		t.Fatalf("file read again: %d", *reads)
	}
}
