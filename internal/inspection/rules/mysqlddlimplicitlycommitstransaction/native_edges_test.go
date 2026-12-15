package mysqlddlimplicitlycommitstransaction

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
	}{
		{"function unknown(PDO $p){$p->rollBack();}", 0},
		{"$p=new PDO(\"mysql:host=x\");$p->beginTransaction();$p->commit();$p->rollBack();", 0},
		{"$p=new PDO(\"mysql:host=x\");$p->beginTransaction();$p->exec($query);$p->rollBack();", 0},
	} {
		t.Run(tc.source, func(t *testing.T) {
			got := engine.Analyze(syntax.Parse("case.php", []byte("<?php "+tc.source), syntax.Options{}))
			if len(got) != tc.want {
				t.Fatalf("got %d want %d: %+v", len(got), tc.want, got)
			}
		})
	}
}
