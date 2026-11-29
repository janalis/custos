package regexcost

import (
	"strings"
	"testing"
)

func TestRestartSubset(t *testing.T) {
	for _, s := range []string{`/([A-Z]+)([A-Z][a-z])/`, `/(\p{Lu}+)(\p{Lu}\p{Ll})/u`, `~(?:[a-z]+)[a-z][A-Z]~`, `#([A-Z])+[A-Z]a#`, `%[A-Z]+Ba%`, `/a+aA/`, `/A+[A-Z]a/`, `/a+[a-z]A/`} {
		if !RestartOverlap(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"", "aa", "abc", `/a+bA/`, "//u", "/a/", "/[A-Z]+[A-Z][a-z]/i", "/[A-Z]+[A-Z][a-z]/uu", "/[A-Z]+[A-Z][a-z]/x", "/[A-Z]+[A-Z][a-z]", `/\p{Lu}+\p{Lu}\p{Ll}/`, `/^[A-Z]+[A-Z][a-z]/`, `/[A-Z]++[A-Z][a-z]/`, `/[A-Z]+?[A-Z][a-z]/`, `/(?>[A-Z]+)[A-Z][a-z]/`, `/[A-Z]{2,}[A-Z][a-z]/`, `/[A-Z]+[A-Z][A-Z]/`, `/[A-Z]+[a-z][A-Z]/`, `/[A-Z]+[A-Z]+[a-z]/`, `/([A-Z]+)([A-Z][a-z])/uD`, `/[A-Z]+[A-Z][a-z]|x/`, `/([A-Z]+)\1[a-z]/`, `/(?R)[A-Z]+[A-Z][a-z]/`, `/x[A-Z]+[A-Z][a-z]/`, `/([A-Z]+[A-Z])+[a-z]/`, `/([A-Z]+)+[A-Z][a-z]/`, `/()[A-Z]+[A-Z][a-z]/`, `/([A-Z]+[A-Z][a-z]/`, `/[A-Z]+[A-Z][a-z])/`, strings.Repeat("x", 4097), "/" + strings.Repeat("(", 10) + "[A-Z]+[A-Z][a-z]" + strings.Repeat(")", 10) + "/", "/" + strings.Repeat("[A-Z]", 130) + "/"} {
		if RestartOverlap(s) {
			t.Fatal(s)
		}
	}
}

func BenchmarkRestartSubset(b *testing.B) {
	for b.Loop() {
		RestartOverlap(`/([A-Z]+)([A-Z][a-z])/`)
	}
}
