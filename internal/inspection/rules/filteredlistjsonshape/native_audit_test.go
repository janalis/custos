package filteredlistjsonshape

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestAuditExplicitIntent(t *testing.T) {
	e := ruletest.Engine(t, New(), 0)
	for _, src := range []string{"json_encode(array_filter([0,1]),JSON_FORCE_OBJECT);", "json_encode(array_filter([0,1]),$unknownFlags);"} {
		got := e.Analyze(syntax.Parse("audit.php", []byte("<?php "+src), syntax.Options{}))
		if len(got) != 0 {
			t.Fatalf("explicit intent produced %+v", got)
		}
	}
}
