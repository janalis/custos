package repeatedwindowbitwisexor

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func reported(t testing.TB, src string) {
	t.Helper()
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatalf("%s %+v", src, got)
	}
}

func TestScopes(t *testing.T) {
	for _, src := range []string{original, strings.Replace(original, "function windows", "class Worker{public function windows", 1) + "}", strings.Replace(original, "function windows", "$fn=function", 1) + ";", strings.Replace(original, "<?php ", "<?php declare(strict_types=1); ", 1)} {
		reported(t, src)
	}
	for _, capture := range []string{"&$other", "$i", "$values", "$width", "$result", "$mask", "$value"} {
		src := strings.Replace(original, "function windows", "$fn=function", 1) + ";"
		src = strings.Replace(src, "){", ")use("+capture+"){", 1)
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("capture.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	src := strings.Replace(original, "function windows", "$fn=function", 1) + ";"
	reported(t, strings.Replace(src, "){", ")use($other){", 1))
	astquery.FunctionParts(syntax.ParseBest("plain.php", []byte("<?php 1;"), syntax.Options{}))
}
