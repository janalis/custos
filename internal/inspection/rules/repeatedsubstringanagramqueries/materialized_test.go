package repeatedsubstringanagramqueries

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func materializedAnagrams() string {
	return strings.Replace(original, `$result[]=count_chars(substr($values,$query[0],$query[2]),1)===count_chars(substr($values,$query[1],$query[2]),1);`, `$left=substr($values,$query[0],$query[2]);$right=substr($values,$query[1],$query[2]);$result[]=count_chars($left,1)===count_chars($right,1);`, 1)
}

func TestMaterializedShapes(t *testing.T) {
	src := materializedAnagrams()
	reported(t, src)
	for _, c := range [][2]string{{`$left=substr`, `echo 1;$left=substr`}, {`$left=substr`, `$left=&substr`}, {`$left=substr`, `$left[0]=substr`}, {`$right=substr`, `echo 1;$right=substr`}, {`$right=substr`, `$right[0]=substr`}, {`count_chars($left,1)`, `count_chars($other,1)`}, {`count_chars($right,1)`, `count_chars($other,1)`}, {`$right`, `$left`}, {`$left`, `$values`}, {`$left`, `$queries`}, {`$left`, `$query`}, {`$left`, `$result`}, {`$right`, `$_GET`}} {
		bad := strings.ReplaceAll(src, c[0], c[1])
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(bad), syntax.Options{})); len(got) != 0 {
			t.Fatal(bad, got)
		}
	}
	for _, name := range []string{"left", "right"} {
		bad := strings.Replace(src, "function anagramQueries", "$fn=function", 1)
		bad = strings.Replace(bad, "){", ")use($"+name+"){", 1) + ";"
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(bad), syntax.Options{})); len(got) != 0 {
			t.Fatal(got)
		}
	}
}

func BenchmarkMaterializedAnagram(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("b.php", []byte(materializedAnagrams()), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
