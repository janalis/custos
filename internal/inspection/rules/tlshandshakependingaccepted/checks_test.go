package tlshandshakependingaccepted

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
		{"\nif (stream_set_blocking($s, false)) { if (stream_socket_enable_crypto($s, true, STREAM_CRYPTO_METHOD_TLS_CLIENT) !== false) { fwrite($s, $secret); } }\n", 1},
		{"\nif (stream_socket_enable_crypto($s, true, STREAM_CRYPTO_METHOD_TLS_CLIENT) === true) { fwrite($s, $secret); }\n", 0},
		{"if(stream_set_blocking($s,false)){if(stream_socket_enable_crypto($s,true,STREAM_CRYPTO_METHOD_TLS_CLIENT)!==false){echo 'ok';}}", 0},
		{"stream_set_blocking($s,false);if(stream_socket_enable_crypto($s,true,STREAM_CRYPTO_METHOD_TLS_CLIENT)!==false){fwrite($s,'x');}", 0},
		{"if(stream_set_blocking($s,true)){if(stream_socket_enable_crypto($s,true,STREAM_CRYPTO_METHOD_TLS_CLIENT)!==false){fwrite($s,'x');}}", 0},
		{"if(false){\nif (stream_set_blocking($s, false)) { if (stream_socket_enable_crypto($s, true, STREAM_CRYPTO_METHOD_TLS_CLIENT) !== false) { fwrite($s, $secret); } }\n}", 0},
		{"$ok=stream_socket_enable_crypto($s,true,STREAM_CRYPTO_METHOD_TLS_CLIENT)!==false;", 0},
		{"function f($s){if(!stream_set_blocking($s,false)){return;}if(stream_socket_enable_crypto($s,true)!==false){a: fwrite($s,'x'); goto a;}}", 1},
	} {
		t.Run(tc.src, func(t *testing.T) {
			got := e.Analyze(syntax.Parse("check.php", []byte("<?php "+tc.src), syntax.Options{}))
			if len(got) != tc.want {
				t.Fatalf("got %d, want %d: %+v", len(got), tc.want, got)
			}
		})
	}
}
