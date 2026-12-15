package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/meta"
	"github.com/janalis/custos/internal/php/syntax"
)

// embedded is a rule an embedding program adds to the catalogue.
type embedded struct{}

func (embedded) ID() string                           { return "Embedded" }
func (embedded) Kinds() []syntax.NodeKind             { return nil }
func (embedded) Check(*analysis.Context, syntax.Node) {}
func (embedded) Facts() meta.Rule                     { return meta.Rule{ID: "Embedded"} }
func (embedded) Description() meta.Description        { return meta.Description{} }

// The rules an embedding program adds are passed to each loader: a rules
// entry configuring one is unknown without them.
func TestExtraRulesConfigurable(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(`{"rules": {"Embedded": {"enabled": false}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("an added rule is unknown without the extra rules")
	}
	c, err := Load(dir, embedded{})
	if err != nil {
		t.Fatal(err)
	}
	if rc, ok := c.Rules["Embedded"]; !ok || rc.Enabled == nil || *rc.Enabled {
		t.Fatalf("got %+v", c.Rules)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if _, err := LoadConfined(root, embedded{}); err != nil {
		t.Fatal(err)
	}
	sources := map[string][]byte{FileName: []byte(`{"rules": {"Embedded": {}}}`)}
	if _, err := ResolveCaptured(dir, sources, embedded{}); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveCaptured(dir, sources); err == nil {
		t.Fatal("captured settings: an added rule is unknown without the extra rules")
	}
	// An editor's settings may configure the added rules too.
	over := File{Rules: map[string]RuleSettings{"Embedded": {Severity: "info"}}}
	if _, err := Overlay(c, over); err == nil {
		t.Fatal("editor settings: an added rule is unknown without the extra rules")
	}
	if merged, err := Overlay(c, over, embedded{}); err != nil || merged.Rules["Embedded"].Severity != diagnostic.SeverityInfo {
		t.Fatalf("editor settings: %+v, %v", merged, err)
	}
}
