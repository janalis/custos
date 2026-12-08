package flow

import (
	"fmt"
	"strings"
	"testing"
)

// pinnedBranches tests request data against literals in both operand
// orders, nested and in loops, so every join meets a pinned binding.
func pinnedBranches(n int) string {
	var src strings.Builder
	src.WriteString("function f($c){ $x=$_GET['x']; $y=g();")
	for i := range n {
		switch i % 4 {
		case 0:
			fmt.Fprintf(&src, "if($x === 'a%d'){ $m = $c ? 1 : 2; }", i)
		case 1:
			fmt.Fprintf(&src, "if('a%d' === $y){ if($y === 'b%d'){ h(); } }", i, i)
		case 2:
			fmt.Fprintf(&src, "while(c()){ if(%d === $x){ h(); } }", i)
		default:
			fmt.Fprintf(&src, "if($x !== 'a%d'){ h(); } elseif($y === %d){ h(); }", i, i)
		}
	}
	src.WriteString("probe($x); return $y;}")
	return src.String()
}

func BenchmarkPinnedBranches(b *testing.B) {
	e, f := environment(b, pinnedBranches(120), nil)
	x := argument(callsNamed(f, "probe")[0])
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if !New(f, e.types, nil, Options{}).Tainted(x, Shell) {
			b.Fatal("request data lost")
		}
	}
}
