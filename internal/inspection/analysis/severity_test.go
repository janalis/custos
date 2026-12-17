package analysis_test

import (
	"testing"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

// twoClassRule reports one finding at its own severity and one at an
// explicit info severity, as rules with several problem classes do.
type twoClassRule struct{ ownRule }

func (twoClassRule) Check(ctx *analysis.Context, n syntax.Node) {
	ctx.ReportNode(n, "own")
	ctx.ReportSeverity(n.Span(), diagnostic.SeverityInfo, "other")
}

func TestConfiguredSeverityOverridesReportSeverity(t *testing.T) {
	src := syntax.Parse("a.php", []byte("<?php f();"), syntax.Options{})
	rules := []analysis.Rule{twoClassRule{ownRule{"Two"}}}
	cases := []struct {
		name string
		cfg  analysis.Config
		want [2]diagnostic.Severity
	}{
		{"default", analysis.Config{}, [2]diagnostic.Severity{diagnostic.SeverityWarning, diagnostic.SeverityInfo}},
		{
			"configured",
			analysis.Config{Rules: map[string]analysis.RuleConfig{"Two": {Severity: diagnostic.SeverityError}}},
			[2]diagnostic.Severity{diagnostic.SeverityError, diagnostic.SeverityError},
		},
	}
	for _, c := range cases {
		e, err := analysis.NewEngine(rules, c.cfg)
		if err != nil {
			t.Fatal(err)
		}
		got := e.Analyze(src)
		if len(got) != 2 || got[0].Severity != c.want[0] || got[1].Severity != c.want[1] {
			t.Fatalf("%s: %+v", c.name, got)
		}
	}
}
