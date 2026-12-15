package forgottendebugoutput

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

// TestFixtureFiles: E8 skips files under a Fixtures directory only.
func TestFixtureFiles(t *testing.T) {
	e := ruletest.Engine(t, New(), 0)
	for path, want := range map[string]int{
		"tests/Fixtures/dump_server.php": 0,
		`tests\Fixtures\dump_server.php`: 0,
		"tests/DumpServerTest.php":       1,
		"src/fixtures/dump.php":          1,
	} {
		got := e.Analyze(syntax.Parse(path, []byte("<?php var_dump($x);"), syntax.Options{}))
		if len(got) != want {
			t.Errorf("%s: got %d findings, want %d", path, len(got), want)
		}
	}
}
