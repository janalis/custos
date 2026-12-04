package index

import (
	"fmt"
	"slices"
	"testing"
)

func TestDependents(t *testing.T) {
	declares := func(path string, fns ...string) *FileSymbols {
		fs := &FileSymbols{Path: path}
		for _, f := range fns {
			fs.Functions = append(fs.Functions, &Function{FQN: f})
		}
		return fs
	}
	aliasing := func(path, class string, aliases map[string]string) *FileSymbols {
		return &FileSymbols{Path: path, Classes: []*Class{{FQN: class, TypeAliases: aliases}}}
	}
	importing := func(path, class, from string) *FileSymbols {
		return &FileSymbols{Path: path, Classes: []*Class{{FQN: class, TypeImports: map[string]TypeImport{"Id": {From: from, Name: "Id"}}}}}
	}
	base := New(nil)
	base.Add(&FileSymbols{Path: "/v/dep.php", ReturnDeps: []string{`N\strlen`}})
	base.Add(&FileSymbols{Path: "/p/shadowed.php", ReturnDeps: []string{`N\strlen`}})
	// A copy hidden by the layer above, importing from an unrelated class.
	base.Add(&FileSymbols{Path: "/p/chain.php", Classes: []*Class{{FQN: "C", TypeImports: map[string]TypeImport{"Id": {From: "Z", Name: "Id"}}}}})
	ix := New(base)
	ix.Add(&FileSymbols{Path: "/p/shadowed.php"}) // rests on nothing now
	ix.Add(&FileSymbols{Path: "/p/calls.php", ReturnDeps: []string{`n\STRLEN`, `N\other`}})
	ix.Add(&FileSymbols{Path: "/p/imports.php", Classes: []*Class{{FQN: "B", TypeImports: map[string]TypeImport{"Id": {From: `\A`, Name: "Id"}}}}})
	ix.Add(&FileSymbols{Path: "/p/a.php", ReturnDeps: []string{`N\strlen`}})
	// C imports from B, which imports from A; E from an unrelated class.
	ix.Add(&FileSymbols{Path: "/p/chain.php", Classes: []*Class{{FQN: "C", TypeImports: map[string]TypeImport{"Id": {From: "B", Name: "Id"}}}}})
	// D imports from Bl, an alias of B (which imports from A).
	ix.Add(&FileSymbols{Path: "/p/bl.php", ClassAliases: [][2]string{{"Bl", "B"}}})
	ix.Add(&FileSymbols{Path: "/p/viaalias.php", Classes: []*Class{{FQN: "D", TypeImports: map[string]TypeImport{"Id": {From: "Bl", Name: "Id"}}}}})
	ix.Add(&FileSymbols{Path: "/p/unrelated.php", Classes: []*Class{{FQN: "E", TypeImports: map[string]TypeImport{"Id": {From: "Z", Name: "Id"}}}}})

	for _, tc := range []struct {
		name          string
		before, after *FileSymbols
		want          []string
	}{
		{"function declared", declares("/p/a.php"), declares("/p/a.php", `N\strlen`), []string{"/p/calls.php", "/v/dep.php"}},
		{"function no longer declared", declares("/p/a.php", `N\strlen`), declares("/p/a.php"), []string{"/p/calls.php", "/v/dep.php"}},
		{"file added", nil, declares("/p/a.php", `N\strlen`), []string{"/p/calls.php", "/v/dep.php"}},
		{"file removed", declares("/p/a.php", `N\strlen`), nil, []string{"/p/calls.php", "/v/dep.php"}},
		{"same functions", declares("/p/a.php", `N\strlen`), declares("/p/a.php", `n\STRLEN`), nil},
		{"function nobody rests on", declares("/p/a.php"), declares("/p/a.php", `N\unused`), nil},
		{"alias changed", aliasing("/p/a.php", "A", map[string]string{"Id": "int"}), aliasing("/p/a.php", "A", map[string]string{"Id": "string"}), []string{"/p/chain.php", "/p/imports.php", "/p/viaalias.php"}},
		{"alias added", aliasing("/p/a.php", "A", nil), aliasing("/p/a.php", "A", map[string]string{"Id": "int"}), []string{"/p/chain.php", "/p/imports.php", "/p/viaalias.php"}},
		{"alias removed", aliasing("/p/a.php", "a", map[string]string{"Id": "int"}), nil, []string{"/p/chain.php", "/p/imports.php", "/p/viaalias.php"}},
		{"import moved", importing("/p/a.php", "A", "X"), importing("/p/a.php", "A", "Y"), []string{"/p/chain.php", "/p/imports.php", "/p/viaalias.php"}},
		{"import added", nil, importing("/p/a.php", "A", "X"), []string{"/p/chain.php", "/p/imports.php", "/p/viaalias.php"}},
		{"same import", importing("/p/a.php", "A", "X"), importing("/p/a.php", "A", `\x`), nil},
		{"class without aliases declared", nil, &FileSymbols{Path: "/p/a.php", Classes: []*Class{{FQN: "Bl"}}}, []string{"/p/viaalias.php"}},
		{"class without aliases kept", &FileSymbols{Path: "/p/a.php", Classes: []*Class{{FQN: "Bl"}}}, &FileSymbols{Path: "/p/a.php", Classes: []*Class{{FQN: "Bl"}}}, nil},
		{"same aliases", aliasing("/p/a.php", "A", map[string]string{"Id": "int"}), aliasing("/p/a.php", "A", map[string]string{"Id": "int"}), nil},
		{"nothing either side", nil, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ix.Dependents(tc.before, tc.after); !slices.Equal(got, tc.want) {
				t.Fatalf("Dependents = %v, want %v", got, tc.want)
			}
		})
	}
}

// BenchmarkDependents is the lookup after an edit declaring a function: a
// project layer of 3,000 files, whose tables the edit dropped (cold) or
// built since (warm), over 30,000 files of dependencies.
func BenchmarkDependents(b *testing.B) {
	base := New(nil)
	add := func(ix *Index, prefix string, n int) {
		for i := range n {
			fs := &FileSymbols{Path: fmt.Sprintf("/%s/f%d.php", prefix, i), ReturnDeps: []string{`N\trim`}}
			if i%10 == 0 {
				fs.Classes = []*Class{{FQN: fmt.Sprintf("C%s%d", prefix, i), TypeImports: map[string]TypeImport{"Id": {From: "A", Name: "Id"}}}}
			}
			ix.Add(fs)
		}
	}
	add(base, "v", 30000)
	ix := New(base)
	add(ix, "p", 3000)
	before := &FileSymbols{Path: "/p/a.php"}
	after := &FileSymbols{Path: "/p/a.php", Functions: []*Function{{FQN: `N\strlen`}}}
	b.Run("warm", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ix.Dependents(before, after)
		}
	})
	b.Run("cold", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ix.restsOnFunction.Store(nil)
			ix.restsOnClass.Store(nil)
			ix.Dependents(before, after)
		}
	})
}

// A file added after a lookup rests on what changes as the first ones do:
// the next lookup finds it.
func TestDependentsSeesFilesAddedSince(t *testing.T) {
	ix := New(nil)
	ix.Add(&FileSymbols{Path: "/b.php", ReturnDeps: []string{`N\strlen`}})
	before := &FileSymbols{Path: "/a.php"}
	after := &FileSymbols{Path: "/a.php", Functions: []*Function{{FQN: `N\strlen`}}}
	if got := ix.Dependents(before, after); !slices.Equal(got, []string{"/b.php"}) {
		t.Fatalf("Dependents = %v, want [/b.php]", got)
	}
	withClass := &FileSymbols{Path: "/a.php", Classes: []*Class{{FQN: "A"}}}
	if got := ix.Dependents(before, withClass); len(got) != 0 {
		t.Fatalf("Dependents = %v, want none", got)
	}
	ix.Add(&FileSymbols{Path: "/c.php", ReturnDeps: []string{`N\strlen`}})
	ix.Add(&FileSymbols{Path: "/d.php", Classes: []*Class{{FQN: "D", TypeImports: map[string]TypeImport{"Id": {From: "A", Name: "Id"}}}}})
	if got := ix.Dependents(before, after); !slices.Equal(got, []string{"/b.php", "/c.php"}) {
		t.Errorf("Dependents = %v, want [/b.php /c.php]", got)
	}
	if got := ix.Dependents(before, withClass); !slices.Equal(got, []string{"/d.php"}) {
		t.Errorf("Dependents = %v, want [/d.php]", got)
	}
}

// A file resting on two functions changed is found once.
func TestDependentsFindsAFileOnce(t *testing.T) {
	ix := New(nil)
	ix.Add(&FileSymbols{Path: "/b.php", ReturnDeps: []string{`N\strlen`, `N\trim`}, Classes: []*Class{{FQN: "B"}}})
	before := &FileSymbols{Path: "/a.php"}
	after := &FileSymbols{Path: "/a.php", Functions: []*Function{{FQN: `N\strlen`}, {FQN: `N\trim`}}}
	if got := ix.Dependents(before, after); !slices.Equal(got, []string{"/b.php"}) {
		t.Errorf("Dependents = %v, want [/b.php]", got)
	}
}

// A file declaring a class, or naming an alias, twice (conditionally): a
// change of either declaration is a change.
func TestDependentsSeesEachDeclaration(t *testing.T) {
	ix := New(nil)
	ix.Add(&FileSymbols{Path: "/d.php", Classes: []*Class{{FQN: "D", TypeImports: map[string]TypeImport{"Id": {From: "A", Name: "Id"}}}}})
	ix.Add(&FileSymbols{Path: "/e.php", Classes: []*Class{{FQN: "E", TypeImports: map[string]TypeImport{"Id": {From: "Al", Name: "Id"}}}}})
	class := func(def string) *Class { return &Class{FQN: "A", TypeAliases: map[string]string{"Id": def}} }
	before := &FileSymbols{Path: "/a.php", Classes: []*Class{class("int"), class("int")}, ClassAliases: [][2]string{{"Al", "A"}, {"Al", "B"}}}
	ix.Add(before)
	first := &FileSymbols{Path: "/a.php", Classes: []*Class{class("string"), class("int")}, ClassAliases: before.ClassAliases}
	if got := ix.Dependents(before, first); !slices.Equal(got, []string{"/d.php", "/e.php"}) {
		t.Errorf("first declaration changed: Dependents = %v, want [/d.php /e.php]", got)
	}
	aliased := &FileSymbols{Path: "/a.php", Classes: before.Classes, ClassAliases: [][2]string{{"Al", "C"}, {"Al", "B"}}}
	if got := ix.Dependents(before, aliased); !slices.Equal(got, []string{"/e.php"}) {
		t.Errorf("first alias renamed: Dependents = %v, want [/e.php]", got)
	}
}

// A file resting on a function changed is read again, not the files
// importing type aliases from its classes: what it declares does not
// change.
func TestDependentsLeavesImportersOfAFunctionDependent(t *testing.T) {
	ix := New(nil)
	ix.Add(&FileSymbols{Path: "/f.php", ReturnDeps: []string{`N\strlen`}, Classes: []*Class{{FQN: "C", TypeAliases: map[string]string{"Id": "int"}}}})
	ix.Add(&FileSymbols{Path: "/g.php", Classes: []*Class{{FQN: "G", TypeImports: map[string]TypeImport{"Id": {From: "C", Name: "Id"}}}}})
	before := &FileSymbols{Path: "/a.php"}
	after := &FileSymbols{Path: "/a.php", Functions: []*Function{{FQN: `N\strlen`}}}
	if got := ix.Dependents(before, after); !slices.Equal(got, []string{"/f.php"}) {
		t.Errorf("Dependents = %v, want [/f.php]", got)
	}
}

// A file resting both on a function and on a class changed in one edit:
// the files importing from its classes are read again too.
func TestDependentsChainsAFileFoundFirstByAFunction(t *testing.T) {
	ix := New(nil)
	ix.Add(&FileSymbols{Path: "/p.php", ReturnDeps: []string{`N\strlen`}, Classes: []*Class{{FQN: "P", TypeImports: map[string]TypeImport{"Id": {From: "A", Name: "Id"}}}}})
	ix.Add(&FileSymbols{Path: "/q.php", Classes: []*Class{{FQN: "Q", TypeImports: map[string]TypeImport{"Id": {From: "P", Name: "Id"}}}}})
	before := &FileSymbols{Path: "/a.php", Classes: []*Class{{FQN: "A", TypeAliases: map[string]string{"Id": "int"}}}}
	after := &FileSymbols{Path: "/a.php", Classes: []*Class{{FQN: "A", TypeAliases: map[string]string{"Id": "string"}}}, Functions: []*Function{{FQN: `N\strlen`}}}
	if got := ix.Dependents(before, after); !slices.Equal(got, []string{"/p.php", "/q.php"}) {
		t.Errorf("Dependents = %v, want [/p.php /q.php]", got)
	}
}

// A file importing from two classes changed is found, and chained, once.
func TestDependentsChainsAFileOnce(t *testing.T) {
	ix := New(nil)
	ix.Add(&FileSymbols{Path: "/p.php", Classes: []*Class{{FQN: "P", TypeImports: map[string]TypeImport{"X": {From: "A", Name: "X"}, "Y": {From: "B", Name: "Y"}}}}})
	ix.Add(&FileSymbols{Path: "/q.php", Classes: []*Class{{FQN: "Q", TypeImports: map[string]TypeImport{"X": {From: "P", Name: "X"}}}}})
	before := &FileSymbols{Path: "/a.php"}
	after := &FileSymbols{Path: "/a.php", Classes: []*Class{{FQN: "A"}, {FQN: "B"}}}
	if got := ix.Dependents(before, after); !slices.Equal(got, []string{"/p.php", "/q.php"}) {
		t.Errorf("Dependents = %v, want [/p.php /q.php]", got)
	}
}
