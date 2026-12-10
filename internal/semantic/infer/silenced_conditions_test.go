package infer_test

import "testing"

// A comparison of an operand silenced with `@` narrows as the comparison of
// the operand does: `@` leaves the value as it is.
func TestSilencedOperandsNarrow(t *testing.T) {
	const head = `<?php class A {} function f(?A $a, ?A $b) { `
	cases := []struct {
		name, body, want string
	}{
		{"silenced operand", `if (@$a !== null) { t('v', $a); } }`, `\A`},
		{"silenced operand on the right", `if (null !== @$a) { t('v', $a); } }`, `\A`},
		{"silenced operand, else", `if (@$a === null) { } else { t('v', $a); } }`, `\A`},
		{"silenced test compared with true", `if (@($a === null) !== true) { t('v', $a); } }`, `\A`},
		{"silenced operand of a correlated exit", `if ($a === null && @$b === null) { return; } if ($b === null) { t('v', $a); } }`, `\A`},
		// Not proven.
		{"silenced operand, null branch", `if (@$a === null) { t('v', $a); } }`, `null`},
		{"silenced operand loosely compared", `if (@$a == false) { } else { t('v', $a); } }`, `\A`},
		{"silenced test compared loosely with true", `if (@($a !== null) != true) { } else { t('v', $a); } }`, `\A`},
		{"silenced operand of another value", `if (@$b !== null) { t('v', $a); } }`, `\A|null`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			native, proven := provenProbe(t, head+c.body)
			if native != c.want || proven != c.want {
				t.Errorf("native %s, proven %s; want %s", native, proven, c.want)
			}
		})
	}
}
