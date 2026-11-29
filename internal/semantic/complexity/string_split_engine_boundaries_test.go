package complexity

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

func TestSplitNativeArrayAndPureCalls(t *testing.T) {
	for _, tt := range []struct {
		params, setup, expr string
		want                bool
	}{
		{"string $text", "", "[]", true},
		{"string $text", "", `explode(':',$text)`, true},
		{"string $text", "", `unknown($text)`, false},
		{"array $parts", "", `$parts`, true},
		{"string $parts", "", `$parts`, false},
		{"array &$parts", "", `$parts`, false},
		{"string $text", `$parts=explode(':',$text);`, `$parts`, true},
		{"string $text", `$parts=[];`, `$parts`, true},
		{"string $text", `$parts=unknown();`, `$parts`, false},
		{"string $text", `$parts=1;`, `$parts`, false},
		{"array $parts", "", `$parts['x']`, false},
	} {
		m, c, e := scanRegressionModel(t, `<?php function probe(`+tt.params+`){`+tt.setup+`return `+tt.expr+`;}`)
		summary := m.stringLoopSummary(c)
		if got := m.splitNativeArray(summary, e, e); got != tt.want {
			t.Fatal(tt, got)
		}
	}
	for _, tt := range []struct {
		params, call string
		want         bool
	}{
		{"$v", `is_int($v)`, true},
		{"$v", `is_string($v)`, true},
		{"string $v", `strlen($v)`, true},
		{"$v", `strlen($v)`, false},
		{"array $v", `count($v)`, true},
		{"$v", `count($v)`, false},
		{"string $v", `explode(':',$v)`, true},
		{"string $v", `unknown($v)`, false},
	} {
		m, c, e := scanRegressionModel(t, `<?php function probe(`+tt.params+`){return `+tt.call+`;}`)
		summary := m.stringLoopSummary(c)
		if got := m.splitPureCall(summary, e.(*syntax.FuncCall)); got != tt.want {
			t.Fatal(tt, got)
		}
	}
}

func TestSplitLoopPositions(t *testing.T) {
	for _, tt := range []struct {
		body string
		want bool
	}{
		{`for($x=explode(':',$text);$i<4;$i++){}`, false},
		{`for(;$i<count(explode(':',$text));$i++){}`, true},
		{`for(;$i<4;$x=explode(':',$text)){}`, true},
		{`for(;$i<4;$i++){explode(':',$text);}`, true},
		{`foreach(explode(':',$text) as$v){}`, false},
		{`foreach($items as$v){explode(':',$text);}`, true},
		{`while(count(explode(':',$text))){}`, true},
		{`do{}while(count(explode(':',$text)));`, true},
		{`foreach($items as$v){$f=function(){explode(':',$text);};}`, false},
		{`explode(':',$text);`, false},
	} {
		_, c, _ := scanRegressionModel(t, `<?php function probe(string $text,array $items){`+tt.body+`}`)
		var call *syntax.FuncCall
		syntax.Inspect(c.body, func(n syntax.Node) bool {
			if x, ok := n.(*syntax.FuncCall); ok {
				if name, ok := x.Name.(*syntax.Name); ok && name.Value == "explode" {
					call = x
				}
			}
			return true
		})
		if call == nil {
			t.Fatal("missing split", tt.body)
		}
		if got := splitOwningLoop(call, c.node) != nil; got != tt.want {
			t.Fatal(tt, got)
		}
	}
}

func TestSplitSummaryEffects(t *testing.T) {
	const source = `<?php function probe(&$text,array $items){
 $nested=function()use(&$text){};
 function localFunction(){}
 $arrow=fn()=>1;
 $alias=&factory();
 $count++;
 foreach($items as&$value){}
 unset($items[0]);
 try{}catch(Exception $caught){}
 ${$key}=1;
 $object->go();C::go();new C;
 }`
	m, c, _ := scanRegressionModel(t, source)
	summary := m.stringLoopSummary(c)
	if !summary.blocked || !summary.shared["$text"] || !summary.shared["$items"] || !summary.shared["$value"] || len(summary.opaque) < 3 {
		t.Fatal("effects were lost", summary)
	}
	roots := map[string]bool{}
	for _, write := range summary.writes {
		roots[write.root] = true
	}
	if !roots["$count"] || !roots["$caught"] || !roots["$items"] {
		t.Fatal("local mutation was omitted", roots)
	}
	var closure *syntax.Closure
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		if x, ok := n.(*syntax.Closure); ok {
			closure = x
		}
		return true
	})
	inner := *c
	inner.node = closure
	inner.body = closure.Body
	inner.params = closure.Params
	if got := m.stringLoopSummary(&inner); !got.shared["$text"] {
		t.Fatal("closure reference capture was not shared")
	}
}
