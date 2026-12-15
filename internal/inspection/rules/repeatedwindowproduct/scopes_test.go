package repeatedwindowproduct

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestScopesAndObservers(t *testing.T) {
	for _, src := range []string{original, strings.Replace(original, "function windows", "class Worker{public function windows", 1) + "}", strings.Replace(original, "function windows", "$fn=function", 1) + ";", strings.Replace(original, "<?php ", "<?php declare(strict_types=1); ", 1)} {
		reports(t, phpversion.PHP80, src)
	}
	for _, capture := range []string{"&$other", "$i", "$values", "$width", "$result"} {
		src := strings.Replace(original, "function windows", "$fn=function", 1) + ";"
		src = strings.Replace(src, "){", ")use("+capture+"){", 1)
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("capture.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	src := strings.Replace(original, "function windows", "$fn=function", 1) + ";"
	reports(t, phpversion.PHP80, strings.Replace(src, "){", ")use($other){", 1))
	astquery.FunctionParts(syntax.ParseBest("plain.php", []byte("<?php 1;"), syntax.Options{}))
	reports(t, phpversion.PHP80, original+"function line(){return __LINE__;}")
}
