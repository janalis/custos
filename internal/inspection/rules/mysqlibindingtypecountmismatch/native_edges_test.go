package mysqlibindingtypecountmismatch

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestOperationalBoundaries(t *testing.T) {
	engine := ruletest.Engine(t, New(), 0)
	for _, tc := range []struct {
		source string
		want   int
	}{{"function named(mysqli_stmt $s){$s->bind_param(types:\"i\",var:$id);}", 0}} {
		t.Run(tc.source, func(t *testing.T) {
			got := engine.Analyze(syntax.Parse("case.php", []byte("<?php "+tc.source), syntax.Options{}))
			if len(got) != tc.want {
				t.Fatalf("got %d want %d: %+v", len(got), tc.want, got)
			}
		})
	}
}
