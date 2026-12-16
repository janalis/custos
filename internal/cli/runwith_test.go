package cli

import (
	"strings"
	"sync"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/pattern"
)

// RunWith calls with different rules may run at once: each sees its own.
func TestRunWithConcurrent(t *testing.T) {
	ids := []string{"FirstExtra", "SecondExtra"}
	var wg sync.WaitGroup
	for _, id := range ids {
		rule, err := pattern.Compile(pattern.Definition{ID: id, Match: pattern.Patterns{"f()"}, Message: "m"})
		if err != nil {
			t.Fatal(err)
		}
		for range 20 {
			wg.Go(func() {
				var out, errOut strings.Builder
				if code := RunWith("test", []string{"explain", id}, strings.NewReader(""), &out, &errOut, []analysis.Rule{rule}); code != 0 || !strings.Contains(out.String(), id) {
					t.Errorf("%s: exit %d, %q %q", id, code, out.String(), errOut.String())
				}
			})
		}
	}
	wg.Wait()
}
