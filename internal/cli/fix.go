package cli

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/output/diff"
	"github.com/janalis/custos/internal/platform/safeio"
	"github.com/janalis/custos/internal/project"
)

func cmdFix(args []string, stdout, stderr io.Writer, extra []analysis.Rule) (int, error) {
	c := newCommon("fix", stdout, stderr, extra)
	c.rules = fixableRules
	c.fs.BoolVar(&c.allowRisky, "allow-risky", false, "apply risky quick-fixes with documented assumptions")
	dry := c.fs.Bool("dry-run", false, "do not write files")
	showDiff := c.fs.Bool("diff", false, "print a unified diff of the changes")
	baselinePath := c.fs.String("baseline", "", "leave alone findings recorded in this baseline file (default: custos.json \"baseline\")")
	s, err := c.prepare(args)
	if err != nil {
		return 2, err
	}
	if _, err := s.applyBaseline(*baselinePath); err != nil {
		return 2, err
	}
	stop, err := c.startProfile()
	if err != nil {
		return 2, err
	}
	defer stop()
	outs := s.project.PrepareFixes()
	changed, edits, failed := 0, 0, 0
	for i, path := range s.project.Files {
		o := outs[i]
		if errors.Is(o.Err, project.ErrSkipped) {
			fmt.Fprintf(stderr, "custos: %v, not fixed\n", o.Err)
			continue
		}
		if o.Err != nil {
			fmt.Fprintln(stderr, "custos:", o.Err)
			failed++
			continue
		}
		if o.Broken {
			fmt.Fprintf(stderr, "custos: %s: does not parse, quick-fixes may be missing\n", filepath.ToSlash(path))
		}
		if o.Output == nil {
			continue
		}
		if *showDiff {
			fmt.Fprint(stdout, diff.Unified(filepath.ToSlash(path), string(o.Source), string(o.Output), 3))
		}
		if !*dry {
			if err := safeio.ReplaceFile(path, o.Source, o.Output, o.Perm); err != nil {
				fmt.Fprintln(stderr, "custos:", err)
				failed++
				continue
			}
		}
		changed++
		edits += o.Applied
	}
	verb := "fixed"
	if *dry {
		verb = "would fix"
	}
	fmt.Fprintf(stderr, "custos: %s %d file(s), %d edit(s)\n", verb, changed, edits)
	if failed > 0 {
		return 2, fmt.Errorf("%d file(s) could not be fixed", failed)
	}
	return 0, nil
}

// fixableRules are the registered rules that offer a quick-fix. fix applies
// nothing else, so running the others would only cost time; the fixture
// tests check that no other rule reports a quick-fix.
func fixableRules(rules []analysis.Rule) []analysis.Rule {
	var out []analysis.Rule
	for _, r := range rules {
		if d, _ := analysis.Describe(rules, r.ID()); d.Fix {
			out = append(out, r)
		}
	}
	return out
}
