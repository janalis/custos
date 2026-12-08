package conformance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/meta"
)

const specsRoot = "../../../specs"

// specBlock is a fenced block of a spec section, read the way the rule
// reference (tools/internal/specmd) reads it.
type specBlock struct {
	lang, body, prose string
}

// specExamples returns the fenced blocks of md's Examples section as the
// rule reference finds them: the heading matched by prefix, a block opened
// by a line starting with ``` and closed by a line that is only ```.
func specExamples(md string) []specBlock {
	i := strings.Index(md, "\n## Examples")
	if i < 0 {
		return nil
	}
	section := md[i+len("\n## Examples"):]
	if j := strings.Index(section, "\n## "); j >= 0 {
		section = section[:j]
	}
	var out []specBlock
	var cur *specBlock
	var body, prose strings.Builder
	for _, line := range strings.Split(strings.TrimSpace(section), "\n") {
		switch {
		case cur == nil && strings.HasPrefix(line, "```"):
			cur = &specBlock{lang: strings.TrimSpace(strings.TrimPrefix(line, "```")), prose: strings.TrimSpace(prose.String())}
			body.Reset()
		case cur != nil && strings.TrimSpace(line) == "```":
			cur.body = body.String()
			out = append(out, *cur)
			cur = nil
			prose.Reset()
		case cur != nil:
			body.WriteString(line + "\n")
		default:
			prose.WriteString(line + "\n")
		}
	}
	return out
}

func withOpenTag(src string) []byte {
	if strings.HasPrefix(strings.TrimSpace(src), "<?") {
		return []byte(src)
	}
	return []byte("<?php\n" + src)
}

// TestSpecExamples runs each Complexity rule on the example its rule page
// shows and requires exactly the findings the example marks, and, when the
// page shows the quick-fix result, exactly that result, so the documentation
// cannot drift from the rule. The page formats the example for the spec's
// PHP range, which moves no finding; the rule runs at the default version,
// as an example may use syntax newer than the rule's minimum.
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
			blocks := specExamples(string(md))
			if len(blocks) == 0 || blocks[0].lang != "php" || !strings.Contains(blocks[0].body, ` descr="`) {
				t.Fatal("the Examples section does not open with a php block marking a finding, so the rule page shows no example")
			}
			var fixed []byte
			if d, _ := meta.Describe(r.ID); d.Fix && len(blocks) > 1 && blocks[1].prose == "" && blocks[1].lang == "php" && !strings.Contains(blocks[1].body, ` descr="`) {
				fixed = withOpenTag(blocks[1].body)
			}
			req := Request{Path: r.ID + ".php", Rules: []string{r.ID}, AllowRisky: true}
			res, err := Check(engine, req, withOpenTag(blocks[0].body), fixed, CompareOptions{Messages: true})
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

func TestSpecExampleParsing(t *testing.T) {
	md := "---\nphp: { min: \"7.4\", max: \"\" }\n---\n# R\n\n## Detection\n\n```php\nskip();\n```\n\n## Examples (PHP 8)\n\nProse.\n\n```php\nfirst();\n```\n```text\n```\n```\n\n## Divergences\n"
	got := specExamples(md)
	if len(got) != 2 || got[0] != (specBlock{lang: "php", body: "first();\n", prose: "(PHP 8)\n\nProse."}) || got[1] != (specBlock{lang: "text"}) {
		t.Errorf("got %+v", got)
	}
	if got := specExamples("# R\n"); got != nil {
		t.Errorf("no section: got %+v", got)
	}
	if string(withOpenTag("<?php\nx();\n")) != "<?php\nx();\n" || string(withOpenTag("x();\n")) != "<?php\nx();\n" {
		t.Error("open tag")
	}
}
