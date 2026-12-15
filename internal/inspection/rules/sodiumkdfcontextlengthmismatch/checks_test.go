package sodiumkdfcontextlengthmismatch

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

// TestChecks counts the findings on short sources.
func TestChecks(t *testing.T) {
	e := ruletest.Engine(t, New(), 0)
	for _, tc := range []struct {
		src  string
		want int
	}{
		{"\nsodium_crypto_kdf_derive_from_key(32, 2, 'short', $key);\n", 1},
		{"\nsodium_crypto_kdf_derive_from_key(32, 2, 'APPKEY01', $key);\n", 0},
		{"sodium_crypto_kdf_derive_from_key(32,1,str_repeat('x',7),$k);", 1},
		{"sodium_crypto_kdf_derive_from_key(32,1,$c,$k);", 0},
		{"if(false){\nsodium_crypto_kdf_derive_from_key(32, 2, 'short', $key);\n}", 0},
	} {
		t.Run(tc.src, func(t *testing.T) {
			got := e.Analyze(syntax.Parse("check.php", []byte("<?php "+tc.src), syntax.Options{}))
			if len(got) != tc.want {
				t.Fatalf("got %d, want %d: %+v", len(got), tc.want, got)
			}
		})
	}
}
