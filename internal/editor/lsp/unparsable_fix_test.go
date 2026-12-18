package lsp

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

// breakingFixRule offers a fix that leaves the file unparsable.
type breakingFixRule struct{}

func (breakingFixRule) ID() string               { return "UnnecessarySemicolon" }
func (breakingFixRule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KNop} }
func (breakingFixRule) Check(ctx *analysis.Context, n syntax.Node) {
	ctx.Report(n.Span(), "breaks", diagnostic.Fix{Title: "Break", Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: n.Span(), NewText: "function ("}}
	}})
}

// TestQuickFixWithUnparsableOutputIsRefused: a quick-fix whose result
// parses worse than the buffer resolves to no edit, as MCP refuses it (a
// client without lazy resolve is not offered it).
func TestQuickFixWithUnparsableOutputIsRefused(t *testing.T) {
	useRules(t, breakingFixRule{})
	cl := startServer(t)
	resolveCaps := map[string]any{"textDocument": map[string]any{"codeAction": map[string]any{"resolveSupport": map[string]any{"properties": []string{"edit"}}}}}
	cl.initialize(map[string]any{"rootUri": "file://" + t.TempDir(), "capabilities": resolveCaps})
	uri := "file:///tmp/break.php"
	cl.open(uri, "<?php\n;\n")
	cl.diagsN(uri, 1)
	line := map[string]any{"line": 1, "character": 0}
	res := actionsUntil(t, cl, map[string]any{"textDocument": map[string]any{"uri": uri}, "range": map[string]any{"start": line, "end": line}, "context": map[string]any{"only": []string{"quickfix"}}}, func(a []codeAction) bool { return len(a) > 0 })
	var actions []codeAction
	_ = json.Unmarshal(res.Result, &actions)
	if len(actions) == 0 || actions[0].Title != "Break" {
		t.Fatalf("actions: %s", res.Result)
	}
	if res = cl.call(3, "codeAction/resolve", actions[0]); res.Error == nil || res.Error.Code != codeRequestFailed || !strings.Contains(res.Error.Message, "would not parse") {
		t.Fatalf("resolved: %s %+v", res.Result, res.Error)
	}
}

// overlappingFixRule offers a fix whose edits overlap: applying part of
// them would not be the fix.
type overlappingFixRule struct{}

func (overlappingFixRule) ID() string               { return "UnnecessarySemicolon" }
func (overlappingFixRule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KNop} }
func (overlappingFixRule) Check(ctx *analysis.Context, n syntax.Node) {
	ctx.Report(n.Span(), "overlaps", diagnostic.Fix{Title: "Overlap", Edits: func() []diagnostic.TextEdit {
		sp := n.Span()
		return []diagnostic.TextEdit{{Span: sp, NewText: "/* a */"}, {Span: syntax.Span{Start: sp.Start, End: sp.Start}, NewText: "/* b */"}}
	}})
}

// TestQuickFixWithOverlappingEditsIsRefused: a quick-fix whose edits
// conflict resolves to no edit, rather than to the part that applies, as
// MCP refuses it.
func TestQuickFixWithOverlappingEditsIsRefused(t *testing.T) {
	useRules(t, overlappingFixRule{})
	cl := startServer(t)
	resolveCaps := map[string]any{"textDocument": map[string]any{"codeAction": map[string]any{"resolveSupport": map[string]any{"properties": []string{"edit"}}}}}
	cl.initialize(map[string]any{"rootUri": "file://" + t.TempDir(), "capabilities": resolveCaps})
	uri := "file:///tmp/overlap.php"
	cl.open(uri, "<?php\n;\n")
	cl.diagsN(uri, 1)
	line := map[string]any{"line": 1, "character": 0}
	res := actionsUntil(t, cl, map[string]any{"textDocument": map[string]any{"uri": uri}, "range": map[string]any{"start": line, "end": line}, "context": map[string]any{"only": []string{"quickfix"}}}, func(a []codeAction) bool { return len(a) > 0 })
	var actions []codeAction
	_ = json.Unmarshal(res.Result, &actions)
	if len(actions) == 0 || actions[0].Title != "Overlap" {
		t.Fatalf("actions: %s", res.Result)
	}
	if res = cl.call(3, "codeAction/resolve", actions[0]); res.Error == nil || res.Error.Code != codeRequestFailed {
		t.Fatalf("resolved: %s %+v", res.Result, res.Error)
	}
}
