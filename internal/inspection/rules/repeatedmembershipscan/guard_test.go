package repeatedmembershipscan

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

func TestStatementShapes(t *testing.T) {
	for _, src := range []string{"<?php ;", "<?php {}", "<?php {;}", "<?php {;;}"} {
		f := syntax.ParseBest("shape.php", []byte(src), syntax.Options{})
		astquery.SoleStatement(f.Stmts[0])
	}
	astquery.BareVariableName(nil)
}
