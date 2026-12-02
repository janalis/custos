package index

import (
	"fmt"
	"slices"
	"sync"
	"testing"

	phpversion "github.com/janalis/custos/internal/php/version"
)

// keysOf lists the keys of a change as "kind:name".
func keysOf(c *Change) []string {
	var out []string
	for _, k := range c.Keys() {
		out = append(out, string(k.Kind)+":"+k.Name)
	}
	return out
}

func readKeys(r *Reads) []string {
	var out []string
	for _, k := range r.Keys() {
		out = append(out, string(k.Kind)+":"+k.Name)
	}
	slices.Sort(out)
	return out
}

// Lookups through a recording view record what they name, and the
// questions spanning the index; the index itself records nothing.
func TestRecordingView(t *testing.T) {
	ix := New(New(nil))
	ix.Add(extract(t, "a.php", `<?php
namespace App;
class Base { public $p; const C = 1; public function m() {} }
class Child extends Base {}
function helper() {}
const LIMIT = 1;
class_alias(Base::class, 'App\Old');
`))
	r := NewReads()
	view := ix.Recording(r)
	ver := phpversion.PHP84
	view.Class(`\App\Old`, ver)
	view.ClassCount("App\\Child")
	view.ClassDecls("App\\Child", ver)
	view.Ancestors("App\\Child", ver)
	view.AncestorsComplete("App\\Child", ver)
	view.ParentChain("App\\Child", ver)
	view.IsSubtype("App\\Child", "App\\Iface", ver)
	view.FindMethod("App\\M1", "m", ver)
	view.FindProperty("App\\M2", "p", ver)
	view.FindConst("App\\M3", "C", ver)
	view.Function("App\\helper", ver)
	view.FunctionDecls("App\\f2", ver)
	view.ResolveFunction("App\\f3", "f3", ver)
	view.Constant("App\\LIMIT", ver)
	view.Extending("App\\E")
	view.Children("App\\E2")
	view.ChildrenAll("App\\E3")
	view.Subclasses("App\\E4")
	view.AliasesOf("App\\E5")
	view.GlobalNames()
	view.HasSelfOut("With")
	view.TypeAlias("App\\T", "x")
	if files := view.ClassFiles("App\\Base", ver); !slices.Equal(files, []string{"a.php"}) {
		t.Fatalf("class files: %v", files)
	}
	if files := view.FunctionFiles("App\\helper", ver); !slices.Equal(files, []string{"a.php"}) {
		t.Fatalf("function files: %v", files)
	}
	want := []string{
		"c:app\\base", "c:app\\child", "c:app\\iface", "c:app\\m1", "c:app\\m2", "c:app\\m3", "c:app\\old", "c:app\\t",
		"d:app\\e", "d:app\\e2", "d:app\\e3", "d:app\\e4", "d:app\\e5",
		"f:app\\f2", "f:app\\f3", "f:app\\helper", "f:f3",
		"g:", "k:app\\limit", "p:app\\base", "q:app\\helper", "s:with",
	}
	if got := readKeys(r); !slices.Equal(got, want) {
		t.Fatalf("reads:\n got %q\nwant %q", got, want)
	}
	if r.Len() != len(want) {
		t.Fatalf("len %d", r.Len())
	}
	ix.Class("App\\Base", ver)
	if r.Len() != len(want) {
		t.Fatal("the index itself recorded a lookup")
	}
	var none *Index
	if none.Recording(r) != nil {
		t.Fatal("a view of no index")
	}
}

// Shared reads take lookups from several goroutines.
func TestSharedReads(t *testing.T) {
	ix := New(nil)
	r := NewSharedReads()
	view := ix.Recording(r)
	var wg sync.WaitGroup
	for _, name := range []string{"A", "B", "C", "D"} {
		wg.Go(func() { view.Class(name, 0) })
	}
	wg.Wait()
	if r.Len() != 4 || len(r.Keys()) != 4 {
		t.Fatalf("shared reads: %v", readKeys(r))
	}
	c := &Change{keys: map[ReadKey]struct{}{{readClass, "c"}: {}}}
	if !r.Meets(c) {
		t.Fatal("shared reads do not meet the change of a class they read")
	}
}

func TestReadsUnion(t *testing.T) {
	a, b := NewReads(), NewReads()
	a.add(readClass, "a")
	b.add(readClass, "b")
	if Union(nil, b) != b || Union(a, nil) != a || Union(NewReads(), b) != b || Union(a, NewReads()) != a {
		t.Fatal("a union with no reads is not the other")
	}
	u := Union(a, b)
	if got := readKeys(u); !slices.Equal(got, []string{"c:a", "c:b"}) || a.Len() != 1 || b.Len() != 1 {
		t.Fatalf("union %v changed its operands or lost keys", got)
	}
	c := &Change{keys: map[ReadKey]struct{}{}}
	unknown := UnknownReads()
	if !unknown.Meets(c) || Union(unknown, a) == a || !Union(unknown, a).Meets(c) || !Union(a, unknown).Meets(c) || !Union(unknown, NewReads()).Meets(c) {
		t.Fatal("unknown reads do not meet every change")
	}
	var none *Reads
	if none.Meets(&Change{all: true}) || u.Meets(c) {
		t.Fatal("reads met a change they hold no key of")
	}
	if !u.Meets(&Change{all: true}) || !(&Change{all: true}).All() {
		t.Fatal("reads do not meet a change reaching every question")
	}
}

// change indexes before, replaces it with after and returns the change.
func change(t *testing.T, others, before, after string) *Change {
	t.Helper()
	ix := New(nil)
	if others != "" {
		ix.Add(extract(t, "others.php", others))
	}
	was := extract(t, "edited.php", before)
	ix.Add(was)
	now := extract(t, "edited.php", after)
	ix.Add(now)
	return ix.Change(was, now)
}

func TestChange(t *testing.T) {
	const others = `<?php
namespace App;
interface Contract {}
class Child extends Base {}
class Grandchild extends Child {}
class Mixed { }
/** @mixin Base */
class Forwarder {}
trait Shared {}
class User { use Shared; }
function other() { global $shared; }
`
	for _, tc := range []struct {
		name, before, after string
		want                []string
	}{
		{"unchanged", `<?php namespace App; class Base { function m() { return 1; } }`, `<?php namespace App; class Base { function m() { return 2; } }`, nil},
		{
			"member", `<?php namespace App; class Base {}`, `<?php namespace App; class Base { function m() {} }`,
			[]string{"c:app\\base", "c:app\\child", "c:app\\forwarder", "c:app\\grandchild"},
		},
		{
			"class added", `<?php namespace App;`, `<?php namespace App; class Added extends Base implements Contract {}`,
			[]string{"c:app\\added", "d:app\\base", "d:app\\contract", "p:app\\added"},
		},
		{
			"inheritance", `<?php namespace App; class Base {}`, `<?php namespace App; class Base implements Contract {}`,
			[]string{"c:app\\base", "c:app\\child", "c:app\\forwarder", "c:app\\grandchild", "d:app\\contract"},
		},
		{
			"trait", `<?php namespace App; trait Shared {}`, `<?php namespace App; trait Shared { function m() {} }`,
			[]string{"c:app\\shared", "c:app\\user"},
		},
		{
			"self-out", `<?php namespace App; class Base {}`, `<?php namespace App; class Base { /** @phpstan-self-out static */ function with() {} }`,
			[]string{"c:app\\base", "c:app\\child", "c:app\\forwarder", "c:app\\grandchild", "s:with"},
		},
		{"function", `<?php namespace App;`, `<?php namespace App; function added() {}`, []string{"f:app\\added", "q:app\\added"}},
		{"signature", `<?php namespace App; function f($a) {}`, `<?php namespace App; function f($a, $b) {}`, []string{"f:app\\f"}},
		{"constant", `<?php namespace App; const A = 1;`, `<?php namespace App; const A = 2;`, []string{"k:app\\a"}},
		{"alias", `<?php namespace App; class Base {}`, `<?php namespace App; class Base {} class_alias(Base::class, 'App\Old');`, []string{"c:app\\old", "d:app\\base"}},
		{"new global", `<?php function f() {}`, `<?php function f() { global $fresh; }`, []string{"g:"}},
		{"global bound elsewhere", `<?php function f() {}`, `<?php function f() { global $shared; }`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := change(t, others, tc.before, tc.after)
			if c.All() {
				t.Fatal("the change reaches every question")
			}
			if got := keysOf(c); !slices.Equal(got, tc.want) {
				t.Fatalf("keys:\n got %q\nwant %q", got, tc.want)
			}
		})
	}
	if c := change(t, "", `<?php function f() {}`, `<?php spl_autoload_register(function ($c) {});`); !c.All() || !c.Holds(ReadKey{readClass, "any"}) {
		t.Fatal("a change of the file's autoloaders does not reach every question")
	}
	if !New(nil).Change(nil, extract(t, "a.php", `<?php`)).All() {
		t.Fatal("a change from unknown declarations does not reach every question")
	}
}

// A class declared twice in the file changes presence when one of them goes;
// one declared for other versions changes its availability.
func TestChangePresence(t *testing.T) {
	c := change(t, "", `<?php if (PHP_VERSION_ID > 80000) { class A {} } else { class A {} }`, `<?php class A {}`)
	if !c.Holds(ReadKey{readClassPresence, "a"}) {
		t.Fatalf("keys %q", keysOf(c))
	}
	c = change(t, "", `<?php if (true) { function f() {} } else { function f() {} }`, `<?php function f() {}`)
	if !c.Holds(ReadKey{readFunctionPresence, "f"}) {
		t.Fatalf("keys %q", keysOf(c))
	}
	if !samePresence([]int{1}, []int{1}, func(int) Avail { return Avail{} }) || samePresence([]int{1}, []int{2}, func(i int) Avail { return Avail{From: phpversion.Version(i)} }) {
		t.Fatal("presence compares availability wrongly")
	}
}

// The names class_alias() gives a changed class, the globals of base
// layers, and diamonds in the hierarchy.
func TestChangeReach(t *testing.T) {
	c := change(t, `<?php namespace App; class_alias(Base::class, 'App\Legacy');`, `<?php namespace App; class Base {}`, `<?php namespace App; class Base { function m() {} }`)
	if !c.Holds(ReadKey{readClass, "app\\legacy"}) {
		t.Fatalf("keys %q", keysOf(c))
	}
	base := New(nil)
	base.Add(extract(t, "base.php", `<?php function stub() { global $inBase; }`))
	ix := New(base)
	was := extract(t, "edited.php", `<?php function f() {}`)
	ix.Add(was)
	now := extract(t, "edited.php", `<?php function f() { global $inBase; }`)
	ix.Add(now)
	if c := ix.Change(was, now); c.Holds(ReadKey{readGlobals, ""}) {
		t.Fatal("a global a base layer binds changed the globals")
	}
	c = change(t, `<?php interface I {} interface J extends I {}`, `<?php`, `<?php class A implements I, J {}`)
	if got := keysOf(c); !slices.Equal(got, []string{"c:a", "d:i", "d:j", "p:a"}) {
		t.Fatalf("keys %q", got)
	}
}

func TestInheritedNames(t *testing.T) {
	cl := &Class{
		Parent: "P", Interfaces: []string{"I"}, Traits: []string{"T"}, Mixins: []string{"M"},
		InterfacesVer: []VerInterfaces{{Interfaces: []string{"Old"}}},
		TypeImports:   map[string]TypeImport{"x": {From: "Types", Name: "x"}},
	}
	got := inheritedNames(cl)
	slices.Sort(got)
	if !slices.Equal(got, []string{"I", "M", "Old", "P", "T", "Types"}) {
		t.Fatalf("inherited names %q", got)
	}
}

// A class inheriting from a changed one through a name class_alias() gives
// it is reached, as is one inheriting from an alias that appears or goes.
func TestChangeThroughAliases(t *testing.T) {
	c := change(t, `<?php namespace App; class_alias(Base::class, 'App\Old'); class Leaf extends Old {}`, `<?php namespace App; class Base {}`, `<?php namespace App; class Base { function m() {} }`)
	if !c.Holds(ReadKey{readClass, "app\\leaf"}) {
		t.Fatalf("keys %q", keysOf(c))
	}
	c = change(t, `<?php namespace App; class Leaf extends Old {}`, `<?php namespace App; class Base {}`, `<?php namespace App; class Base {} class_alias(Base::class, 'App\Old');`)
	if !c.Holds(ReadKey{readClass, "app\\leaf"}) || !c.Holds(ReadKey{readClass, "app\\old"}) {
		t.Fatalf("keys %q", keysOf(c))
	}
}

// A namespaced class_alias() or define() function, or an alias whose
// fallback changes, decides whether declarations of other files exist:
// the change reaches every question.
func TestChangeOfDeclarationFallbacks(t *testing.T) {
	for _, tc := range []struct{ name, before, after string }{
		{"class_alias function", `<?php namespace App;`, `<?php namespace App; function class_alias($a, $b) {}`},
		{"define function", `<?php namespace App; function define($a, $b) {}`, `<?php namespace App;`},
		{"alias fallback", `<?php namespace A { class_alias('X', 'Y'); }`, `<?php namespace { class_alias('X', 'Y'); }`},
	} {
		if c := change(t, `<?php namespace App; class_alias('Base', 'App\Old');`, tc.before, tc.after); !c.All() {
			t.Errorf("%s: keys %q", tc.name, keysOf(c))
		}
	}
	if !sameFallbacks(&FileSymbols{ClassAliases: [][2]string{{"Y", "X"}}, ClassAliasFallbacks: map[int]string{0: "a\\class_alias"}}, &FileSymbols{}) {
		t.Fatal("an alias that goes changed its fallback")
	}
}

// The questions about the classes extending one change when a class comes
// to inherit from it through an alias, and for every ancestor of a class
// an alias appears or goes for.
func TestChangeExtendingThroughAliases(t *testing.T) {
	c := change(t, `<?php namespace App; class Base {} class B {} class_alias(Base::class, 'App\Old');`, `<?php namespace App; class C extends B {}`, `<?php namespace App; class C extends Old {}`)
	if !c.Holds(ReadKey{readExtending, "app\\base"}) {
		t.Fatalf("keys %q", keysOf(c))
	}
	c = change(t, `<?php namespace App; class G {} class Leaf extends Old {}`, `<?php namespace App; class Base extends G {}`, `<?php namespace App; class Base extends G {} class_alias(Base::class, 'App\Old');`)
	if !c.Holds(ReadKey{readExtending, "app\\g"}) || !c.Holds(ReadKey{readExtending, "app\\base"}) {
		t.Fatalf("keys %q", keysOf(c))
	}
}

// Every declaration of a class declared more than once is followed: the
// classes extending the ancestors of any of them change.
func TestChangeAncestorsOfEveryDeclaration(t *testing.T) {
	c := change(t, `<?php class A {} class B {} if (PHP_VERSION_ID > 80000) { class Base extends A {} } else { class Base extends B {} }`, `<?php`, `<?php class D extends Base {}`)
	if !c.Holds(ReadKey{readExtending, "a"}) || !c.Holds(ReadKey{readExtending, "b"}) {
		t.Fatalf("keys %q", keysOf(c))
	}
	c = change(t, `<?php class A {} class B {} if (PHP_VERSION_ID > 80000) { class Base extends A {} } else { class Base extends B {} } class Leaf extends Old {}`, `<?php`, `<?php class_alias('Base', 'Old');`)
	if !c.Holds(ReadKey{readExtending, "a"}) || !c.Holds(ReadKey{readExtending, "b"}) {
		t.Fatalf("keys %q", keysOf(c))
	}
}

// BenchmarkLookups times the lookups summaries make most, through the
// index and through a recording view (go test -bench Lookups -benchmem).
func BenchmarkLookups(b *testing.B) {
	ix := New(nil)
	ix.Add(extract(b, "a.php", `<?php namespace App; class Base { function m() {} } class Child extends Base {} function helper() {}`))
	for _, tc := range []struct {
		name string
		view func() *Index
	}{
		{"plain", func() *Index { return ix }},
		{"recording", func() *Index { return ix.Recording(NewReads()) }},
	} {
		b.Run(tc.name, func(b *testing.B) {
			view := tc.view()
			for b.Loop() {
				view.Class("App\\Child", phpversion.PHP84)
				view.FindMethod("App\\Child", "m", phpversion.PHP84)
				view.Function("App\\helper", phpversion.PHP84)
			}
		})
	}
}

// A class coming to extend one it used as a trait changes the classes
// extending it, though it reads the same class-likes.
func TestChangeOfInheritanceWay(t *testing.T) {
	c := change(t, `<?php namespace App; class A {}`, `<?php namespace App; class B { use A; }`, `<?php namespace App; class B extends A {}`)
	if !c.Holds(ReadKey{readExtending, "app\\a"}) {
		t.Fatalf("keys %q", keysOf(c))
	}
}

func TestSameInheritance(t *testing.T) {
	versioned := &Class{InterfacesVer: []VerInterfaces{{Interfaces: []string{"I"}}}}
	imported := &Class{TypeImports: map[string]TypeImport{"x": {From: "I"}}}
	if !sameInheritance([]*Class{versioned}, []*Class{versioned}) || sameInheritance([]*Class{versioned}, []*Class{imported}) {
		t.Fatal("interfaces of other versions compared like imported types")
	}
}

// Reads meet a change holding one of their keys, whichever holds more, and
// a union holds the keys of both.
func TestMeetsAndUnion(t *testing.T) {
	r := NewReads()
	for _, n := range []string{"a", "b", "c"} {
		r.add(readClass, n)
	}
	small := &Change{keys: map[ReadKey]struct{}{{readClass, "b"}: {}}}
	other := &Change{keys: map[ReadKey]struct{}{{readClass, "z"}: {}}}
	if !r.Meets(small) || r.Meets(other) {
		t.Fatal("reads meet a change by its keys")
	}
	big := &Change{keys: map[ReadKey]struct{}{}}
	for _, n := range []string{"w", "x", "y", "z"} {
		big.add(readClass, n)
	}
	if r.Meets(big) {
		t.Fatal("reads met a larger change holding none of their keys")
	}
	big.add(readClass, "c")
	if !r.Meets(big) {
		t.Fatal("reads did not meet a larger change holding one of their keys")
	}
	u := small.Union(other)
	if !u.Holds(ReadKey{readClass, "b"}) || !u.Holds(ReadKey{readClass, "z"}) || u.All() || len(small.keys) != 1 {
		t.Fatal("a union does not hold both changes' keys, or changed one")
	}
	if NewReads().Meets(&Change{all: true}) {
		t.Fatal("reads recording nothing met a change of every question")
	}
	if !small.Union(&Change{all: true}).All() {
		t.Fatal("a union with a change of every question is not one")
	}
}

// Changes from several earlier declarations holds the keys of each.
func TestChanges(t *testing.T) {
	ix := New(nil)
	ix.Add(extract(t, "others.php", `<?php namespace App; class Child extends Base {}`))
	first := extract(t, "edited.php", `<?php namespace App; class Base { function a() {} }`)
	second := extract(t, "edited.php", `<?php namespace App; function f() {}`)
	now := extract(t, "edited.php", `<?php namespace App; class Base {}`)
	ix.Add(now)
	c := ix.Changes([]*FileSymbols{first, second}, now)
	for _, k := range []ReadKey{{readClass, "app\\child"}, {readFunction, "app\\f"}} {
		if !c.Holds(k) {
			t.Fatalf("keys %q", keysOf(c))
		}
	}
}

// BenchmarkChanges times the change from several states of a file typed
// one after another, the classes of the index walked once (go test -bench
// Changes -benchmem).
func BenchmarkChanges(b *testing.B) {
	ix := New(nil)
	for i := range 2000 {
		ix.Add(extract(b, fmt.Sprintf("c%d.php", i), fmt.Sprintf(`<?php class C%d extends Base {}`, i)))
	}
	var states []*FileSymbols
	for i := range 10 {
		states = append(states, extract(b, "edited.php", fmt.Sprintf(`<?php class Base { function m%d() {} }`, i)))
	}
	now := extract(b, "edited.php", `<?php class Base {}`)
	ix.Add(now)
	b.Run("changes", func(b *testing.B) {
		for b.Loop() {
			ix.Changes(states, now)
		}
	})
	b.Run("each", func(b *testing.B) {
		for b.Loop() {
			for _, s := range states {
				ix.Change(s, now)
			}
		}
	})
}

func TestUnionOfAChangeWithoutKeys(t *testing.T) {
	c := (&Change{all: true}).Union(&Change{keys: map[ReadKey]struct{}{{readClass, "a"}: {}}})
	if !c.All() || !c.Holds(ReadKey{readClass, "b"}) {
		t.Fatal("union")
	}
}

// BenchmarkMeets times reads met by changes of a few keys and of many, the
// smaller side walked (go test -bench Meets -benchmem).
func BenchmarkMeets(b *testing.B) {
	reads := NewReads()
	for i := range 200 {
		reads.add(readClass, fmt.Sprintf("r%d", i))
	}
	few := &Change{keys: map[ReadKey]struct{}{{readClass, "x"}: {}, {readFunction, "y"}: {}}}
	many := &Change{keys: map[ReadKey]struct{}{}}
	for i := range 2000 {
		many.add(readClass, fmt.Sprintf("c%d", i))
	}
	for name, c := range map[string]*Change{"few": few, "many": many} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				reads.Meets(c)
			}
		})
	}
}
