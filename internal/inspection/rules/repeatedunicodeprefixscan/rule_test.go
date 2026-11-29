package repeatedunicodeprefixscan

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const source = `<?php function suffix($s,$i){$tail=substr($s,$i);preg_match('/x/',$tail);}function lengthScan($s){for($i=0;$i<strlen($s);$i++){grapheme_strlen(substr($s,0,$i));}}function scan($s,$i,&$next){$next=$i;$tail=substr($s,$i);preg_match('/x/',$tail,$m);$next+=strlen($m[0]);}function run($s){$i=0;while($i<strlen($s)){scan($s,$i,$next);$i=$next;}}`

func TestDiagnostic(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedUnicodePrefixScan" || len(r.Kinds()) != 0 {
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
