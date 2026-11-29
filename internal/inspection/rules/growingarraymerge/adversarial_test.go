package growingarraymerge

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

func TestReferenceYieldBeforeInitializationExportsAccumulator(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{
		`<?php function stream(array $xs){$rows=[[]];foreach($rows as &$out){}$out=[];foreach($xs as $x){$rows[0]=[5=>99];$out=array_merge($out,[$x]);}return $out;}`,
		`<?php function &stream(array $xs){$out=[];yield $out;$out=[];foreach($xs as $x){$out=array_merge($out,[$x]);yield $x;}return $out;}`,
		`<?php class Stream {function &rows(array $xs){$out=[];yield $out;$out=[];foreach($xs as $x){$out=array_merge($out,[$x]);yield $x;}return $out;}}`,
		`<?php $stream=function &(array $xs){$out=[];yield $out;$out=[];foreach($xs as $x){$out=array_merge($out,[$x]);yield $x;}return $out;};`,
	} {
		f := syntax.ParseBest("generator.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatal(f.Errors)
		}
		if got := e.Analyze(f); len(got) > 0 {
			t.Fatalf("earlier reference yield aliases later fresh assignment: %s %v", src, got)
		}
	}
}

func TestSuffixLineMagicConstantPreventsRegionRewrite(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{`<?php function line_sensitive(array $xs){$out=[];foreach($xs as $x){$out=array_merge(
$out,
[$x]
);}return __LINE__;}`, `<?php class LineSensitive {function run(array $xs){$out=[];foreach($xs as $x){$out=array_merge(
$out,
[$x]
);}return __LINE__;}}`} {
		f := syntax.ParseBest("line.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatal(f.Errors)
		}
		if got := e.Analyze(f); len(got) > 0 {
			t.Fatalf("region rewrite changes observed suffix line: %s %v", src, got)
		}
	}
}
