package conformance

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/meta"
)

// TestMain refuses a -rule filter that names no rule: the exact ID is
// needed, and a misspelled one would otherwise run nothing and pass.
func TestMain(m *testing.M) {
	flag.Parse()
	if id := *ruleFilter; id != "" {
		if _, ok := meta.Lookup(id); !ok {
			fmt.Fprintf(os.Stderr, "-rule %s: no such rule%s\n", id, suggestion(id))
			os.Exit(2)
		}
	}
	os.Exit(m.Run())
}

// suggestion names the rule whose ID differs from id only in case.
func suggestion(id string) string {
	rules, _ := meta.All()
	for _, r := range rules {
		if strings.EqualFold(r.ID, id) {
			return " (did you mean " + r.ID + "?)"
		}
	}
	return ""
}
