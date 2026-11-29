package repeatedsortinloop

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

func TestReferenceGeneratorExportsSortedLocal(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{
		`<?php function stream(array $xs){$rows=[[2,1]];foreach($rows as &$ys){}$ys=[2,1];$out=[];foreach($xs as $x){sort($ys);$out[]=$ys;$rows[0]=[9,0];}return $out;}`,
		`<?php function &stream(array $xs,array $ys){foreach($xs as $x){sort($ys);yield $ys;}}`,
		`<?php class Stream {function &rows(array $xs,array $ys){foreach($xs as $x){sort($ys);yield $ys;}}}`,
		`<?php $stream=function &(array $xs,array $ys){foreach($xs as $x){sort($ys);yield $ys;}};`,
	} {
		f := syntax.ParseBest("generator.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatal(f.Errors)
		}
		if got := e.Analyze(f); len(got) > 0 {
			t.Fatalf("reference-yield consumer can mutate sorted local: %s %v", src, got)
		}
	}
}

func TestSuffixLineMagicConstantPreventsRegionRewrite(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{`<?php function line_sensitive(array $xs,array $ys){foreach($xs as $x){sort($ys);}return __LINE__;}`, `<?php class LineSensitive {function run(array $xs,array $ys){foreach($xs as $x){sort($ys);}return __LINE__;}}`} {
		f := syntax.ParseBest("line.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatal(f.Errors)
		}
		if got := e.Analyze(f); len(got) > 0 {
			t.Fatalf("region rewrite changes observed suffix line: %s %v", src, got)
		}
	}
}
