package semanticquery

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const trieSample = `<?php function f(array $strings,array $patterns){$out=[];foreach($strings as $text){$found=false;foreach($patterns as $pattern){if(str_starts_with($text,$pattern)){$found=true;break;}}$out[]=$found;}return $out;}`

type stringSetProbe struct{ suffix bool }

func (stringSetProbe) ID() string { return "RepeatedSuffixSetScan" }
func (stringSetProbe) Semantic()  {}
func (stringSetProbe) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func (r stringSetProbe) Check(ctx *analysis.Context, n syntax.Node) {
	if node, fixes := StringSetScan(ctx, n, r.suffix); node != nil {
		ctx.Shared(loopCacheNamesKey{n}, func() any { panic("fresh-name inventory was not shared") })
		first, second := LoopEffectSummary(ctx, node), LoopEffectSummary(ctx, node)
		if first != second {
			panic("loop effect summary was not shared")
		}
		ctx.ReportNode(node, "trie", fixes...)
	}
}

func trieEngine(t testing.TB, suffix bool) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{stringSetProbe{suffix}}, analysis.Config{PHP: phpversion.PHP80, Only: []string{"RepeatedSuffixSetScan"}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestStringSetTrieBoundaries(t *testing.T) {
	for _, suffix := range []bool{false, true} {
		sample := trieSample
		if suffix {
			sample = strings.ReplaceAll(sample, "str_starts_with", "str_ends_with")
		}
		e := trieEngine(t, suffix)
		changes := [][2]string{
			{"array $strings", "array &$strings"},
			{"array $strings", "$strings"},
			{"array $strings", "array $strings=[]"},
			{"foreach($strings as $text)", "foreach($strings as &$text)"},
			{"foreach($strings as $text)", "foreach($strings as $key=>$text)"},
			{"foreach($patterns as $pattern)", "foreach($patterns as &$pattern)"},
			{"foreach($patterns as $pattern)", "foreach($strings as $pattern)"},
			{"($text,$pattern)", "(string:$text,needle:$pattern)"},
			{"($text,$pattern)", "($pattern,$text)"},
			{"$found=true;break;", "$found=true;"},
			{"$out[]=$found;", "$out[0]=$found;"},
			{"$found", "$text"},
			{"$strings", "$_GET"},
			{"$out=[];", "/* keep */ $out=[];"},
			{"function f", "function &f"},
			{"function f", "class Bag {function &f"},
			{"function f", "$f=function &"},
			{"$out=[];", "echo 1;"},
			{"$out=[];", "sort($strings);"},
			{"$out=[];", "$out=[1];"},
			{"$out=[];", "$out[0]=[];"},
			{"$found=false;", "echo 1;"},
			{"$found=false;", "$found=1;"},
			{"$out[]=$found;", ""},
			{"break;}}", "break;}echo 1;}"},
			{"$found=true;break;", "echo 1;break;"},
			{"$found=true;break;", "$found=1;break;"},
			{"$found=true;break;", "$found=true;continue;"},
			{"$out[]=$found;", "echo 1;"},
			{"return $out;", "echo $out;"},
		}
		for _, c := range changes {
			src := strings.ReplaceAll(sample, c[0], c[1])
			if strings.Contains(c[1], "class Bag") {
				src += "}"
			}
			if strings.Contains(c[1], "$f=") {
				src += ";"
			}
			f := syntax.ParseBest("boundary.php", []byte(src), syntax.Options{})
			if len(f.Errors) > 0 {
				t.Fatal(src, f.Errors)
			}
			if got := e.Analyze(f); len(got) > 0 {
				t.Fatalf("%s %v", src, got)
			}
		}
		for _, src := range []string{"<?php function emptyBody(){}", sample + "function observed(){return __LINE__;}", strings.Replace(sample, "<?php ", "<?php declare(ticks=1); ", 1)} {
			if got := e.Analyze(syntax.ParseBest("barrier.php", []byte(src), syntax.Options{})); len(got) > 0 {
				t.Fatal(src, got)
			}
		}
		closure := strings.Replace(sample, "function f", "$f=function", 1) + ";"
		for _, capture := range []string{"&$found", "$found"} {
			src := strings.Replace(closure, "){", ")use("+capture+"){", 1)
			if got := e.Analyze(syntax.ParseBest("capture.php", []byte(src), syntax.Options{})); len(got) > 0 {
				t.Fatal(src, got)
			}
		}
		for _, src := range []string{strings.Replace(sample, "function f", "class Bag {function f", 1) + "}", closure, strings.Replace(closure, "){", ")use($unused){", 1)} {
			got := e.Analyze(syntax.ParseBest("scope.php", []byte(src), syntax.Options{}))
			if len(got) != 1 || len(got[0].Fixes) != 1 {
				t.Fatal(src, got)
			}
			got[0].Fixes[0].Edits()
		}
		builtin := "str_starts_with"
		if suffix {
			builtin = "str_ends_with"
		}
		for _, bad := range []string{"echo 1;", "if(true){$found=true;break;}"} {
			src := strings.Replace(sample, "if("+builtin+"($text,$pattern)){$found=true;break;}", bad, 1)
			if got := e.Analyze(syntax.ParseBest("if.php", []byte(src), syntax.Options{})); len(got) > 0 {
				t.Fatal(src, got)
			}
		}
		bare := strings.Replace(sample, "foreach($patterns as $pattern){if("+builtin+"($text,$pattern)){$found=true;break;}}", "foreach($patterns as $pattern)if("+builtin+"($text,$pattern)){$found=true;break;}", 1)
		got := e.Analyze(syntax.ParseBest("bare.php", []byte(bare), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatal(bare, got)
		}
		edits := got[0].Fixes[0].Edits()
		if len(edits) != 1 {
			t.Fatal(edits)
		}
		original := syntax.ParseBest("collision.php", []byte(sample), syntax.Options{})
		start := original.Stmts[0].(*syntax.Function).Body.Span().Start
		name := fmt.Sprintf("$__custosStringTrie%d_0Ok", start)
		src := strings.ReplaceAll(sample, "$found", name)
		got = e.Analyze(syntax.ParseBest("collision.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, fmt.Sprintf("$__custosStringTrie%d_1Ok", start)) {
			t.Fatal("fresh-name collision", got)
		}
	}
	if node, fixes := StringSetScan(&analysis.Context{PHP: phpversion.PHP74}, nil, false); node != nil || len(fixes) > 0 {
		t.Fatal("PHP8 required")
	}
	f := syntax.ParseBest("plain.php", []byte("<?php 1;"), syntax.Options{})
	if n, fix := StringSetScan(&analysis.Context{PHP: phpversion.PHP80, File: f}, f, false); n != nil || len(fix) > 0 {
		t.Fatal("unsupported callable")
	}
	if trieVariable(f.Stmts[0].(*syntax.ExprStmt).Expr) != "" {
		t.Fatal("literal variable")
	}
}
