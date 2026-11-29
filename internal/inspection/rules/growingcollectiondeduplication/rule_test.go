package growingcollectiondeduplication

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const source = `<?php function distinctPrefixes(array $items){$values=[];foreach($items as$item){if(is_string($item)){$values[]=$item;echo count(array_unique($values));}}}`

func TestDiagnostic(t *testing.T) {
	r := New()
	if r.ID() != "GrowingCollectionDeduplication" || len(r.Kinds()) != 0 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
	r.(interface{ Complexity() }).Complexity()
	r.Check(nil, nil)
	e, err := analysis.NewEngine([]analysis.Rule{r}, analysis.Config{Only: []string{r.ID()}, PHP: phpversion.PHP84})
	if err != nil {
		t.Fatal(err)
	}
	f := syntax.ParseBest("input.php", []byte(source), syntax.Options{})
	got := e.Analyze(f)
	if len(got) != 1 {
		t.Fatal(got)
	}
	for _, finding := range got {
		if len(finding.Fixes) != 0 {
			t.Fatal(finding)
		}
	}
	if got := e.Analyze(syntax.ParseBest("empty.php", []byte("<?php function emptyScan($s){return strlen($s);}"), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
	suppressed := strings.Replace(source, "<?php ", "<?php /** @custos-ignore-file "+r.ID()+" */ ", 1)
	if got := e.Analyze(syntax.ParseBest("suppressed.php", []byte(suppressed), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func BenchmarkDiagnostic(b *testing.B) {
	r := New()
	e, _ := analysis.NewEngine([]analysis.Rule{r}, analysis.Config{Only: []string{r.ID()}, PHP: phpversion.PHP84})
	f := syntax.ParseBest("b.php", []byte(source), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
