package catalogue

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// TestImportedLocals: every decision about a local's value agrees on the
// calls that may replace it under a name chosen at run time. Each source
// reports with nothing in place of IMPORT (the control), and stays silent
// whichever builtin imports the variables. mb_parse_str() once counted in
// some of these places only.
func TestImportedLocals(t *testing.T) {
	sources := map[string]string{
		"ArrayChunkInvalidSize":                 `function f(array $a, $s) { $n = 0; IMPORT return array_chunk($a, $n); }`,
		"CompactArguments":                      `function f($s) { IMPORT return compact('name'); }`,
		"ExhaustedGeneratorReused":              `function gen() { yield 1; } function f($s) { $g = gen(); iterator_to_array($g); IMPORT foreach ($g as $v) {} }`,
		"FractionalModuloOperand":               `function f(int $n, $s) { $w = 0.5; IMPORT return $n % $w; }`,
		"GdJpegQualityOutsideSupportedRange":    `function f($i, $p, $s) { $q = 101; IMPORT imagejpeg($i, $p, $q); }`,
		"GetTypeMissUse":                        `function f($v, $s) { $t = 'array'; IMPORT return gettype($v) === $t; }`,
		"HashContextUsedAfterFinalization":      `function f($s) { $h = hash_init('sha256'); hash_final($h); IMPORT hash_update($h, 'x'); }`,
		"IntdivZeroDivisor":                     `function f($s) { $n = 0; IMPORT return intdiv(9, $n); }`,
		"IssetArgumentExistence":                `function f($s) { IMPORT return isset($name); }`,
		"JsonInvalidDepth":                      `function f($x, $s) { $n = 0; IMPORT return json_encode($x, 0, $n); }`,
		"MemberAccessOnNonObject":               `function f($s) { $a = [1]; IMPORT return $a->foo(); }`,
		"SignalWaitFailureAcceptedAsSignal":     `function f($set, $s) { if ($r = pcntl_sigwaitinfo($set)) { IMPORT handle($r); } }`,
		"SodiumSecretboxNonceReused":            `function f(string $key, $s) { $n = random_bytes(24); sodium_crypto_secretbox('invoice', $n, $key); IMPORT sodium_crypto_secretbox('receipt', $n, $key); }`,
		"RangeZeroStep":                         `function f($s) { $n = 0; IMPORT return range(1, 5, $n); }`,
		"GdPngCompressionOutsideSupportedRange": `function f($i, $p, $s) { $q = 50; IMPORT imagepng($i, $p, $q); }`,
	}
	for id, src := range sources {
		t.Run(id, func(t *testing.T) {
			e, err := analysis.NewEngine(All(), analysis.Config{PHP: phpversion.PHP74, Only: []string{id}})
			if err != nil {
				t.Fatal(err)
			}
			count := func(statement string) int {
				code := "<?php " + strings.Replace(src, "IMPORT", statement, 1)
				return len(e.Analyze(syntax.Parse("imports.php", []byte(code), syntax.Options{Version: phpversion.PHP74})))
			}
			if count("") == 0 {
				t.Fatal("the control reports nothing")
			}
			for _, call := range []string{"extract($s);", "parse_str($s);", "mb_parse_str($s);", `\MB_Parse_Str($s);`} {
				if got := count(call); got != 0 {
					t.Errorf("%s: %d findings, want none", call, got)
				}
			}
		})
	}
}
