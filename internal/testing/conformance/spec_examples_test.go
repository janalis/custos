package conformance

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/meta"
)

const specsRoot = "../../../specs"

// firstPHPExample matches the first php block of a spec's Examples section:
// the block the rule reference renders, with its findings highlighted.
var firstPHPExample = regexp.MustCompile("(?s)```php\n(.*?)```\n")

// specExample returns the first php block of the "## Examples" section of
// md, or "" when there is none.
func specExample(md string) string {
	_, section, ok := strings.Cut(md, "\n## Examples\n")
	if !ok {
		return ""
	}
	if end := strings.Index(section, "\n## "); end >= 0 {
		section = section[:end]
	}
	m := firstPHPExample.FindStringSubmatch(section)
	if m == nil {
		return ""
	}
	return m[1]
}

// TestSpecExamples runs each Complexity rule on the example its rule page
// shows and requires exactly the findings the example marks, so the
// documentation cannot drift from the rule.
func TestSpecExamples(t *testing.T) {
	rules, err := meta.All()
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, r := range rules {
		if r.Group != "Complexity" || !wanted([]string{r.ID}) {
			continue
		}
		t.Run(r.ID, func(t *testing.T) {
			md, err := os.ReadFile(filepath.Join(specsRoot, r.ID+".md"))
			if err != nil {
				t.Fatal(err)
			}
			example := specExample(string(md))
			if !strings.Contains(example, ` descr="`) {
				t.Fatal("the first example of the spec marks no finding, so the rule page shows none")
			}
			marked := []byte(example)
			if !strings.HasPrefix(strings.TrimSpace(example), "<?") {
				marked = append([]byte("<?php\n"), marked...)
			}
			req := Request{Path: r.ID + ".php", Rules: []string{r.ID}}
			res, err := Check(engine, req, marked, nil, CompareOptions{Messages: true})
			if err != nil {
				t.Fatal(err)
			}
			reportResult(t, res)
		})
		checked++
	}
	if checked == 0 && *ruleFilter == "" {
		t.Fatal("no Complexity rule found")
	}
}

func TestSpecExample(t *testing.T) {
	md := "# R\n\n## Detection\n\n```php\nskip();\n```\n\n## Examples\n\nProse.\n\n```php\nfirst();\n```\n\n```php\nsecond();\n```\n\n## Divergences\n"
	if got := specExample(md); got != "first();\n" {
		t.Errorf("got %q", got)
	}
	for _, md := range []string{"# R\n", "## Examples\n\nnone\n\n## Next\n\n```php\nx();\n```\n"} {
		if got := specExample(md); got != "" {
			t.Errorf("%q: got %q", md, got)
		}
	}
}
