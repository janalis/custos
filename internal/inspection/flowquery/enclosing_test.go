package flowquery

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/testbudget"
)

// The values of each part of a long `??` chain are found without each of
// its variables climbing the chain to its function again.
func TestValuesOfLongChains(t *testing.T) {
	var src strings.Builder
	src.WriteString("<?php function f() { $a = 'x'; $q = $a")
	for i := range 1900 {
		fmt.Fprintf(&src, " ?? $b%d", i)
	}
	src.WriteString("; } $a = 'top'; probe($a);")
	f := syntax.Parse("chain.php", []byte(src.String()), syntax.Options{})
	if len(f.Errors) != 0 {
		t.Fatal(f.Errors)
	}
	var parts []syntax.Expr
	var outside *syntax.Variable
	syntax.InspectFile(f, func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.Binary:
			parts = append(parts, x)
		case *syntax.Variable:
			if x.Name == "a" && syntax.EnclosingFuncLike(x) == nil {
				outside = x
			}
		}
		return true
	})
	runtime.GC()
	start := testbudget.CPU()
	for i := 0; i < len(parts); i += 10 {
		if _, known := PossibleValuesKnown(f, parts[i]); !known {
			t.Fatal("unknown values")
		}
	}
	if d := testbudget.CPU() - start; d > testbudget.Of(300*time.Millisecond) {
		t.Errorf("found in %v", d)
	}
	vals, known := PossibleValuesKnown(f, parts[0])
	if !known || len(vals) != 1 {
		t.Fatalf("whole chain: %v %v", vals, known)
	}
	if literal, ok := vals[0].(*syntax.Literal); !ok || literal.Raw != "'x'" {
		t.Errorf("whole chain: %v", vals)
	}
	// Top-level code holds no function to read assignments from.
	if vals, known := PossibleValuesKnown(f, outside); !known || len(vals) != 0 {
		t.Errorf("top-level variable: %v %v", vals, known)
	}
}
