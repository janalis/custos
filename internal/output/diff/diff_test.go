package diff

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
)

func TestUnified(t *testing.T) {
	old := "a\nb\nc\nd\ne\nf\ng\n"
	nw := "a\nb\nC\nd\ne\nf\ng\nh\n"
	got := Unified("x.php", old, nw, 1)
	want := "--- a/x.php\n+++ b/x.php\n@@ -2,3 +2,3 @@\n b\n-c\n+C\n d\n@@ -7,1 +7,2 @@\n g\n+h\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	if Unified("x", "same", "same", 3) != "" {
		t.Fatal("equal texts must give empty diff")
	}
}

func TestUnifiedEdges(t *testing.T) {
	// Empty old text, change at the start (context clipped), no final newline.
	got := Unified("x", "", "a\nb", 3)
	want := "--- a/x\n+++ b/x\n@@ -0,0 +1,2 @@\n+a\n+b\n\\ No newline at end of file\n"
	if got != want {
		t.Fatalf("got:\n%q\nwant:\n%q", got, want)
	}
	got = Unified("x", "a\nb\n", "a\nc\n", 3)
	want = "--- a/x\n+++ b/x\n@@ -1,2 +1,2 @@\n a\n-b\n+c\n"
	if got != want {
		t.Fatalf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestUnifiedEmptyRanges(t *testing.T) {
	// Without context, pure deletions and insertions have an empty range
	// that names the preceding line (as diff -U0).
	if got, want := Unified("x", "a\nb\nc\n", "a\nc\n", 0), "--- a/x\n+++ b/x\n@@ -2,1 +1,0 @@\n-b\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if got, want := Unified("x", "a\nc\n", "a\nb\nc\n", 0), "--- a/x\n+++ b/x\n@@ -1,0 +2,1 @@\n+b\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestUnifiedMergesCloseHunks(t *testing.T) {
	// Two changes separated by no more than 2*context equal lines share a hunk.
	got := Unified("x", "a\nb\nc\nd\ne\n", "a\nB\nc\nD\ne\n", 1)
	want := "--- a/x\n+++ b/x\n@@ -1,5 +1,5 @@\n a\n-b\n+B\n c\n-d\n+D\n e\n"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestUnifiedAbsolutePath(t *testing.T) {
	got := Unified("/tmp/p/x.php", "a\n", "b\n", 3)
	want := "--- a/tmp/p/x.php\n+++ b/tmp/p/x.php\n@@ -1,1 +1,1 @@\n-a\n+b\n"
	if got != want {
		t.Fatalf("got:\n%q\nwant:\n%q", got, want)
	}
}

func applyEdits(text string, edits []Edit) string {
	for i := len(edits) - 1; i >= 0; i-- {
		text = text[:edits[i].Start] + edits[i].Text + text[edits[i].End:]
	}
	return text
}

func TestEdits(t *testing.T) {
	long := strings.Repeat("x\n", maxEditLines)
	for _, tc := range []struct {
		old, new string
		edits    int
	}{
		{"a\nb\nc\n", "a\nb\nc\n", 0},
		{"", "a\n", 1},
		{"a\n", "", 1},
		{"a\nb\nc\nd\ne\n", "a\nB\nc\nD\ne\n", 2},
		{"a\nb\nc\n", "a\nc\n", 1},
		{"a\nc", "a\nb\nc", 1},
		{"a\n" + long + "z\n", "a\n" + strings.Repeat("y\n", maxEditLines) + "z\n", 1},
	} {
		edits := Edits(tc.old, tc.new)
		if len(edits) != tc.edits || applyEdits(tc.old, edits) != tc.new {
			t.Fatalf("%q -> %q: %+v", tc.old, tc.new, edits)
		}
	}
}

// Past maxEditLines changed lines, what lies between the first and the last
// difference is one hunk, which still turns the old text into the new.
func TestUnifiedReplacesLargeDifferences(t *testing.T) {
	lines := func(prefix string, n int) string {
		var b strings.Builder
		for i := range n {
			fmt.Fprintf(&b, "%s%d\n", prefix, i)
		}
		return b.String()
	}
	const n = maxEditLines
	got := Unified("x", "a\nb\n"+lines("old", n)+"y\nz\n", "a\nb\n"+lines("new", n)+"y\nz\n", 1)
	want := fmt.Sprintf("--- a/x\n+++ b/x\n@@ -2,%[1]d +2,%[1]d @@\n b\n", n+2) +
		strings.ReplaceAll(lines("old", n), "old", "-old") + strings.ReplaceAll(lines("new", n), "new", "+new") + " y\n"
	if got != want {
		t.Errorf("replaced: %.300s", got)
	}
	// One text ends where the other goes on.
	got = Unified("x", "a\n", "a\n"+lines("new", n+1), 0)
	want = fmt.Sprintf("--- a/x\n+++ b/x\n@@ -1,0 +2,%d @@\n", n+1) + strings.ReplaceAll(lines("new", n+1), "new", "+new")
	if got != want {
		t.Errorf("added: %.300s", got)
	}
}

// The search keeps one entry per diagonal a step could reach, not one per
// line of both texts: 2,000 changed lines took 250 MB.
func TestUnifiedMemory(t *testing.T) {
	var before, after strings.Builder
	for i := range 20000 {
		fmt.Fprintf(&before, "line %d\n", i)
		if i%20 == 0 {
			fmt.Fprintf(&after, "changed %d\n", i)
		} else {
			fmt.Fprintf(&after, "line %d\n", i)
		}
	}
	var from, to runtime.MemStats
	runtime.ReadMemStats(&from)
	out := Unified("x", before.String(), after.String(), 3)
	runtime.ReadMemStats(&to)
	if n := strings.Count(out, "\n+changed"); n != 1000 {
		t.Fatalf("%d changes", n)
	}
	if mb := (to.TotalAlloc - from.TotalAlloc) >> 20; mb > 32 {
		t.Errorf("allocated %d MB", mb)
	}
}
