package repeatedsubstringanagramqueries

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function anagramQueries(string $values,array $queries){$result=[];foreach($queries as $query){$result[]=count_chars(substr($values,$query[0],$query[2]),1)===count_chars(substr($values,$query[1],$query[2]),1);}return $result;}`

func engine(t testing.TB) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: phpversion.PHP80, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func reported(t testing.TB, src string) {
	t.Helper()
	got := engine(t).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatalf("%s %+v", src, got)
	}
}

func TestContractAndScopes(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedSubstringAnagramQueries" || len(r.Kinds()) != 3 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
	for _, src := range []string{original, strings.Replace(original, "function anagramQueries", "class Worker{function anagramQueries", 1) + "}", strings.Replace(original, "function anagramQueries", "$fn=function", 1) + ";", strings.Replace(original, "<?php ", "<?php declare(strict_types=1); ", 1)} {
		reported(t, src)
	}
}

func BenchmarkAnagramQueries(b *testing.B) {
	e := engine(b)
	f := syntax.ParseBest("b.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
