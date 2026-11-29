package repeatedstringslicedrain

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function bytes(string $remaining){$result=[];while($remaining!==''){$result[]=$remaining[0];$remaining=substr($remaining,1);}return $result;}`

func engine(t testing.TB, version phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}, PHP: version})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedStringSliceDrain" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestByteBehavior(t *testing.T) {
	e := engine(t, phpversion.PHP80)
	got := e.Analyze(syntax.Parse("bytes.php", []byte(original), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || got[0].Fixes[0].Risky {
		t.Fatal(got)
	}
	edit := got[0].Fixes[0].Edits()[0]
	fixed := original[:edit.Span.Start] + edit.NewText + original[edit.Span.End:]
	f := syntax.Parse("fixed.php", []byte(fixed), syntax.Options{})
	if len(f.Errors) > 0 || len(e.Analyze(f)) > 0 || strings.Contains(fixed, "%!") {
		t.Fatal(fixed, f.Errors)
	}
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, input := range []string{`''`, `'a'`, `'abc'`, `"a\0b"`, `"\x00\xff\xfe\x80\x7f"`, `"é漢🙂"`, `implode('',array_map('chr',range(0,255)))`, `str_repeat('abcdef',128)`, `'0'`, `-123`, `1.25`, `true`, `false`, `null`, `array(1)`, `new stdClass`, `new StringInput`, `new ThrowingInput`} {
		prefix := `function invoke($x){return bytes($x);} `
		invocation := `;class StringInput{function __toString(){echo 'convert';return "a\0é";}} class ThrowingInput{function __toString(){throw new RuntimeException('conversion');}} set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$input=` + input + `;try{$result=invoke($input);echo serialize($result);}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}`
		before, err := exec.Command(php, "-r", prefix+strings.TrimPrefix(original, "<?php ")+invocation).CombinedOutput()
		if err != nil {
			t.Fatalf("original %s: %v %s", input, err, before)
		}
		after, err := exec.Command(php, "-r", prefix+strings.TrimPrefix(fixed, "<?php ")+invocation).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatalf("%s: before %q after %q err %v", input, before, after, err)
		}
	}
}

func BenchmarkByteDrain(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
