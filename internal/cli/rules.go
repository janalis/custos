package cli

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/meta"
	"github.com/janalis/custos/internal/project/config"
)

func cmdRules(args []string, stdout, stderr io.Writer, extra []analysis.Rule) error {
	fs := newFlagSet("rules", stdout, stderr)
	asJSON := fs.Bool("json", false, "JSON output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := noArgs("rules", fs.Args()); err != nil {
		return err
	}
	all, err := catalogue()
	if err != nil {
		return err
	}
	// The catalogue is listed even when the project's configuration is
	// broken: valid rule IDs are what fixing it needs.
	cfg, err := config.Load(".", extra...)
	if err != nil {
		fmt.Fprintf(stderr, "custos: %v (custom rules not listed)\n", err)
		cfg = &config.Config{}
	}
	implemented := map[string]bool{}
	for _, r := range registry() {
		implemented[r.ID()] = true
	}
	own := cfg.Registry(extra)
	for _, r := range own {
		implemented[r.ID()] = true
	}
	all = analysis.AllFacts(all, own)
	if *asJSON {
		type row struct {
			meta.Rule
			Implemented bool `json:"implemented"`
		}
		var out []row
		for _, r := range all {
			out = append(out, row{r, implemented[r.ID]})
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	}
	for _, r := range all {
		mark := " "
		if implemented[r.ID] {
			mark = "✓"
		}
		def := "off"
		if r.OnByDefault() {
			def = "on"
		}
		fmt.Fprintf(stdout, "%s %-45s %-26s %-8s %s\n", mark, r.ID, r.Group, r.Severity, def)
	}
	return nil
}
