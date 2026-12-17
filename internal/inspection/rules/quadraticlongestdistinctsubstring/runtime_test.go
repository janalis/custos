package quadraticlongestdistinctsubstring

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/testing/phpcache"

	"github.com/janalis/custos/internal/fixing"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestPHPDifferential(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, kind := range []string{"function", "method", "closure", "strict", "namespace"} {
		src := sample
		call := "distinctLength($text)"
		switch kind {
		case "method":
			src = strings.Replace(src, "function distinctLength", "class Window{function distinctLength", 1) + "}"
			call = "(new Window)->distinctLength($text)"
		case "closure":
			src = strings.Replace(src, "function distinctLength", "$run=function", 1) + ";"
			call = "$run($text)"
		case "strict":
			src = strings.Replace(src, "<?php", "<?php declare(strict_types=1);", 1)
		case "namespace":
			src = strings.Replace(src, "strlen(", "\\strlen(", 1)
			src = strings.Replace(src, "<?php", `<?php namespace ByteProof;function strlen($s){throw new \RuntimeException('strlen');}function ord($s){throw new \RuntimeException('ord');}function array_fill($a,$b,$c){throw new \RuntimeException('fill');}`, 1)
		}
		fixed := fixing.FixSource(ruletest.Engine(t, New(), phpversion.PHP80), "bytes.php", []byte(src), fixing.Options{AllowRisky: true})
		if fixed.Applied != 1 {
			t.Fatal(kind, "missing fix")
		}
		invoke := `$cases=['','a','aaaa','abcabcbb','bbbbb','pwwkew','abba','0123456789012',"a\0b\0c","\xff\xc3\xa9\x80\xc3\xa9"];$all='';for($byte=0;$byte<256;$byte++){$all.=chr($byte);}$cases[]=$all;$cases[]=$all.$all;mt_srand(1824);for($case=0;$case<1800;$case++){$text='';for($i=0;$i<$case%85;$i++){$text.=chr(mt_rand(0,$case%2?255:4));}$cases[]=$text;}foreach($cases as $text){echo serialize(CALL);echo serialize($text);}`
		invoke = strings.ReplaceAll(invoke, "CALL", call)
		before, err := phpcache.Run(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invoke)
		if err != nil {
			t.Fatalf("%s: %v %s", kind, err, before)
		}
		after, err := phpcache.Run(php, "-n", "-r", strings.TrimPrefix(string(fixed.Source), "<?php")+invoke)
		if err != nil || string(before) != string(after) {
			t.Fatalf("%s: %v before%s after%s", kind, err, before, after)
		}
	}
}
