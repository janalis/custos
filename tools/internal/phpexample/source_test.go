package phpexample

import (
	"bytes"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/format"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestSourceAndRanges(t *testing.T) {
	source := []byte("<?php\nfunction answer(){return 1;}\n")
	start := strings.Index(string(source), "return")
	output, ranges := Source(source, 0, []syntax.Span{{Start: uint32(start), End: uint32(start + len("return 1;"))}, {Start: uint32(start), End: uint32(start)}})
	if !strings.Contains(string(output), "function answer()\n{\n    return 1;\n}") {
		t.Fatal(string(output))
	}
	if string(output[ranges[0].Start:ranges[0].End]) != "return 1;" || ranges[1].Start != ranges[1].End {
		t.Fatal(ranges, string(output))
	}
	first, last := Lines(output, ranges[0])
	if first != 5 || last != 5 {
		t.Fatal(first, last)
	}
	again, mapped := Source(output, 0, ranges)
	if !bytes.Equal(output, again) || mapped[0] != ranges[0] {
		t.Fatal("non-idempotent presentation", string(again), mapped)
	}
	snippet, _ := Source([]byte("function answer(){return 1;}\n"), 0, nil)
	if bytes.Contains(snippet, []byte("<?php")) || !bytes.HasPrefix(snippet, []byte("function answer()\n{")) {
		t.Fatal(string(snippet))
	}
}

func TestSourceExceptionsAndVersions(t *testing.T) {
	for _, source := range []string{"", "\n\n", "<?php broken(", "<?php\n// @custos-format-ignore\nfunction x(){}\n"} {
		output, ranges := Source([]byte(source), phpversion.PHP84, []syntax.Span{{Start: 0, End: 0}})
		if string(output) != source || len(ranges) != 1 {
			t.Fatal(source, string(output), ranges)
		}
	}
	source := []byte("<?php\n$a=array(1,2);\n")
	old, _ := Source(source, phpversion.PHP53, nil)
	if !bytes.Contains(old, []byte("array(1, 2)")) {
		t.Fatal(string(old))
	}
	if Version("5.3", "") != phpversion.PHP53 || Version("", "5.6") != phpversion.PHP56 || Version("wrong", "") != phpversion.Max {
		t.Fatal("version selection")
	}

	if first, last := Lines([]byte("abc"), syntax.Span{Start: 99, End: 99}); first != 1 || last != 1 {
		t.Fatal(first, last)
	}
}

func TestPositionMappingBoundaries(t *testing.T) {
	changes := []format.Change{{Report: true}, {Start: 1, End: 1, New: "\n"}, {Start: 3, End: 5, New: "  "}}
	for _, tt := range []struct {
		offset int
		right  bool
		want   int
	}{{0, true, 0}, {1, true, 2}, {1, false, 1}, {2, true, 3}, {3, true, 4}, {4, true, 6}, {4, false, 4}, {5, false, 6}} {
		if got := position(tt.offset, tt.right, changes); got != tt.want {
			t.Fatal(tt, got)
		}
	}
	if clamp(-1, 3) != 0 || clamp(4, 3) != 3 {
		t.Fatal("range clamping")
	}
}

func TestMarkedConstructsAndImportsStayIntact(t *testing.T) {
	source := []byte("<?php\nuse Zoo\\Last as Last;\nuse App\\First;\nfunction f(){list($a,$b)=array(1,2);}\n")
	start := strings.Index(string(source), "as Last") + 3
	output, ranges := Source(source, phpversion.PHP84, []syntax.Span{{Start: uint32(start), End: uint32(start + 4)}})
	for _, want := range []string{"use Zoo\\Last as Last;\nuse App\\First;", "function f()\n{", "list($a, $b) = array(1, 2);"} {
		if !strings.Contains(string(output), want) {
			t.Fatal(want, string(output))
		}
	}
	if string(output[ranges[0].Start:ranges[0].End]) != "Last" {
		t.Fatal(ranges, string(output))
	}
	modern, _ := Source(source, phpversion.PHP84, nil)
	if strings.Contains(string(modern), "list(") || strings.Contains(string(modern), "array(") {
		t.Fatal("ordinary examples did not use Symfony syntax", string(modern))
	}
}

func TestLayoutKeepsConstructs(t *testing.T) {
	got := string(Layout([]byte("<?php\nfunction f(){return $a<>NULL ? array() : list($b)=$c;}\n"), phpversion.PHP84))
	if want := "<?php\n\nfunction f()\n{\n    return $a <> NULL ? array() : list($b) = $c;\n}\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
