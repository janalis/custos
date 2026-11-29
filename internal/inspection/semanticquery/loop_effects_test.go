package semanticquery

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

type invariantProbe struct{ family string }

func (r invariantProbe) ID() string               { return "LoopInvariantArrayKeys" }
func (r invariantProbe) Semantic()                {}
func (r invariantProbe) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (r invariantProbe) Check(ctx *analysis.Context, n syntax.Node) {
	if found, fx := LoopInvariantComputation(ctx, n.(*syntax.FuncCall), r.family); found {
		ctx.ReportNode(n, "found", fx...)
	}
}

func TestLoopEffects(t *testing.T) {
	cases := []struct {
		family, source string
		want           bool
	}{
		{"keys", `$a=[1];foreach($items as $item){$out[]=array_keys($a);}`, true},
		{"keys", `$a=[1];foreach($items as $item){if(isset($a[$item])){$a[$item]=2;}$out[]=array_keys($a);}`, true},
		{"keys", `$a=[1];foreach($items as $item){if(array_key_exists($item,$a)){$a[$item]=2;}$out[]=array_keys($a);}`, true},
		{"keys", `$a=['x'=>''];foreach($items as $item){if($a[$item]!==''){continue;}else{$a[$item]=2;}$out[]=array_keys($a);}`, true},
		{"keys", `$a=[1];foreach($items as $item){$a[]=2;$out[]=array_keys($a);}`, false},
		{"keys", `$a=[1];foreach($items as $item){unset($a[0]);$out[]=array_keys($a);}`, false},
		{"keys", `$a=[1];foreach($items as $item){$a=[2];$out[]=array_keys($a);}`, false},
		{"keys", `$a=[1];$b=&$a;foreach($items as $item){$out[]=array_keys($a);}`, false},
		{"keys", `$a=[1];foreach($items as &$a){$out[]=array_keys($a);}`, false},
		{"keys", `$a=[1];foreach($items as $item){get_defined_vars();$out[]=array_keys($a);}`, false},
		{"keys", `$a=[1];foreach($items as $item){$out[]=array_keys(array:$a);}`, false},
		{"keys", `$a=[1];foreach($items as $item){$out[]=array_keys(...$a);}`, false},
		{"keys", `$a=[1];foreach(array_keys($a) as $item){}`, false},
		{"keys", `$a=[1];for($x=array_keys($a);false;){}`, false},
		{"keys", `$a=[1];for(;$i<2;$i++){$out[]=array_keys($a);}`, true},
		{"keys", `$a=[1];while($run){$out[]=array_keys($a);}`, true},
		{"keys", `$a=[1];do{$out[]=array_keys($a);}while($run);`, true},
		{"string", `foreach($items as $item){$out[]=strrev($text);}`, true},
		{"string", `foreach($items as $item){$text='new';$out[]=strrev($text);}`, false},
		{"string", `foreach($items as $item){unknown();$out[]=strrev($text);}`, false},
		{"string", `foreach($items as $item){$out[]=str_rot13($text);}`, true},
		{"string", `foreach($items as $item){$out[]=bin2hex($text);}`, true},
		{"aggregate", `$a=[1,2];foreach($items as $item){$out[]=min($a);}`, true},
		{"aggregate", `$a=[1,2];foreach($items as $item){$out[]=max($a);}`, true},
		{"aggregate", `$a=[];foreach($items as $item){$out[]=min($a);}`, false},
		{"aggregate", `$a=['x'];foreach($items as $item){$out[]=array_sum($a);}`, false},
		{"aggregate", `$a=[1];foreach($items as $item){$out[]=array_sum($a);}`, true},
		{"unknown", `foreach($items as $item){$out[]=strrev($text);}`, false},
	}
	for _, c := range cases {
		t.Run(c.family+c.source, func(t *testing.T) {
			e, err := analysis.NewEngine([]analysis.Rule{invariantProbe{c.family}}, analysis.Config{PHP: phpversion.PHP80, Only: []string{"LoopInvariantArrayKeys"}})
			if err != nil {
				t.Fatal(err)
			}
			src := "<?php function f(array $items,string $text){" + c.source + "}"
			got := e.Analyze(syntax.ParseBest("test.php", []byte(src), syntax.Options{}))
			if (len(got) > 0) != c.want {
				t.Fatalf("%s: %+v", src, got)
			}
		})
	}
}

func TestInvariantFixBoundaries(t *testing.T) {
	cases := []struct {
		source, family string
		reports, fixes int
		old            bool
	}{
		{`function f(array $items,string $text){$a=[1];foreach($items as $item){in_array($item,array_keys($a),true);}}`, "keys", 0, 0, false},
		{`function f(array $items,string $text){$a=[1];foreach($items as $item){in_array($item,array_keys($a),false);}}`, "keys", 1, 1, false},
		{`function f(array $items,string $text){$a=[1];foreach($items as $item){in_array(array_keys($a),$items,true);}}`, "keys", 1, 1, false},
		{`function f(array $items,string $text){$a=[1];foreach($items as $item){in_array($item,array_keys($a),strict:true);}}`, "keys", 1, 1, false},
		{`function f(array $items,string $text){$a=[1];foreach($items as $item){in_array($item,array_keys($a),...$items);}}`, "keys", 1, 1, false},
		{`function f(array $items,string $text){$a=[1];foreach($items as $item){$object->run(array_keys($a));}}`, "keys", 1, 0, false},
		{`function f(array $items,string $text){$a=[1];foreach($items as $item){unknown(array_keys($a));}}`, "keys", 1, 0, false},
		{`function f(array $items,string $text){$a=[1];foreach($items as $item){count(array_keys($a));}}`, "keys", 1, 1, false},
		{`function f(array $items,string $text){$a=[1];foreach($items as $item){array_keys($a);}}`, "aggregate", 0, 0, false},

		{`function f(array $items,string $text){foreach($items as $item) echo strrev($text);}`, "string", 1, 1, false},
		{`function f(array $items,string $text){if(true) foreach($items as $item){echo strrev($text);}}`, "string", 1, 0, false},
		{`function f(array $items,string $text){foreach($items as $item){echo strrev($text);}}`, "string", 1, 0, true},
		{`function f(array $items,string $text){foreach($items as $item){$x = $cache ??= strrev($text);}}`, "string", 0, 0, false},
		{`function f(array $items,string $text){foreach($items as $item){$x =& strrev($text);}}`, "string", 1, 0, false},
		{`function f(array $items,string $text){foreach($items as $item){unknown(strrev($text));}}`, "string", 0, 0, false},
		{`function f(array $items,string $text){foreach($items as $item){strlen(strrev($text));}}`, "string", 0, 0, false},
		{`function f(array $items,string $text){foreach($items as $item){$x[]=strrev();}}`, "string", 0, 0, false},
		{`function f(array $items,string $text){foreach($items as $item){$x[]=strrev('x');}}`, "string", 0, 0, false},
		{`function f(array $items,string $text){foreach($items as $item){$x[]=strrev($_GET);}}`, "string", 0, 0, false},
		{`function f(array $items,string $text){$x[]=strrev($text);}`, "string", 0, 0, false},
		{`function f(array $items,string $text){foreach($items as $item){echo array_keys($text);}}`, "keys", 0, 0, false},
		{`function f(array $items,array $text){foreach($items as $item){echo strrev($text);}}`, "string", 0, 0, false},
		{`function f(array $items,string $text){$a=[&$text];foreach($items as $item){echo array_sum($a);}}`, "aggregate", 0, 0, false},
		{`function f(array $items,string $text){foreach($items as $item){echo array_sum($items);}}`, "aggregate", 0, 0, false},
	}
	for _, c := range cases {
		e, _ := analysis.NewEngine([]analysis.Rule{invariantProbe{c.family}}, analysis.Config{PHP: phpversion.PHP80, Only: []string{"LoopInvariantArrayKeys"}})
		if c.old {
			e, _ = analysis.NewEngine([]analysis.Rule{invariantProbe{c.family}}, analysis.Config{PHP: phpversion.PHP74, Only: []string{"LoopInvariantArrayKeys"}})
		}
		got := e.Analyze(syntax.ParseBest("test.php", []byte("<?php "+c.source), syntax.Options{}))
		fixes := 0
		for _, d := range got {
			fixes += len(d.Fixes)
		}
		if len(got) != c.reports || fixes != c.fixes {
			t.Errorf("%s: %+v", c.source, got)
		}
	}
}

func TestInvariantCacheCollision(t *testing.T) {
	src := "<?php function f(array $items,string $text){foreach($items as $item){echo strrev($text);}MARK}"
	offset := strings.Index(src, "strrev")
	src = strings.Replace(src, "MARK", fmt.Sprintf("$closure=function()use($__custosInvariant%d){};", offset), 1)
	e, _ := analysis.NewEngine([]analysis.Rule{invariantProbe{"string"}}, analysis.Config{PHP: phpversion.PHP80, Only: []string{"LoopInvariantArrayKeys"}})
	got := e.Analyze(syntax.ParseBest("test.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func BenchmarkInvariantManySites(b *testing.B) {
	for _, count := range []int{16, 128, 512} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			src := "<?php function f(array $items,string $text){foreach($items as $item){" + strings.Repeat("echo strrev($text);", count) + "}}"
			e, _ := analysis.NewEngine([]analysis.Rule{invariantProbe{"string"}}, analysis.Config{PHP: phpversion.PHP80, Only: []string{"LoopInvariantArrayKeys"}})
			file := syntax.ParseBest("many.php", []byte(src), syntax.Options{})
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				e.Analyze(file)
			}
		})
	}
}

func TestInvariantCallableRegions(t *testing.T) {
	for _, source := range []string{
		`<?php class Example{public function run(array $items,string $text){$out=[];foreach($items as $item){$out[]=strrev($text);}return $out;}}`,
		`<?php $run=function(array $items,string $text){$out=[];foreach($items as $item){$out[]=strrev($text);}return $out;};`,
		`<?php function outer(array $items,string $text){return function()use($items,$text){$out=[];foreach($items as $item){$out[]=strrev($text);}return $out;};}`,
		`<?php function region(array $items,string $text){$before=1;if($before){$out=[];foreach($items as $item){$out[]=strrev($text);}return $out;}return [];}`,
	} {
		e, _ := analysis.NewEngine([]analysis.Rule{invariantProbe{"string"}}, analysis.Config{PHP: phpversion.PHP80, Only: []string{"LoopInvariantArrayKeys"}})
		got := e.Analyze(syntax.ParseBest("region.php", []byte(source), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatalf("%s: %+v", source, got)
		}
	}
}
