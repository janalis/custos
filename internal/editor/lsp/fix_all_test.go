package lsp

import (
	"io"
	"testing"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

func fixAllParams(uri string, only ...string) codeActionParams {
	p := freshActionParams(uri)
	p.Context.Only = only
	return p
}

func fixAllOf(actions []codeAction) *codeAction {
	for i := range actions {
		if actions[i].Kind == kindFixAll {
			return &actions[i]
		}
	}
	return nil
}

// TestFixOnSaveRightAfterTyping: an editor asking for fix-all before the
// delayed analysis of the last edit gets the fixes of the current text.
func TestFixOnSaveRightAfterTyping(t *testing.T) {
	s := whiteBox(t, t.TempDir(), io.Discard, testRule{})
	s.resolve = true
	uri := "file:///tmp/save.php"
	openFresh(s, uri, "<?php\n$a = 1;\n")
	freshChange(s, uri, 2, "<?php\n$a = 2;;\n")
	for _, only := range []string{kindFixAll, "source.fixAll", "source"} {
		got := s.actionsNow(fixAllParams(uri, only))
		if len(got) != 1 || got[0].Edit == nil || got[0].Edit.DocumentChanges[0].Edits[0].NewText != "<?php\n$a = 2;\n" {
			t.Errorf("%s: %+v", only, got)
		}
	}
	// A menu waits for the findings, and nothing to fix is no action.
	if got := s.actionsNow(fixAllParams(uri)); len(got) != 0 {
		t.Errorf("menu: %+v", got)
	}
	freshChange(s, uri, 3, "<?php\n$a = 3;\n")
	if got := s.actionsNow(fixAllParams(uri, kindFixAll)); len(got) != 0 {
		t.Errorf("nothing to fix: %+v", got)
	}
	// An edit made meanwhile wins.
	freshChange(s, uri, 4, "<?php\n;\n")
	v := s.view(uri)
	freshChange(s, uri, 4, "<?php\n;;\n")
	if s.fixAll(t.Context(), v) != nil {
		t.Error("fixed a text replaced since")
	}
	if s.fixAll(t.Context(), s.view("file:///tmp/closed.php")) != nil {
		t.Error("fixed a closed document")
	}
}

// TestFixAllOnFreshFindings: asked for by name, fix-all comes with its
// edit; in a menu it is computed once chosen.
func TestFixAllOnFreshFindings(t *testing.T) {
	s := whiteBox(t, t.TempDir(), io.Discard, testRule{})
	s.resolve = true
	uri := "file:///tmp/menu.php"
	openFresh(s, uri, "<?php ;")
	if a := fixAllOf(s.actionsNow(fixAllParams(uri, kindFixAll))); a == nil || a.Edit == nil {
		t.Errorf("by name: %+v", a)
	}
	a := fixAllOf(s.actionsNow(fixAllParams(uri)))
	if a == nil || a.Edit != nil {
		t.Fatalf("menu: %+v", a)
	}
	got, rerr := s.resolveAction(t.Context(), *a)
	if resolved, ok := got.(codeAction); !ok || rerr != nil || resolved.Edit == nil {
		t.Errorf("resolved: %+v %+v", got, rerr)
	}
}

// TestFixAllNeedsAnAllowedFix: no fix-all for risky fixes alone, unless the
// settings allow them, nor for fixes that cannot apply.
func TestFixAllNeedsAnAllowedFix(t *testing.T) {
	for name, tc := range map[string]struct {
		rule     analysis.Rule
		settings string
		resolve  bool
		want     bool
	}{
		"risky":              {riskyOnlyRule{}, `{}`, true, false},
		"risky allowed":      {riskyOnlyRule{}, `{"allowRisky": true}`, true, true},
		"cannot apply":       {overlappingFixRule{}, `{}`, false, false},
		"applies, no lazy":   {testRule{}, `{}`, false, true},
		"risky, not lazy":    {riskyOnlyRule{}, `{}`, false, false},
		"allowed, not lazy ": {riskyOnlyRule{}, `{"allowRisky": true}`, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			s := whiteBox(t, t.TempDir(), io.Discard, tc.rule)
			s.resolve, s.initOpts = tc.resolve, []byte(tc.settings)
			uri := "file:///tmp/allowed.php"
			openFresh(s, uri, "<?php ;")
			if got := fixAllOf(s.actionsNow(fixAllParams(uri))); (got != nil) != tc.want {
				t.Errorf("fix-all: %+v", got)
			}
		})
	}
}

// riskyOnlyRule offers one risky fix per `;`.
type riskyOnlyRule struct{ testRule }

func (riskyOnlyRule) Check(ctx *analysis.Context, n syntax.Node) {
	sp := n.Span()
	ctx.Report(sp, "empty statement", diagnostic.Fix{Title: "Remove", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: sp, NewText: ""}}
	}})
}
