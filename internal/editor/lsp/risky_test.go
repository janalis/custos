package lsp

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/meta"
	"github.com/janalis/custos/internal/php/syntax"
)

// riskyRule flags every `;` empty statement with a risky fix first (a
// comment in its place) and a safe one second (deleting it).
type riskyRule struct{}

func (riskyRule) ID() string { return "RiskyDemo" }
func (riskyRule) Facts() meta.Rule {
	return meta.Rule{ID: "RiskyDemo", Group: "Custom", Severity: diagnostic.SeverityWarning, EnabledByDefault: true, HasFix: true}
}
func (riskyRule) Description() meta.Description { return meta.Description{} }
func (riskyRule) Kinds() []syntax.NodeKind      { return []syntax.NodeKind{syntax.KNop} }
func (riskyRule) Check(ctx *analysis.Context, n syntax.Node) {
	sp := n.Span()
	ctx.Report(sp, "empty statement",
		diagnostic.Fix{Title: "Rewrite", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: sp, NewText: "/*r*/"}} }},
		diagnostic.Fix{Title: "Remove", Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: sp, NewText: ""}} }},
	)
}

// TestRiskyFixesLabeledNotPreferred: a risky quick-fix carries "(risky)" in
// its title and the first safe fix is the preferred one.
func TestRiskyFixesLabeledNotPreferred(t *testing.T) {
	useRules(t)
	cl := startServerWith(t, []analysis.Rule{riskyRule{}})
	cl.initialize(map[string]any{"rootUri": "file://" + t.TempDir()})
	uri := "file:///tmp/risky.php"
	cl.open(uri, "<?php\n;\n")
	cl.diagsFor(uri)
	params := map[string]any{"textDocument": map[string]any{"uri": uri}, "range": map[string]any{"start": map[string]any{"line": 1, "character": 0}, "end": map[string]any{"line": 1, "character": 1}}, "context": map[string]any{"only": []string{"quickfix"}}}
	var titles []string
	preferred := map[string]bool{}
	actionsUntil(t, cl, params, func(actions []codeAction) bool {
		titles, preferred = nil, map[string]bool{}
		for _, a := range actions {
			titles = append(titles, a.Title)
			preferred[a.Title] = a.IsPreferred
		}
		return len(actions) > 0
	})
	if !strings.Contains(strings.Join(titles, "|"), "Rewrite (risky)|Remove") || preferred["Rewrite (risky)"] || !preferred["Remove"] {
		t.Fatalf("titles %v, preferred %v", titles, preferred)
	}
}

// TestFixAllAllowRisky: fix-all leaves risky fixes alone unless the editor
// settings set allowRisky, like `custos fix --allow-risky`.
func TestFixAllAllowRisky(t *testing.T) {
	useRules(t)
	for _, allow := range []bool{false, true} {
		cl := startServerWith(t, []analysis.Rule{riskyRule{}})
		cl.initialize(map[string]any{"rootUri": "file://" + t.TempDir(), "initializationOptions": map[string]any{"allowRisky": allow}})
		uri := "file:///tmp/risky.php"
		cl.open(uri, "<?php\n;\n")
		cl.diagsFor(uri)
		raw := json.RawMessage(mustString(60))
		_ = cl.c.write(&message{ID: &raw, Method: "workspace/executeCommand", Params: mustJSON(map[string]any{"command": cmdFixFile, "arguments": []any{uri}})})
		m := cl.waitFor("fix reply", func(m *message) bool {
			return m.Method == "workspace/applyEdit" || (m.ID != nil && string(*m.ID) == string(raw) && m.Method == "")
		})
		if applied := m.Method == "workspace/applyEdit"; applied != allow || (allow && !strings.Contains(string(m.Params), "/*r*/")) {
			t.Fatalf("allowRisky %v: %s %s", allow, m.Method, m.Params)
		}
	}
}
