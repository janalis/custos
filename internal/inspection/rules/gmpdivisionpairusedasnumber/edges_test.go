package gmpdivisionpairusedasnumber

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestEdges(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   int
	}{
		{"gmp_add('2',gmp_div_qr('3','2'));", 1},
		{"$p=gmp_div_qr('3','2');gmp_strval($p);", 1},
		{"gmp_strval(gmp_div_qr('3','2')[0]);", 0},
		{"gmp_abs(gmp_div_qr('3','2'));", 1},
		{"$p=gmp_div_qr(10,3);gmp_pow($p,2);", 1},
		{"gmp_pow(num: gmp_div_qr(10,3), exponent: 2);", 1},
		{"gmp_pow(exponent: 2, num: gmp_div_qr(10,3));", 1},
		{"gmp_pow(gmp_div_qr(10,3)[0],2);", 0},
		{"gmp_pow(2,gmp_div_qr(10,3));", 0},
		{"gmp_intval(gmp_div_qr(10,3));", 1},
		{"strlen('2');", 0},
		{"gmp_strval($x);", 0},
	} {
		t.Run(tc.source, func(t *testing.T) {
			e := ruletest.Engine(t, New(), 0)
			got := e.Analyze(syntax.Parse("edge.php", []byte("<?php "+tc.source), syntax.Options{}))
			if len(got) != tc.want {
				t.Fatalf("got %d want %d: %+v", len(got), tc.want, got)
			}
		})
	}
}
