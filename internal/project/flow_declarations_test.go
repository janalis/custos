package project

import (
	"context"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/flow"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/infer"
)

var (
	declClassOpen  = regexp.MustCompile(`(?m)^(final |abstract |readonly )*class (\w+)[^{]*\{`)
	declMethod     = regexp.MustCompile(`(?m)^(\s*)(public|protected|private)( static)? function (\w+)\(`)
	declReturnType = regexp.MustCompile(`\)\s*:\s*[\\\w?|]+(\s*\{)`)
	declExtends    = regexp.MustCompile(`(class \w+) extends [\\\w]+`)
	declImplements = regexp.MustCompile(`( implements [\\\w, ]+?)(\s*\{)`)
)

// mutateDeclarations returns src with one declaration changed by a
// mutation rng picks among those that apply, and its name; "" when none
// applies.
func mutateDeclarations(rng *rand.Rand, src string, n int) (string, string) {
	suffix := strconv.Itoa(n)
	class := declClassOpen.FindStringSubmatchIndex(src)
	type mutation struct {
		name  string
		apply func() string
	}
	var ms []mutation
	add := func(name string, apply func() string) { ms = append(ms, mutation{name, apply}) }
	add("function", func() string { return src + "\nfunction custos_oracle_" + suffix + "($a) { return $a; }\n" })
	add("global", func() string {
		return src + "\nfunction custos_oracle_global_" + suffix + "() { global $custosOracle" + suffix + "; return $custosOracle" + suffix + "; }\n"
	})
	add("constant", func() string { return src + "\nconst CUSTOS_ORACLE_" + suffix + " = 1;\n" })
	if class != nil {
		open, name := class[1], src[class[4]:class[5]]
		add("method", func() string {
			return src[:open] + "\n    public function custosOracle" + suffix + "() { return $this; }\n" + src[open:]
		})
		add("property", func() string { return src[:open] + "\n    public $custosOracle" + suffix + ";\n" + src[open:] })
		add("class-constant", func() string { return src[:open] + "\n    const CUSTOS_ORACLE_" + suffix + " = 1;\n" + src[open:] })
		add("subclass", func() string { return src + "\nclass CustosOracle" + suffix + " extends " + name + " {}\n" })
		add("alias", func() string {
			return src + "\nclass_alias(" + name + "::class, 'CustosOracleAlias" + suffix + "');\n"
		})
		rest := src[open:]
		if m := declMethod.FindAllStringSubmatchIndex(rest, -1); m != nil {
			pick := m[rng.IntN(len(m))]
			at := func(i int) int { return open + pick[i] }
			add("rename", func() string { return src[:at(9)] + "Renamed" + suffix + src[at(9):] })
			add("parameter", func() string { return src[:at(1)] + "$custosOracle = null, " + src[at(1):] })
			add("visibility", func() string { return src[:at(4)] + "private" + src[at(5):] })
			if pick[6] < 0 {
				add("static", func() string { return src[:at(5)] + " static" + src[at(5):] })
			}
			if r := declReturnType.FindStringSubmatchIndex(src[at(1):]); r != nil {
				add("return-type", func() string {
					return src[:at(1)+r[0]] + ")" + src[at(1)+r[2]:]
				})
				// Another class: calls on the result resolve elsewhere.
				add("retype", func() string {
					return src[:at(1)+r[0]] + "): \\ArrayObject" + src[at(1)+r[2]:]
				})
			}
		}
		if e := declExtends.FindStringSubmatchIndex(src); e != nil {
			add("extends", func() string { return src[:e[3]] + src[e[1]:] })
		}
		if i := declImplements.FindStringSubmatchIndex(src); i != nil {
			add("implements", func() string { return src[:i[2]] + src[i[3]:] })
		}
	}
	m := ms[rng.IntN(len(ms))]
	return m.apply(), m.name
}

// Declaration edits update a recorded build as a build of all files from
// none would make it, on the index holding the new declarations. A project
// given by CUSTOS_ORACLE_CORPUS (its src directory, with its vendor
// directory) is edited CUSTOS_ORACLE_DECLS times (default 20), files picked
// with CUSTOS_ORACLE_SEED (or those CUSTOS_ORACLE_EDITS lists, in turn); one
// edit in four leaves the declarations as they are.
func TestDeclarationUpdateOracle(t *testing.T) {
	root := os.Getenv("CUSTOS_ORACLE_CORPUS")
	if root == "" {
		t.Skip("set CUSTOS_ORACLE_CORPUS")
	}
	edits := 20
	if n, err := strconv.Atoi(os.Getenv("CUSTOS_ORACLE_DECLS")); err == nil {
		edits = n
	}
	seed, _ := strconv.ParseUint(os.Getenv("CUSTOS_ORACLE_SEED"), 10, 64)
	rng := rand.New(rand.NewPCG(seed, seed))
	opt := syntax.Options{Version: phpversion.PHP84}
	files, _ := Discover([]string{filepath.Join(root, "src")}, nil)
	ix := BuildIndex(IndexSources(root, files, nil, nil), opt, infer.Options{})
	var targets []string
	if list := os.Getenv("CUSTOS_ORACLE_EDITS"); list != "" {
		for rel := range strings.SplitSeq(list, ",") {
			targets = append(targets, filepath.Join(root, rel))
		}
	}
	at := map[string]int{}
	for i, f := range files {
		at[f] = i
	}
	build := BuildFlowRecorded(context.Background(), files, nil, opt, ix, WithVendorFlow(root, ix, opt, flow.Options{}), nil)
	sources := map[string][]byte{}
	fallbacks, reached := 0, 0
	for n := range edits {
		path := files[rng.IntN(len(files))]
		if len(targets) > 0 {
			path = targets[n%len(targets)]
		}
		src, ok := sources[path]
		if !ok {
			var err error
			if src, err = os.ReadFile(path); err != nil {
				t.Fatal(err)
			}
		}
		edited, kind := string(src)+"\n// edit "+strconv.Itoa(n)+"\n", "comment"
		if rng.IntN(4) > 0 {
			edited, kind = mutateDeclarations(rng, string(src), n)
		}
		was := ExtractSymbols(path, src, opt, infer.Options{})
		now := ExtractSymbols(path, []byte(edited), opt, infer.Options{})
		ix.DropStaleInferred(now)
		ix.Add(now)
		sources[path] = []byte(edited)
		start := time.Now()
		var next *FlowBuild
		update := "update"
		if index.SameDeclarations(was, now) {
			next, ok = build.Update(context.Background(), map[string][]byte{path: []byte(edited)}, ix)
		} else {
			change := ix.Change(was, now)
			for i, r := range build.asked {
				if i != at[path] && r.Meets(change) {
					reached++
				}
			}
			next, ok = build.UpdateDeclarations(context.Background(), map[string][]byte{path: []byte(edited)}, ix, change)
			if os.Getenv("CUSTOS_ORACLE_WHY") != "" {
				if !ok {
					t.Logf("refused: all %v, change %v", change.All(), change.Keys())
				} else {
					t.Logf("reached %d files, %d dependency answers dropped", next.reached, next.dropped)
				}
			}
		}
		srcs := make([][]byte, len(files))
		for i, f := range files {
			srcs[i] = sources[f]
		}
		if !ok {
			// As the language server does: a full build, new dependency
			// summaries included.
			fallbacks++
			update = "full build"
			next = BuildFlowRecorded(context.Background(), files, srcs, opt, ix, WithVendorFlow(root, ix, opt, flow.Options{}), nil)
		}
		took := time.Since(start)
		if ok {
			next.Published() // as the language server does
		}
		start = time.Now()
		full := BuildFlowOrdered(context.Background(), files, srcs, opt, ix, WithVendorFlow(root, ix, opt, flow.Options{}), nil)
		t.Logf("edit %d %s %s: %s %v, full %v", n, rel(root, path), kind, update, took.Round(time.Millisecond), time.Since(start).Round(time.Millisecond))
		if diff := firstDifference(next, full); diff != "" {
			t.Fatalf("edit %d (%s of %s): %s", n, kind, rel(root, path), diff)
		}
		build = next
	}
	t.Logf("%d edits: %d full builds, %d files reached by declaration changes", edits, fallbacks, reached)
}

func rel(root, path string) string { return strings.TrimPrefix(path, root+string(filepath.Separator)) }

// firstDifference describes the first difference between the summaries of
// two builds of the same files, "" for none.
func firstDifference(a, b *FlowBuild) string {
	for i, r := range a.results {
		if (r == nil) != (b.results[i] == nil) || r != nil && !reflect.DeepEqual(r.Summaries, b.results[i].Summaries) {
			return fmt.Sprintf("summaries of %s differ from a full build", a.files[i])
		}
	}
	// The snapshots are made of these summaries; their dependency
	// providers differ.
	return ""
}

// declare replaces the declarations of path in ix with those of src and
// returns the change.
func declare(t *testing.T, ix *index.Index, path, src string, opt syntax.Options) *index.Change {
	t.Helper()
	was := ix.Symbols(path)
	now := ExtractSymbols(path, []byte(src), opt, infer.Options{})
	ix.DropStaleInferred(now)
	ix.Add(now)
	return ix.Change(was, now)
}

// fullBuild is the build of all files from none with the sources given.
func fullBuild(build *FlowBuild, sources map[string]string, ix *index.Index) *FlowBuild {
	srcs := make([][]byte, len(build.files))
	for i, path := range build.files {
		if src, ok := sources[path]; ok {
			srcs[i] = []byte(src)
		}
	}
	return BuildFlowOrdered(context.Background(), build.files, srcs, build.opt, ix, build.options, nil)
}

// A declaration edit summarizes again the files whose summaries asked the
// index about what changed, and no other.
func TestUpdateDeclarationsReachesAskers(t *testing.T) {
	root := t.TempDir()
	paths := map[string]string{}
	for name, src := range map[string]string{
		"helper.php": "<?php class Helper { function go($c) { return 'safe'; } }",
		"caller.php": "<?php function run() { $h = new Helper; system($h->go($_GET['x'])); }",
		"other.php":  "<?php function other($c) { return $c; }",
	} {
		paths[name] = filepath.Join(root, name)
		writeFile(t, paths[name], src)
	}
	files := slices.Sorted(maps.Values(paths))
	opt := syntax.Options{Version: phpversion.Default}
	ix := BuildIndex(files, opt, infer.Options{})
	build := BuildFlowRecorded(context.Background(), files, nil, opt, ix, flow.Options{}, nil)
	counts := countSummaries(t)
	src := "<?php class Helper { function go($c) { return $c; } function more() {} }"
	change := declare(t, ix, paths["helper.php"], src, opt)
	next, ok := build.UpdateDeclarations(context.Background(), map[string][]byte{paths["helper.php"]: []byte(src)}, ix, change)
	if !ok {
		t.Fatal("update refused")
	}
	if counts[paths["caller.php"]] == 0 || counts[paths["other.php"]] != 0 {
		t.Fatalf("summaries made: %v", counts)
	}
	if diff := firstDifference(next, fullBuild(build, map[string]string{paths["helper.php"]: src}, ix)); diff != "" {
		t.Fatal(diff)
	}
	// What the update summarized again is recorded for the next one, its
	// steps included.
	if !next.asked[next.at[paths["caller.php"]]].Meets(change) {
		t.Fatal("the caller's reads were not recorded again")
	}
	for _, name := range []string{"caller.php", "helper.php", "other.php"} {
		if len(next.steps[next.at[paths[name]]]) == 0 {
			t.Fatalf("%s keeps no step", name)
		}
	}
	// Without a change, it is Update.
	body := src + " // edited"
	if _, ok := next.UpdateDeclarations(context.Background(), map[string][]byte{paths["helper.php"]: []byte(body)}, ix, nil); !ok {
		t.Fatal("an update without a change refused")
	}
}

// Within a recursion the files are summarized from none again, but for the
// summaries the change does not reach.
func TestUpdateDeclarationsInRecursion(t *testing.T) {
	paths, files, ix := rescopeProject(t)
	opt := syntax.Options{Version: phpversion.Default}
	build := BuildFlowRecorded(context.Background(), files, nil, opt, ix, flow.Options{}, nil)
	// A file outside the recursion holding an earlier summary that asked
	// anything loses it.
	loop := build.at[paths["loop.php"]]
	kept := build.steps[loop][len(build.steps[loop])-1]
	build.steps[loop] = []flowStep{{kept.result, kept.against, index.UnknownReads()}, kept}
	sources := map[string]string{}
	for _, edit := range []struct{ file, src string }{
		{"ping.php", "<?php function ping($n, $m = 0) { if ($n) { pong(helper($n)); } exec($n); }"},
		{"helper.php", "<?php function helper($x, $y = 1) { return $x; }"},
	} {
		path := paths[edit.file]
		sources[path] = edit.src
		change := declare(t, ix, path, edit.src, opt)
		next, ok := build.UpdateDeclarations(context.Background(), map[string][]byte{path: []byte(edit.src)}, ix, change)
		if !ok {
			t.Fatalf("%s: update refused", edit.file)
		}
		if diff := firstDifference(next, fullBuild(build, sources, ix)); diff != "" {
			t.Fatalf("%s: %s", edit.file, diff)
		}
		if slices.ContainsFunc(next.steps[loop], func(step flowStep) bool { return step.reads == index.UnknownReads() }) {
			t.Fatalf("%s: loop.php keeps a summary the change reaches", edit.file)
		}
		next.Published()
		build = next
	}
}

// An update cannot tell what a build that did not record its summaries'
// questions reaches: it refuses. A change of every question, or a provider
// that does not record what the dependency summaries asked, builds every
// file from none, as a full build, from a new provider and chain.
func TestUpdateDeclarationsRefuses(t *testing.T) {
	paths, files, ix := rescopeProject(t)
	opt := syntax.Options{Version: phpversion.Default}
	path, src := paths["shell.php"], "<?php function shell($c, $d = 0) { system($c); }"
	change := declare(t, ix, path, src, opt)
	edit := map[string][]byte{path: []byte(src)}
	if _, ok := BuildFlowOrdered(context.Background(), files, nil, opt, ix, flow.Options{}, nil).UpdateDeclarations(context.Background(), edit, ix, change); ok {
		t.Fatal("a build without records updated")
	}
	options := flow.Options{Vendor: flow.NewVendor(ix, opt, false, func(string) bool { return false }, nil)}
	build := BuildFlowRecorded(context.Background(), files, nil, opt, ix, options, nil)
	fromNone := func(next *FlowBuild, ok bool) {
		t.Helper()
		if !ok || next.owed == build.owed || next.options.Vendor == build.options.Vendor {
			t.Fatalf("update ok=%v: not built from none on a chain and provider of its own", ok)
		}
		if diff := firstDifference(next, fullBuild(build, map[string]string{path: src}, ix)); diff != "" {
			t.Fatal(diff)
		}
	}
	fromNone(build.UpdateDeclarations(context.Background(), edit, ix, index.New(nil).Change(nil, nil)))
	if options.Vendor.Records() || !build.options.Vendor.Records() {
		t.Fatal("the recorded build's dependency summaries do not record, or the command line's do")
	}
	build = BuildFlowRecorded(context.Background(), files, nil, opt, ix, options, nil)
	build.options.Vendor = options.Vendor
	fromNone(build.UpdateDeclarations(context.Background(), edit, ix, change))
	if _, ok := build.Update(context.Background(), map[string][]byte{"unknown.php": nil}, ix); ok {
		t.Fatal("a body edit of an unknown file updated")
	}
}

// A declaration edit that changes only what the index answers (the type a
// function returns, so the method a call resolves to), not a contract any
// file declares, still reaches the files whose summaries asked.
func TestUpdateDeclarationsFollowsIndexAnswers(t *testing.T) {
	root := t.TempDir()
	paths := map[string]string{}
	for name, src := range map[string]string{
		"a.php":      "<?php class A { function go($c) { return $c; } }",
		"b.php":      "<?php class B { function go($c) { return 'safe'; } }",
		"helper.php": "<?php function make(): A { return factory(); }",
		"caller.php": "<?php function run($x) { $h = make(); return $h->go($x); } function sink() { system(run($_GET['x'])); }",
	} {
		paths[name] = filepath.Join(root, name)
		writeFile(t, paths[name], src)
	}
	files := slices.Sorted(maps.Values(paths))
	opt := syntax.Options{Version: phpversion.Default}
	ix := BuildIndex(files, opt, infer.Options{})
	build := BuildFlowRecorded(context.Background(), files, nil, opt, ix, flow.Options{}, nil)
	src := "<?php function make(): B { return factory(); }"
	change := declare(t, ix, paths["helper.php"], src, opt)
	next, ok := build.UpdateDeclarations(context.Background(), map[string][]byte{paths["helper.php"]: []byte(src)}, ix, change)
	if !ok {
		t.Fatal("update refused")
	}
	caller := build.at[paths["caller.php"]]
	if reflect.DeepEqual(build.results[caller].Summaries, next.results[caller].Summaries) {
		t.Fatal("the edit changed nothing the caller summarizes: the test proves nothing")
	}
	if diff := firstDifference(next, fullBuild(build, map[string]string{paths["helper.php"]: src}, ix)); diff != "" {
		t.Fatal(diff)
	}
}

// A build recording only its steps records only those again when an update
// within a recursion builds from none: it records no reads.
func TestUpdateKeepsWhatTheBuildRecords(t *testing.T) {
	paths, files, ix := rescopeProject(t)
	opt := syntax.Options{Version: phpversion.Default}
	build := buildFlow(context.Background(), files, nil, opt, ix, flow.Options{}, nil, nil, nil, recordSteps, nil)
	next, ok := build.Update(context.Background(), map[string][]byte{paths["ping.php"]: []byte("<?php function ping($n) { if ($n) { pong(helper($n)); } passthru($n); }")}, ix)
	if !ok || next.recording() != recordSteps {
		t.Fatalf("update ok=%v, records %v", ok, next.recording())
	}
	// Outside the recursion, the update keeps the steps without reads.
	next, ok = next.Update(context.Background(), map[string][]byte{paths["shell.php"]: []byte("<?php function shell($c) { passthru($c); }")}, ix)
	if !ok || next.recording() != recordSteps {
		t.Fatalf("update ok=%v, records %v", ok, next.recording())
	}
	if BuildFlowOrdered(context.Background(), files, nil, opt, ix, flow.Options{}, nil).recording() != recordNothing {
		t.Fatal("a build records")
	}
}

// The summaries a file holds from earlier builds that asked what a
// declaration change reaches are dropped, though its last one did not ask.
func TestUpdateDeclarationsDropsReachedSteps(t *testing.T) {
	paths, files, ix := rescopeProject(t)
	opt := syntax.Options{Version: phpversion.Default}
	build := BuildFlowRecorded(context.Background(), files, nil, opt, ix, flow.Options{}, nil)
	loop := build.at[paths["loop.php"]]
	kept := build.steps[loop][len(build.steps[loop])-1]
	stale := flowStep{kept.result, kept.against, index.UnknownReads()}
	build.steps[loop] = []flowStep{stale, kept}
	path, src := paths["shell.php"], "<?php function shell($c, $d = 0) { system($c); }"
	change := declare(t, ix, path, src, opt)
	next, ok := build.UpdateDeclarations(context.Background(), map[string][]byte{path: []byte(src)}, ix, change)
	if !ok {
		t.Fatal("update refused")
	}
	if len(next.steps[loop]) != 1 || next.steps[loop][0].reads == stale.reads {
		t.Fatalf("steps of loop.php: %d", len(next.steps[loop]))
	}
}

// A dependency answer resting on a project declaration is forgotten when
// the declaration changes, and the files that read it summarized again.
func TestUpdateDeclarationsDropsDependencyAnswers(t *testing.T) {
	root := t.TempDir()
	paths := map[string]string{}
	for name, src := range map[string]string{
		"vendor/lib/f.php": "<?php namespace Lib; class A { function go($c) { return $c; } } class B { function go($c) { return 'safe'; } } function pass($x) { $h = \\App\\make(); return $h->go($x); }",
		"src/make.php":     "<?php namespace App; function make(): \\Lib\\A { return factory(); }",
		"src/caller.php":   "<?php function run() { system(\\Lib\\pass($_GET['x'])); }",
	} {
		paths[name] = filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(paths[name]), 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, paths[name], src)
	}
	files := []string{paths["src/caller.php"], paths["src/make.php"]}
	opt := syntax.Options{Version: phpversion.Default}
	ix := BuildIndex(append(slices.Clone(files), paths["vendor/lib/f.php"]), opt, infer.Options{})
	build := BuildFlowRecorded(context.Background(), files, nil, opt, ix, WithVendorFlow(root, ix, opt, flow.Options{}), nil)
	src := "<?php namespace App; function make(): \\Lib\\B { return factory(); }"
	change := declare(t, ix, paths["src/make.php"], src, opt)
	next, ok := build.UpdateDeclarations(context.Background(), map[string][]byte{paths["src/make.php"]: []byte(src)}, ix, change)
	if !ok || next.dropped == 0 || next.reached == 0 {
		t.Fatalf("update ok=%v, dropped %d, reached %d", ok, next.dropped, next.reached)
	}
	caller := build.at[paths["src/caller.php"]]
	if reflect.DeepEqual(build.results[caller].Summaries, next.results[caller].Summaries) {
		t.Fatal("the edit changed nothing the caller summarizes: the test proves nothing")
	}
	full := BuildFlowOrdered(context.Background(), files, [][]byte{nil, []byte(src)}, opt, ix, WithVendorFlow(root, ix, opt, flow.Options{}), nil)
	if diff := firstDifference(next, full); diff != "" {
		t.Fatal(diff)
	}
	// Without a record of what each file consulted, the readers of the
	// answers forgotten are unknown: the update builds from none.
	next.traced = false
	back := "<?php namespace App; function make(): \\Lib\\A { return factory(); }"
	change = declare(t, ix, paths["src/make.php"], back, opt)
	again, ok := next.UpdateDeclarations(context.Background(), map[string][]byte{paths["src/make.php"]: []byte(back)}, ix, change)
	if !ok || again.owed == next.owed {
		t.Fatal("an update without records of the files' reads did not build from none")
	}
	full = BuildFlowOrdered(context.Background(), files, [][]byte{nil, []byte(back)}, opt, ix, WithVendorFlow(root, ix, opt, flow.Options{}), nil)
	if diff := firstDifference(again, full); diff != "" {
		t.Fatal(diff)
	}
}

// A change reaching more than a third of the files summarizes every file
// from none, taking the others' earlier summaries, as a full build would.
func TestUpdateDeclarationsReachingManyFiles(t *testing.T) {
	root := t.TempDir()
	paths := map[string]string{}
	for name, src := range map[string]string{
		"helper.php": "<?php class Helper { function go($c) { return $c; } }",
		"a.php":      "<?php function a() { $h = new Helper; system($h->go($_GET['x'])); }",
		"b.php":      "<?php function b() { $h = new Helper; echo $h->go($_GET['y']); }",
	} {
		paths[name] = filepath.Join(root, name)
		writeFile(t, paths[name], src)
	}
	files := slices.Sorted(maps.Values(paths))
	opt := syntax.Options{Version: phpversion.Default}
	ix := BuildIndex(files, opt, infer.Options{})
	build := BuildFlowRecorded(context.Background(), files, nil, opt, ix, flow.Options{}, nil)
	src := "<?php class Helper { function go($c): int { return (int) $c; } }"
	change := declare(t, ix, paths["helper.php"], src, opt)
	next, ok := build.UpdateDeclarations(context.Background(), map[string][]byte{paths["helper.php"]: []byte(src)}, ix, change)
	if !ok || next.reached*reachedShare <= len(files) {
		t.Fatalf("update ok=%v, reached %d of %d", ok, next.reached, len(files))
	}
	if diff := firstDifference(next, fullBuild(build, map[string]string{paths["helper.php"]: src}, ix)); diff != "" {
		t.Fatal(diff)
	}
}

// What a failed declaration update owed (the files its change reaches,
// the dependency answers it forgot) stays owed: the next update, of a body
// alone, does it, and publishing that update settles it.
func TestOwedByFailedUpdates(t *testing.T) {
	root := t.TempDir()
	paths := map[string]string{}
	for name, src := range map[string]string{
		"vendor/lib/f.php": "<?php namespace Lib; class A { function go($c) { return $c; } } class B { function go($c) { return 'safe'; } } function pass($x) { $h = \\App\\make(); return $h->go($x); }",
		"src/make.php":     "<?php namespace App; function make(): \\Lib\\A { return factory(); }",
		"src/caller.php":   "<?php function run() { system(\\Lib\\pass($_GET['x'])); }",
		"src/other.php":    "<?php function other($x) { return $x; }",
	} {
		paths[name] = filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(paths[name]), 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, paths[name], src)
	}
	files := []string{paths["src/caller.php"], paths["src/make.php"], paths["src/other.php"]}
	opt := syntax.Options{Version: phpversion.Default}
	ix := BuildIndex(append(slices.Clone(files), paths["vendor/lib/f.php"]), opt, infer.Options{})
	build := BuildFlowRecorded(context.Background(), files, nil, opt, ix, WithVendorFlow(root, ix, opt, flow.Options{}), nil)
	src := "<?php namespace App; function make(): \\Lib\\B { return factory(); }"
	change := declare(t, ix, paths["src/make.php"], src, opt)
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, ok := build.UpdateDeclarations(canceled, map[string][]byte{paths["src/make.php"]: []byte(src)}, ix, change); ok {
		t.Fatal("a canceled update completed")
	}
	if len(build.options.Vendor.Pending()) == 0 {
		t.Fatal("the answers a failed update forgot are not pending")
	}
	if !build.Owes(paths["src/make.php"]) || build.Owes(paths["src/other.php"]) || (&FlowBuild{}).Owes(paths["src/make.php"]) {
		t.Fatal("Owes does not tell the file a failed update left owed")
	}
	if owedChanges(build) != 1 {
		t.Fatal("the change a failed update made is not owed")
	}
	if _, ok := build.Update(context.Background(), map[string][]byte{"unknown.php": nil}, ix); ok {
		t.Fatal("an unknown file updated")
	}
	// An update of another file does it too, with the source the change
	// was made with.
	elsewhere, ok := build.Update(context.Background(), map[string][]byte{paths["src/other.php"]: []byte("<?php function other($x) { return $x; } // edited")}, ix)
	if !ok || string(elsewhere.sources[paths["src/make.php"]]) != src {
		t.Fatalf("update ok=%v lost the source of the change owed", ok)
	}
	full := BuildFlowOrdered(context.Background(), files, [][]byte{nil, []byte(src), []byte("<?php function other($x) { return $x; } // edited")}, opt, ix, WithVendorFlow(root, ix, opt, flow.Options{}), nil)
	if diff := firstDifference(elsewhere, full); diff != "" {
		t.Fatal(diff)
	}
	body := src + " // edited"
	var last *FlowBuild
	for range 2 {
		// An update not published leaves it owed: the next does it again.
		next, ok := build.Update(context.Background(), map[string][]byte{paths["src/make.php"]: []byte(body)}, ix)
		if !ok || next.reached == 0 || len(build.options.Vendor.Pending()) == 0 {
			t.Fatalf("update ok=%v, reached %d, pending %v", ok, next.reached, build.options.Vendor.Pending())
		}
		full := BuildFlowOrdered(context.Background(), files, [][]byte{nil, []byte(body), nil}, opt, ix, WithVendorFlow(root, ix, opt, flow.Options{}), nil)
		if diff := firstDifference(next, full); diff != "" {
			t.Fatal(diff)
		}
		if next.owed != build.owed {
			t.Fatal("an update does not continue the chain")
		}
		build.Published() // nothing settled: build did none of it
		if owedChanges(build) != 1 {
			t.Fatal("publishing a build that did nothing settled what is owed")
		}
		if next.settles == nil {
			t.Fatal("the update records nothing it did")
		}
		last = next
	}
	if settled, declarations := last.Settles(); !declarations || !slices.Contains(settled, paths["src/make.php"]) || !slices.Contains(settled, paths["src/other.php"]) {
		t.Fatalf("settles %v, declarations %v", settled, declarations)
	}
	last.Published()
	if settled, _ := last.Settles(); settled != nil {
		t.Fatal("a published update still settles")
	}
	if owedChanges(build) != 0 || len(build.options.Vendor.Pending()) != 0 {
		t.Fatal("publishing the update did not settle what it did")
	}
}

// Once published, what an update did is no longer owed.
func TestPublishedSettles(t *testing.T) {
	paths, files, ix := rescopeProject(t)
	opt := syntax.Options{Version: phpversion.Default}
	build := BuildFlowRecorded(context.Background(), files, nil, opt, ix, flow.Options{}, nil)
	path, src := paths["shell.php"], "<?php function shell($c, $d = 0) { system($c); }"
	change := declare(t, ix, path, src, opt)
	next, ok := build.UpdateDeclarations(context.Background(), map[string][]byte{path: []byte(src)}, ix, change)
	if !ok || owedChanges(build) != 1 {
		t.Fatalf("update ok=%v, owed %d", ok, owedChanges(build))
	}
	next.Published()
	if owedChanges(build) != 0 || next.settles != nil {
		t.Fatal("publishing did not settle what the update did")
	}
	next.Published()
	// A change no update can do is owed until a build from none: every
	// update of the chain builds from none, with the sources edited.
	for _, update := range []func() (*FlowBuild, bool){
		func() (*FlowBuild, bool) {
			return next.UpdateDeclarations(context.Background(), map[string][]byte{path: []byte(src)}, ix, index.New(nil).Change(nil, nil))
		},
		func() (*FlowBuild, bool) {
			return next.Update(context.Background(), map[string][]byte{paths["loop.php"]: []byte("<?php function loop($n) { if ($n) { loop($n - 1); } } // edited")}, ix)
		},
	} {
		built, ok := update()
		if !ok || built.owed == next.owed || !next.owed.refused {
			t.Fatal("an update of a refused chain did not build from none")
		}
		if got := string(built.sources[path]); got != src {
			t.Fatalf("the source edited with the change refused is lost: %q", got)
		}
		if settled, declarations := built.Settles(); !slices.Contains(settled, path) || !declarations {
			t.Fatalf("a build from none settles %v, declarations %v", settled, declarations)
		}
	}
	// A file the build lacks is summarized by a build of all files: the
	// update refuses, but the change is owed, not the chain refused.
	other := BuildFlowRecorded(context.Background(), files, nil, opt, ix, flow.Options{}, nil)
	if _, ok := other.UpdateDeclarations(context.Background(), map[string][]byte{"unknown.php": []byte(src)}, ix, change); ok || other.owed.refused || owedChanges(other) != 1 {
		t.Fatal("a change of a file the build lacks updated, or is not owed")
	}
	if _, ok := other.UpdateDeclarations(context.Background(), map[string][]byte{"unknown.php": []byte(src)}, ix, index.New(nil).Change(nil, nil)); ok || !other.owed.refused {
		t.Fatal("a change of every question of a file the build lacks did not refuse the chain")
	}
	// A build that does not record knows nothing owed.
	plain := BuildFlowOrdered(context.Background(), files, nil, opt, ix, flow.Options{}, nil)
	if _, ok := plain.Update(context.Background(), map[string][]byte{path: []byte(src)}, ix); !ok {
		t.Fatal("a body update of a build that does not record refused")
	}
	plain.Published()
}

// owedChanges counts the declaration changes b's chain owes.
func owedChanges(b *FlowBuild) int {
	b.owed.mu.Lock()
	defer b.owed.mu.Unlock()
	n := 0
	for _, e := range b.owed.edits {
		if e.change != nil {
			n++
		}
	}
	return n
}

// Every update owes its edits until a build doing them is published: a
// body edit whose update failed is done by the next, and of the sources
// edited, the newest wins, the chain refused or not.
func TestOwedEditsInOrder(t *testing.T) {
	paths, files, ix := rescopeProject(t)
	opt := syntax.Options{Version: phpversion.Default}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	shell, loop := paths["shell.php"], paths["loop.php"]
	// A body edit whose update failed.
	build := BuildFlowRecorded(context.Background(), files, nil, opt, ix, flow.Options{}, nil)
	body := "<?php function shell($c) { passthru($c); }"
	if _, ok := build.Update(canceled, map[string][]byte{shell: []byte(body)}, ix); ok {
		t.Fatal("a canceled update completed")
	}
	next, ok := build.Update(context.Background(), map[string][]byte{loop: []byte("<?php function loop($n) { if ($n) { loop($n - 1); } } // edited")}, ix)
	if !ok || string(next.sources[shell]) != body {
		t.Fatalf("update ok=%v lost the body edit owed", ok)
	}
	// A refused edit, then a newer one of the same file.
	build = BuildFlowRecorded(context.Background(), files, nil, opt, ix, flow.Options{}, nil)
	older := "<?php function shell($c, $d = 0) { system($c); }"
	if _, ok := build.UpdateDeclarations(canceled, map[string][]byte{shell: []byte(older)}, ix, index.New(nil).Change(nil, nil)); ok {
		t.Fatal("a canceled update completed")
	}
	newer := "<?php function shell($c, $d = 0, $e = 1) { system($c); }"
	change := declare(t, ix, shell, newer, opt)
	if _, ok := build.UpdateDeclarations(canceled, map[string][]byte{shell: []byte(newer)}, ix, change); ok {
		t.Fatal("a canceled update completed")
	}
	next, ok = build.Update(context.Background(), map[string][]byte{loop: []byte("<?php function loop($n) { if ($n) { loop($n - 1); } } // again")}, ix)
	if !ok || string(next.sources[shell]) != newer {
		t.Fatalf("update ok=%v took %q", ok, next.sources[shell])
	}
}

// The declarations of a file the build lacks (a new, unsaved one) reach,
// should the build of all files not be published, the build's files whose
// summaries asked the index about them.
func TestUpdateDeclarationsOfAFileTheBuildLacks(t *testing.T) {
	root := t.TempDir()
	paths := map[string]string{}
	for name, src := range map[string]string{
		"a.php":      "<?php class A { function go($c) { return $c; } }",
		"b.php":      "<?php class B { function go($c) { return 'safe'; } }",
		"helper.php": "<?php function make(): A { return factory(); }",
		"caller.php": "<?php function run($x) { $h = make(); return $h->go($x); } function sink() { system(run($_GET['x'])); }",
	} {
		paths[name] = filepath.Join(root, name)
		writeFile(t, paths[name], src)
	}
	files := slices.Sorted(maps.Values(paths))
	opt := syntax.Options{Version: phpversion.Default}
	ix := BuildIndex(files, opt, infer.Options{})
	build := BuildFlowRecorded(context.Background(), files, nil, opt, ix, flow.Options{Vendor: flow.NewVendor(ix, opt, false, func(string) bool { return false }, nil)}, nil)
	fresh := filepath.Join(root, "fresh.php")
	src := "<?php function make(): B { return factory(); }"
	now := ExtractSymbols(fresh, []byte(src), opt, infer.Options{})
	ix.Add(now)
	// As the language server compares a file the index did not hold.
	change := ix.Change(&index.FileSymbols{Path: fresh}, now)
	if change.All() {
		t.Fatal("the change reaches every question")
	}
	if _, ok := build.UpdateDeclarations(context.Background(), map[string][]byte{fresh: []byte(src)}, ix, change); ok {
		t.Fatal("a change of a file the build lacks updated")
	}
	body := map[string][]byte{paths["a.php"]: []byte("<?php class A { function go($c) { return $c; } } // edited")}
	next, ok := build.Update(context.Background(), body, ix)
	if !ok || next.reached == 0 {
		t.Fatalf("update ok=%v reached %d", ok, next.reached)
	}
	if diff := firstDifference(next, fullBuild(build, map[string]string{paths["a.php"]: string(body[paths["a.php"]])}, ix)); diff != "" {
		t.Fatal(diff)
	}
}
