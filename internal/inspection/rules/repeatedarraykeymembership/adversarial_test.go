package repeatedarraykeymembership

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/testing/phpcache"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestNoncanonicalNumericStringKeys(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(sample), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal(got)
	}
	if got[0].Fixes[0].Risky {
		t.Fatal("expected safe fix")
	}
	edit := got[0].Fixes[0].Edits()[0]
	fixed := sample[:edit.Span.Start] + edit.NewText + sample[edit.Span.End:]
	invocation := `function rawKeys(){${"1"}=42;${"0"}=43;${"-1"}=44;${"01"}=45;return get_defined_vars();}$map=rawKeys();$map[1]='canonical';echo serialize(keyMembership(array('1',1,'0',0,'-1',-1,'01'),$map));`
	before, err := phpcache.Run(php, "-n", "-r", strings.TrimPrefix(sample, "<?php")+invocation)
	if err != nil {
		t.Fatal(err, string(before))
	}
	after, err := phpcache.Run(php, "-n", "-r", strings.TrimPrefix(fixed, "<?php")+invocation)
	if err != nil {
		t.Fatal(err, string(after))
	}
	if string(before) != string(after) {
		t.Fatalf("noncanonical keys: original %s != fixed %s", before, after)
	}
}
