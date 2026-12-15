package shortstreamreadunchecked

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestAuditGuardInvalidation(t *testing.T) {
	e := ruletest.Engine(t, New(), 0)
	got := e.Analyze(syntax.Parse("audit.php", []byte("<?php $v=fread($h,4);if(strlen($v)===4){$v=fread($h,4);unpack('Nsize',$v);}"), syntax.Options{}))
	if len(got) != 1 {
		t.Fatalf("new result wrongly inherits guard: %+v", got)
	}
}
