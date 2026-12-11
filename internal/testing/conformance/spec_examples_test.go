package conformance

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/format"
	"github.com/janalis/custos/internal/inspection/meta"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/specmd"
)

const specsRoot = "../../../specs"

// specExamples returns the fenced blocks of md's Examples section, read as
// the rule reference reads them.
func specExamples(md string) []specmd.Block {
	return specmd.Blocks(specmd.Section(md, "Examples"))
}

// withOpenTag adds an opening tag to a PHP fragment; a block whose code
// (markup aside) opens with a tag or with HTML, such as a template, stays as
// written.
func withOpenTag(src string) []byte {
	clean, _, err := ParseMarkup([]byte(src))
	if err != nil {
		clean = []byte(src)
	}
	if strings.HasPrefix(strings.TrimSpace(string(clean)), "<") {
		return []byte(src)
	}
	return []byte("<?php\n" + src)
}

var (
	exampleDirective = regexp.MustCompile(`<!-- custos-example: (.*?) -->`)
	exampleOption    = regexp.MustCompile(`<!-- custos-example: option ([A-Za-z_][A-Za-z0-9_]*)=(.*?) -->`)
	examplePHP       = regexp.MustCompile(`<!-- custos-example: php=([0-9.]+) -->`)
	exampleStyle     = regexp.MustCompile(`<!-- custos-example: style=(regular|yoda) -->`)
	exampleFile      = regexp.MustCompile(`<!-- custos-example: file=(\S+) -->`)
	specPHPMax       = regexp.MustCompile(`(?m)^php:\s*\{\s*min:\s*"[^"]*",\s*max:\s*"([^"]*)"\s*\}`)
)

// exampleRequest is how the rule runs on md's example: at the version the
// example's prose names (<!-- custos-example: php=7.0 -->), else at the
// spec's maximum version when it has one, else at the default; with the
// comparison style (style=yoda), file name (file=preload.php), complete
// project (complete-project) and options (option NAME=VALUE) the prose
// declares, all of which the rule page lists.
func exampleRequest(id, prose string) Request {
	req := Request{Path: id + ".php", Rules: []string{id}, AllowRisky: true}
	if m := examplePHP.FindStringSubmatch(prose); m != nil {
		req.PHP = m[1]
	}
	if m := exampleStyle.FindStringSubmatch(prose); m != nil {
		req.ComparisonStyle = m[1]
	}
	if m := exampleFile.FindStringSubmatch(prose); m != nil {
		req.Path = m[1]
	}
	req.CompleteWorld = strings.Contains(prose, "<!-- custos-example: complete-project -->")
	for _, m := range exampleOption.FindAllStringSubmatch(prose, -1) {
		if req.Options == nil {
			req.Options = map[string]string{}
		}
		req.Options[id+"."+m[1]] = harnessValue(m[2])
	}
	return req
}

// harnessValue turns an option value written as in custos.json into the
// raw form the harness reads (see convertOption): a JSON string becomes its
// text, other values stay as written.
func harnessValue(raw string) string {
	var s string
	if json.Unmarshal([]byte(raw), &s) == nil {
		return s
	}
	return raw
}

// checkDirectives reports the example directives in prose that the rule
// page would show but the check could not honor: an unknown key, a
// comparison style other than regular or yoda, an option the rule does not
// declare, an option value that is not JSON or is the option's default.
func checkDirectives(r meta.Rule, md, prose string) []string {
	var problems []string
	if m := specPHPMax.FindStringSubmatch(md); m != nil && m[1] != "" && !examplePHP.MatchString(prose) {
		problems = append(problems, "the rule stops at PHP "+m[1]+": declare the version the example runs at with php=")
	}
	seen := map[string]bool{}
	for _, m := range exampleDirective.FindAllStringSubmatch(prose, -1) {
		d := m[1]
		key, value, _ := strings.Cut(d, "=")
		if seen[key] {
			problems = append(problems, "directive written twice: "+key)
		}
		seen[key] = true
		switch {
		case d == "preserve" || d == "complete-project":
		case key == "php":
			if _, err := phpversion.Parse(value); err != nil || !examplePHP.MatchString(m[0]) {
				problems = append(problems, "php must be a PHP version such as 7.4: "+d)
			}
		case key == "file":
			if !exampleFile.MatchString(m[0]) {
				problems = append(problems, "file must be a file name without spaces: "+d)
			}
		case key == "style":
			if value != "regular" && value != "yoda" {
				problems = append(problems, "style must be regular or yoda: "+d)
			}
		case strings.HasPrefix(d, "option "):
			name, raw, _ := strings.Cut(strings.TrimPrefix(d, "option "), "=")
			problems = append(problems, checkOption(r, name, raw)...)
		default:
			problems = append(problems, "unknown directive: "+d)
		}
	}
	return problems
}

func checkOption(r meta.Rule, name, raw string) []string {
	for _, o := range r.Options {
		if o.Name != name {
			continue
		}
		var v any
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			return []string{"option " + name + ": the value is not written as in custos.json: " + raw}
		}
		if !optionTyped(o.Type, v) {
			return []string{"option " + name + " expects a value of type " + o.Type + ": " + raw}
		}
		def := o.Default
		if def == nil && o.Type == "list" {
			def = []any{}
		}
		if def != nil && mustJSON(def) == mustJSON(v) {
			return []string{"option " + name + " is set to its default " + raw}
		}
		return nil
	}
	return []string{"the rule declares no option " + name}
}

// optionTyped reports whether the decoded JSON value v fits an option of
// the given type.
func optionTyped(typ string, v any) bool {
	switch typ {
	case "bool":
		_, ok := v.(bool)
		return ok
	case "int":
		n, ok := v.(float64)
		return ok && n == float64(int64(n))
	case "string", "enum":
		_, ok := v.(string)
		return ok
	case "list":
		_, ok := v.([]any)
		return ok
	}
	return true
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// fixBlock returns the block that shows the quick-fix result of the example
// in blocks[0], written in lang: the next block, when the rule has a fix and
// that block has no prose before it, the same language and no marked
// finding. It returns nil otherwise.
func fixBlock(fix bool, blocks []specmd.Block, lang string) *specmd.Block {
	if !fix || len(blocks) < 2 {
		return nil
	}
	b := &blocks[1]
	if b.Prose != "" || b.Lang != lang || strings.Contains(b.Body, ` descr="`) {
		return nil
	}
	return b
}

// noFixBlock lists the rules whose page cannot show the quick-fix result.
var noFixBlock = map[string]bool{
	// The fix writes the advisories package entry exactly as upstream's
	// fixtures spell it, which make cleanroom rejects anywhere in the
	// repository; the spec shows it with a placeholder instead.
	"SecurityAdvisories": true,
}

// missingFixBlock reports whether rule id, which has a quick-fix when fix is
// set, fails to show its result: every rule page with a quick-fix shows it,
// except those in noFixBlock.
func missingFixBlock(id string, fix bool, blocks []specmd.Block, lang string) bool {
	return fix && !noFixBlock[id] && fixBlock(fix, blocks, lang) == nil
}

// TestSpecExamples runs each rule on the example its rule page shows and
// requires exactly the findings the example marks, and, when the page shows
// the quick-fix result, exactly that result, so the documentation cannot
// drift from the rule. The page formats the example for the spec's PHP
// range, which moves no finding. Every rule must have such an example.
func TestSpecExamples(t *testing.T) {
	rules, err := meta.All()
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, r := range rules {
		if !wanted([]string{r.ID}) {
			continue
		}
		md, err := os.ReadFile(filepath.Join(specsRoot, r.ID+".md"))
		if err != nil {
			t.Fatal(err)
		}
		blocks := specExamples(string(md))
		// Marked as the rule reference sees it: at least one expectation.
		marked := false
		if len(blocks) > 0 && (blocks[0].Lang == "php" || blocks[0].Lang == "json") {
			_, exps, err := ParseMarkup([]byte(blocks[0].Body))
			marked = err == nil && len(exps) > 0
		}
		t.Run(r.ID, func(t *testing.T) {
			if !marked {
				t.Fatal("the Examples section does not open with a php (or composer.json) block marking a finding, so the rule page shows no example")
			}
			for _, p := range checkDirectives(r, string(md), blocks[0].Prose) {
				t.Error(p)
			}
			lang := blocks[0].Lang
			source := withOpenTag
			req := exampleRequest(r.ID, blocks[0].Prose)
			if lang == "json" { // a Composer manifest
				source = func(body string) []byte { return []byte(body) }
				if !exampleFile.MatchString(blocks[0].Prose) {
					req.Path = "composer.json"
				}
			}
			d, _ := meta.Describe(r.ID)
			if missingFixBlock(r.ID, d.Fix, blocks, lang) {
				t.Error("the Examples section shows no quick-fix result: add the fixed code as a " + lang + " block right after the marked example")
			}
			var fixed []byte
			if b := fixBlock(d.Fix, blocks, lang); b != nil {
				fixed = source(b.Body)
			}
			// A Complexity quick-fix shows exactly the code it writes, which
			// must be short and in the Symfony style.
			exact := r.Group == "Complexity" && fixed != nil
			if exact {
				for _, p := range complexityFixProblems(source(blocks[0].Body), fixed, req.PHP) {
					t.Error(p)
				}
			}
			res, err := Check(engine, req, source(blocks[0].Body), fixed, CompareOptions{Messages: true, IgnoreLayout: !exact, ExactFix: exact})
			if err != nil {
				t.Fatal(err)
			}
			reportResult(t, res)
		})
		checked++
	}
	if checked == 0 && *ruleFilter == "" {
		t.Fatal("no rule example found")
	}
}

// complexityFixCap is how many times the non-blank lines of the code it
// replaces a Complexity quick-fix may write, measured on the spec example.
const complexityFixCap = 2

// complexityFixProblems reports how fixed, the quick-fix result of the marked
// example at PHP version php, breaks the Complexity quick-fix rules: at most
// complexityFixCap times the example's non-blank lines, laid out in the
// Symfony style.
func complexityFixProblems(marked, fixed []byte, php string) []string {
	var problems []string
	clean, _, err := ParseMarkup(marked)
	if err != nil {
		clean = marked
	}
	if n, m := nonBlankLines(fixed), nonBlankLines(clean); n > complexityFixCap*m {
		problems = append(problems, fmt.Sprintf("the quick-fix writes %d non-blank lines for an example of %d: a Complexity quick-fix may write at most %d times the code it replaces", n, m, complexityFixCap))
	}
	settings, _ := format.Resolve("symfony", false)
	ver, _ := phpversion.Parse(php)
	res := format.Source("example.php", fixed, format.Options{Settings: &settings.Settings, PHP: ver})
	switch {
	case res.Skipped != "":
		problems = append(problems, "the quick-fix result cannot be laid out: "+res.Skipped)
	case !bytes.Equal(res.Output, fixed):
		problems = append(problems, fmt.Sprintf("the quick-fix result is not in the Symfony style; laid out, it reads:\n%s", res.Output))
	}
	return problems
}

// nonBlankLines counts the lines of b holding more than whitespace.
func nonBlankLines(b []byte) int {
	n := 0
	for _, line := range bytes.Split(b, []byte("\n")) {
		if len(bytes.TrimSpace(line)) > 0 {
			n++
		}
	}
	return n
}

func TestComplexityFixProblems(t *testing.T) {
	example := []byte("<?php\n\n$a = <warning descr=\"m\">f()</warning>;\n")
	for _, c := range []struct {
		name, fixed string
		want        int
	}{
		{"short and laid out", "<?php\n\n$a = g();\n", 0},
		{"too long", "<?php\n\n$a = g();\n$b = 1;\n$c = 2;\n$d = 3;\n", 1},
		{"not laid out", "<?php\n\n$a=g();\n", 1},
		{"unparsable", "<?php\n\n$a = ;\n", 1},
	} {
		if got := complexityFixProblems(example, []byte(c.fixed), ""); len(got) != c.want {
			t.Errorf("%s: %q", c.name, got)
		}
	}
	if got := complexityFixProblems([]byte("<?php\n<warning"), []byte("<?php\n"), "8.0"); len(got) != 0 {
		t.Errorf("unparsable markup: %q", got)
	}
}

func TestSpecExampleParsing(t *testing.T) {
	md := "---\nphp: { min: \"7.4\", max: \"\" }\n---\n# R\n\n## Detection\n\n```php\nskip();\n```\n\n## Examples (PHP 8)\n\nProse.\n\n```php\nfirst();\n```\n```text\n```\n```\n\n## Divergences\n"
	got := specExamples(md)
	if len(got) != 2 || got[0] != (specmd.Block{Lang: "php", Body: "first();\n", Prose: "(PHP 8)\n\nProse."}) || got[1] != (specmd.Block{Lang: "text"}) {
		t.Errorf("got %+v", got)
	}
	if got := specExamples("# R\n"); got != nil {
		t.Errorf("no section: got %+v", got)
	}
	req := exampleRequest("R", "<!-- custos-example: php=5.6 -->\n<!-- custos-example: option A=true -->\n<!-- custos-example: option B=[\"x\"] -->\n<!-- custos-example: option C=\"PHPUNIT90\" -->\n<!-- custos-example: option D=\"a\\\\b\" -->")
	if req.PHP != "5.6" || len(req.Options) != 4 || req.Options["R.A"] != "true" || req.Options["R.B"] != `["x"]` || req.Options["R.C"] != "PHPUNIT90" || req.Options["R.D"] != `a\b` {
		t.Errorf("directives: %+v", req)
	}
	req = exampleRequest("R", "<!-- custos-example: style=yoda -->\n<!-- custos-example: file=preload.php -->\n<!-- custos-example: complete-project -->")
	if req.ComparisonStyle != "yoda" || req.Path != "preload.php" || !req.CompleteWorld {
		t.Errorf("setup directives: %+v", req)
	}
	if req := exampleRequest("R", ""); req.PHP != "" || req.CompleteWorld || req.ComparisonStyle != "" || !req.AllowRisky || req.Rules[0] != "R" {
		t.Errorf("default: %+v", req)
	}
	if string(withOpenTag("<ul>\n<?= $x ?>\n")) != "<ul>\n<?= $x ?>\n" || string(withOpenTag("<warning descr=\"No '<?xml'.\">f();</warning>\n")) != "<?php\n<warning descr=\"No '<?xml'.\">f();</warning>\n" || string(withOpenTag("$x = '<?xml';\n")) != "<?php\n$x = '<?xml';\n" || string(withOpenTag("<warning>\n")) != "<warning>\n" || string(withOpenTag("<?php\nx();\n")) != "<?php\nx();\n" || string(withOpenTag("x();\n")) != "<?php\nx();\n" {
		t.Error("open tag")
	}
}

func TestFixBlock(t *testing.T) {
	ex := specmd.Block{Lang: "php", Body: "<warning descr=\"x\">f();</warning>\n"}
	res := specmd.Block{Lang: "php", Body: "g();\n"}
	cases := []struct {
		name    string
		id      string
		fix     bool
		blocks  []specmd.Block
		found   bool
		missing bool
	}{
		{"no fix", "R", false, []specmd.Block{ex, res}, false, false},
		{"one block", "R", true, []specmd.Block{ex}, false, true},
		{"prose", "R", true, []specmd.Block{ex, {Lang: "php", Body: "g();\n", Prose: "Or:"}}, false, true},
		{"other lang", "R", true, []specmd.Block{ex, {Lang: "json", Body: "{}\n"}}, false, true},
		{"marked", "R", true, []specmd.Block{ex, ex}, false, true},
		{"result", "R", true, []specmd.Block{ex, res}, true, false},
		{"exempt", "SecurityAdvisories", true, []specmd.Block{ex}, false, false},
	}
	for _, c := range cases {
		if got := fixBlock(c.fix, c.blocks, "php"); (got != nil) != c.found || (got != nil && got.Body != res.Body) {
			t.Errorf("%s: fixBlock = %+v", c.name, got)
		}
		if got := missingFixBlock(c.id, c.fix, c.blocks, "php"); got != c.missing {
			t.Errorf("%s: missingFixBlock = %v", c.name, got)
		}
	}
}

func TestCheckDirectives(t *testing.T) {
	r := meta.Rule{ID: "R", Options: []meta.Option{{Name: "ON", Type: "bool", Default: true}, {Name: "LIST", Type: "list"}, {Name: "N", Type: "int"}, {Name: "E", Type: "enum"}, {Name: "S", Type: "string"}, {Name: "X", Type: "other"}}}
	ok := "<!-- custos-example: preserve -->\n<!-- custos-example: php=7.0 -->\n<!-- custos-example: file=preload.php -->\n<!-- custos-example: complete-project -->\n<!-- custos-example: style=yoda -->\n<!-- custos-example: option ON=false -->\n<!-- custos-example: option LIST=[\"a\"] -->\n<!-- custos-example: option N=3 -->\n<!-- custos-example: option E=\"V2\" -->\n<!-- custos-example: option S=\"a.b\" -->\n<!-- custos-example: option X=1 -->"
	if got := checkDirectives(r, "", ok); got != nil {
		t.Errorf("valid directives: %q", got)
	}
	bad := "<!-- custos-example: complete-projects -->\n<!-- custos-example: style=Yoda -->\n<!-- custos-example: option ON=true -->\n<!-- custos-example: option LIST=a, b -->\n<!-- custos-example: option OFF=1 -->\n<!-- custos-example: php=x -->\n<!-- custos-example: php=8 -->\n<!-- custos-example: file=a b.php -->\n<!-- custos-example: option ON=1 -->\n<!-- custos-example: option N=1.5 -->\n<!-- custos-example: option E=2 -->\n<!-- custos-example: option LIST=\"a\" -->"
	if got := checkDirectives(r, "", bad); len(got) != 15 {
		t.Errorf("invalid directives: %q", got)
	}
}

func TestCheckDirectivesSetup(t *testing.T) {
	r := meta.Rule{ID: "R", Options: []meta.Option{{Name: "LIST", Type: "list"}}}
	md := "---\nphp: { min: \"\", max: \"7.4\" }\n---\n"
	if got := checkDirectives(r, md, ""); len(got) != 1 {
		t.Errorf("max version without php=: %q", got)
	}
	if got := checkDirectives(r, md, "<!-- custos-example: php=7.4 -->"); got != nil {
		t.Errorf("max version with php=: %q", got)
	}
	twice := "<!-- custos-example: php=7.0 -->\n<!-- custos-example: php=7.1 -->\n<!-- custos-example: option LIST=[\"a\"] -->\n<!-- custos-example: option LIST=[\"b\"] -->"
	if got := checkDirectives(r, "", twice); len(got) != 2 {
		t.Errorf("repeated directives: %q", got)
	}
	if got := checkDirectives(r, "", "<!-- custos-example: option LIST=[] -->"); len(got) != 1 {
		t.Errorf("list option at its default: %q", got)
	}
}

// orderSensitive are rules whose finding depends on which side of a
// comparison an operand is written on.
var orderSensitive = map[string]bool{"ComparisonOperandsOrder": true}

// TestSpecExamplesIgnoreOperandOrder swaps the operands of each equality
// comparison in every rule page's example, one at a time, and requires the
// rule to report the same number of findings: `null === $x` (the Yoda style
// the Symfony standard enforces) and `$key === $row['id']` mean what their
// mirrored forms mean.
func TestSpecExamplesIgnoreOperandOrder(t *testing.T) {
	rules, err := meta.All()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rules {
		if !wanted([]string{r.ID}) || orderSensitive[r.ID] {
			continue
		}
		md, err := os.ReadFile(filepath.Join(specsRoot, r.ID+".md"))
		if err != nil {
			t.Fatal(err)
		}
		blocks := specExamples(string(md))
		if len(blocks) == 0 || blocks[0].Lang != "php" {
			continue
		}
		clean, _, err := ParseMarkup(withOpenTag(blocks[0].Body))
		if err != nil {
			t.Fatal(err)
		}
		req := exampleRequest(r.ID, blocks[0].Prose)
		checkSwaps(t, req, r.ID, clean)
	}
}

// checkSwaps requires rule id to report as many findings on each swapped
// form of src as on src, except for the comparisons written as in skip.
func checkSwaps(t *testing.T, req Request, id string, src []byte, skip ...string) {
	t.Helper()
	swaps := swappedComparisons(req.Path, src)
	if len(swaps) == 0 {
		return
	}
	want := ruleFindings(t, req, id, src)
	for _, swapped := range swaps {
		if slices.Contains(skip, swapped.from) {
			continue
		}
		if got := ruleFindings(t, req, id, swapped.src); got != want {
			t.Errorf("%s: %d findings instead of %d once `%s` is written `%s`", id, got, want, swapped.from, swapped.to)
		}
	}
}

func ruleFindings(t *testing.T, req Request, id string, src []byte) int {
	t.Helper()
	req.Source = src
	fs, err := engine.Analyze(req)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, f := range fs {
		if f.Rule == id {
			n++
		}
	}
	return n
}

type swappedComparison struct {
	src      []byte
	from, to string
}

// swappedComparisons returns src once per equality comparison, with that
// comparison's operands swapped. Comparisons whose swap would regroup the
// expression (an operand of lower precedence, or a comparison parent, which
// does not chain) are left out, as are sources that do not parse.
func swappedComparisons(path string, src []byte) []swappedComparison {
	var out []swappedComparison
	f := syntax.Parse(path, src, parseOpts())
	if len(f.Errors) > 0 {
		return nil
	}
	syntax.InspectFile(f, func(n syntax.Node) bool {
		b, ok := n.(*syntax.Binary)
		if !ok || !equality(src, b) || !tight(src, b.Left) || !tight(src, b.Right) {
			return true
		}
		if p, ok := b.Parent().(*syntax.Binary); ok && comparison(src, p) {
			return true
		}
		l, r, op := b.Left.Span(), b.Right.Span(), b.Op.Span
		to := string(src[r.Start:r.End]) + " " + string(src[op.Start:op.End]) + " " + string(src[l.Start:l.End])
		// `echo'a'==f()` keeps a separator once the call comes first.
		sep := ""
		if l.Start > 0 && wordByte(src[l.Start-1]) {
			sep = " "
		}
		// `$a==1and $b` keeps one before a following word, too.
		end := ""
		if int(r.End) < len(src) && wordByte(src[r.End]) && wordByte(src[l.End-1]) {
			end = " "
		}
		mut := string(src[:l.Start]) + sep + to + end + string(src[r.End:])
		out = append(out, swappedComparison{[]byte(mut), string(src[b.Span().Start:b.Span().End]), to})
		return true
	})
	return out
}

func equality(src []byte, b *syntax.Binary) bool {
	switch string(src[b.Op.Span.Start:b.Op.Span.End]) {
	case "===", "!==", "==", "!=", "<>":
		return true
	}
	return false
}

func comparison(src []byte, b *syntax.Binary) bool {
	switch string(src[b.Op.Span.Start:b.Op.Span.End]) {
	case "<", "<=", ">", ">=", "<=>":
		return true
	}
	return equality(src, b)
}

// tight reports whether e binds tighter than a comparison, so it keeps its
// grouping on either side of one.
func tight(src []byte, e syntax.Expr) bool {
	switch x := e.(type) {
	case *syntax.Binary:
		switch string(src[x.Op.Span.Start:x.Op.Span.End]) {
		case "+", "-", "*", "/", "%", ".", "**", "<<", ">>":
			return true
		}
		return false
	case *syntax.Unary:
		// `@include $f`, `!yield $x`: the operand decides.
		return tight(src, x.Expr)
	case *syntax.Assign, *syntax.Ternary, *syntax.Yield, *syntax.YieldFrom, *syntax.Print, *syntax.Include,
		*syntax.Throw, *syntax.ArrowFunction:
		return false
	}
	return true
}

func wordByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

// orderSensitiveFixtures lists, per own fixture, the comparisons (as
// written) whose findings depend on the operand order.
var orderSensitiveFixtures = map[string][]string{
	// D6 reports `f($x == 1)`, a misplaced parenthesis of `f($x) == 1`;
	// the Yoda `1 == f($x)` cannot be mistyped that way.
	"SuspiciousBinaryOperation/branches.php": {"$x == 1"},
}

// TestOwnFixturesIgnoreOperandOrder applies the operand swap of
// TestSpecExamplesIgnoreOperandOrder to every own fixture.
func TestOwnFixturesIgnoreOperandOrder(t *testing.T) {
	rules, err := meta.All()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rules {
		if !wanted([]string{r.ID}) || orderSensitive[r.ID] {
			continue
		}
		dir := filepath.Join(ownRoot, strings.ToLower(r.ID), "testdata")
		files, _ := filepath.Glob(filepath.Join(dir, "*.php"))
		for _, f := range files {
			if strings.HasSuffix(f, ".fixed.php") {
				continue
			}
			req, marked, _ := ownCase(t, r.ID, dir, f, ".json")
			clean, _, err := ParseMarkup(marked)
			if err != nil {
				t.Fatal(err)
			}
			checkSwaps(t, req, r.ID, clean, orderSensitiveFixtures[r.ID+"/"+filepath.Base(f)]...)
		}
	}
}
