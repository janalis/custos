package format

import (
	"math/rand/v2"
	"sort"
	"strings"
	"testing"
)

// apply replays changes on src.
func apply(src []byte, changes []Change) []byte {
	cs := append([]Change(nil), changes...)
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].Start < cs[j].Start })
	var out []byte
	pos := uint32(0)
	for _, c := range cs {
		if c.Report {
			continue
		}
		out = append(out, src[pos:c.Start]...)
		out = append(out, c.New...)
		pos = c.End
	}
	return append(out, src[pos:]...)
}

func TestComposeReplays(t *testing.T) {
	src := []byte("abcdef")
	// first: "abcdef" -> "aXcdf" (b->X, delete e), second: "aXcdf" -> "aXYcd!f"
	first := []Change{{Rule: "r1", Start: 1, End: 2, New: "X"}, {Rule: "r2", Start: 4, End: 5, New: ""}}
	mid := apply(src, first)
	second := []Change{{Rule: "r3", Start: 2, End: 2, New: "Y"}, {Rule: "r4", Start: 4, End: 4, New: "!"}}
	out := apply(mid, second)
	got := apply(src, compose(first, second, out))
	if string(got) != string(out) {
		t.Fatalf("compose replays %q, want %q (mid %q)", got, out, mid)
	}
}

// randomEdits returns sorted edits of a text of n bytes that never
// overlap; some insert, some delete and some touch the previous one.
func randomEdits(r *rand.Rand, n int) []Change {
	var cs []Change
	for pos := 0; pos < n; {
		start := pos + r.IntN(4)
		if start > n {
			break
		}
		end := min(start+r.IntN(3), n)
		cs = append(cs, Change{Rule: "r", Start: uint32(start), End: uint32(end), New: strings.Repeat("x", r.IntN(3))})
		pos = end
		if start == end {
			pos++ // one insertion per offset
		}
	}
	return cs
}

func TestComposeReplaysRandomEdits(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 2000 {
		src := []byte(strings.Repeat("abcdefghij", 1+r.IntN(4)))
		first := randomEdits(r, len(src))
		mid := apply(src, first)
		second := randomEdits(r, len(mid))
		out := apply(mid, second)
		if got := apply(src, compose(first, second, out)); string(got) != string(out) {
			t.Fatalf("compose replays %q, want %q\nfirst %+v\nsecond %+v", got, out, first, second)
		}
	}
}

// BenchmarkCompose composes two passes of many edits, as in a large file
// both passes change throughout.
func BenchmarkCompose(b *testing.B) {
	r := rand.New(rand.NewPCG(1, 2))
	src := []byte(strings.Repeat("abcdefghij", 20000))
	first := randomEdits(r, len(src))
	mid := apply(src, first)
	second := randomEdits(r, len(mid))
	out := apply(mid, second)
	b.ReportAllocs()
	for b.Loop() {
		compose(first, second, out)
	}
}
