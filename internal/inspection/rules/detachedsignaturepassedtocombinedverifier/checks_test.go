package detachedsignaturepassedtocombinedverifier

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
		{"\n$sig = sodium_crypto_sign_detached($message, $secret); sodium_crypto_sign_open($sig, $public);\n", 1},
		{"\n$sig = sodium_crypto_sign_detached($message, $secret); sodium_crypto_sign_verify_detached($sig, $message, $public);\n", 0},
		{"$s=sodium_crypto_sign_detached($m,$k);sodium_crypto_sign_open($s.$m,$p);", 0},
		{"sodium_crypto_sign_open($s,$p);", 0},
		{"if(false){\n$sig = sodium_crypto_sign_detached($message, $secret); sodium_crypto_sign_open($sig, $public);\n}", 0},
	} {
		t.Run(tc.src, func(t *testing.T) {
			got := e.Analyze(syntax.Parse("check.php", []byte("<?php "+tc.src), syntax.Options{}))
			if len(got) != tc.want {
				t.Fatalf("got %d, want %d: %+v", len(got), tc.want, got)
			}
		})
	}
}
