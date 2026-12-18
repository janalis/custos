package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func write(t *testing.T, root, path, src string) {
	t.Helper()
	path = filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

func layout(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for path, src := range map[string]string{
		"internal/inspection/meta/rules.json":        `[{"id":"Example"}]`,
		"internal/inspection/meta/native-rules.json": `[]`,
		"internal/inspection/rules/example/rule.go": `// Package example implements the Example inspection. It says more here.
package example
import "github.com/janalis/custos/internal/inspection/analysis"
type rule struct{}
func (rule) ID() string { return "Example" }
func New() analysis.Rule { return rule{} }
`,
		"internal/inspection/catalogue/catalogue.go": `package catalogue
import inspection "github.com/janalis/custos/internal/inspection/rules/example"
func All() []any { return []any{inspection.New()} }
`,
		"cmd/custos/main.go": "package main\nimport \"github.com/janalis/custos/internal/cli\"\nfunc main(){cli.Run()}",
		"specs/Example.md":   "---\nkind: syntax\n---\n# Example\n" + specBody,
		"internal/inspection/rules/example/testdata/basic.php":                       "<?php\n",
		"internal/inspection/rules/example/testdata/old.json":                        `{"php": "7.4", "options": {"STRICT": true}}`,
		"internal/inspection/rules/example/testdata/old.php":                         "<?php\n",
		"internal/inspection/rules/example/testdata/manifest/composer.json":          "{}",
		"internal/inspection/rules/example/testdata/configured/composer.json":        "{}",
		"internal/inspection/rules/example/testdata/configured/composer.config.json": `{"php": "8.1"}`,
		"internal/ignored_test.go":                                                   "not Go; test files are excluded",
		"internal/asset.txt":                                                         "asset",
	} {
		write(t, root, path, src)
	}
	return root
}

func TestCheck(t *testing.T) {
	root := layout(t)
	problems, err := check(root)
	if err != nil || len(problems) != 0 {
		t.Fatalf("%v: %v", problems, err)
	}
}

func TestViolations(t *testing.T) {
	cases := []struct{ name, path, src, want string }{
		{"dependency", "internal/semantic/types/bad.go", "package types\nimport \"github.com/janalis/custos/internal/output/report\"", "forbidden dependency"},
		{"cross rule", "internal/inspection/rules/example/bad.go", "package example\nimport \"github.com/janalis/custos/internal/inspection/rules/other\"", "forbidden dependency"},
		{"init", "internal/inspection/rules/example/init.go", "package example\nfunc init(){}", "cannot register"},
		{"duplicate ID", "internal/inspection/rules/other/rule.go", "package other\ntype rule struct{}\nfunc (rule) ID()string{return \"Example\"}", "duplicate inspection ID"},
		{"unknown ID", "internal/inspection/rules/other/rule.go", "package other\ntype rule struct{}\nfunc (rule) ID()string{return \"Other\"}", "unknown inspection ID"},
		{"wrong directory", "internal/inspection/rules/wrong/rule.go", "package wrong\ntype rule struct{}\nfunc (rule) ID()string{return \"Odd\"}", "directory must be lowercase"},
		{"missing constructor", "internal/inspection/rules/example/rule.go", "package example\ntype rule struct{}\nfunc (rule) ID()string{return \"Example\"}", "New constructor missing"},
		{"missing registration", "internal/inspection/catalogue/catalogue.go", "package catalogue\nfunc All() []any{return nil}", "exactly once (got 0)"},
		{"duplicate registration", "internal/inspection/catalogue/catalogue.go", "package catalogue\nimport \"github.com/janalis/custos/internal/inspection/rules/example\"\nfunc All() []any{return []any{example.New(),example.New()}}", "exactly once (got 2)"},
		{"missing implementation", "internal/inspection/meta/rules.json", `[{"id":"Missing"}]`, "implementation missing"},
		{"empty ID", "internal/inspection/rules/example/rule.go", "package example\ntype rule struct{}\nfunc (rule) ID()string{ return \"\" }\nfunc New()any{return rule{}}", "unknown inspection ID"},
		{"spec budget", "specs/Example.md", "# Example\nStops at the analysis budget.\n", "move \"analysis budget\""},
		{"spec path", "specs/Example.md", "# Example\nListed in `testdata/ea-divergences.json`.\n", "move \"`testdata/\""},
		{"spec Go file", "specs/Example.md", "# Example\nSee rule.go.\n", "move \"rule.go\""},
		{"missing fixture", "internal/inspection/rules/example/testdata/basic.php", "fixture", ""},
		{"opaque ID", "internal/inspection/rules/example/rule.go", "package example\ntype rule struct{}\nfunc (rule) ID()string{ if true {return}; return name }\nfunc (rule) OtherID()int{return 1}", "implementation missing"},
		{"numeric ID", "internal/inspection/rules/example/rule.go", "package example\ntype rule struct{}\nfunc (rule) ID()int{return 123}", "implementation missing"},
		{"missing package comment", "internal/inspection/rules/example/rule.go", "package example\nimport \"github.com/janalis/custos/internal/inspection/analysis\"\ntype rule struct{}\nfunc (rule) ID() string { return \"Example\" }\nfunc New() analysis.Rule { return rule{} }", "package comment missing"},
		{"free package comment", "internal/inspection/rules/example/doc.go", "// Package example checks things.\npackage example", "package comment must start with \"Package example implements the Example inspection.\""},
		{"native package comment on EA rule", "internal/inspection/rules/example/doc.go", "// Package example implements the native Example inspection.\npackage example", "package comment must start with"},
		{"run-on package comment", "internal/inspection/rules/example/doc.go", "// Package example implements the Example inspection.More.\npackage example", "package comment must start with"},
		{"positive fixture", "internal/inspection/rules/example/testdata/positive.php", "<?php\n", "testdata/positive.php: rename the fixture to basic"},
		{"negative fixture", "internal/inspection/rules/example/testdata/negative.php", "<?php\n", "testdata/negative.php: rename the fixture to false-positives"},
		{"valid fixture fix", "internal/inspection/rules/example/testdata/valid.fixed.php", "<?php\n", "testdata/valid.fixed.php: rename the fixture to false-positives"},
		{"negative sidecar", "internal/inspection/rules/example/testdata/negative.json", `{"php": "8.1"}`, "testdata/negative.json: rename the fixture to false-positives"},
		{"empty sidecar", "internal/inspection/rules/example/testdata/old.json", "{ }", "testdata/old.json: empty sidecar; delete it"},
		{"empty options", "internal/inspection/rules/example/testdata/old.json", `{"php": "7.4", "options": {}}`, "testdata/old.json: empty options; remove the key"},
		{"default PHP", "internal/inspection/rules/example/testdata/old.json", `{"php": "8.4", "options": {"STRICT": true}}`, `testdata/old.json: php "8.4" is the default; remove the key`},
		{"invalid sidecar", "internal/inspection/rules/example/testdata/old.json", `{"php":`, "testdata/old.json: invalid sidecar"},
		{"empty manifest settings", "internal/inspection/rules/example/testdata/configured/composer.config.json", "{}", "testdata/configured/composer.config.json: empty sidecar"},
		{"copied helper", "internal/inspection/rules/example/sole.go", "package example\nfunc only(body syntax.Stmt) syntax.Stmt {\n\tif block, ok := body.(*syntax.Block); ok {\n\t\tif len(block.Stmts) != 1 {\n\t\t\treturn nil\n\t\t}\n\t\treturn block.Stmts[0]\n\t}\n\treturn body\n}\n", "sole.go:2: only copies astquery.SoleStatement; call it instead"},
		{"copied memoized helper", "internal/inspection/rules/example/ticks.go", "package example\nfunc ticks(f *syntax.File) bool {\n\treturn f.Memo(tickMemo{}, func() any {\n\t\tfound := false\n\t\tsyntax.Inspect(f, func(n syntax.Node) bool {\n\t\t\tif d, ok := n.(*syntax.Declare); ok {\n\t\t\t\tfor _, item := range d.Items {\n\t\t\t\t\tif item.Key != nil && strings.EqualFold(item.Key.Value, \"ticks\") {\n\t\t\t\t\t\tfound = true\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t}\n\t\t\treturn !found\n\t\t})\n\t\treturn found\n\t}).(bool)\n}\n", "ticks.go:2: ticks copies astquery.DeclaresTicks; call it instead"},
		{"span source slice", "internal/inspection/rules/example/text.go", "package example\nfunc f(ctx *analysis.Context, n syntax.Node) string {\n\treturn string(ctx.File.Src[n.Span().Start:n.Span().End])\n}\n", "text.go:3: take a node's source with ctx.Text"},
		{"one-edit fix literal", "internal/inspection/rules/example/fix.go", "package example\nfunc f(s syntax.Span) diagnostic.Fix {\n\treturn diagnostic.Fix{Title: \"t\", Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: s}} }}\n}\n", "fix.go:3: build a one-edit fix with astquery.EditFix"},
		{"copied literal check", "internal/inspection/rules/example/zero.go", "package example\nfunc zero(e syntax.Expr, raw string) bool {\n\tlit, ok := e.(*syntax.Literal)\n\treturn ok && lit.LitKind == syntax.LitInt && lit.Raw == raw\n}\n", "zero.go:2: zero copies astquery.IntLiteral; call it instead"},
		{"direct read", "internal/project/read.go", "package project\nimport \"os\"\nfunc f() { os.ReadFile(\"x\"); os.Stat(\"x\") }", "read.go:3: read files through internal/platform/safeio, not os.ReadFile"},
		{"catalogue expression", "internal/inspection/catalogue/catalogue.go", "package catalogue\nimport \"github.com/janalis/custos/internal/inspection/rules/example\"\nfunc All() []any { f(); example.Other(); factory.New().New(); return nil }", "exactly once"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := layout(t)
			write(t, root, tc.path, tc.src)
			problems, err := check(root)
			if err != nil {
				t.Fatal(err)
			}
			if tc.want != "" && !strings.Contains(strings.Join(problems, "\n"), tc.want) {
				t.Fatalf("%v", problems)
			}
		})
	}
}

func TestMissingArtifacts(t *testing.T) {
	for _, path := range []string{"specs/Example.md", "internal/inspection/rules/example/testdata"} {
		t.Run(path, func(t *testing.T) {
			root := layout(t)
			if err := os.RemoveAll(filepath.Join(root, path)); err != nil {
				t.Fatal(err)
			}
			problems, err := check(root)
			if err != nil || len(problems) == 0 {
				t.Fatalf("%v: %v", problems, err)
			}
		})
	}
	root := layout(t)
	if err := os.Remove(filepath.Join(root, "specs/Example.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "specs/Example.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"basic.php", "old.php"} {
		if err := os.Remove(filepath.Join(root, "internal/inspection/rules/example/testdata", name)); err != nil {
			t.Fatal(err)
		}
	}
	write(t, root, "internal/inspection/rules/example/testdata/readme.txt", "empty")
	if err := os.Mkdir(filepath.Join(root, "internal/inspection/rules/example/testdata/subdir.php"), 0o755); err != nil {
		t.Fatal(err)
	}
	problems, err := check(root)
	if err != nil || len(problems) != 2 {
		t.Fatalf("%v: %v", problems, err)
	}
}

func TestRun(t *testing.T) {
	var out, stderr bytes.Buffer
	if got := run([]string{"-bad"}, &out, &stderr); got != 2 {
		t.Fatal(got)
	}
	if got := run([]string{"-root", t.TempDir()}, &out, &stderr); got != 2 {
		t.Fatal(got)
	}
	root := layout(t)
	if got := run([]string{"-root", root}, &out, &stderr); got != 0 {
		t.Fatalf("%d: %s", got, stderr.String())
	}
	write(t, root, "internal/php/syntax/bad.go", "package syntax\nimport \"github.com/janalis/custos/internal/cli\"")
	if got := run([]string{"-root", root}, &out, &stderr); got != 1 {
		t.Fatal(got)
	}
}

func TestErrors(t *testing.T) {
	for _, path := range []string{"internal/inspection/meta/rules.json", "internal/bad.go"} {
		root := layout(t)
		write(t, root, path, "invalid")
		if _, err := check(root); err == nil {
			t.Fatal("expected error")
		}
	}
	root := layout(t)
	if err := os.RemoveAll(filepath.Join(root, "cmd")); err != nil {
		t.Fatal(err)
	}
	if _, err := check(root); err == nil {
		t.Fatal("expected walk error")
	}
}

func TestBoundaries(t *testing.T) {
	for _, from := range []string{"internal/php/syntax", "internal/semantic/infer", "internal/diagnostic", "internal/fixing", "internal/inspection/meta", "internal/inspection/analysis", "internal/inspection/astquery", "internal/inspection/flowquery", "internal/inspection/rules/example", "internal/inspection/catalogue", "internal/inspection/semanticquery", "internal/inspection/phpunit", "internal/project", "internal/project/baseline", "internal/output/report", "internal/platform/safeio"} {
		if allowed(from, "internal/cli") {
			t.Fatalf("%s permits CLI", from)
		}
	}
	for _, pair := range [][2]string{{"internal/php/syntax", "internal/php/version"}, {"internal/semantic/infer", "internal/semantic/types"}, {"internal/diagnostic", "internal/php/syntax"}, {"internal/fixing", "internal/diagnostic"}, {"internal/inspection/meta", "internal/diagnostic"}, {"internal/inspection/analysis", "internal/semantic/infer"}, {"internal/inspection/astquery", "internal/php/syntax"}, {"internal/inspection/astquery", "internal/diagnostic"}, {"internal/inspection/flowquery", "internal/inspection/astquery"}, {"internal/inspection/rules/example", "internal/inspection/phpunit"}, {"internal/inspection/catalogue", "internal/inspection/rules/example"}, {"internal/inspection/semanticquery", "internal/inspection/flowquery"}, {"internal/project", "internal/fixing"}, {"internal/output/report", "internal/diagnostic"}, {"internal/platform/safeio", "internal/platform/safeio"}, {"cmd/custos", "internal/cli"}, {"internal/editor/lsp", "internal/project"}} {
		if !allowed(pair[0], pair[1]) {
			t.Fatal(pair)
		}
	}
}

func TestConstructor(t *testing.T) {
	for _, src := range []string{"func New() analysis.Rule{return nil}", "func Other() analysis.Rule{return nil}", "func (r rule) New() analysis.Rule{return nil}", "func New(arg int) analysis.Rule{return nil}", "func New(){}", "func New()(analysis.Rule,error){return nil,nil}", "func New() int{return 0}", "func New() analysis.Other{return nil}", "func New() fake.Rule{return nil}"} {
		file, err := parser.ParseFile(token.NewFileSet(), "test.go", "package example\n"+src, 0)
		if err != nil {
			t.Fatal(err)
		}
		got := constructor(file.Decls[0].(*ast.FuncDecl), map[string]string{"analysis": "github.com/janalis/custos/internal/inspection/analysis"})
		if got != (src == "func New() analysis.Rule{return nil}") {
			t.Fatalf("%s: %v", src, got)
		}
	}
}

func TestOrphanRuleDirectory(t *testing.T) {
	root := layout(t)
	write(t, root, "internal/inspection/rules/orphan/helper.go", "package orphan\nconst unused = 1")
	problems, err := check(root)
	if err != nil || !strings.Contains(strings.Join(problems, "\n"), "rule directory has no inspection ID") {
		t.Fatalf("%v: %v", problems, err)
	}
}

func TestNativeCatalogue(t *testing.T) {
	root := layout(t)
	write(t, root, "internal/inspection/meta/rules.json", `[]`)
	write(t, root, "internal/inspection/meta/native-rules.json", `[{"id":"Example"}]`)
	write(t, root, "specs/Example.md", "---\nkind: syntax\n---\n# Example\n"+strings.Replace(specBody, "## Divergences\n\nNone.", "## Divergences\n\n"+nativeOpener, 1))
	if problems, err := check(root); err != nil || len(problems) != 1 || !strings.Contains(problems[0], "implements the native Example inspection.") {
		t.Fatalf("native catalogue without native comment: %v, %v", problems, err)
	}
	write(t, root, "internal/inspection/rules/example/doc.go", "// Package example implements the native Example inspection.\npackage example\n")
	write(t, root, "internal/inspection/rules/example/rule.go", "package example\nimport \"github.com/janalis/custos/internal/inspection/analysis\"\ntype rule struct{}\nfunc (rule) ID() string { return \"Example\" }\nfunc New() analysis.Rule { return rule{} }\n")
	if problems, err := check(root); err != nil || len(problems) != 0 {
		t.Fatalf("native catalogue: %v, %v", problems, err)
	}
	write(t, root, "internal/inspection/meta/rules.json", `[{"id":"Example"}]`)
	if _, err := check(root); err == nil {
		t.Fatal("duplicate catalogue ID accepted")
	}
	write(t, root, "internal/inspection/meta/native-rules.json", `{`)
	if _, err := check(root); err == nil {
		t.Fatal("malformed native catalogue accepted")
	}
	if err := os.Remove(filepath.Join(root, "internal/inspection/meta/native-rules.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := check(root); err == nil {
		t.Fatal("missing native catalogue accepted")
	}
}

func TestMCPAdapterBoundaries(t *testing.T) {
	for _, to := range []string{"internal/php/syntax", "internal/semantic/infer", "internal/diagnostic", "internal/fixing", "internal/project/config", "internal/output/diff", "internal/inspection/analysis", "internal/inspection/meta", "internal/platform/safeio"} {
		if !allowed("internal/editor/mcp", to) {
			t.Errorf("MCP adapter cannot use %s", to)
		}
	}
	for _, to := range []string{"internal/cli", "internal/editor/lsp", "internal/inspection/catalogue", "internal/inspection/rules/example", "internal/output/report"} {
		if allowed("internal/editor/mcp", to) {
			t.Errorf("MCP adapter can import %s", to)
		}
	}
}

func TestSystemAccess(t *testing.T) {
	for _, path := range []string{"os", "os/exec", "syscall", "net", "net/http", "net/http/httputil"} {
		if !systemPackage(path) {
			t.Errorf("%s allowed", path)
		}
	}
	for _, path := range []string{"net/url", "net/netip", "unsafe", "io/fs", "strings"} {
		if systemPackage(path) {
			t.Errorf("%s forbidden", path)
		}
	}
	root := layout(t)
	write(t, root, "internal/inspection/rules/example/fs.go", "package example\nimport \"os\"\nvar _ = os.Stat\n")
	write(t, root, "internal/project/fs.go", "package project\nimport \"os\"\nvar _ = os.Stat\n")
	problems, err := check(root)
	if err != nil || len(problems) != 1 || !strings.Contains(problems[0], "rules/example/fs.go: analysis code cannot use os") {
		t.Fatalf("%v: %v", problems, err)
	}
}

// The public API may wrap the internals; nothing internal may use it.
func TestPublicAPIBoundaries(t *testing.T) {
	root := layout(t)
	write(t, root, "pkg/custos/api.go", "package custos\nimport \"github.com/janalis/custos/internal/project\"\nvar _ = project.Open\n")
	write(t, root, "internal/project/api.go", "package project\nimport \"github.com/janalis/custos/pkg/custos\"\nvar _ = custos.Run\n")
	problems, err := check(root)
	if err != nil || len(problems) != 2 || !strings.Contains(problems[0]+problems[1], "internal/project/api.go: forbidden dependency on pkg/custos") || !strings.Contains(problems[0]+problems[1], "pkg/custos/api.go: forbidden dependency on internal/project") {
		t.Fatalf("%v: %v", problems, err)
	}
}

func TestAdapterBoundaries(t *testing.T) {
	for _, pair := range [][2]string{{"internal/editor/lsp", "internal/inspection/analysis"}, {"internal/cli", "internal/editor/mcp"}, {"internal/testing/conformance", "internal/project"}, {"internal/inspection/pattern", "internal/inspection/semanticquery"}, {"pkg/custos", "internal/cli"}, {"pkg/custos", "pkg/custos/ast"}, {"pkg/custos/ast", "internal/php/syntax"}, {"internal/diagnostic/markup", "internal/diagnostic"}, {"internal/format", "internal/php/syntax"}} {
		if !allowed(pair[0], pair[1]) {
			t.Error(pair)
		}
	}
	for _, pair := range [][2]string{{"internal/editor/lsp", "internal/inspection/catalogue"}, {"internal/editor/lsp", "internal/editor/mcp"}, {"internal/editor/lsp", "internal/cli"}, {"internal/cli", "internal/testing/testbudget"}, {"internal/testing/conformance", "internal/editor/lsp"}, {"internal/unlisted", "internal/php/syntax"}, {"internal/inspection/pattern", "internal/project"}, {"internal/project", "pkg/custos"}, {"internal/project", "internal/inspection/catalogue"}, {"internal/project", "internal/inspection/rules/example"}, {"internal/project/config", "internal/testing/ruletest"}, {"internal/project", "internal/editor/lsp"}, {"pkg/custos/ast", "internal/cli"}, {"pkg/custos", "internal/project"}, {"internal/diagnostic/markup", "internal/php/syntax"}, {"internal/format/editorconfig", "internal/php/syntax"}, {"internal/format", "internal/project"}} {
		if allowed(pair[0], pair[1]) {
			t.Error(pair)
		}
	}
}

// An exported semantic query that only one rule uses belongs in that rule,
// and one nothing uses outside tests is deleted; one semanticquery itself
// uses stays.
func TestSingleRuleQueries(t *testing.T) {
	root := layout(t)
	write(t, root, "internal/inspection/semanticquery/query.go", `package semanticquery
type Kind int
var Unused, local = 1, 2
const Limit = 3
func Single() {}
func Inner() {}
func helper() { Inner() }
func (Kind) Method() {}
`)
	write(t, root, "internal/inspection/rules/example/query.go", `package example
import sq "github.com/janalis/custos/internal/inspection/semanticquery"
func use() { sq.Single(); sq.Inner(); _ = sq.Limit; _ = local.Field }
`)
	problems, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(problems, "\n")
	for _, name := range []string{"Single", "Limit"} {
		if !strings.Contains(got, name+" is used only by internal/inspection/rules/example") {
			t.Errorf("%s not reported: %v", name, problems)
		}
	}
	if !strings.Contains(got, "Unused has no user outside tests") {
		t.Errorf("Unused not reported: %v", problems)
	}
	if len(problems) != 3 {
		t.Fatalf("%v", problems)
	}
}

// The syntax and flow query packages are held to the same rule, each name
// counted in its own package: a name both declare is two queries.
func TestSingleRuleQueriesPerPackage(t *testing.T) {
	root := layout(t)
	write(t, root, "internal/inspection/astquery/query.go", `package astquery
func Walk() {}
`)
	write(t, root, "internal/inspection/flowquery/query.go", `package flowquery
func Walk() {}
`)
	write(t, root, "internal/inspection/rules/one/use.go", `package one
import (
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/flowquery"
)
func use() { astquery.Walk(); flowquery.Walk() }
`)
	write(t, root, "internal/inspection/rules/two/use.go", `package two
import "github.com/janalis/custos/internal/inspection/flowquery"
func use() { flowquery.Walk() }
`)
	problems, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	var single []string
	for _, p := range problems {
		if strings.Contains(p, "is used only by") {
			single = append(single, p)
		}
	}
	if len(single) != 1 || !strings.HasPrefix(single[0], "internal/inspection/astquery/query.go: Walk is used only by internal/inspection/rules/one") {
		t.Fatalf("%v", single)
	}
}

// A spec's kind follows the marker methods of the type declaring the
// rule's ID; markers on another type of the package do not count.
func TestSpecKind(t *testing.T) {
	const rule = "// Package example implements the Example inspection.\npackage example\nimport \"github.com/janalis/custos/internal/inspection/analysis\"\ntype rule struct{}\ntype other struct{}\nfunc New() analysis.Rule { return rule{} }\nfunc (other) Flow() {}\n"
	cases := []struct{ name, methods, kind, want string }{
		{"syntax", "func (rule) ID() string { return \"Example\" }\n", "syntax", ""},
		{"semantic", "func (rule) ID() string { return \"Example\" }\nfunc (rule) Semantic() {}\n", "semantic", ""},
		{"flow on pointer", "func (*rule) ID() string { return \"Example\" }\nfunc (*rule) Semantic() {}\nfunc (*rule) Flow() {}\n", "flow", ""},
		{"stale syntax", "func (rule) ID() string { return \"Example\" }\nfunc (rule) Semantic() {}\n", "syntax", `Example: specification kind "syntax", code calls for "semantic"`},
		{"stale semantic", "func (rule) ID() string { return \"Example\" }\nfunc (rule) Semantic() {}\nfunc (rule) Flow() {}\n", "semantic", `Example: specification kind "semantic", code calls for "flow"`},
		{"missing", "func (rule) ID() string { return \"Example\" }\n", "", `Example: specification kind "", code calls for "syntax"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := layout(t)
			write(t, root, "internal/inspection/rules/example/rule.go", rule+tc.methods)
			spec := "# Example\n" + specBody
			if tc.kind != "" {
				spec = "---\nkind: " + tc.kind + "\n---\n" + spec
			}
			write(t, root, "specs/Example.md", spec)
			problems, err := check(root)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(problems, "\n"); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// specBody holds every template section, so a fixture spec reports only
// what a test changes.
const specBody = "\n## Summary\n\nS.\n\n## Detection\n\nD.\n\n## Exceptions (no report)\n\n- E1. None.\n\n## Report\n\nR.\n\n## Fix\n\nNone.\n\n## Options\n\nNone.\n\n## PHP versions\n\nAll.\n\n## Examples\n\nE.\n\n## Divergences\n\nNone.\n"

func TestSpecConventions(t *testing.T) {
	spec := "---\nkind: syntax\nneeds: [names, flow]\nphp: { min: \"7.4\", max: \"\" }\n---\n# Example\n" + specBody
	fixed := strings.Replace(spec, "## Fix\n\nNone.", "## Fix\n\nF1. Rewrite.", 1)
	native := strings.Replace(spec, "## Divergences\n\nNone.", "## Divergences\n\nNative custos inspection, independently specified; no EA\ncounterpart or EA conformance requirement. More.", 1)
	cases := []struct {
		name, spec string
		native     bool
		fixes      map[string]bool
		want       string
	}{
		{"conforming", spec, false, map[string]bool{"Example": false}, ""},
		{"fix described", fixed, false, map[string]bool{"Example": true}, ""},
		{"no descriptions", fixed, false, nil, ""},
		{"native opener", native, true, nil, ""},
		{"order", strings.Replace(spec, "## Summary", "## Options\n\nNone.\n\n## Summary", 1), false, nil, `"Options" comes before`},
		{"needs", strings.Replace(spec, "flow]", "project summaries]", 1), false, nil, `needs "project summaries"`},
		{"min 5.3", strings.Replace(spec, `"7.4"`, `"5.3"`, 1), false, nil, "lowest supported version"},
		{"native without opener", spec, true, nil, "Divergences must start with"},
		{"fix said none", spec, false, map[string]bool{"Example": true}, "fixtures show a quick-fix"},
		{"fix never applied", fixed, false, map[string]bool{"Example": false}, "never apply"},
		{"no gating synonym", strings.Replace(spec, "## PHP versions\n", "## PHP versions\n\nNo version restriction.\n", 1), false, nil, "write: No gating."},
		{"and later", strings.Replace(spec, "## PHP versions\n", "## PHP versions\n\nPHP 8.1 and later.\n", 1), false, nil, "write: Requires PHP 8.1 or later."},
	}
	for _, tc := range cases {
		got := strings.Join(specConventions(tc.spec, tc.native, tc.fixes, "Example"), "\n")
		if tc.want == "" && got != "" || !strings.Contains(got, tc.want) {
			t.Errorf("%s: %q", tc.name, got)
		}
	}
}

func TestCheckSpecConventions(t *testing.T) {
	root := layout(t)
	write(t, root, "specs/Example.md", "---\nkind: syntax\nneeds: [everything]\n---\n# Example\n"+specBody)
	if problems, err := check(root); err != nil || len(problems) != 1 || !strings.Contains(problems[0], `Example: specification needs "everything"`) {
		t.Fatalf("%v: %v", problems, err)
	}
}

func TestSidecarOptionTypes(t *testing.T) {
	root := layout(t)
	write(t, root, "internal/inspection/meta/rules.json", `[{"id":"Example","options":[{"name":"STRICT","type":"bool"},{"name":"NAME","type":"string"}]},{"id":"Other","options":[{"name":"MAX","type":"int"}]}]`)
	write(t, root, "specs/Other.md", "---\nkind: syntax\n---\n# Other\n"+specBody)
	write(t, root, "internal/inspection/rules/example/testdata/old.json", `{"options": {"STRICT": "true", "NAME": "x", "Other.MAX": "2", "Other.MISSING": "y"}}`)
	problems, err := check(root)
	got := strings.Join(problems, "\n")
	if err != nil || !strings.Contains(got, "option STRICT is of type bool") || !strings.Contains(got, "option Other.MAX is of type int") || strings.Contains(got, "NAME") || strings.Contains(got, "MISSING") {
		t.Fatalf("%v: %v", problems, err)
	}
}

func TestRedundantFixed(t *testing.T) {
	root := layout(t)
	write(t, root, "internal/inspection/rules/example/testdata/same.php", "<?php\n<warning descr=\"m\">$a</warning>;\n")
	write(t, root, "internal/inspection/rules/example/testdata/same.fixed.php", "<?php\n$a;")
	write(t, root, "internal/inspection/rules/example/testdata/changed.php", "<?php\n$a;\n")
	write(t, root, "internal/inspection/rules/example/testdata/changed.fixed.php", "<?php\n$b;\n")
	write(t, root, "internal/inspection/rules/example/testdata/orphan.fixed.php", "<?php\n")
	write(t, root, "internal/inspection/rules/example/testdata/manifest/composer.fixed.json", "{}")
	problems, err := check(root)
	got := strings.Join(problems, "\n")
	if err != nil || len(problems) != 2 || !strings.Contains(got, "testdata/same.fixed.php: the fixes leave") || !strings.Contains(got, "manifest/composer.fixed.json: the fixes leave") {
		t.Fatalf("%v: %v", problems, err)
	}
}

func TestNumberedTestFiles(t *testing.T) {
	root := layout(t)
	for _, name := range []string{"parser_2_test.go", "round19_test.go", "followup2_internal_test.go", "utf8_test.go", "rfc3986_test.go"} {
		write(t, root, "internal/inspection/rules/example/"+name, "package example\n")
	}
	problems, err := check(root)
	got := strings.Join(problems, "\n")
	if err != nil || len(problems) != 3 || strings.Contains(got, "utf8") || strings.Contains(got, "rfc3986") {
		t.Fatalf("%v: %v", problems, err)
	}
}

func TestLoadFixes(t *testing.T) {
	root := t.TempDir()
	if fixes, err := loadFixes(root); fixes != nil || err != nil {
		t.Fatal(fixes, err)
	}
	write(t, root, "internal/inspection/meta/descriptions.json", `{"A": {"fix": true}, "B": {}}`)
	if fixes, err := loadFixes(root); err != nil || !fixes["A"] || fixes["B"] || len(fixes) != 2 {
		t.Fatal(fixes, err)
	}
	write(t, root, "internal/inspection/meta/descriptions.json", `{`)
	if _, err := loadFixes(root); err == nil {
		t.Fatal("malformed descriptions accepted")
	}
	if err := os.Remove(filepath.Join(root, "internal/inspection/meta/descriptions.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "internal/inspection/meta/descriptions.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := loadFixes(root); err == nil {
		t.Fatal("unreadable descriptions accepted")
	}
	if _, err := check(root); err == nil {
		t.Fatal("check ignored unreadable descriptions")
	}
}

func TestSpecHeadings(t *testing.T) {
	if got := missingSpecHeadings("# Example\n" + specBody); got != nil {
		t.Fatalf("complete spec: %v", got)
	}
	spec := strings.Replace(specBody, "## Exceptions (no report)", "## Exceptions", 1)
	spec = strings.Replace(spec, "## Divergences\n", "## Divergences \r\n", 1)
	if got := strings.Join(missingSpecHeadings(spec), ","); got != "Exceptions (no report)" {
		t.Fatalf("got %q", got)
	}
	root := layout(t)
	write(t, root, "specs/Example.md", "---\nkind: syntax\n---\n# Example\n")
	problems, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(problems, "\n"), `Example: specification section "Summary" missing`) {
		t.Fatalf("%v", problems)
	}
}

func TestSpecOptions(t *testing.T) {
	cases := []struct{ options, want string }{
		{"None.", ""},
		{"| Option | Type | Default | Effect |\n|---|---|---|---|\n| A | bool | true | Reports empty bodies. |", ""},
		{"| Option | Type | Default | Effect |\n| --- | --- | --- | --- |", "empty table"},
		{"| A | bool | true | Enables D2. |", "refers to D2"},
		{"Comparison style selects the operand order of F1.", "refers to F1"},
	}
	for _, tc := range cases {
		problems := specProblems("---\nkind: syntax\n---\n# Example\n\n## Exceptions (no report)\n\n- E1. None.\n\n## Options\n\n"+tc.options+"\n\n## PHP versions\n\nNo gating (D1).\n", "syntax")
		got := strings.Join(problems, "\n")
		if tc.want == "" && got != "" || !strings.Contains(got, tc.want) || tc.want != "" && len(problems) != 1 {
			t.Errorf("%q: %v", tc.options, problems)
		}
	}
}

func TestSpecExceptions(t *testing.T) {
	for body, want := range map[string]bool{
		"- E1. Dynamic names are excluded.": true,
		"- **E2a** Closures.":               true,
		"Dynamic names are excluded.":       false,
		"See EE1.":                          false,
	} {
		problems := specProblems("---\nkind: syntax\n---\n# Example\n\n## Exceptions (no report)\n\n"+body+"\n\n## Report\n\nR.\n", "syntax")
		if ok := len(problems) == 0; ok != want {
			t.Errorf("%q: %v", body, problems)
		}
	}
}

func TestVersionOrdering(t *testing.T) {
	root := layout(t)
	write(t, root, "internal/inspection/rules/example/gate.go", `package example
import phpversion "github.com/janalis/custos/internal/php/version"
var v phpversion.Version
var (
	_ = v < phpversion.PHP80
	_ = phpversion.PHP74 <= v
	_ = v.AtLeast(phpversion.PHP80) && v == phpversion.PHP53 && v+1 > 2
	_ = other.Limit > v
)
`)
	write(t, root, "internal/semantic/infer/gate.go", "package infer\nimport phpversion \"github.com/janalis/custos/internal/php/version\"\nvar _ = 1 < phpversion.PHP80\n")
	problems, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	want := "internal/inspection/rules/example/gate.go:5: compare PHP versions with AtLeast or Below\ninternal/inspection/rules/example/gate.go:6: compare PHP versions with AtLeast or Below"
	if got := strings.Join(problems, "\n"); got != want {
		t.Fatalf("%v", problems)
	}
}

func TestReceiver(t *testing.T) {
	for src, want := range map[string]string{
		"func f() {}":              "",
		"func (r rule) f() {}":     "rule",
		"func (r *rule) f() {}":    "rule",
		"func (r rule[T]) f() {}":  "",
		"func (r pkg.Rule) f() {}": "",
	} {
		file, err := parser.ParseFile(token.NewFileSet(), "test.go", "package example\n"+src, 0)
		if err != nil {
			t.Fatal(err)
		}
		if got := receiver(file.Decls[0].(*ast.FuncDecl)); got != want {
			t.Errorf("%s: %q", src, got)
		}
	}
}

func TestSharedShapes(t *testing.T) {
	if want := strings.Count(sharedShapes, "\nfunc "); len(copiedShapes) == 0 || want != 64 {
		t.Fatalf("%d shapes parsed, %d written", len(copiedShapes), want)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "shapes.go", sharedShapes, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range file.Decls {
		fn := decl.(*ast.FuncDecl)
		if got, want := copiedHelper(fset, fn), strings.Replace(fn.Name.Name, "_", ".", 1); got != want {
			t.Errorf("%s: %q", fn.Name.Name, got)
		}
	}
	method, _ := parser.ParseFile(fset, "m.go", "package m\nfunc (r) only(s syntax.Stmt) syntax.Stmt { return s }\nfunc external(s syntax.Stmt) syntax.Stmt\nfunc kept(s syntax.Stmt) syntax.Stmt { var x = s; for _, y := range []int{} { _ = y }; return x }\n", 0)
	for _, decl := range method.Decls {
		if got := copiedHelper(fset, decl.(*ast.FuncDecl)); got != "" {
			t.Errorf("%s: %q", decl.(*ast.FuncDecl).Name.Name, got)
		}
	}
}

func TestUndocumentedPackages(t *testing.T) {
	doc := "| Root | Responsibilities |\n|---|---|\n| `internal/php` | `syntax`: parser; `version`. |\n| `internal/php/deep` | Own row. |\n| `internal/semantic` | `wire/wiretest` helps. |\n"
	packages := map[string]bool{
		"internal/php":                    true,
		"internal/php/syntax":             true,
		"internal/php/deep":               true,
		"internal/php/deep/more":          true,
		"internal/php/version/sub":        true,
		"internal/semantic/wire/wiretest": true,
		"internal/semantic/hidden":        true,
		"cmd/custos":                      true,
	}
	got := undocumentedPackages(doc, packages)
	sort.Strings(got)
	if want := "cmd/custos,internal/php/deep/more,internal/php/version/sub,internal/semantic/hidden"; strings.Join(got, ",") != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	root := layout(t)
	write(t, root, "docs/contributing/architecture.md", "| `internal/inspection` | `catalogue`, `rules`. |\n")
	problems, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(problems, "\n"), "cmd/custos: package missing from the ownership table") {
		t.Fatalf("%v", problems)
	}
}

func TestOneEditFix(t *testing.T) {
	cases := map[string]bool{
		`diagnostic.Fix{Title: "t", Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: s, NewText: x}} }}`:  true,
		`diagnostic.Fix{Title: "t", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: s}} }}`: true,
		`diagnostic.Fix{Title: "t", Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: s}, {Span: u}} }}`:   false,
		`diagnostic.Fix{Title: "t", Edits: func() []diagnostic.TextEdit { e := edits(); return e }}`:                               false,
		`diagnostic.Fix{Title: "t", Edits: func() []diagnostic.TextEdit { return edits() }}`:                                       false,
		`diagnostic.Fix{Title: "t", Edits: func() []diagnostic.TextEdit { panic(x) }}`:                                             false,
		`diagnostic.Fix{Title: "t", Edits: func() []diagnostic.TextEdit { return a, b }}`:                                          false,
		`diagnostic.Fix{Title: "t", Edits: edits}`:                                                                                 false,
		`diagnostic.Fix{Title: "t", Group: "g", Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: s}} }}`:  false,
		`diagnostic.Fix{"t", func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: s}} }}`:                            false,
		`diagnostic.Fix{Title: "t"}`: false,
		`other.Fix{Title: "t", Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: s}} }}`: false,
		`diagnostic.Edit{Title: "t"}`: false,
		`Fix{Title: "t"}`:             false,
		`(diagnostic.Fix{}).Title`:    false,
	}
	for src, want := range cases {
		e, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatal(src, err)
		}
		if got := oneEditFix(e); got != want {
			t.Errorf("%s: got %v", src, got)
		}
	}
}

func TestSpanSourceSlice(t *testing.T) {
	cases := map[string]bool{
		`ctx.File.Src[n.Span().Start:n.Span().End]`:               true,
		`c.ctx.File.Src[n.Value.Span().Start:n.Value.Span().End]`: true,
		`ctx.File.Src[a.Span().Start:b.Span().End]`:               false,
		`ctx.File.Src[n.Span().Start:n.Span().End:n.Span().End]`:  false,
		`ctx.File.Src[n.Span().Start:call.Span().Start]`:          false,
		`ctx.File.Src[n.Span().Start:]`:                           false,
		`ctx.File.Src[start:n.Span().End]`:                        false,
		`ctx.File.Src[n.Start:n.End]`:                             false,
		`ctx.File.Src[n.Span(1).Start:n.Span(1).End]`:             false,
		`ctx.File.Src[f().Start:f().End]`:                         false,
		`ctx.File.Src[n.Bounds().Start:n.Bounds().End]`:           false,
		`file.Src[n.Span().Start:n.Span().End]`:                   true,
		`f.Src[p.Cond.Span().Start:p.Cond.Span().End]`:            true,
		`ctx.Src[n.Span().Start:n.Span().End]`:                    true,
		`f.Src[ns.Span().Start:c.Span().End]`:                     false,
		`c.ctx.Src[n.Span().Start:n.Span().End]`:                  false,
		`files[0].Src[n.Span().Start:n.Span().End]`:               false,
		`ctx.File.Text[n.Span().Start:n.Span().End]`:              false,
		`src[n.Span().Start:n.Span().End]`:                        false,
		`n.Span()`:                                                false,
	}
	for src, want := range cases {
		e, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatal(src, err)
		}
		if got := spanSourceSlice(e); got != want {
			t.Errorf("%s: got %v", src, got)
		}
	}
}
