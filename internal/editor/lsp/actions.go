package lsp

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/project/baseline"
)

// actionData identifies a fix for lazy resolution.
type actionData struct {
	Snapshot uint64 `json:"snapshot"`
	URI      string `json:"uri"`
	Version  int    `json:"version"`
	Rule     string `json:"rule,omitempty"`
	Start    uint32 `json:"start,omitempty"`
	End      uint32 `json:"end,omitempty"`
	Fix      int    `json:"fix,omitempty"`
	All      bool   `json:"all,omitempty"`
	// Suppress asks for a `// @custos-ignore <Rule>` comment instead of a fixing.
	Suppress bool `json:"suppress,omitempty"`
}

// fixTitle is a quick-fix's title, marked when the fix is risky: it rests
// on documented behavioral assumptions, so it is never preferred either.
func fixTitle(fx diagnostic.Fix) string {
	if fx.Risky {
		return fx.Title + " (risky)"
	}
	return fx.Title
}

// allowRisky reports whether the editor settings (initializationOptions)
// opt into risky fixes for fix-all, like `custos fix --allow-risky`.
func (s *Server) allowRisky() bool {
	s.mu.Lock()
	opts := s.initOpts
	s.mu.Unlock()
	var editor struct {
		AllowRisky bool `json:"allowRisky"`
	}
	return json.Unmarshal(opts, &editor) == nil && editor.AllowRisky
}

// maxSuppressions bounds the suppressions one request is offered: each is
// checked by analyzing the document again. A cursor's line has far fewer;
// a selection of the whole file could have hundreds.
const maxSuppressions = 50

// codeActions lists the actions on the findings in the range of p.
func (s *Server) codeActions(ctx context.Context, v view, p codeActionParams) []codeAction {
	if !v.fresh() {
		// Edited, and not analyzed again yet. An editor fixing on save asks
		// right after the last key: that is computed from the text.
		if a, ok := s.fixAllNow(ctx, v, p); ok {
			return []codeAction{a}
		}
		return []codeAction{}
	}
	d, lines, findings, version, snapshot := v.doc, v.lines, v.findings, v.version, v.snapshot

	start := lines.OffsetUTF16(p.Range.Start.Line, p.Range.Start.Character)
	end := lines.OffsetUTF16(p.Range.End.Line, p.Range.End.Character)
	actions := []codeAction{}
	fixable, risky := 0, s.allowRisky()
	// Diagnostics the client sends back identify findings exactly via data.
	named := map[diagData]bool{}
	for _, d := range p.Context.Diagnostics {
		if d.Data != nil {
			named[*d.Data] = true
		}
	}
	var suppress []codeAction
	for _, f := range findings {
		if ctx.Err() != nil {
			return nil
		}
		// Fix-all applies the first fix of a finding, when allowed to.
		if len(f.Fixes) > 0 && (risky || !f.Fixes[0].Risky) {
			fixable++
		}
		inRange := f.Span.End >= start && f.Span.Start <= end
		if !p.wants("quickfix") || (!inRange && !named[diagData{Rule: f.Rule, Start: f.Span.Start, End: f.Span.End}]) {
			continue
		}
		diag := toDiagnostic(lines, f)
		preferred := slices.IndexFunc(f.Fixes, func(fx diagnostic.Fix) bool { return !fx.Risky })
		for i, fx := range f.Fixes {
			data := actionData{URI: p.TextDocument.URI, Version: version, Snapshot: snapshot, Rule: f.Rule, Start: f.Span.Start, End: f.Span.End, Fix: i}
			a := codeAction{Title: fixTitle(fx), Kind: "quickfix", Diagnostics: []protocolDiagnostic{diag}, IsPreferred: i == preferred, Data: mustJSON(data)}
			if !s.resolve {
				// A fix that cannot apply (its edits fail, or it needs a
				// newer PHP version than the target) is not offered.
				if a.Edit = s.buildEdit(ctx, data); a.Edit == nil {
					continue
				}
			}
			actions = append(actions, a)
		}
		if len(suppress) == maxSuppressions {
			continue
		}
		data := actionData{URI: p.TextDocument.URI, Version: version, Snapshot: snapshot, Rule: f.Rule, Start: f.Span.Start, End: f.Span.End, Suppress: true}
		a := codeAction{Title: "Suppress " + f.Rule + " for this statement", Kind: "quickfix", Diagnostics: []protocolDiagnostic{diag}, Data: mustJSON(data)}
		// Only offered when it works (a line to annotate, and re-analysis
		// confirms just this finding goes away), even with lazy resolve.
		edit := s.buildEdit(ctx, data)
		if edit == nil {
			continue
		}
		if !s.resolve {
			a.Edit = edit
		}
		suppress = append(suppress, a)
	}
	// Fixes first, then the suppressions (less often wanted).
	actions = append(actions, suppress...)
	switch {
	case fixable == 0 || !p.wants(kindFixAll):
	case s.resolve && len(p.Context.Only) == 0:
		// Listed in a menu: computed once chosen.
		data := actionData{URI: p.TextDocument.URI, Version: version, Snapshot: snapshot, All: true}
		actions = append(actions, codeAction{Title: fixAllTitle, Kind: kindFixAll, Data: mustJSON(data)})
	default:
		if edit := s.fixAll(ctx, v); edit != nil {
			actions = append(actions, codeAction{Title: fixAllTitle, Kind: kindFixAll, Edit: edit})
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.docs[p.TextDocument.URI] != d || d.analyzed != version || d.version != version || d.snapshot != snapshot || d.analysisEngine != s.engine {
		return []codeAction{}
	}
	return actions
}

const fixAllTitle = "custos: fix all problems in file"

// wants reports whether the client takes actions of kind: it names no
// kinds, that one or a parent of it.
func (p codeActionParams) wants(kind string) bool {
	return len(p.Context.Only) == 0 || slices.ContainsFunc(p.Context.Only, func(k string) bool {
		return kind == k || strings.HasPrefix(kind, k+".")
	})
}

// fixAllNow is the fix-all action with its edit, for a client asking for
// that kind by name; false when it does not, or nothing would change.
func (s *Server) fixAllNow(ctx context.Context, v view, p codeActionParams) (codeAction, bool) {
	if len(p.Context.Only) == 0 || !p.wants(kindFixAll) {
		return codeAction{}, false
	}
	edit := s.fixAll(ctx, v)
	return codeAction{Title: fixAllTitle, Kind: kindFixAll, Edit: edit}, edit != nil
}

// fixAll is the edit applying every quick-fix allowed to the text of v; nil
// when none applies, or the document changed meanwhile.
func (s *Server) fixAll(ctx context.Context, v view) *workspaceEdit {
	if v.doc == nil || v.engine == nil || v.cfg == nil {
		return nil
	}
	res := fixing.FixSourceContext(ctx, withBaseline(v.engine, v.baseline), v.path, v.text, fixing.Options{Parse: v.cfg.Parse(), AllowRisky: s.allowRisky(), Hidden: v.baseline.Hidden(v.path)})
	if res.Applied == 0 {
		return nil
	}
	edit := s.docEdit(v.uri, v.version, v.lines, []diagnostic.TextEdit{{Span: syntax.Span{Start: 0, End: uint32(len(v.text))}, NewText: string(res.Source)}})
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.current(v) {
		return nil
	}
	return edit
}

func (s *Server) resolveAction(ctx context.Context, a codeAction) (any, *rpcError) {
	var data actionData
	if err := json.Unmarshal(a.Data, &data); err != nil {
		return nil, &rpcError{Code: codeInvalidParams, Message: "bad code action data"}
	}
	if data.All {
		v := s.view(data.URI)
		if v.fresh() && v.version == data.Version && v.snapshot == data.Snapshot {
			if a.Edit = s.fixAll(ctx, v); a.Edit == nil {
				return nil, &rpcError{Code: codeRequestFailed, Message: "no quick-fix applies to this file"}
			}
		}
	} else {
		a.Edit = s.buildEdit(ctx, data)
	}
	if a.Edit == nil {
		return nil, &rpcError{Code: codeRequestFailed, Message: "fix no longer applies: the document changed, or the result would not parse, need a newer PHP version than the project targets or change the text the file prints"}
	}
	return a, nil
}

// buildEdit computes the workspace edit for a fix or a suppression.
func (s *Server) buildEdit(ctx context.Context, data actionData) *workspaceEdit {
	s.mu.Lock()
	d, ok := s.docs[data.URI]
	// No engine (no configuration loaded): never analyzed by one.
	if !ok || s.engine == nil || d.version != data.Version || d.analyzed != d.version || d.analysisEngine != s.engine || d.snapshot != data.Snapshot {
		s.mu.Unlock()
		return nil
	}
	text, lines, findings, path, e, cfg, bl := d.text, d.lines, d.findings, d.path, s.engine, s.cfg, s.baseline
	s.mu.Unlock()

	var edits []diagnostic.TextEdit
	if data.Suppress {
		edit, ok := suppressEdit(withBaseline(e, bl), bl, path, text, findings, data, cfg.Parse())
		if !ok {
			return nil
		}
		edits = []diagnostic.TextEdit{edit}
	} else {
		for _, f := range findings {
			if f.Rule == data.Rule && f.Span.Start == data.Start && f.Span.End == data.End && data.Fix >= 0 && data.Fix < len(f.Fixes) {
				edits, _ = fixing.Edits(f.Fixes[data.Fix])
				break
			}
		}
		if edits == nil || !fixing.Sound(edits, len(text)) {
			return nil
		}
		out, _ := fixing.Apply(text, edits)
		if fixing.CheckOutput(path, text, syntax.ParseBest(path, out, cfg.Parse()), cfg.Parse()) != nil {
			return nil
		}
	}
	edit := s.docEdit(data.URI, data.Version, lines, edits)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.docs[data.URI] != d || d.version != data.Version || d.analyzed != d.version || d.snapshot != data.Snapshot || s.engine != e || s.baseline != bl {
		return nil
	}
	return edit
}

// docEdit is an edit of one document, in the form the client takes.
func (s *Server) docEdit(uri string, version int, lines *syntax.LineIndex, edits []diagnostic.TextEdit) *workspaceEdit {
	tes := make([]textEdit, 0, len(edits))
	for _, e := range edits {
		tes = append(tes, textEdit{Range: toRange(lines, e.Span), NewText: e.NewText})
	}
	if s.plainEdits {
		return &workspaceEdit{Changes: map[string][]textEdit{uri: tes}}
	}
	v := version
	return &workspaceEdit{DocumentChanges: []textDocumentEdit{{TextDocument: versionedTextDocumentIdentifier{URI: uri, Version: &v}, Edits: tes}}}
}

func (s *Server) executeCommand(ctx context.Context, p executeCommandParams) (any, *rpcError) {
	if len(p.Arguments) == 0 {
		return nil, &rpcError{Code: codeInvalidParams, Message: "missing document URI argument"}
	}
	var uri string
	if err := json.Unmarshal(p.Arguments[0], &uri); err != nil {
		return nil, &rpcError{Code: codeInvalidParams, Message: "first argument must be a document URI"}
	}
	var only string
	if p.Command == cmdFixRule {
		if len(p.Arguments) < 2 || json.Unmarshal(p.Arguments[1], &only) != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "custos.fixRule needs (uri, ruleId)"}
		}
	} else if p.Command != cmdFixFile {
		return nil, &rpcError{Code: codeMethodNotFound, Message: "unknown command " + p.Command}
	}
	s.mu.Lock()
	d, ok := s.docs[uri]
	if !ok {
		s.mu.Unlock()
		return nil, &rpcError{Code: codeInvalidParams, Message: "document not open"}
	}
	text, lines, version, path, e, cfg, revision, bl := d.text, d.lines, d.version, d.path, s.engine, s.cfg, d.revision, s.baseline
	s.mu.Unlock()
	if e == nil || cfg == nil {
		return nil, &rpcError{Code: codeRequestFailed, Message: "no configuration loaded"}
	}
	opt := fixing.Options{Parse: cfg.Parse(), AllowRisky: s.allowRisky(), Hidden: bl.Hidden(path)}
	if only != "" {
		m, err := analysis.Resolve(cfg.Registry(s.rules), only)
		if err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: err.Error()}
		}
		opt.Filter = func(f diagnostic.Finding) bool { return f.Rule == m.ID }
	}
	res := fixing.FixSourceContext(ctx, withBaseline(e, bl), path, text, opt)
	if res.Applied == 0 || ctx.Err() != nil {
		return nil, nil
	}
	edit := s.docEdit(uri, version, lines, []diagnostic.TextEdit{{Span: syntax.Span{Start: 0, End: uint32(len(text))}, NewText: string(res.Source)}})
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.docs[uri] != d || d.version != version || d.revision != revision || s.engine != e || s.baseline != bl {
		return nil, &rpcError{Code: codeRequestFailed, Message: "analysis changed; rerun the fix command"}
	}
	if err := s.c.request("workspace/applyEdit", map[string]any{"label": "custos fix", "edit": edit}); err != nil {
		return nil, &rpcError{Code: codeInternalError, Message: err.Error()}
	}
	return nil, nil
}

// suppressEdit builds the `// @custos-ignore` edit for one finding and checks
// it by re-analyzing the edited source: exactly that finding must go away
// (a comment before a file's first statement would silence the rule in the
// whole file, so such an edit is refused). e analyzes with baseline bl,
// which hides the findings it covers from both counts. Only the finding's
// rule runs: no other counts.
func suppressEdit(e *analysis.Engine, bl *baseline.Baseline, path string, text []byte, findings []diagnostic.Finding, data actionData, opt syntax.Options) (diagnostic.TextEdit, bool) {
	before := 0
	found := false
	for _, f := range findings {
		if f.Rule == data.Rule {
			before++
			found = found || (f.Span.Start == data.Start && f.Span.End == data.End)
		}
	}
	if !found {
		return diagnostic.TextEdit{}, false
	}
	edit, ok := analysis.SuppressEdit(syntax.ParseBest(path, text, opt), data.Rule, syntax.Span{Start: data.Start, End: data.End})
	if !ok {
		return diagnostic.TextEdit{}, false
	}
	edited := make([]byte, 0, len(text)+len(edit.NewText))
	edited = append(append(append(edited, text[:edit.Span.Start]...), edit.NewText...), text[edit.Span.Start:]...)
	remaining := e.Running(data.Rule).Analyze(syntax.ParseBest(path, edited, opt))
	if bl != nil {
		remaining = bl.FilterFindings(path, edited, remaining)
	}
	after := 0
	for _, f := range remaining {
		if f.Rule == data.Rule {
			after++
		}
	}
	return edit, after == before-1
}
