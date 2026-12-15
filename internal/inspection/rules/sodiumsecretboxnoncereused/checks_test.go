package sodiumsecretboxnoncereused

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

// TestChecks counts the findings on short sources.
func TestChecks(t *testing.T) {
	e := ruletest.Engine(t, New(), 0)
	for _, tc := range []struct {
		src  string
		want int
	}{
		{"\n$n = random_bytes(SODIUM_CRYPTO_SECRETBOX_NONCEBYTES); sodium_crypto_secretbox('alpha', $n, $k); sodium_crypto_secretbox('beta', $n, $k);\n", 1},
		{"\nsodium_crypto_secretbox('alpha', random_bytes(SODIUM_CRYPTO_SECRETBOX_NONCEBYTES), $k); sodium_crypto_secretbox('beta', random_bytes(SODIUM_CRYPTO_SECRETBOX_NONCEBYTES), $k);\n", 0},
		{"function f($k,$n){sodium_crypto_secretbox('a',$n,$k);sodium_crypto_secretbox('a',$n,$k);}", 0},
		{"function f($k,$n){sodium_crypto_secretbox('a',$n,$k);sodium_crypto_secretbox($m,$n,$k);}", 0},
		{"function f($k,$n){sodium_crypto_secretbox('a',$n,$k);$n=random_bytes(24);sodium_crypto_secretbox('b',$n,$k);}", 0},
		{"function f($k,$n){sodium_crypto_secretbox('a',$n,$k);$k=random_bytes(32);sodium_crypto_secretbox('b',$n,$k);}", 0},
		{"if(false){\n$n = random_bytes(SODIUM_CRYPTO_SECRETBOX_NONCEBYTES); sodium_crypto_secretbox('alpha', $n, $k); sodium_crypto_secretbox('beta', $n, $k);\n}", 0},
		{`function f($k,$n){sodium_crypto_secretbox('a',$n,$k);$cb=function()use(&$k){$k='changed';};$cb();sodium_crypto_secretbox('b',$n,$k);}`, 0}, // state escaped through a reference
	} {
		t.Run(tc.src, func(t *testing.T) {
			got := e.Analyze(syntax.Parse("check.php", []byte("<?php "+tc.src), syntax.Options{}))
			if len(got) != tc.want {
				t.Fatalf("got %d, want %d: %+v", len(got), tc.want, got)
			}
		})
	}
}

// Before PHP 7.2 the sodium functions do not exist and the rule stays silent.
func TestBeforeSodium(t *testing.T) {
	e := ruletest.Engine(t, New(), phpversion.PHP71)
	if got := e.Analyze(syntax.Parse("old.php", []byte("<?php $n=random_bytes(24);sodium_crypto_secretbox('a',$n,$k);sodium_crypto_secretbox('b',$n,$k);"), syntax.Options{})); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}
