package semanticquery

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/types"
	"github.com/janalis/custos/internal/testing/testbudget"
)

func TestNativeCallbackLiteralReachability(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want bool
	}{
		{"function f(){if(false){probe();}}", false},
		{"function f(){if(true){}else{probe();}}", false},
		{"function f(){return;probe();}", false},
		{"function f(){if($unknown){probe();}}", true},
		{"function f(){if(true){probe();}}", true},
		{"function f(){if(false){}else{probe();}}", true},
		{"probe();", true},
		{"function f(){if(0){probe();}}", false},
		{"function f(){if(1){}else{probe();}}", false},
		{"function f(){if(2){probe();}}", true},
		{"function f(){if(0.0){probe();}}", true},
		{"function f(){if(0 && $x){probe();}}", false},
		{"function f(){if((1 or $x)){}else{probe();}}", false},
		{"function f(){if(1 && $x){probe();}}", true},
		{"function f(){if($x . 1){probe();}}", true},
		{"function f(){return 0 && probe();}", false},
		{"function f(){return false || probe();}", true},
		{"function f(){return probe() && 0;}", true},
		{"function f(){return 1 + probe();}", true},
		{"function f(){if(0){probe(probe(0 && probe()));}}", false},
		{"function f(){if(1){}else{probe(probe());}}", false},
		{"function f(){if(1){probe(probe());}else{}}", true},
		{"function f(){return probe(probe(1 && probe()));}", true},
		{"function f(){if(0){$g = function () { probe(); };}}", true},
	} {
		t.Run(tc.src, func(t *testing.T) {
			f := syntax.Parse("reach.php", []byte("<?php "+tc.src), syntax.Options{})
			checked := false
			// Asked alone, then with what the other calls of the file
			// found, outermost first and innermost first.
			memo, cut := truths{}, cuts{}
			var calls []*syntax.FuncCall
			syntax.InspectFile(f, func(n syntax.Node) bool {
				if c, ok := n.(*syntax.FuncCall); ok {
					checked = true
					calls = append(calls, c)
					if got := nativeCallbackReachable(f, c, truths{}, cuts{}); got != tc.want {
						t.Fatalf("got %v, want %v", got, tc.want)
					}
					if got := nativeCallbackReachable(f, c, memo, cut); got != tc.want {
						t.Fatalf("shared: got %v, want %v", got, tc.want)
					}
				}
				return true
			})
			memo, cut = truths{}, cuts{}
			for _, c := range slices.Backward(calls) {
				if got := nativeCallbackReachable(f, c, memo, cut); got != tc.want {
					t.Fatalf("innermost first: got %v, want %v", got, tc.want)
				}
			}
			if !checked {
				t.Fatal("missing probe")
			}
		})
	}
}

func BenchmarkNativeCallbackReachable(b *testing.B) {
	f := syntax.Parse("reach.php", []byte("<?php function f($x){if($x){probe();}}"), syntax.Options{})
	var call *syntax.FuncCall
	syntax.InspectFile(f, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.FuncCall); ok {
			call = c
		}
		return true
	})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		nativeCallbackReachable(f, call, truths{}, cuts{})
	}
}

func TestAuditCurlMethodEscape(t *testing.T) {
	probeNative(t, "class Holder{function retain($h){}} $owner=new Holder();$h=curl_init('https://example.invalid');$owner->retain($h);probe($h);", func(ctx *analysis.Context, c *syntax.FuncCall) {
		if NativeCurlDefault(ctx, c, CallArgument(c.Args, 0, ""), "CURLOPT_RETURNTRANSFER") {
			t.Fatal("method escape preserved default proof")
		}
	})
}

func TestAuditFailureGuardsTrackReachingValue(t *testing.T) {
	for _, src := range []string{
		"$v=preg_replace('/x/','y','x');if($v!==null){$v=preg_replace('/x/','y','x');probe($v);}",
		"if(preg_replace('/x/','y','x')!==null){probe(preg_replace('/x/','y','x'));}",
	} {
		t.Run(src, func(t *testing.T) {
			probeNative(t, src, func(ctx *analysis.Context, c *syntax.FuncCall) {
				if NativeFailureExcluded(ctx, CallArgument(c.Args, 0, ""), types.Unknown, "null") {
					t.Fatal("old producer guard applied to new result")
				}
			})
		})
	}
}

// Asking about each call of a long condition costs its length: the truth
// of each operator, and whether it keeps what follows from running, is
// found once for all the calls below it, and stays right.
func TestNativeCallbackReachabilityOfLongConditions(t *testing.T) {
	for _, tc := range []struct {
		first string
		want  bool
	}{{"$x", true}, {"0", false}} {
		var spent [2]time.Duration
		for i, n := range []int{900, 3600} {
			var src strings.Builder
			src.WriteString("<?php function f($x){ if (" + tc.first)
			for j := range n {
				fmt.Fprintf(&src, " && f%d()", j)
			}
			src.WriteString(") {} }")
			f := syntax.Parse("reach.php", []byte(src.String()), syntax.Options{})
			memo, cut := truths{}, cuts{}
			start := testbudget.CPU()
			syntax.InspectFile(f, func(n syntax.Node) bool {
				if c, ok := n.(*syntax.FuncCall); ok && nativeCallbackReachable(f, c, memo, cut) != tc.want {
					t.Fatalf("%s: got %v", tc.first, !tc.want)
				}
				return true
			})
			spent[i] = testbudget.CPU() - start
		}
		if spent[1] > 8*(spent[0]+testbudget.Step)+testbudget.Of(20*time.Millisecond) {
			t.Errorf("%s: %v for the condition, %v for a quarter of it", tc.first, spent[1], spent[0])
		}
	}
}

// A call far below a constant condition is found cut off from it, by every
// call asked about first or last, and one below a live condition is not.
func TestNativeCallbackReachabilityFarBelowConstantConditions(t *testing.T) {
	for _, tc := range []struct {
		cond string
		want bool
	}{{"0", false}, {"1", true}} {
		var src strings.Builder
		src.WriteString("<?php function f($x){ if (" + tc.cond + ") { return g0()")
		for i := 1; i < 200; i++ {
			fmt.Fprintf(&src, " ?? g%d()", i)
		}
		src.WriteString("; } }")
		f := syntax.Parse("reach.php", []byte(src.String()), syntax.Options{})
		var calls []*syntax.FuncCall
		syntax.InspectFile(f, func(n syntax.Node) bool {
			if c, ok := n.(*syntax.FuncCall); ok {
				calls = append(calls, c)
			}
			return true
		})
		for _, order := range [][]*syntax.FuncCall{calls, slices.Collect(func(yield func(*syntax.FuncCall) bool) {
			for _, c := range slices.Backward(calls) {
				if !yield(c) {
					return
				}
			}
		})} {
			memo, cut := truths{}, cuts{}
			for _, c := range order {
				if got := nativeCallbackReachable(f, c, memo, cut); got != tc.want {
					t.Fatalf("if (%s): call at %d: got %v", tc.cond, c.Span().Start, got)
				}
			}
		}
	}
}
