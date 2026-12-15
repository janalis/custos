package contentdispositionfilenameneedsquoting

import (
	"os"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/conformance"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestUnreachableCall(t *testing.T) {
	raw, err := os.ReadFile("testdata/basic.php")
	if err != nil {
		t.Fatal(err)
	}
	src, _, err := conformance.ParseMarkup(raw)
	if err != nil {
		t.Fatal(err)
	}
	body := strings.TrimPrefix(string(src), "<?php")
	e := ruletest.Engine(t, New(), 0)
	file := syntax.Parse("dead.php", []byte("<?php function unreachable(){return;"+body+"}"), syntax.Options{})
	if len(file.Errors) != 0 {
		t.Fatal(file.Errors)
	}
	if got := e.Analyze(file); len(got) != 0 {
		t.Fatalf("dead call: %+v", got)
	}
}
