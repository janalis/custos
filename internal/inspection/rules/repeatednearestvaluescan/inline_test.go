package repeatednearestvaluescan

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const inlineOriginal = `<?php function nearest(array $values,array $queries){$out=[];foreach($queries as $query){$best=null;$distance=PHP_INT_MAX;foreach($values as $value){if(abs($value-$query)<$distance){$distance=abs($value-$query);$best=$value;}}$out[]=$best;}return $out;}`

func TestInlineShapes(t *testing.T) {
	for _, src := range []string{inlineOriginal, strings.Replace(inlineOriginal, "function nearest", "class Finder{function nearest", 1) + "}", strings.Replace(inlineOriginal, "function nearest", "$fn=static function", 1) + ";", strings.Replace(strings.Replace(inlineOriginal, "function nearest", "$fn=function", 1), "){", ")use($candidate){", 1) + ";"} {
		reported(t, src)
	}
	for _, change := range [][2]string{
		{`abs($value-$query)<$distance`, `abs($value+$query)<$distance`},
		{"abs($value-$query)<$distance", "abs($query-$value)<$distance"},
		{"abs($value-$query)<$distance", "abs($value-$query)<=$distance"},
		{"$distance=abs($value-$query);", "$distance=abs($value+$query);"},
		{"$distance=abs($value-$query);", "$distance=$value;"},
		{"$distance=abs($value-$query);", "$distance=custom($value-$query);"},
		{"$distance=abs($value-$query);", "$distance=abs(num:$value-$query);"},
	} {
		src := strings.Replace(inlineOriginal, change[0], change[1], 1)
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	src := strings.Replace(original, "$candidate=abs($value-$query);", "$candidate[0]=abs($value-$query);", 1)
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(src), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}
