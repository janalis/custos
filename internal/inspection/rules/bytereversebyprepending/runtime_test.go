package bytereversebyprepending

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/testing/phpcache"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestPHPBytes(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, prefix := range []string{"", "namespace ReverseProof; function strrev($bytes){return 'shadowed';}", `namespace ReverseProof; use function \strlen as byte_length; function strrev($bytes){return 'shadowed';}`} {
		src := strings.Replace(sample, "<?php", "<?php "+prefix, 1)
		if strings.Contains(prefix, "byte_length") {
			src = strings.Replace(src, "strlen($bytes)", "byte_length($bytes)", 1)
		}
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bytes.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatal(got)
		}
		ed := got[0].Fixes[0].Edits()[0]
		out := src[:ed.Span.Start] + ed.NewText + src[ed.Span.End:]
		invocation := `$cases=array('', 'a', 'abba', 'abc', "a\0b", "\xFF\xFE\x80\xC0", "é日本語", "\r\n\t");$all='';for($byte=0;$byte<256;$byte++){$value=\chr($byte);$cases[]=$value;$all.=$value;}$cases[]=$all;$cases[]=$all.$all;
 foreach($cases as $input){$original=$input;$positional=backwards($input);$named=backwards(bytes:$input);echo \bin2hex($positional).':'.\bin2hex($named).':'.($input===$original?'same':'changed')."\n";}`
		before, err := phpcache.Run(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invocation)
		if err != nil {
			t.Fatal(err, string(before))
		}
		after, err := phpcache.Run(php, "-n", "-r", strings.TrimPrefix(out, "<?php")+invocation)
		if err != nil {
			t.Fatal(err, string(after))
		}
		if string(before) != string(after) {
			t.Errorf("byte behavior differs in namespace %q", prefix)
		}
	}
}
