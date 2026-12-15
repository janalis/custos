package validatedintegerzerorejected

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestAuditFixPreservesValidationComment(t *testing.T) {
	src := []byte("<?php if(! /* zero is accepted */ (filter_var($v,FILTER_VALIDATE_INT))){reject();}")
	e := ruletest.Engine(t, New(), 0)
	got := e.Analyze(syntax.Parse("comment.php", src, syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatalf("findings %+v", got)
	}
	fixed, _ := fixing.Apply(src, got[0].Fixes[0].Edits())
	if !strings.Contains(string(fixed), "/* zero is accepted */") {
		t.Fatalf("lost comment: %s", fixed)
	}
}
