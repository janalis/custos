package lsp

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/janalis/custos/internal/semantic/flow"
	"github.com/janalis/custos/internal/testing/testbudget"

	"github.com/janalis/custos/internal/inspection/rules/abstractclassinstantiation"
	"github.com/janalis/custos/internal/inspection/rules/untrustedshellcommand"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/infer"
	"github.com/janalis/custos/internal/semantic/names"
)

// After a file changes in the index the way the editor changes it, the
// other files whose settled symbols rest on it are settled again: each
// case builds the project index, edits a.php, and compares what the index
// serves with a fresh full build of the same files.

type staleCase struct {
	name   string
	before map[string]string // files at the initial build
	edited string            // new text of a.php
	// query reads the value under test from ix; c is the parsed file of
	// c.php (the reader), for answers served to an analysis.
	query func(t *testing.T, ix *index.Index, c *syntax.File, s *Server) string
}

func runStaleCase(t *testing.T, tc staleCase) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard)
	var files []string
	for name, text := range tc.before {
		p := filepath.Join(root, name)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		files = append(files, p)
	}
	sort.Strings(files)
	opt, iopt := s.cfg.Parse(), s.cfg.Infer()
	incremental := project.BuildIndex(files, opt, iopt)

	// The edit, as the editor applies it: the file, then the files resting
	// on what it changed.
	a := filepath.Join(root, "a.php")
	if err := os.WriteFile(a, []byte(tc.edited), 0o644); err != nil {
		t.Fatal(err)
	}
	before := incremental.Symbols(a)
	after := addSource(incremental, s.cfg, a, []byte(tc.edited))
	resettle(incremental, s.cfg, [][2]*index.FileSymbols{{before, after}}, func(path string) ([]byte, bool) {
		src, err := os.ReadFile(path)
		return src, err == nil
	}, t.Logf)
	fresh := project.BuildIndex(files, opt, iopt)

	cpath := filepath.Join(root, "c.php")
	csrc, _ := os.ReadFile(cpath)
	cfile := syntax.ParseBest(cpath, csrc, opt)

	got, want := tc.query(t, incremental, cfile, s), tc.query(t, fresh, cfile, s)
	t.Logf("incremental=%q fresh=%q", got, want)
	if got != want {
		t.Errorf("STALE: incremental index serves %q, fresh build serves %q", got, want)
	}
}

// bodyReturnFor is the return type an analysis of c gets for a call to fn
// (declared in another file) from the index.
func bodyReturnFor(ix *index.Index, c *syntax.File, s *Server, fn string) string {
	f := ix.Function(fn, 0)
	if f == nil {
		return "<no function>"
	}
	e := infer.NewEnv(c, names.New(c), ix, s.cfg.PHP, s.cfg.Infer())
	return f.Inferred + " / served:" + e.BodyReturnType(f).DocString()
}

func TestEditResettlesDependents(t *testing.T) {
	cases := []staleCase{
		{
			// (a) inferred return of a function in A, read by C.
			name: "a_function_inferred_return",
			before: map[string]string{
				"a.php": `<?php function a() { return 1; }`,
				"c.php": `<?php $x = a();`,
			},
			edited: `<?php function a() { return "s"; }`,
			query: func(t *testing.T, ix *index.Index, c *syntax.File, s *Server) string {
				return bodyReturnFor(ix, c, s, "a")
			},
		},
		{
			// (b) inferred method return through inheritance across files.
			name: "b_inherited_method_inferred_return",
			before: map[string]string{
				"a.php": `<?php class P { final function m() { return 1; } }`,
				"b.php": `<?php class K extends P {}`,
				"c.php": `<?php (new K)->m();`,
			},
			edited: `<?php class P { final function m() { return "s"; } }`,
			query: func(t *testing.T, ix *index.Index, c *syntax.File, s *Server) string {
				m := ix.FindMethod("K", "m", 0)
				if m == nil {
					return "<no method>"
				}
				return m.Inferred
			},
		},
		{
			// (c) class_alias target in A.
			name: "c_class_alias_target",
			before: map[string]string{
				"a.php": `<?php class_alias('X', 'Al');`,
				"b.php": `<?php class X {} class Y {}`,
				"c.php": `<?php new Al;`,
			},
			edited: `<?php class_alias('Y', 'Al');`,
			query: func(t *testing.T, ix *index.Index, c *syntax.File, s *Server) string {
				cl := ix.Class("Al", 0)
				if cl == nil {
					return "<no class>"
				}
				return cl.FQN
			},
		},
		{
			// (c') class_alias in A used as the parent of a class in B.
			name: "c2_class_alias_as_parent",
			before: map[string]string{
				"a.php": `<?php class_alias('X', 'Al');`,
				"b.php": `<?php class X { final function m() { return 1; } } class Y { final function m() { return "s"; } } class K extends Al {}`,
				"c.php": `<?php (new K)->m();`,
			},
			edited: `<?php class_alias('Y', 'Al');`,
			query: func(t *testing.T, ix *index.Index, c *syntax.File, s *Server) string {
				m := ix.FindMethod("K", "m", 0)
				if m == nil {
					return "<no method>"
				}
				return m.Class + "::m " + m.Inferred
			},
		},
		{
			// (d) B's inferred return rests on the global strlen (namespace
			// fallback); A starts declaring N\strlen.
			name: "d_return_deps_declared_later",
			before: map[string]string{
				"a.php": `<?php namespace N; function other() {}`,
				"b.php": `<?php namespace N; function b() { return strlen("x"); }`,
				"c.php": `<?php N\b();`,
			},
			edited: `<?php namespace N; function strlen($s) { return "s"; }`,
			query: func(t *testing.T, ix *index.Index, c *syntax.File, s *Server) string {
				return bodyReturnFor(ix, c, s, `N\b`)
			},
		},
		{
			// (d') A stops declaring N\strlen.
			name: "d2_return_deps_undeclared_later",
			before: map[string]string{
				"a.php": `<?php namespace N; function strlen($s) { return "s"; }`,
				"b.php": `<?php namespace N; function b() { return strlen("x"); }`,
				"c.php": `<?php N\b();`,
			},
			edited: `<?php namespace N; function other() {}`,
			query: func(t *testing.T, ix *index.Index, c *syntax.File, s *Server) string {
				return bodyReturnFor(ix, c, s, `N\b`)
			},
		},
		{
			// (e) a type alias B imports from A changes its definition.
			name: "e_imported_type_alias",
			before: map[string]string{
				"a.php": `<?php /** @phpstan-type Id int */ class A {}`,
				"b.php": `<?php /** @phpstan-import-type Id from A */ class B { /** @return Id */ function m() { return 1; } }`,
				"c.php": `<?php (new B)->m();`,
			},
			edited: `<?php /** @phpstan-type Id string */ class A {}`,
			query: func(t *testing.T, ix *index.Index, c *syntax.File, s *Server) string {
				m := ix.FindMethod("B", "m", 0)
				if m == nil {
					return "<no method>"
				}
				return m.DocReturn
			},
		},
		{
			// A class declared under an alias's name hides the alias.
			name: "h_class_hiding_an_alias",
			before: map[string]string{
				"a.php":  `<?php`,
				"b.php":  `<?php /** @phpstan-type Id int */ class B {}`,
				"bl.php": `<?php class_alias('B', 'Bl');`,
				"c.php":  `<?php /** @phpstan-import-type Id from Bl */ class C { /** @return Id */ function m() { return 1; } }`,
			},
			edited: `<?php class Bl {}`,
			query: func(t *testing.T, ix *index.Index, c *syntax.File, s *Server) string {
				m := ix.FindMethod("C", "m", 0)
				if m == nil {
					return "<no method>"
				}
				return m.DocReturn
			},
		},
		{
			name: "g_own_function_no_longer_declared",
			before: map[string]string{
				"a.php": `<?php namespace N; function strlen($s) { return "x"; } function f() { return strlen("x"); }`,
				"c.php": `<?php N\f();`,
			},
			edited: `<?php namespace N; function f() { return strlen("x"); }`,
			query: func(t *testing.T, ix *index.Index, c *syntax.File, s *Server) string {
				return bodyReturnFor(ix, c, s, `N\f`)
			},
		},
		{
			name: "f_alias_through_class_alias",
			before: map[string]string{
				"a.php": `<?php /** @phpstan-type Id int */ class A {}`,
				// Named in another file: only the index tells the alias.
				"al.php": `<?php class_alias('A', 'Al');`,
				"b.php":  `<?php /** @phpstan-import-type Id from Al */ class B { /** @return Id */ function m() { return 1; } }`,
				"c.php":  `<?php (new B)->m();`,
			},
			edited: `<?php /** @phpstan-type Id string */ class A {}`,
			query: func(t *testing.T, ix *index.Index, c *syntax.File, s *Server) string {
				m := ix.FindMethod("B", "m", 0)
				if m == nil {
					return "<no method>"
				}
				return m.DocReturn
			},
		},
		{
			name: "f2_class_alias_moved",
			before: map[string]string{
				"x.php": `<?php /** @phpstan-type Id int */ class X {}`,
				"y.php": `<?php /** @phpstan-type Id string */ class Y {}`,
				"a.php": `<?php class_alias('X', 'Al');`,
				"b.php": `<?php /** @phpstan-import-type Id from Al */ class B { /** @return Id */ function m() { return 1; } }`,
				"c.php": `<?php (new B)->m();`,
			},
			edited: `<?php class_alias('Y', 'Al');`,
			query: func(t *testing.T, ix *index.Index, c *syntax.File, s *Server) string {
				m := ix.FindMethod("B", "m", 0)
				if m == nil {
					return "<no method>"
				}
				return m.DocReturn
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { runStaleCase(t, tc) })
	}
}

// The same edits reach the server's index through each of its paths, and
// it serves what a fresh full build serves.
func TestServerResettlesDependents(t *testing.T) {
	cases := []struct {
		name   string
		before map[string]string
		edited string
		query  func(ix *index.Index) string
	}{
		{
			name: "d_return_deps_declared_later",
			before: map[string]string{
				"a.php": `<?php namespace N; function other() {}`,
				"b.php": `<?php namespace N; function b() { return strlen("x"); }`,
			},
			edited: `<?php namespace N; function strlen($s) { return "s"; }`,
			query: func(ix *index.Index) string {
				if f := ix.Function(`N\b`, 0); f != nil {
					return f.Inferred
				}
				return "<none>"
			},
		},
		{
			name: "d2_return_deps_undeclared_later",
			before: map[string]string{
				"a.php": `<?php namespace N; function strlen($s) { return "s"; }`,
				"b.php": `<?php namespace N; function b() { return strlen("x"); }`,
			},
			edited: `<?php namespace N; function other() {}`,
			query: func(ix *index.Index) string {
				if f := ix.Function(`N\b`, 0); f != nil {
					return f.Inferred
				}
				return "<none>"
			},
		},
		{
			name: "e_imported_type_alias",
			before: map[string]string{
				"a.php": `<?php /** @phpstan-type Id int */ class A {}`,
				"b.php": `<?php /** @phpstan-import-type Id from A */ class B { /** @return Id */ function m() { return 1; } }`,
			},
			edited: `<?php /** @phpstan-type Id string */ class A {}`,
			query: func(ix *index.Index) string {
				if m := ix.FindMethod("B", "m", 0); m != nil {
					return m.DocReturn
				}
				return "<none>"
			},
		},
		{
			// C imports from B an alias B builds on one it imports from A,
			// which imports from B in turn.
			name: "e4_type_alias_through_a_cycle",
			before: map[string]string{
				"a.php": `<?php /** @phpstan-type Id int
 * @phpstan-import-type X from B */ class A {}`,
				"b.php": `<?php /** @phpstan-import-type Id from A
 * @phpstan-type X Id */ class B {}`,
				"c.php": `<?php /** @phpstan-import-type X from B */ class C { /** @return X */ function m() { return 1; } }`,
			},
			edited: `<?php /** @phpstan-type Id string
 * @phpstan-import-type X from B */ class A {}`,
			query: func(ix *index.Index) string {
				if m := ix.FindMethod("C", "m", 0); m != nil {
					return m.DocReturn
				}
				return "<none>"
			},
		},
		{
			name: "f_alias_through_class_alias",
			before: map[string]string{
				"a.php": `<?php /** @phpstan-type Id int */ class A {}`,
				// Named in another file: only the index tells the alias.
				"al.php": `<?php class_alias('A', 'Al');`,
				"b.php":  `<?php /** @phpstan-import-type Id from Al */ class B { /** @return Id */ function m() { return 1; } }`,
			},
			edited: `<?php /** @phpstan-type Id string */ class A {}`,
			query: func(ix *index.Index) string {
				if m := ix.FindMethod("B", "m", 0); m != nil {
					return m.DocReturn
				}
				return "<none>"
			},
		},
		{
			name: "f2_class_alias_moved",
			before: map[string]string{
				"x.php": `<?php /** @phpstan-type Id int */ class X {}`,
				"y.php": `<?php /** @phpstan-type Id string */ class Y {}`,
				"a.php": `<?php class_alias('X', 'Al');`,
				"b.php": `<?php /** @phpstan-import-type Id from Al */ class B { /** @return Id */ function m() { return 1; } }`,
			},
			edited: `<?php class_alias('Y', 'Al');`,
			query: func(ix *index.Index) string {
				if m := ix.FindMethod("B", "m", 0); m != nil {
					return m.DocReturn
				}
				return "<none>"
			},
		},
		{
			name: "e2_type_alias_declared_later",
			before: map[string]string{
				"a.php": `<?php class A {}`,
				"b.php": `<?php /** @phpstan-import-type Id from A */ class B { /** @return Id */ function m() { return 1; } }`,
			},
			edited: `<?php /** @phpstan-type Id string */ class A {}`,
			query: func(ix *index.Index) string {
				if m := ix.FindMethod("B", "m", 0); m != nil {
					return m.DocReturn
				}
				return "<none>"
			},
		},
		{
			name: "e3_type_alias_removed",
			before: map[string]string{
				"a.php": `<?php /** @phpstan-type Id string */ class A {}`,
				"b.php": `<?php /** @phpstan-import-type Id from A */ class B { /** @return Id */ function m() { return 1; } }`,
			},
			edited: `<?php class A {}`,
			query: func(ix *index.Index) string {
				if m := ix.FindMethod("B", "m", 0); m != nil {
					return m.DocReturn
				}
				return "<none>"
			},
		},
	}
	// How the edit of a.php reaches the index.
	vias := map[string]func(t *testing.T, s *Server, a, edited string){
		"flow pause": func(t *testing.T, s *Server, a, edited string) {
			uri := "file://" + a
			s.docs[uri] = &document{uri: uri, path: a, text: []byte(edited), revision: 1}
			s.mu.Lock()
			epoch := s.flowEpoch
			s.mu.Unlock()
			s.reindexDoc(uri)
			s.mu.Lock()
			moved := s.flowEpoch != epoch
			s.mu.Unlock()
			if !moved {
				t.Error("summaries built on the files settled again may be published")
			}
		},
		"flow edit": func(t *testing.T, s *Server, a, edited string) {
			uri := "file://" + a
			s.docs[uri] = &document{uri: uri, path: a, text: []byte(edited), revision: 1}
			s.mu.Lock()
			epoch := s.flowEpoch
			s.mu.Unlock()
			builds := 0
			s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
				builds++
				return project.BuildFlowRecorded(ctx, files, srcs, opt, ix, options, order)
			})
			s.indexDoc(uri)
			waitFileChanges(t, s)
			s.setFlowBuilder(nil)
			s.mu.Lock()
			moved := s.flowEpoch != epoch
			s.mu.Unlock()
			if !moved {
				t.Error("summaries built on the files settled again may be published")
			}
			if builds != 0 {
				t.Errorf("an edit built the summaries %d times: the pause builds them", builds)
			}
			// The pause builds them, at the epoch the edit moved to.
			s.reindexDoc(uri)
			s.mu.Lock()
			current := s.flowBuildEpoch == s.flowEpoch
			s.mu.Unlock()
			if !current {
				t.Error("the pause after the edit published no build of the current epoch")
			}
		},
		"plain pause": func(t *testing.T, s *Server, a, edited string) {
			uri := "file://" + a
			s.docs[uri] = &document{uri: uri, path: a, text: []byte(edited), revision: 1}
			s.indexPlain(uri)
		},
		"disk event": func(t *testing.T, s *Server, a, edited string) {
			if err := os.WriteFile(a, []byte(edited), 0o644); err != nil {
				t.Fatal(err)
			}
			s.queueFileChanges([]fileChange{{URI: "file://" + a, Type: 2}})
			waitFileChanges(t, s)
		},
		"rebuild holding the buffer": func(t *testing.T, s *Server, a, edited string) {
			uri := "file://" + a
			s.docs[uri] = &document{uri: uri, path: a, text: []byte(edited), revision: 1}
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.buildIndex()
		},
	}
	for _, tc := range cases {
		for via, edit := range vias {
			t.Run(tc.name+"/"+via, func(t *testing.T) {
				root := t.TempDir()
				var files []string
				for name, text := range tc.before {
					p := filepath.Join(root, name)
					if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
						t.Fatal(err)
					}
					files = append(files, p)
				}
				sort.Strings(files)
				s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
				if !s.beginIndexing() {
					t.Fatal("index not requested")
				}
				s.buildIndex()
				a := filepath.Join(root, "a.php")
				edit(t, s, a, tc.edited)
				waitFileChanges(t, s)
				// The saved file now holds the edit too: the fresh build reads it.
				if err := os.WriteFile(a, []byte(tc.edited), 0o644); err != nil {
					t.Fatal(err)
				}
				fresh := project.BuildIndex(files, s.cfg.Parse(), s.cfg.Infer())
				s.mu.Lock()
				ix := s.index
				s.mu.Unlock()
				got, want := tc.query(ix), tc.query(fresh)
				if got != want {
					t.Errorf("server index serves %q, fresh build serves %q", got, want)
				}
			})
		}
	}
}

// A dependent open in the editor is settled again from its buffer, not
// from the saved file.
func TestResettledDependentReadsItsBuffer(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "a.php"), filepath.Join(root, "b.php")
	for p, text := range map[string]string{
		a: `<?php namespace N; function other() {}`,
		b: `<?php namespace N; function b() { return 1; }`,
	} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Without flow, no rebuild follows to install the buffer again.
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	buri := "file://" + b
	s.docs[buri] = &document{uri: buri, path: b, text: []byte(`<?php namespace N; function b() { return strlen("x"); }`), revision: 1}
	s.indexPlain(buri)
	waitFileChanges(t, s)
	auri := "file://" + a
	s.docs[auri] = &document{uri: auri, path: a, text: []byte(`<?php namespace N; function strlen($s) { return "s"; }`), revision: 1}
	s.indexPlain(auri)
	waitFileChanges(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.index.Function(`N\b`, 0)
	if f == nil || f.Inferred != "" {
		t.Fatalf("b's buffer, resting on N\\strlen now declared, keeps an inferred return: %+v", f)
	}
	if fs := s.index.Symbols(b); fs == nil || len(fs.ReturnDeps) == 0 { // the saved file calls nothing
		t.Fatal("b was settled again from its saved file, not its buffer")
	}
}

// Closing a template whose buffer declared a function settles again the
// files resting on it, as the saved file declares it no more.
func TestClosingATemplateResettlesDependents(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":[".","view.inc"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	view, b := filepath.Join(root, "view.inc"), filepath.Join(root, "b.php")
	for p, text := range map[string]string{
		view: `<?php namespace N; function other() {}`,
		b:    `<?php namespace N; function b() { return strlen("x"); }`,
	} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + view
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: `<?php namespace N; function strlen($s) { return "s"; }`}})
	s.indexPlain(uri)
	waitFileChanges(t, s)
	inferred := func() string {
		s.mu.Lock()
		defer s.mu.Unlock()
		if f := s.index.Function(`N\b`, 0); f != nil {
			return f.Inferred
		}
		return "<none>"
	}
	if got := inferred(); got != "" {
		t.Fatalf("with the buffer declaring N\\strlen, b infers %q", got)
	}
	s.close(uri)
	waitFileChanges(t, s)
	if got := inferred(); got != "int" {
		t.Fatalf("after the close, b infers %q, not int", got)
	}
}

// A rebuild holding open both the file changed and one resting on it
// settles the latter again from its buffer.
func TestRebuildResettlesAnOpenDependent(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "a.php"), filepath.Join(root, "b.php")
	for p, text := range map[string]string{
		a: `<?php namespace N; function other() {}`,
		b: `<?php namespace N; function b() { return strlen("x"); }`,
	} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	for path, text := range map[string]string{
		a: `<?php namespace N; function strlen($s) { return "s"; }`,
		b: `<?php namespace N; function b() { return strlen("y"); }`,
	} {
		s.docs["file://"+path] = &document{uri: "file://" + path, path: path, text: []byte(text), revision: 1}
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if f := s.index.Function(`N\b`, 0); f == nil || f.Inferred != "" {
		t.Fatalf("b, resting on N\\strlen the buffer of a declares, keeps an inferred return: %+v", f)
	}
}

// A file resting on the change but gone from disk is left as the index
// holds it: the disk event of its deletion removes it.
func TestResettleSkipsAGoneDependent(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard)
	a, b := filepath.Join(root, "a.php"), filepath.Join(root, "b.php")
	ix := index.New(nil)
	held := extractSource(s.cfg, b, []byte(`<?php namespace N; function b() { return strlen("x"); }`))
	ix.Add(held)
	before := addSource(ix, s.cfg, a, []byte(`<?php namespace N; function other() {}`))
	after := addSource(ix, s.cfg, a, []byte(`<?php namespace N; function strlen($s) { return "s"; }`))
	if resettle(ix, s.cfg, [][2]*index.FileSymbols{{before, after}}, func(string) ([]byte, bool) { return nil, false }, t.Logf) {
		t.Fatal("a file gone was added again")
	}
	if ix.Symbols(b) != held {
		t.Fatal("a file gone was replaced")
	}
}

// A batch changing on disk a file and one resting on it, the first applied
// first: the second, read anew when the first is applied, changed what a
// third rests on, which is settled again then (its own event changes no
// more of the index).
func TestBatchResettlesWhatADependentChanged(t *testing.T) {
	root := t.TempDir()
	a, b, e := filepath.Join(root, "a.php"), filepath.Join(root, "b.php"), filepath.Join(root, "e.php")
	write := func(files map[string]string) {
		t.Helper()
		for p, text := range files {
			if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	write(map[string]string{
		// a also rests on N\trim, which b comes to declare: it is reached
		// again, and left as installed.
		a: `<?php namespace N; function other() { return trim(" "); }`,
		b: `<?php namespace N; function b() { return strlen("x"); }`,
		// e rests on both: reached from a's change and from b's.
		e: `<?php namespace N; function e() { return trim(" "); } function e2() { return strlen(" "); }`,
	})
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	write(map[string]string{
		a: `<?php namespace N; function strlen($s) { return "s"; } function other() { return trim(" "); }`,
		b: `<?php namespace N; function b() { return strlen("x"); } function trim($s) { return 1; }`,
	})
	s.queueFileChanges([]fileChange{{URI: "file://" + a, Type: 2}, {URI: "file://" + b, Type: 2}})
	waitFileChanges(t, s)
	fresh := project.BuildIndex([]string{a, b, e}, s.cfg.Parse(), s.cfg.Infer())
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, fn := range []string{`N\e`, `N\e2`, `N\other`, `N\b`} {
		got, want := s.index.Function(fn, 0), fresh.Function(fn, 0)
		if got == nil || want == nil || got.Inferred != want.Inferred {
			t.Errorf("%s: the index infers %+v, a fresh build %+v", fn, got, want)
		}
	}
}

// The full flow build installs the open buffers; files settled again then
// are read by that build, which is published.
func TestFlowBuildInstallingADeclarationChangeIsPublished(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "a.php"), filepath.Join(root, "b.php")
	for p, text := range map[string]string{
		a: `<?php namespace N; function other() {}`,
		b: `<?php namespace N; function b() { return strlen("x"); }`,
	} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	uri := "file://" + a
	s.mu.Lock()
	s.docs[uri] = &document{uri: uri, path: a, text: []byte(`<?php namespace N; function strlen($s) { return "s"; }`), revision: 1}
	built := s.flowBuild
	s.mu.Unlock()
	s.refreshFlow()
	s.mu.Lock()
	published := s.flowBuild != built
	s.mu.Unlock()
	if !published {
		t.Fatal("the build settling files again was not published")
	}
}

// A pause settling other files again moves the epoch (a build in
// progress, which read them before, is not published) and builds the
// summaries again: no update, told only of the edited file, runs.
func TestPauseSettlingFilesDiscardsItsUpdate(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "a.php"), filepath.Join(root, "b.php")
	for p, text := range map[string]string{
		a: `<?php namespace N; function other() {}`,
		b: `<?php namespace N; function b() { return strlen("x"); }`,
	} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	uri := "file://" + a
	s.mu.Lock()
	s.docs[uri] = &document{uri: uri, path: a, text: []byte(`<?php namespace N; function strlen($s) { return "s"; }`), revision: 1}
	epoch := s.flowEpoch
	s.mu.Unlock()
	ran := false
	s.setFlowUpdater(func(ctx context.Context, b *project.FlowBuild, changed map[string][]byte, ix *index.Index, change *index.Change) (*project.FlowBuild, bool) {
		s.mu.Lock()
		ran = true
		s.mu.Unlock()
		return b.UpdateDeclarations(ctx, changed, ix, change)
	})
	s.reindexDoc(uri)
	waitFileChanges(t, s)
	if ran {
		t.Fatal("an update told only of the edited file ran")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.flowEpoch == epoch || s.flowBuildEpoch != s.flowEpoch {
		t.Fatalf("epoch %d (was %d), build published at %d", s.flowEpoch, epoch, s.flowBuildEpoch)
	}
}

// A file resting on the change but read again the same (another file
// declares the function too) is no change: nothing is built again.
func TestResettleReadingTheSameIsNoChange(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard)
	a, b, c := filepath.Join(root, "a.php"), filepath.Join(root, "b.php"), filepath.Join(root, "c.php")
	ix := index.New(nil)
	addSource(ix, s.cfg, c, []byte(`<?php namespace N; function strlen($s) { return 1; }`))
	bsrc := []byte(`<?php namespace N; function b() { return strlen("x"); }`)
	addSource(ix, s.cfg, b, bsrc)
	before := addSource(ix, s.cfg, a, []byte(`<?php namespace N; function strlen($s) { return "s"; }`))
	after := addSource(ix, s.cfg, a, []byte(`<?php namespace N; function other() {}`))
	if resettle(ix, s.cfg, [][2]*index.FileSymbols{{before, after}}, func(string) ([]byte, bool) { return bsrc, true }, t.Logf) {
		t.Fatal("b, read the same, was reported changed")
	}
}

// A file read again before one it rests on, which reads anew differently,
// is read again after it: d imports from E an alias E builds on A's, and
// e's saved file, its event not applied yet, changes E's alias.
func TestResettleReadsAgainWhatALaterFileChanged(t *testing.T) {
	root := t.TempDir()
	path := func(name string) string { return filepath.Join(root, name) }
	write := func(files map[string]string) {
		t.Helper()
		for name, text := range files {
			if err := os.WriteFile(path(name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	write(map[string]string{
		"a.php": `<?php /** @phpstan-type Id int */ class A {}`,
		"d.php": `<?php /** @phpstan-import-type X from E */ class D { /** @return X */ function m() { return 1; } }`,
		"e.php": `<?php /** @phpstan-import-type Id from A
 * @phpstan-type X Id */ class E {}`,
	})
	s := whiteBox(t, root, io.Discard)
	files := []string{path("a.php"), path("d.php"), path("e.php")}
	ix := project.BuildIndex(files, s.cfg.Parse(), s.cfg.Infer())
	write(map[string]string{
		"a.php": `<?php /** @phpstan-type Id string */ class A {}`,
		"e.php": `<?php /** @phpstan-import-type Id from A
 * @phpstan-type X Id|null */ class E {}`,
	})
	src, _ := os.ReadFile(path("a.php"))
	before := ix.Symbols(path("a.php"))
	after := addSource(ix, s.cfg, path("a.php"), src)
	resettle(ix, s.cfg, [][2]*index.FileSymbols{{before, after}}, func(p string) ([]byte, bool) {
		src, err := os.ReadFile(p)
		return src, err == nil
	}, t.Logf)
	fresh := project.BuildIndex(files, s.cfg.Parse(), s.cfg.Infer())
	got, want := ix.FindMethod("D", "m", 0), fresh.FindMethod("D", "m", 0)
	if got == nil || want == nil || got.DocReturn != want.DocReturn {
		t.Fatalf("D::m returns %+v, a fresh build %+v", got, want)
	}
}

// Closing a template whose buffer declared a function its saved file only
// calls puts back the saved file's inferred returns: the buffer's entry,
// replaced, declares nothing they rest on.
func TestClosingKeepsTheSavedFilesReturns(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":[".","a.inc"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	a := filepath.Join(root, "a.inc")
	saved := `<?php namespace N; function f() { return strlen("x"); }`
	if err := os.WriteFile(a, []byte(saved), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + a
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: saved + ` function strlen($s) { return "s"; }`}})
	s.indexPlain(uri)
	s.close(uri)
	waitFileChanges(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if f := s.index.Function(`N\f`, 0); f == nil || f.Inferred != "int" {
		t.Fatalf("after the close, N\\f infers %+v, not int", f)
	}
}

// The full flow build records, for each open buffer, what the index holds
// once every buffer is installed: installing c settles again b, open and
// installed before it.
func TestFlowBuildRecordsBuffersSettledAgain(t *testing.T) {
	root := t.TempDir()
	b, c := filepath.Join(root, "b.php"), filepath.Join(root, "c.php")
	for p, text := range map[string]string{
		b: `<?php namespace N; function b() { return strlen("x"); }`,
		c: `<?php namespace N; function c() {}`,
	} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	s.mu.Lock()
	for p, text := range map[string]string{
		b: `<?php namespace N; function b() { return strlen("y"); }`,
		c: `<?php namespace N; function strlen($s) { return "s"; }`,
	} {
		s.docs["file://"+p] = &document{uri: "file://" + p, path: p, text: []byte(text), revision: 1}
	}
	s.mu.Unlock()
	s.refreshFlow()
	s.mu.Lock()
	defer s.mu.Unlock()
	if index.Fingerprint(s.flowSymbols[b]) != index.Fingerprint(s.index.Symbols(b)) {
		t.Fatal("the build records b as installed before c settled it again")
	}
}

// The full flow build records for a buffer settled again by a later
// install the declarations of the text it builds, not of an edit read
// meanwhile.
func TestFlowBuildRecordsTheTextItBuilds(t *testing.T) {
	root := t.TempDir()
	zero, a, b := filepath.Join(root, "0.php"), filepath.Join(root, "a.php"), filepath.Join(root, "b.php")
	tA := `<?php namespace N; function a() { return strlen("x"); }`
	for p, text := range map[string]string{
		zero: `<?php namespace N; function z() { return strlen("x"); }`,
		a:    tA,
		b:    `<?php namespace N; function other() {}`,
	} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	auri := "file://" + a
	s.mu.Lock()
	s.docs[auri] = &document{uri: auri, path: a, text: []byte(tA), revision: 1}
	s.docs["file://"+b] = &document{uri: "file://" + b, path: b, text: []byte(`<?php namespace N; function strlen($s) { return "s"; }`), revision: 1}
	s.mu.Unlock()
	// Settling 0.php again, before a.php, an edit of a lands.
	old := readChanged
	t.Cleanup(func() { readChanged = old })
	readChanged = func(path string) ([]byte, error) {
		if path == zero {
			s.mu.Lock()
			s.docs[auri].text = []byte(tA + ` function added() {}`)
			s.mu.Unlock()
		}
		return old(path)
	}
	s.refreshFlow()
	readChanged = old
	s.mu.Lock()
	defer s.mu.Unlock()
	if fs := s.flowSymbols[a]; fs == nil || len(fs.Functions) != 1 {
		t.Fatalf("the build records for a the declarations of an edit it did not read: %+v", fs)
	}
}

// A batch of changes a file rests on reads it once.
func TestBatchReadsASharedDependentOnce(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard)
	ix := index.New(nil)
	shared := filepath.Join(root, "shared.php")
	src := []byte(`<?php namespace N; function s() { return strlen(trim("x")); } function t() { return trim("x"); }`)
	addSource(ix, s.cfg, shared, src)
	var changes [][2]*index.FileSymbols
	for i, fn := range []string{"strlen", "trim"} {
		p := filepath.Join(root, fmt.Sprintf("f%d.php", i))
		before := addSource(ix, s.cfg, p, []byte(`<?php namespace N;`))
		after := addSource(ix, s.cfg, p, []byte(fmt.Sprintf(`<?php namespace N; function %s($s) { return "s"; }`, fn)))
		changes = append(changes, [2]*index.FileSymbols{before, after})
	}
	reads := 0
	resettle(ix, s.cfg, changes, func(path string) ([]byte, bool) {
		if path == shared {
			reads++
		}
		return src, true
	}, t.Logf)
	if reads != 1 {
		t.Fatalf("the shared file was read %d times", reads)
	}
}

// Reading a file resting on a change panicking leaves it as the index
// holds it, and installMu released: the next install does not wait.
func TestResettlePanicReleasesInstalls(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "a.php"), filepath.Join(root, "b.php")
	for p, text := range map[string]string{
		a: `<?php namespace N; function other() {}`,
		b: `<?php namespace N; function b() { return strlen("x"); }`,
	} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	old := readChanged
	t.Cleanup(func() { readChanged = old })
	readChanged = func(path string) ([]byte, error) {
		if path == b {
			panic("reading b")
		}
		return old(path)
	}
	if err := os.WriteFile(a, []byte(`<?php namespace N; function strlen($s) { return "s"; }`), 0o644); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + a, Type: 2}})
	waitFileChanges(t, s)
	readChanged = old
	done := make(chan struct{})
	go func() {
		s.installMu.Lock()
		defer s.installMu.Unlock()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(testbudget.Of(5 * time.Second)):
		t.Fatal("installMu stayed held after a panic reading a dependent")
	}
}

// A panic in an install section (a parse of a saved file, a scan of the
// index) releases installMu: the next install does not wait.
func TestInstallingReleasesOnPanic(t *testing.T) {
	s := &Server{}
	func() {
		defer func() { _ = recover() }()
		s.installing(func() { panic("parsing") })
	}()
	if !s.installMu.TryLock() {
		t.Fatal("installMu stayed held after a panic in an install section")
	}
	s.installMu.Unlock()
}

// A file resting on a change whose reading panics is logged, and counts as
// settled again: what was built on it is built again.
func TestResettleCountsAFailedRead(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "a.php"), filepath.Join(root, "b.php")
	for p, text := range map[string]string{
		a: `<?php namespace N; function other() {}`,
		b: `<?php namespace N; function b() { return strlen("x"); }`,
	} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	ix := s.index
	before := ix.Symbols(a)
	after := addSource(ix, s.cfg, a, []byte(`<?php namespace N; function strlen($s) { return "s"; }`))
	var logged []string
	added := resettle(ix, s.cfg, [][2]*index.FileSymbols{{before, after}}, func(string) ([]byte, bool) {
		panic("reading b")
	}, func(format string, args ...any) { logged = append(logged, fmt.Sprintf(format, args...)) })
	if !added {
		t.Error("a file left resting on a change counts as settled")
	}
	if len(logged) != 1 || !strings.Contains(logged[0], "b.php") {
		t.Errorf("logged %q, want the failure reading b.php", logged)
	}
}

// A file read again keeps no reference to the text it was read from: the
// index outlives it.
func TestReadAgainCopiesNames(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	ix := s.index
	path := filepath.Join(root, "b.php")
	src := []byte(`<?php class Bee {}`)
	ch, _, failed := readAgain(ix, s.cfg, path, func(string) ([]byte, bool) { return src, true })
	if failed != nil || ch[1] == nil || len(ch[1].Classes) != 1 {
		t.Fatalf("read again: %v, %+v", failed, ch[1])
	}
	name := unsafe.StringData(ch[1].Classes[0].FQN)
	start := uintptr(unsafe.Pointer(&src[0]))
	if p := uintptr(unsafe.Pointer(name)); p >= start && p < start+uintptr(len(src)) {
		t.Error("the class name read again points into its source")
	}
}

// A file changed on disk is indexed with no reference to the text read:
// the index outlives it.
func TestDiskChangeCopiesNames(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "b.php")
	if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	src := []byte(`<?php class Bee {}`)
	old := readChanged
	t.Cleanup(func() { readChanged = old })
	readChanged = func(p string) ([]byte, error) {
		if p == path {
			return src, nil
		}
		return old(p)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + path, Type: 2}})
	waitFileChanges(t, s)
	s.mu.Lock()
	fs := s.index.Symbols(path)
	s.mu.Unlock()
	if fs == nil || len(fs.Classes) != 1 {
		t.Fatalf("indexed %+v", fs)
	}
	start := uintptr(unsafe.Pointer(&src[0]))
	if p := uintptr(unsafe.Pointer(unsafe.StringData(fs.Classes[0].FQN))); p >= start && p < start+uintptr(len(src)) {
		t.Error("the class name indexed points into the text read")
	}
}
