package phpexample

import (
	"bytes"
	"strings"
	"testing"

	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestMarkdownFences(t *testing.T) {
	source := []byte("Intro\n```php{2}\n<?php\nfunction x(){return 1;}\n```\n\n  ```php [After fix]\n  function x(){return 1;}\n  ```\n")
	output := Markdown(source, 0)
	for _, want := range []string{"```php{3,4,5,6}", "function x()\n{", "  function x()\n  {\n      return 1;\n  }"} {
		if !strings.Contains(string(output), want) {
			t.Fatal(want, string(output))
		}
	}
	if !bytes.Equal(output, Markdown(output, 0)) {
		t.Fatal("Markdown presentation is not idempotent", string(output))
	}
	for _, source := range []string{"```php\nfunction x(){}", "```phpt\nraw\n```\n", "```json\n{}\n```\n", "```php{999}\nf();\n```\n"} {
		if output := Markdown([]byte(source), 0); string(output) != source {
			t.Fatal(source, string(output))
		}
	}
}

func TestMarkdownExceptions(t *testing.T) {
	preserve := "<!-- custos-example: preserve -->\n```php\nfunction x(){}\n```\n"
	if got := Markdown([]byte(preserve), 0); string(got) != preserve {
		t.Fatal(string(got))
	}
	source := "<!-- custos-example: preserve -->\n```php [Before]\nfunction x(){}\n```\n```php [After fix]\nfunction x(){}\n```\n"
	output := string(Markdown([]byte(source), 0))
	if !strings.Contains(output, "```php [Before]\nfunction x(){}") || !strings.Contains(output, "```php [After fix]\nfunction x()\n{\n}") {
		t.Fatal(output)
	}
	old := "<!-- custos-example: php=5.3 -->\n```php\n$a=array(1,2);\n```\n"
	if output := string(Markdown([]byte(old), phpversion.PHP84)); !strings.Contains(output, "array(1, 2)") {
		t.Fatal(output)
	}
	bad := "<!-- custos-example: php=invalid -->\n```php\nf();\n```\n"
	if output := Markdown([]byte(bad), 0); !bytes.Contains(output, []byte("f();")) {
		t.Fatal(string(output))
	}
}

func TestHighlightRangeValidation(t *testing.T) {
	for _, fence := range []string{"```php{0}", "```php{2-1}", "```php{1-2-3}", "```php{1-99}", "```php{1- }", "```php{ }"} {
		if _, ok := highlightRanges([]byte("a\nb\n"), fence); ok {
			t.Fatal(fence)
		}
	}
	ranges, ok := highlightRanges([]byte("a\nb\nc"), "```php{1,2-3}")
	if !ok || len(ranges) != 2 || lineMarks([]byte("a\nb\nc"), ranges) != "{1,2,3}" {
		t.Fatal(ranges, ok)
	}
}

func TestOpaqueAndAlternateFences(t *testing.T) {
	opaque := "````markdown\n```php\nfunction x(){}\n```\n````\n"
	if got := Markdown([]byte(opaque), 0); string(got) != opaque {
		t.Fatal(string(got))
	}
	alternate := "~~~PHP\nfunction x(){}\n~~~\n"
	if got := Markdown([]byte(alternate), 0); !bytes.Contains(got, []byte("function x()\n{")) {
		t.Fatal(string(got))
	}
	for _, line := range []string{"plain", "`php", "~~php"} {
		if _, _, _, ok := fence(line); ok {
			t.Fatal(line)
		}
	}
}
