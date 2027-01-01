package catalogue

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// TestRewrittenLocals: a rule that judges a local by the literal assigned to
// it stays silent when anything may have replaced that value before the use,
// and only then: what another scope does to its own variable of that name
// says nothing. The value resolution decides both for every rule.
func TestRewrittenLocals(t *testing.T) {
	rules := map[string]struct{ bad, use string }{
		"ArrayChunkInvalidSize":                        {"0", `array_chunk([1, 2], $n);`},
		"FilteredListJsonShape":                        {"[0, 1]", `json_encode(array_filter($n));`},
		"GdJpegQualityOutsideSupportedRange":           {"-2", `imagejpeg($i, 'a.jpg', $n);`},
		"GdPngCompressionOutsideSupportedRange":        {"-2", `imagepng($i, 'a.png', $n);`},
		"IntdivZeroDivisor":                            {"0", `intdiv(9, $n);`},
		"IntlTwelveHourFieldUsedForTwentyFourHourTime": {"23", `$c->set(\IntlCalendar::FIELD_HOUR, $n);`},
		"InverseTrigInvalidRealDomain":                 {"-2", `acos($n);`},
		"JsonEncodeNonFiniteNumber":                    {"INF", `json_encode($n);`},
		"JsonForceObjectChangesNestedLists":            {"[[1, 2]]", `json_encode($n, JSON_FORCE_OBJECT);`},
		"JsonInvalidDepth":                             {"0", `json_encode([1], 0, $n);`},
		"SqliteBindingIndexZero":                       {"0", `$l->bindValue($n, 'ready');`},
		"SysvMessageSerializationMismatch":             {"0", `$q = msg_get_queue(1); if (msg_send($q, 1, 'abcdef', $n)) { msg_receive($q, 1, $type, 10, $message); }`},
		"SysvMessageExceedsReceiveCapacity":            {"5", `$q = msg_get_queue(1); if (msg_send($q, 1, 'abcdef', false)) { msg_receive($q, 1, $type, $n, $message, false); }`},
	}
	// BAD is the literal, which one increment makes valid, and USE the call
	// judged.
	reported := map[string]string{
		"plain":              `$n = BAD; USE`,
		"copy":               `$m = BAD; $n = $m; USE`,
		"other variable":     `$n = BAD; $m = 1; $m++; USE`,
		"closure's own":      `$n = BAD; $h = function () { $n = 1; $n++; foreach ([1] as $n) {} extract([]); }; USE`,
		"closure by value":   `$n = BAD; $h = function () use ($n) { $n = 5; }; $h(); USE`,
		"arrow function own": `$n = BAD; $h = fn ($n) => $n++; USE`,
	}
	silent := map[string]string{
		"increment":               `$n = BAD; $n++; USE`,
		"steps":                   `$n = BAD; --$n; $n++; $n++; USE`,
		"increment in expression": `$n = BAD; $g($n++); USE`,
		"increment of the source": `$m = BAD; $m++; $n = $m; USE`,
		"compound assignment":     `$n = BAD; $n .= $s; USE`,
		"conditional assignment":  `$n = BAD; if ($s) { $n = $s; } USE`,
		"loop step":               `$n = BAD; while ($g()) { $n++; } USE`,
		"for step":                `for ($n = BAD; $g(); $n++) { } USE`,
		"closure by reference":    `$n = BAD; $h = function () use (&$n) { $n = 5; }; $h(); USE`,
		"reference of the source": `$m = BAD; $h = function () use (&$m) { $m = 5; }; $h(); $n = $m; USE`,
		"foreach value":           `$n = BAD; foreach ($s as $n) { } USE`,
		"foreach key":             `$n = BAD; foreach ($s as $n => $v) { } USE`,
		"foreach list":            `$n = BAD; foreach ($s as [$n]) { } USE`,
		"foreach keyed list":      `$n = BAD; foreach ($s as ['k' => $n]) { } USE`,
		"foreach reference":       `$n = BAD; foreach ($s as &$n) { } USE`,
		"foreach over reference":  `$n = BAD; foreach ($n as &$v) { $v = 1; } USE`,
		"list":                    `$n = BAD; [$n] = $s; USE`,
		"list by reference":       `$n = BAD; [&$v] = $n; $v = 1; USE`,
		"catch":                   `$n = BAD; try { $g(); } catch (\Exception $n) { } USE`,
		"extract":                 `$n = BAD; extract($s); USE`,
		"reference assignment":    `$n = BAD; $v = &$n; $v = $s; USE`,
		"bound to a reference":    `$n = BAD; $n = &$s; USE`,
		"reference in an array":   `$n = BAD; $a = [&$n]; $a[0] = 1; USE`,
		"global":                  `$n = BAD; global $n; USE`,
		"static":                  `static $n = BAD; USE $n = 1;`,
		"variable variable":       `$n = BAD; $$s = 1; USE`,
		"reference parameter":     `$n = BAD; change($n); USE`,
		"unknown call":            `$n = BAD; $g($n); USE`,
		"settype":                 `$n = BAD; settype($n, 'string'); USE`,
		"include":                 `$n = BAD; include $s; USE`,
		"eval":                    `$n = BAD; eval($s); USE`,
		"unset":                   `$n = BAD; unset($n); USE`,
		"later in a loop":         `$n = BAD; while ($g()) { USE $n = $s; }`,
		"stepped in a loop":       `$n = BAD; while ($g()) { USE $n++; }`,
		"goto":                    `$n = BAD; again: USE $n++; if ($g()) { goto again; }`,
	}
	opt := syntax.Options{Version: phpversion.PHP85}
	for id, r := range rules {
		t.Run(id, func(t *testing.T) {
			e, err := analysis.NewEngine(All(), analysis.Config{PHP: phpversion.PHP85, Only: []string{id}})
			if err != nil {
				t.Fatal(err)
			}
			count := func(body string) int {
				body = strings.NewReplacer("BAD", r.bad, "USE", r.use).Replace(body)
				code := "<?php function change(&$n) { $n = 1; } function f(\\GdImage $i, \\SQLite3Stmt $l, \\IntlCalendar $c, callable $g, $s) { " + body + " }"
				f := syntax.Parse("locals.php", []byte(code), opt)
				if len(f.Errors) > 0 {
					t.Fatalf("%s: %v", body, f.Errors)
				}
				return len(e.Analyze(f))
			}
			for name, body := range reported {
				if got := count(body); got != 1 {
					t.Errorf("%s: %s: %d findings, want 1", id, name, got)
				}
			}
			for name, body := range silent {
				if got := count(body); got != 0 {
					t.Errorf("%s: %s: %d findings, want none", id, name, got)
				}
			}
		})
	}
}
