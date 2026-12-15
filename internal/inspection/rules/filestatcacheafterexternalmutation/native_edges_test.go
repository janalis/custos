package filestatcacheafterexternalmutation

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestOperationalBoundaries(t *testing.T) {
	engine := ruletest.Engine(t, New(), phpversion.PHP82)
	for _, tc := range []struct {
		source string
		want   int
	}{
		{"$x=1;exec(\"touch /tmp/a\");filesize(\"/tmp/a\");", 0},
		{"echo 1;exec(\"touch /tmp/a\");filesize(\"/tmp/a\");", 0},
		{"$x=filesize(\"/tmp/a\");exec(\"touch /tmp/a; printf done\");filesize(\"/tmp/a\");", 0},
		{"$x=filemtime(\"/tmp/a\");system(\"truncate -s 0 /tmp/a\");filemtime(\"/tmp/a\");", 1},
	} {
		t.Run(tc.source, func(t *testing.T) {
			got := engine.Analyze(syntax.Parse("case.php", []byte("<?php "+tc.source), syntax.Options{}))
			if len(got) != tc.want {
				t.Fatalf("got %d want %d: %+v", len(got), tc.want, got)
			}
		})
	}
}
