package main

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/meta"
	"github.com/janalis/custos/tools/internal/phpexample"
)

func TestSymfonyPresentationAndMarkedLines(t *testing.T) {
	spec := "---\nphp: { min: \"5.3\", max: \"\" }\n---\n\n## Detection\n\n```php\nfunction secondary(){return 2;}\n```\n\n## Examples\n\n```php\n<?php\nfunction sample(){<warning descr=\"Inspect this call.\">work(array(1,2));</warning>}\n```\n\n```php\n<?php\nfunction sample(){consume(array(1,2));}\n```\n"
	rule := meta.Rule{ID: "Sample", Group: "Complexity", Native: true, Severity: diagnostic.SeverityWarning}
	output := page(rule, "complexity", meta.Description{Fix: true}, spec)
	for _, want := range []string{"```php{5} [Before]", "function sample()\n{\n    work(array(1, 2));\n}", "<li>line 5: Inspect this call.</li>", "function secondary()\n{\n    return 2;\n}", "consume(array(1, 2));"} {
		if !strings.Contains(output, want) {
			t.Fatal(want, output)
		}
	}
	if strings.Contains(output, "<warning") || strings.Contains(output, "work([") {
		t.Fatal("markers or old syntax changed", output)
	}
	if got := string(phpexample.Markdown([]byte(output), phpexample.Version("5.3", ""))); got != output {
		t.Fatal("generated extracts are not idempotent", got)
	}
	if second := page(rule, "complexity", meta.Description{Fix: true}, spec); second != output {
		t.Fatal("nondeterministic generation")
	}
}

func TestIntentionalStyleBeforeAndUnmarkedSelection(t *testing.T) {
	spec := "# Sample\n\n## Examples\n\n<!-- custos-example: preserve -->\n```php\n<?php\n<warning descr=\"Use a different layout.\">function sample(){return 1;}</warning>\n```\n\n```php\n<?php\nfunction sample(){return 2;}\n```\n"
	rule := meta.Rule{ID: "Sample", Group: "Code style", Severity: diagnostic.SeverityWarning}
	output := page(rule, "code-style", meta.Description{Fix: true}, spec)
	if !strings.Contains(output, "```php{2} [Before]\n<?php\nfunction sample(){return 1;}") || !strings.Contains(output, "function sample()\n{\n    return 2;\n}") {
		t.Fatal(output)
	}
	unmarked := page(rule, "code-style", meta.Description{}, "# Sample\n\n## Examples\n\n```php\nf();\n```\n")
	if strings.Contains(unmarked, "## Example\n") {
		t.Fatal("unmarked example publishing changed")
	}
}

func TestDiagnosticConstructSurvivesSymfonyLayout(t *testing.T) {
	spec := "# Sample\n\n## Examples\n\n```php\n<?php\nfunction f(){<warning descr=\"Use short list syntax.\">list($a,$b)</warning>=array(1,2);}\n```\n\n```php\n<?php\nfunction f(){[$a,$b]=[1,2];}\n```\n"
	rule := meta.Rule{ID: "Sample", Group: "Language level migration", Severity: diagnostic.SeverityWarning}
	output := page(rule, "language-level-migration", meta.Description{Fix: true}, spec)
	if !strings.Contains(output, "list($a, $b) = array(1, 2);") || !strings.Contains(output, "[$a, $b] = [1, 2];") || !strings.Contains(output, "line 5: Use short list syntax.") {
		t.Fatal(output)
	}
}

func TestModeledPHPVersionNotes(t *testing.T) {
	md := "# VersionExample\n\n## PHP versions\n\nDiagnostics have no version restriction. The quick-fix requires PHP 7.3.\n"
	got := page(meta.Rule{ID: "VersionExample"}, "correctness", meta.Description{}, md)
	if !strings.Contains(got, "## PHP versions\n\nDiagnostics have no version restriction. The quick-fix requires PHP 7.3.") {
		t.Fatalf("missing case-specific version notes: %s", got)
	}
	if strings.Contains(got, "PHP ≥ 7.3") {
		t.Fatal("quick-fix requirement became a diagnostic minimum")
	}
}

// The After fix tab shows the code the quick-fix writes: the Symfony layout
// applies, but no construct is rewritten (array syntax, operator spelling,
// keyword case, else if, visibility, import slashes).
func TestAfterFixKeepsTheFixConstructs(t *testing.T) {
	spec := "---\nphp: { min: \"8.0\", max: \"\" }\n---\n\n## Examples\n\n```php\n<?php\nfunction f($a){<warning descr=\"Simplify.\">return $a;</warning>}\n```\n\n```php\n<?php\nuse \\Redis;\nclass C { const A = 1; }\nfunction f($a){if ($a<>FALSE) { return array(1); } else if ($a) { return NULL; }}\n```\n"
	rule := meta.Rule{ID: "Sample", Group: "Code style", Severity: diagnostic.SeverityWarning}
	output := page(rule, "code-style", meta.Description{Fix: true}, spec)
	_, after, ok := strings.Cut(output, "[After fix]")
	if !ok {
		t.Fatal("no After fix tab", output)
	}
	for _, want := range []string{"use \\Redis;", "    const A = 1;", "$a <> FALSE", "return array(1);", "} else if ($a) {", "return NULL;", "function f($a)\n{"} {
		if !strings.Contains(after, want) {
			t.Errorf("After fix lacks %q:\n%s", want, after)
		}
	}
}

// A json example is a Composer manifest: shown as written, with its
// findings, and its quick-fix result when the next block shows it.
func TestManifestExample(t *testing.T) {
	spec := "# Sample\n\n## Examples\n\n```json\n{\n  <warning descr=\"Move it.\">\"a\"</warning>:   1\n}\n```\n\n```json\n{\n  \"b\": 1\n}\n```\n"
	output := page(meta.Rule{ID: "Sample", Group: "Security", Severity: diagnostic.SeverityWarning}, "security", meta.Description{Fix: true}, spec)
	if !strings.Contains(output, "```json{2} [Before]\n{\n  \"a\":   1\n}\n```\n\n```json [After fix]\n{\n  \"b\": 1\n}\n```") || !strings.Contains(output, "line 2: Move it.") {
		t.Fatal(output)
	}
	if plain := page(meta.Rule{ID: "Sample"}, "security", meta.Description{}, spec); !strings.Contains(plain, "```json{2}\n{\n") {
		t.Fatal(plain)
	}
}

// An example that assumes non-default options says so on the page.
func TestExampleOptionsAreListed(t *testing.T) {
	spec := "# Sample\n\n## Examples\n\n<!-- custos-example: option LIMIT=3 -->\n<!-- custos-example: option STRICT=true -->\n\n```php\n<?php\n<warning descr=\"Too many.\">f();</warning>\n```\n"
	output := page(meta.Rule{ID: "Sample", Group: "Code style", Severity: diagnostic.SeverityWarning}, "code-style", meta.Description{}, spec)
	if !strings.Contains(output, "Reported with the options `LIMIT` set to `3` and `STRICT` set to `true`.\n\n```php{3}") {
		t.Fatal(output)
	}
	if plain := page(meta.Rule{ID: "Sample"}, "code-style", meta.Description{}, "# Sample\n\n## Examples\n\n```php\n<?php\n<warning descr=\"X.\">f();</warning>\n```\n"); strings.Contains(plain, "Reported with the option") {
		t.Fatal("option note without directives", plain)
	}
}

func TestExampleVersionIsListed(t *testing.T) {
	if got := exampleSetup("<!-- custos-example: php=7.4 -->"); got != "Reported on PHP 7.4." {
		t.Fatal(got)
	}
	if got := exampleSetup("<!-- custos-example: php=5.6 -->\n<!-- custos-example: option A=1 -->"); got != "Reported on PHP 5.6, with the option `A` set to `1`." {
		t.Fatal(got)
	}
	all := "<!-- custos-example: file=preload.php -->\n<!-- custos-example: complete-project -->\n<!-- custos-example: style=yoda -->"
	two := "<!-- custos-example: option A=1 -->\n<!-- custos-example: option B=2 -->\n<!-- custos-example: option C=3 -->"
	if got := exampleSetup(two); got != "Reported with the options `A` set to `1`, `B` set to `2` and `C` set to `3`." {
		t.Errorf("options: %q", got)
	}
	if got := exampleSetup(all); got != "Reported in a file named `preload.php`, in a project whose Composer dependencies are all installed, with `comparisonStyle` set to `yoda`." {
		t.Fatal(got)
	}
}
