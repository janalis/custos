package conformance

import "testing"

func TestSameTokens(t *testing.T) {
	laidOut := "<?php\n\nif ($a) {\n    unset(\n        $b,\n        $c\n    );\n} // done  here\n$s = \"Hello $name\";\n"
	for _, c := range []struct {
		other, php string
		want       bool
	}{
		{"<?php\nif ($a) {unset($b,$c);} // done here\n$s = \"Hello $name\";", "", true},
		{"<?php\nif ($a) {unset($b,$c);} // done here\n$s = \"Hello $name\";", "7.4", true},
		{"<?php\nif ($a) {unset($b, $c, );} // done here\n$s = \"Hello $name\";", "", false},
		{"<?php\nif ($a) {unset($b,$c);} // done there\n$s = \"Hello $name\";", "", false},
		{"<?php\nif ($a) {unset($b,$c);} // done here\n$s = \"Hello$name\";", "", false},
	} {
		if got := sameTokens([]byte(laidOut), []byte(c.other), c.php); got != c.want {
			t.Errorf("sameTokens(%q, %q) = %t, want %t", c.other, c.php, got, c.want)
		}
	}
	// #[ opens an attribute from PHP 8.0 and a comment before it.
	attr, split := []byte("<?php\n#[A] function f() {}\n"), []byte("<?php\n#[A]\nfunction f() {}\n")
	if !sameTokens(attr, split, "8.0") || sameTokens(attr, split, "7.4") {
		t.Error("the attribute line must compare by the example's PHP version")
	}
}
