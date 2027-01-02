package custos

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"

	"github.com/janalis/custos/pkg/custos/ast"
)

func noEval(t *testing.T) Rule {
	t.Helper()
	return MustRule(Info{ID: "NoEval", Severity: SeverityError, Summary: "eval runs arbitrary code.", HasFix: true, PHPMin: "7.0"},
		[]ast.NodeKind{ast.KEval},
		func(ctx *Context, n ast.Node) {
			e := n.(*ast.Eval)
			ctx.ReportNode(n, "Remove eval of "+ctx.Text(e.Expr), Fix{Title: "Remove", Edits: func() []TextEdit {
				return []TextEdit{{Span: n.Span(), NewText: "null"}}
			}})
		})
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.php"), []byte("<?php\n$a = eval('1;');\ndump(2);\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	dump, err := Pattern(PatternDefinition{ID: "NoDump", Match: Patterns{`\dump(...)`}, Message: "Remove the dump"})
	if err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	code := Run("test", []string{"analyse", "--no-cache", "--rule", "NoEval,NoDump", "."}, strings.NewReader(""), &out, &errb, noEval(t), dump)
	if code != 1 || !strings.Contains(out.String(), "error: Remove eval of '1;' [NoEval] (fixable)") || !strings.Contains(out.String(), "[NoDump]") {
		t.Fatalf("analyse: %d %s %s", code, out.String(), errb.String())
	}
	// custos.json configures a rule written in Go like any other.
	if err := os.WriteFile(filepath.Join(dir, "custos.json"), []byte(`{"rules": {"NoEval": {"severity": "info"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := Run("test", []string{"analyse", "--no-cache", "--rule", "NoEval", "."}, strings.NewReader(""), &out, &errb, noEval(t)); code != 0 || !strings.Contains(out.String(), "info: Remove eval") {
		t.Fatalf("configured: %d %s %s", code, out.String(), errb.String())
	}
	if err := os.Remove(filepath.Join(dir, "custos.json")); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := Run("test", []string{"explain", "NoEval"}, strings.NewReader(""), &out, &errb, noEval(t)); code != 0 || !strings.Contains(out.String(), "group: Custom, severity: error, enabled by default, has a quick-fix") {
		t.Fatalf("explain: %d %s", code, out.String())
	}
	if code := Run("test", []string{"fix", "--no-cache", "--rule", "NoEval"}, strings.NewReader(""), &out, &errb, noEval(t)); code != 0 {
		t.Fatalf("fix: %d %s", code, errb.String())
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "a.php")); string(got) != "<?php\n$a = null;\ndump(2);\n" {
		t.Fatalf("fixed: %q", got)
	}
	// A custom build is not a custos release: it does not replace itself.
	errb.Reset()
	if code := Run("1.0.0", []string{"self-update"}, strings.NewReader(""), &out, &errb, noEval(t)); code != 2 || !strings.Contains(errb.String(), "rebuild this program") {
		t.Fatalf("self-update: %d %s", code, errb.String())
	}
	// The extra rules last for one run only.
	out.Reset()
	if code := Run("test", []string{"explain", "NoEval"}, strings.NewReader(""), &out, &errb); code != 2 {
		t.Fatalf("explain without the rule: %d", code)
	}
}

func TestMain_(t *testing.T) {
	defer func() { exit = os.Exit }()
	got := -1
	exit = func(code int) { got = code }
	args := os.Args
	defer func() { os.Args = args }()
	os.Args = []string{"custos", "version"}
	Main("test", noEval(t))
	if got != 0 {
		t.Fatalf("exit %d", got)
	}
}

func TestNewRule(t *testing.T) {
	check := func(*Context, ast.Node) {}
	kinds := []ast.NodeKind{ast.KEval}
	for _, tc := range []struct {
		info  Info
		kinds []ast.NodeKind
		check func(*Context, ast.Node)
		want  string
	}{
		{Info{ID: "lower"}, kinds, check, "must start with an uppercase letter"},
		{Info{ID: "StaticClosureCanBeUsed"}, kinds, check, "names a built-in rule"},
		{Info{ID: "R", Severity: "fatal"}, kinds, check, "invalid severity"},
		{Info{ID: "R", PHPMin: "9"}, kinds, check, "invalid version"},
		{Info{ID: "R"}, nil, check, "needs node kinds"},
		{Info{ID: "R"}, kinds, nil, "needs node kinds"},
	} {
		if _, err := NewRule(tc.info, tc.kinds, tc.check); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%+v: %v", tc.info, err)
		}
	}
	r, err := NewRule(Info{ID: "R", Disabled: true}, kinds, check)
	if err != nil {
		t.Fatal(err)
	}
	f := r.(analysis.Described).Facts()
	if f.Severity != SeverityWarning || f.EnabledByDefault || f.Group != Group || r.ID() != "R" || len(r.Kinds()) != 1 {
		t.Fatalf("facts %+v", f)
	}
	if d := r.(analysis.Described).Description(); d.Fix || d.Summary != "" {
		t.Fatalf("description %+v", d)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("MustRule did not panic")
		}
	}()
	MustRule(Info{ID: "bad"}, kinds, check)
}

// TestPartialCallsOptIn: only a rule asking for it receives calls that
// build a closure.
func TestPartialCallsOptIn(t *testing.T) {
	check := func(*Context, ast.Node) {}
	plain := MustRule(Info{ID: "Plain"}, []ast.NodeKind{ast.KFuncCall}, check)
	partial := MustRule(Info{ID: "Partial", PartialCalls: true}, []ast.NodeKind{ast.KFuncCall}, check)
	if _, ok := plain.(analysis.PartialCallRule); ok {
		t.Fatal("a rule receives partial applications only on request")
	}
	if _, ok := partial.(analysis.PartialCallRule); !ok || partial.ID() != "Partial" {
		t.Fatal("PartialCalls opts the rule in")
	}
}

// TestContext runs a node rule and a file rule reading everything their
// context offers.
func TestContext(t *testing.T) {
	dir := t.TempDir()
	src := "<?php\nnamespace App;\nclass Model {}\nclass User extends Model {}\nfunction find(): ?User { return null; }\n$u = find();\nstrlen('x');\nnew User();\n"
	if err := os.WriteFile(filepath.Join(dir, "a.php"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "custos.json"), []byte(`{"php": "8.3", "rules": {"ProbeFile": {"options": {"on": true, "n": 3, "s": "x", "l": ["a", "b"]}}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	probe := MustRule(Info{ID: "Probe"}, []ast.NodeKind{ast.KFuncCall, ast.KNew}, func(ctx *Context, n ast.Node) {
		switch n := n.(type) {
		case *ast.FuncCall:
			ty := ctx.TypeOf(n)
			ctx.ReportNode(n, fmt.Sprintf("fn=%s global=%q type=%s known=%t nullable=%t user=%t classes=%v accepted=%t,%t", ctx.FunctionName(n), ctx.GlobalFunctionName(n), ty, ty.Known(), ty.Nullable(), ty.Has(`\App\User`), ty.Classes(), ctx.Accepts(`\App\Model|null`, n), ctx.Accepts(`\App\Model`, n)))
		case *ast.New:
			ctx.ReportNode(n, "class="+ctx.ClassName(n.Class.(*ast.Name)))
		}
	})
	probeFile, err := NewFileRule(Info{ID: "ProbeFile"}, func(ctx *Context) {
		first := ctx.File().Stmts[0].Span()
		memo := ctx.Memo("k", func() any { return 7 }).(int) + ctx.Memo("k", func() any { return 0 }).(int)
		ctx.ReportSeverity(first, SeverityInfo, fmt.Sprintf("php=%s bytes=%d test=%t on=%t n=%d s=%s l=%v set=%t unset=%t memo=%d", ctx.PHP(), len(ctx.Source()), ctx.IsTestFile(), ctx.Bool("on"), ctx.Int("n"), ctx.String("s"), ctx.List("l"), ctx.OptionSet("on"), ctx.OptionSet("off"), memo))
		ctx.Report(first, "first="+ctx.SpanText(first))
	})
	if err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	Run("test", []string{"analyse", "--no-cache", "--rule", "Probe,ProbeFile", "--fail-on=never", "."}, strings.NewReader(""), &out, &errb, probe, probeFile)
	for _, want := range []string{
		`fn=find global="" type=\App\User|null known=true nullable=true user=true classes=[\App\User] accepted=true,false`,
		`fn=strlen global="strlen" type=int known=true nullable=false user=false classes=[] accepted=false,false`,
		`class=App\User`,
		`php=8.3 bytes=` + fmt.Sprint(len(src)) + ` test=false on=true n=3 s=x l=[a b] set=true unset=false memo=14`,
		`first=namespace App;`,
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %s in:\n%s%s", want, out.String(), errb.String())
		}
	}
	for _, tc := range []struct {
		info  Info
		check func(*Context)
	}{{Info{ID: "lower"}, func(*Context) {}}, {Info{ID: "R"}, nil}} {
		if _, err := NewFileRule(tc.info, tc.check); err == nil {
			t.Errorf("%+v: no error", tc.info)
		}
	}
}
