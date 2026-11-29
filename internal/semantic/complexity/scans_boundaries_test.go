package complexity

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/names"
)

func scanRegressionFile(t testing.TB, path, src string) *syntax.File {
	t.Helper()
	f := syntax.ParseBest(path, []byte(src), syntax.Options{})
	if len(f.Errors) > 0 {
		t.Fatalf("%s: %v", src, f.Errors)
	}
	return f
}

func TestScanSnapshotRevisionAndOwnedEvidence(t *testing.T) {
	const src = `<?php function tail(string $text,int $cursor){$slice=substr($text,$cursor);preg_match("/x/",$slice);}`
	f := scanRegressionFile(t, "revision.php", src)
	snapshot := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	facts := snapshot.Facts(f)
	var selected []ScanFact
	for _, fact := range facts {
		if fact.Kind == UnboundedSuffixProcessing {
			selected = append(selected, fact)
		}
	}
	if len(selected) != 1 || selected[0].Source != "$text" || selected[0].Offset != "$cursor" || !selected[0].RegexScan || selected[0].Repeated || selected[0].Bounded || selected[0].CursorProgress {
		t.Fatalf("%+v", facts)
	}
	original := snapshot.Facts(f)
	facts[0].Source = "changed"
	facts[0].Unknown[0] = "changed"
	if !reflect.DeepEqual(original, snapshot.Facts(f)) {
		t.Fatal("snapshot evidence aliases caller memory")
	}
	if snapshot.Facts(scanRegressionFile(t, "revision.php", src+" // changed revision")) != nil || snapshot.Facts(scanRegressionFile(t, "different.php", src)) != nil || snapshot.Facts(nil) != nil {
		t.Fatal("stale or unrelated source accepted")
	}
	var missing *ScanSnapshot
	if missing.Facts(f) != nil {
		t.Fatal("nil snapshot returned evidence")
	}
	if got := snapshot.Facts(scanRegressionFile(t, "revision.php", src)); !reflect.DeepEqual(got, original) {
		t.Fatal("identical independent syntax tree rejected")
	}
}

func TestScanLexicalBoundaries(t *testing.T) {
	for _, tt := range []struct {
		expr syntax.Expr
		want string
	}{
		{&syntax.Variable{Name: "text"}, "$text"},
		{&syntax.Variable{NameExpr: &syntax.Variable{Name: "dynamic"}}, ""},
		{&syntax.PropertyFetch{Var: &syntax.Variable{Name: "this"}, Name: &syntax.Identifier{Value: "text"}}, "$this->text"},
		{&syntax.PropertyFetch{Var: &syntax.Variable{Name: "other"}, Name: &syntax.Identifier{Value: "text"}}, ""},
		{&syntax.PropertyFetch{Var: &syntax.Variable{Name: "this"}, Name: &syntax.Variable{Name: "dynamic"}}, ""},
		{&syntax.Literal{LitKind: syntax.LitInt, Raw: "1"}, ""},
	} {
		if got := scanRoot(tt.expr); got != tt.want {
			t.Fatalf("%T: %q", tt.expr, got)
		}
	}
	if !scanConstant(&syntax.Literal{LitKind: syntax.LitInt, Raw: "1"}) || scanConstant(&syntax.Variable{Name: "x"}) || !scanZero(&syntax.Literal{LitKind: syntax.LitInt, Raw: "0"}) || scanZero(&syntax.Literal{LitKind: syntax.LitInt, Raw: "1"}) {
		t.Fatal("constant classification")
	}
	if scanArgs(nil) != nil {
		t.Fatal("nil args")
	}
	for _, arg := range []syntax.Expr{&syntax.Arg{Name: &syntax.Identifier{Value: "text"}}, &syntax.Arg{ByRef: true}, &syntax.Arg{Unpack: true}, &syntax.Variable{Name: "placeholder"}} {
		if scanArgs(&syntax.ArgList{Args: []syntax.Expr{arg}}) != nil {
			t.Fatalf("unsupported argument accepted: %T", arg)
		}
	}
	a := scanState{"stable": {source: "text"}, "unstable": {source: "old"}}
	b := scanClone(a)
	b["unstable"] = provenance{source: "new"}
	if len(scanJoin(a, b)) != 1 || a["unstable"].source != "old" {
		t.Fatal("branch join aliases or retains conflicting provenance")
	}
}

func TestScanProgressRequiresActualPositiveStep(t *testing.T) {
	for _, step := range []string{"$cursor+=0x0;", "$cursor+=00;", "$cursor+=0b0;", "if(false){$cursor++;}", "$f=function()use(&$cursor){$cursor++;};"} {
		f := scanRegressionFile(t, "progress.php", "<?php function walk(string $text){$cursor=0;while($cursor<strlen($text)){"+step+"}}")
		var loop syntax.Node
		syntax.Inspect(f, func(n syntax.Node) bool {
			if _, ok := n.(*syntax.While); ok {
				loop = n
				return false
			}
			return true
		})
		if scanAdvance(loop, "$cursor") {
			t.Fatalf("unproven progress accepted: %s", step)
		}
	}
}

func TestScanLongWrapperPropagationIsDeterministic(t *testing.T) {
	var src strings.Builder
	src.WriteString(`<?php function leaf(string $text,int $cursor){return substr($text,$cursor);}`)
	previous := "leaf"
	for i := 0; i < 8; i++ {
		name := fmt.Sprintf("bridge%d", i)
		fmt.Fprintf(&src, `function %s(string $text,int $cursor){return %s($text,$cursor);}`, name, previous)
		previous = name
	}
	fmt.Fprintf(&src, `function consume(string $text){for($cursor=0;$cursor<strlen($text);$cursor++){%s($text,$cursor);}}`, previous)
	f := scanRegressionFile(t, "wrappers.php", src.String())
	want := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f)
	for i := 0; i < 16; i++ {
		got := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f)
		if !reflect.DeepEqual(want, got) {
			t.Fatalf("wrapper evidence depends on map iteration: before=%+v after=%+v", want, got)
		}
	}
}

func TestScanJoinEmptyAndEquivalentOrigins(t *testing.T) {
	p := provenance{source: "$text", offset: "$cursor", suffix: true, copy: syntax.Span{Start: 1, End: 2}}
	other := p
	other.copy = syntax.Span{Start: 3, End: 4}
	for _, tt := range []struct {
		a, b scanState
		want scanState
	}{
		{scanState{"missing": p}, scanState{}, scanState{}},
		{scanState{"x": {empty: true}}, scanState{"x": p}, scanState{"x": p}},
		{scanState{"x": p}, scanState{"x": {empty: true}}, scanState{"x": p}},
		{scanState{"x": p}, scanState{"x": other}, scanState{"x": {source: "$text", offset: "$cursor", suffix: true}}},
	} {
		if got := scanJoin(tt.a, tt.b); !reflect.DeepEqual(got, tt.want) {
			t.Fatalf("got %+v want %+v", got, tt.want)
		}
	}
}

func scanRegressionModel(t testing.TB, src string) (*scanModel, *scanCallable, syntax.Expr) {
	t.Helper()
	f := scanRegressionFile(t, "guards.php", src)
	ix := index.New(nil)
	ix.Add(index.Extract(f))
	r := names.New(f)
	m := &scanModel{ix: ix, php: phpversion.PHP84, calls: map[string][]*scanCallable{}, summaries: map[string][]helperScan{}, facts: map[string][]ScanFact{}}
	var probe *scanCallable
	var expr syntax.Expr
	syntax.Inspect(f, func(n syntax.Node) bool {
		var key, class, name string
		switch x := n.(type) {
		case *syntax.Function:
			name = x.Name.Value
			key, _ = r.Function(name, x.Span().Start)
		case *syntax.Method:
			name = x.Name.Value
			if owner, ok := x.Parent().(*syntax.ClassLike); ok {
				class = r.DeclFQN(owner)
				key = class + "::" + name
			}
		default:
			return true
		}
		if key != "" {
			c := &scanCallable{file: f, node: n, resolver: r, key: strings.ToLower(key), class: class, params: syntax.FuncLikeParams(n), body: syntax.FuncLikeBody(n)}
			m.calls[c.key] = append(m.calls[c.key], c)
			if name == "probe" {
				probe = c
				for _, statement := range c.body.Stmts {
					if ret, ok := statement.(*syntax.Return); ok {
						expr = ret.Expr
					}
				}
			}
		}
		return true
	})
	if probe == nil {
		t.Fatal("probe not found")
	}
	return m, probe, expr
}

func TestScanValueOriginalProvenanceGuards(t *testing.T) {
	for _, tt := range []struct {
		expression string
		source     string
		empty      bool
	}{
		{`null`, "", false}, {`''`, "", true}, {`(string)$text`, "$text", false}, {`'prefix'.$text`, "$text", false}, {`$text.'suffix'`, "$text", false}, {`substr($unknown,$cursor)`, "", false}, {`substr($text,1,2)`, "", false}, {`substr($text,0,$cursor)`, "$text", false},
	} {
		m, c, e := scanRegressionModel(t, `<?php function probe($text,$cursor){return `+tt.expression+`;}`)
		got := m.value(c, e, scanState{"$text": {source: "$text"}})
		if got.source != tt.source || got.empty != tt.empty {
			t.Fatalf("%s: %+v", tt.expression, got)
		}
	}
	m, c, _ := scanRegressionModel(t, `<?php function probe($text){return $text;}`)
	if got := m.value(c, nil, nil); got != (provenance{}) {
		t.Fatal(got)
	}
}

func TestScanTargetRejectsDynamicAndUnavailableDispatch(t *testing.T) {
	for _, src := range []string{
		`<?php function probe($text){return $callback($text);}`,
		`<?php function probe($text){return Missing::length($text);}`,
		`<?php class Box{function length($text){return mb_strlen($text);}} function probe($text){return Box::length($text);}`,
		`<?php function probe($text){return $class::length($text);}`,
		`<?php class Box{static function length($text){return mb_strlen($text);}} function probe($text,$method){return Box::$method($text);}`,
		`<?php class Box{public function probe($text,$method){return $this->$method($text);}}`,
		`<?php class Box{public function probe($text){return $this->missing($text);}}`,
		`<?php class Box{public function probe($text){return $other->length($text);}}`,
		`<?php class Box{public function length($text){return mb_strlen($text);}public function probe($text){return $this->length($text);}}`,
	} {
		m, c, e := scanRegressionModel(t, src)
		if got := m.target(c, e); got != nil {
			t.Fatalf("unproven dispatch: %s %+v", src, got)
		}
	}
	m, c, e := scanRegressionModel(t, `<?php class Box{static function length($text){return mb_strlen($text);}static function probe($text){return self::length($text);}}`)
	if m.target(c, e) == nil {
		t.Fatal("resolved self static dispatch lost")
	}
	m, c, e = scanRegressionModel(t, `<?php final class Box{function length($text){return mb_strlen($text);}function probe($text){return $this->length($text);}}`)
	if m.target(c, e) == nil {
		t.Fatal("final-class dispatch lost")
	}
}

func TestScanConstructedPropertyRequiresUniqueDirectAssignment(t *testing.T) {
	for _, src := range []string{
		`<?php function probe($text){return strlen($text);}`,
		`<?php class Box{function length(){}} function probe($text){$box=new Box;return $box->length();}`,
		`<?php function probe($text,$type){return (new $type($text))->length();}`,
		`<?php class Box{function length(){}} function probe($text){return (new Box($text))->length();}`,
		`<?php class Box{function __construct($text){$this->text='constant';}function length(){}}function probe($text){return (new Box($text))->length();}`,
		`<?php class Box{function __construct($a,$b){$this->text=$a;$this->text=$b;}function length(){}}function probe($text){return (new Box($text,$text))->length();}`,
		`<?php class Box{function __construct($a){$this->other=$a;}function length(){}}function probe($text){return (new Box($text))->length();}`,
		`<?php class Box{function __construct($a){$this->text=$a;}function length(){}}function probe($text){return (new Box)->length();}`,
	} {
		m, c, e := scanRegressionModel(t, src)
		if got := m.constructed(c, e, "$this->text", scanState{"$text": {source: "$text"}}); got.source != "" {
			t.Fatalf("unsupported constructor: %s %+v", src, got)
		}
	}
	m, c, e := scanRegressionModel(t, `<?php class Box{function __construct($a){$this->text=$a;$this->text=$a;}function length(){}}function probe($text){return (new Box($text))->length();}`)
	if got := m.constructed(c, e, "$this->text", scanState{"$text": {source: "$text"}}); got.source != "$text" {
		t.Fatal(got)
	}
	for key, cs := range m.calls {
		if strings.HasSuffix(key, "::__construct") {
			m.calls[key] = append(cs, cs[0])
			break
		}
	}
	if got := m.constructed(c, e, "$this->text", scanState{"$text": {source: "$text"}}); got.source != "" {
		t.Fatal("ambiguous constructor accepted", got)
	}
}

func TestScanEmitMergesRegexEvidence(t *testing.T) {
	m, c, _ := scanRegressionModel(t, `<?php function probe($text){return $text;}`)
	fact := ScanFact{Kind: UnboundedSuffixProcessing, Span: syntax.Span{Start: 1, End: 3}, Source: "$text"}
	m.emit(c, fact)
	fact.RegexScan = true
	m.emit(c, fact)
	fact.RegexScan = false
	m.emit(c, fact)
	got := m.facts[c.file.Path]
	if len(got) != 1 || !got[0].RegexScan {
		t.Fatal(got)
	}
}

func TestScanProgressLoopFormsAndUnknownCursor(t *testing.T) {
	for _, body := range []string{`do {$cursor+=0x1;}while($condition);`, `foreach($items as $item){$cursor++;}`} {
		f := scanRegressionFile(t, "loops.php", `<?php function probe($cursor,$condition,$items){`+body+`}`)
		var loop syntax.Node
		syntax.Inspect(f, func(n syntax.Node) bool {
			switch n.(type) {
			case *syntax.DoWhile, *syntax.Foreach:
				loop = n
				return false
			}
			return true
		})
		if !scanAdvance(loop, "$cursor") {
			t.Fatal(body)
		}
	}
	f := scanRegressionFile(t, "dynamic.php", `<?php function probe($cursor){while(true){$$cursor++;}}`)
	var loop syntax.Node
	syntax.Inspect(f, func(n syntax.Node) bool {
		if _, ok := n.(*syntax.While); ok {
			loop = n
			return false
		}
		return true
	})
	if scanAdvance(loop, "") {
		t.Fatal("empty cursor identity claimed progress")
	}
}

func TestScanLoopAndHelperDefensiveGuards(t *testing.T) {
	f := scanRegressionFile(t, "loops.php", `<?php function probe($text,$items){while(true){$alias=&$text;$f=function(){ $hidden=1; };foreach($items as $item){$text++;}}}`)
	var loop syntax.Node
	syntax.Inspect(f, func(n syntax.Node) bool {
		if _, ok := n.(*syntax.While); ok {
			loop = n
			return false
		}
		return true
	})
	if got := scanLoopState(loop, scanState{"$text": {source: "$text"}}); len(got) > 0 {
		t.Fatal("reference loop retained source", got)
	}
	if scanNextProgress(&scanCallable{}, -1, 0) {
		t.Fatal("negative parameter slot accepted")
	}
	m, c, _ := scanRegressionModel(t, `<?php function probe($text){return $text;}`)
	c.body.Stmts = append(c.body.Stmts, nil)
	m.walkCallable(c, true)
}

func TestScanWalkerScopeBranchesAndUnavailableBindings(t *testing.T) {
	for _, source := range []string{
		`<?php function probe($text,$cursor,$flag){$f=fn()=>substr($text,$cursor);function nested(){return 1;}if($flag){$x=$text;}elseif($flag===2){$x=$text;}else{$x=$text;}preg_match('/x/',substr($x,$cursor));}`,
		`<?php function probe($text,$cursor){$f=function()use(&$text){$text='changed';};preg_match('/x/',substr($text,$cursor));}`,
		`<?php function probe($text,$cursor){$alias=&$text;preg_match('/x/',substr($text,$cursor));}`,
		`<?php function probe($text,$cursor){global $text;preg_match('/x/',substr($text,$cursor));}`,
		`<?php function probe($text,$cursor){unset($text);preg_match('/x/',substr($text,$cursor));}`,
		`<?php function probe($text,$cursor){$text.='suffix';preg_match('/x/',substr($text,$cursor));}`,
		`<?php class Reader{function probe($cursor){preg_match('/x/',substr($this->text,$cursor));mb_strlen($this->text);}}`,
		`<?php function unicode($text){return mb_strlen($text);}function probe($text){unicode();unicode('fixed');}`,
		`<?php function tail($text,$cursor){preg_match('/x/',substr($text,$cursor));}function probe($text){tail($text);}`,
		`<?php class Box{function __construct($text){$this->text=$text;}function length(){return mb_strlen($this->text);}}function probe($text){return (new Box('fixed'))->length();}`,
		`<?php class Box{function mutate(&$text){}function probe($text){$this->mutate($text);preg_match('/x/',substr($text,$cursor));}}`,
	} {
		f := scanRegressionFile(t, "walkers.php", source)
		snapshot := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
		_ = snapshot.Facts(f)
	}
}

func TestScanWalkerSuffixJoinsMatchOutputsAndOpaqueProperties(t *testing.T) {
	for _, source := range []string{
		`<?php function probe($text,$cursor){do{preg_match('/x/',substr($text,$cursor));$cursor++;}while($cursor<strlen($text));}`,
		`<?php function probe($text,$cursor){$text??='';preg_match('/x/',substr($text,$cursor));}`,
		`<?php function probe($text,$cursor,$flag){if($flag){$tail=substr($text,$cursor);}else{$tail=substr($text,$cursor);}preg_match('/x/',$tail);}`,
		`<?php function probe($text,$cursor){$tail=substr($text,$cursor);preg_match('/x/',$tail,$matches);}`,
		`<?php class Reader{function probe($cursor){$this->opaque();preg_match('/x/',substr($this->text,$cursor));}}`,
	} {
		f := scanRegressionFile(t, "final-walkers.php", source)
		BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f)
	}
}

func TestScanFixedOffsetProofBoundaries(t *testing.T) {
	for _, tt := range []struct {
		expression string
		want       bool
	}{
		{`1`, true}, {`-1`, true}, {`+1`, true}, {`(int)1`, true}, {`1+2`, true}, {`2-1`, true}, {`2*3`, true}, {`'a'.'b'`, true}, {`strlen('prefix')`, true}, {`strlen($text)`, false}, {`~1`, false}, {`1/2`, false}, {`$text`, false}, {`strlen('a','b')`, false},
	} {
		m, c, e := scanRegressionModel(t, `<?php function probe($text){return `+tt.expression+`;}`)
		if got := m.fixed(c, e, 0); got != tt.want {
			t.Fatalf("%s: %v", tt.expression, got)
		}
	}
	m, c, e := scanRegressionModel(t, `<?php function probe($text){return 1;}`)
	if m.fixed(c, nil, 0) || m.fixed(c, e, 9) {
		t.Fatal("nil expression or exhausted depth accepted")
	}
}

func TestScanCaptureAndHelperBindingRegressions(t *testing.T) {
	for _, tt := range []struct {
		prefix, body string
		want         int
	}{
		{"", `$reader=function()use($text){return $text;};`, 1},
		{"", `$reader=fn()=>$text;`, 1},
		{"", `$reader=function()use(&$text){return $text;};`, 0},
		{`function keep($text){return strlen($text);}`, `$alias=$text;keep($alias);`, 1},
		{`function keep(&$text){$text='changed';}`, `$alias=$text;keep($alias);`, 0},
		{"", `$alias=$text;keep($alias);`, 0},
	} {
		f := scanRegressionFile(t, "bindings.php", `<?php namespace Review; `+tt.prefix+`function probe($text,$cursor){`+tt.body+`preg_match('/x/',substr($text,$cursor));}`)
		facts := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f)
		count := 0
		for _, fact := range facts {
			if fact.Kind == UnboundedSuffixProcessing {
				count++
			}
		}
		if count != tt.want {
			t.Fatalf("%s %s: got %+v", tt.prefix, tt.body, facts)
		}
	}
}

func TestScanConstructedMagicPropertiesDoNotProveInputDecoding(t *testing.T) {
	const src = `<?php class Box{function __construct($text){$this->text=$text;}function __set($name,$value){}function __get($name){return 'fixed';}function length(){return mb_strlen($this->text);}}function probe($text){for($cursor=0;$cursor<strlen($text);$cursor++){(new Box(substr($text,0,$cursor)))->length();}}`
	f := scanRegressionFile(t, "magic.php", src)
	facts := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f)
	for _, fact := range facts {
		if fact.Kind == RepeatedUnicodePrefixScan {
			t.Fatal("magic property was assumed to retain constructor input", fact)
		}
	}
}

func TestScanMagicPropertyReadDoesNotProveUnboundedSubject(t *testing.T) {
	const src = `<?php class Box{function __get($name){return 'fixed';}function probe($cursor){preg_match('/x/',substr($this->text,$cursor));}}`
	f := scanRegressionFile(t, "magic-read.php", src)
	facts := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f)
	for _, fact := range facts {
		if fact.Kind == UnboundedSuffixProcessing {
			t.Fatal("constant magic getter became unbounded input", fact)
		}
	}
}

func TestScanPropertyHookReadDoesNotProveUnboundedSubject(t *testing.T) {
	const src = `<?php class Box{public string $text{get{return 'fixed';}}function probe($cursor){preg_match('/x/',substr($this->text,$cursor));}}`
	f := scanRegressionFile(t, "hook-read.php", src)
	facts := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f)
	for _, fact := range facts {
		if fact.Kind == UnboundedSuffixProcessing {
			t.Fatal("property hook became ordinary input identity", fact)
		}
	}
}

func TestScanUnknownBudgetReachesCallableEstimate(t *testing.T) {
	f := scanRegressionFile(t, "large-cost.php", `<?php function large($text){`+strings.Repeat(`$x=$text;`, 3000)+`return 1;}`)
	got := Analyze([]*syntax.File{f})
	if len(got) != 1 {
		t.Fatal(got)
	}
	found := false
	for _, reason := range got[0].Unknown {
		if strings.Contains(reason, "string-processing") {
			found = true
		}
	}
	if !found {
		t.Fatalf("scan budget limit omitted from callable result: %+v", got)
	}
}
