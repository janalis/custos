package pdoexeczerorejectedasfailure

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

// TestChecks counts the findings on short sources.
func TestChecks(t *testing.T) {
	e := ruletest.Engine(t, New(), 0)
	for _, tc := range []struct {
		src  string
		want int
	}{
		{"\n$pdo = new PDO($dsn); if (!$pdo->exec('DELETE FROM jobs WHERE done = 1')) { throw new RuntimeException(); }\n", 1},
		{"\n$pdo = new PDO($dsn); if ($pdo->exec('DELETE FROM jobs WHERE done = 1') === false) { throw new RuntimeException(); }\n", 0},
		{"function f(PDO $p){if($p->exec('DELETE FROM x')==false){return false;}}", 1},
		{"function f(PDO $p){if(!$p->exec('DELETE FROM x')){echo 'none';}}", 0},
		{"if(false){\n$pdo = new PDO($dsn); if (!$pdo->exec('DELETE FROM jobs WHERE done = 1')) { throw new RuntimeException(); }\n}", 0},
	} {
		t.Run(tc.src, func(t *testing.T) {
			got := e.Analyze(syntax.Parse("check.php", []byte("<?php "+tc.src), syntax.Options{}))
			if len(got) != tc.want {
				t.Fatalf("got %d, want %d: %+v", len(got), tc.want, got)
			}
		})
	}
}
