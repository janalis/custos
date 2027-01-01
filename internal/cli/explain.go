package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/meta"
	"github.com/janalis/custos/internal/project/config"
)

func cmdExplain(args []string, stdout, stderr io.Writer, extra []analysis.Rule) error {
	fs := newFlagSet("explain", stdout, stderr)
	fs.Usage = func() { fmt.Fprintln(stdout, "usage: custos explain <rule>") }
	if err := fs.Parse(args); err != nil {
		return err
	}
	if args = fs.Args(); len(args) != 1 {
		return errors.New("usage: custos explain <rule>")
	}
	custom := extra
	m, err := analysis.Resolve(custom, args[0])
	if err != nil {
		// Not a built-in rule: maybe a custom rule of the project here.
		cfg, err := config.Load(".", extra...)
		if err != nil {
			return err
		}
		custom = cfg.Registry(extra)
		if m, err = analysis.Resolve(custom, args[0]); err != nil {
			return err
		}
	}
	d, described := analysis.Describe(custom, m.ID)
	explainRule(stdout, m, d, described)
	return nil
}

func explainRule(stdout io.Writer, m *meta.Rule, d meta.Description, described bool) {
	def := "enabled by default"
	if !m.OnByDefault() {
		def = "disabled by default"
	}
	if m.Experimental {
		def += ", experimental"
	}
	if m.TypeCheck != "" {
		def += ", on with typeCheck: " + m.TypeCheck
	}
	fix := ""
	if described && d.Fix {
		fix = ", has a quick-fix"
	}
	name, suppression := m.ID, "@custos-ignore "+m.ID
	if m.LegacyID != "" {
		name += " (" + m.LegacyID + ")"
		suppression = "@noinspection " + m.LegacyID
	}
	fmt.Fprintf(stdout, "%s\n  group: %s, severity: %s, %s%s\n  suppress with: %s\n\n", name, m.Group, m.Severity, def, fix, suppression)
	if described {
		fmt.Fprintln(stdout, d.Summary)
		if d.Options != "" {
			fmt.Fprintf(stdout, "\nOptions:\n%s\n", d.Options)
		}
	}
}
