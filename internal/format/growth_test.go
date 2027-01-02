package format

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/testing/testbudget"
)

// Formatting takes time in proportion to the source, however it is laid
// out: generated files hold lines and switches of thousands of elements.
// Each of these took ten seconds or more when a token looked its line, its
// brackets or its indented regions up by going through those before it.
func TestLongSourcesStayLinear(t *testing.T) {
	check := keptCheck
	keptCheck = nil
	t.Cleanup(func() { keptCheck = check })
	settings, err := Resolve("per", false)
	if err != nil {
		t.Fatal(err)
	}
	repeat := func(n int, format string) string {
		var b strings.Builder
		for i := range n {
			fmt.Fprintf(&b, format, i)
		}
		return b.String()
	}
	for name, src := range map[string]string{
		"array":  "$a = [" + repeat(6000, "'k%d' => [1, 'v'], ") + "];\n",
		"items":  "$a = [" + repeat(6000, "$x->a(%d)->b, ") + "];\n",
		"calls":  repeat(12000, "f(%d, [1, 2]); ") + "\n",
		"switch": "switch ($x) {\n" + repeat(40000, "    case %d:\n        f();\n        break;\n") + "}\n",
	} {
		t.Run(name, func(t *testing.T) {
			start := testbudget.CPU()
			if r := Source("x.php", []byte("<?php\n"+src), Options{Settings: &settings.Settings}); r.Skipped != "" {
				t.Fatal(r.Skipped)
			}
			if d := testbudget.CPU() - start; d > testbudget.Of(3*time.Second) {
				t.Errorf("took %s", d)
			}
		})
	}
}
