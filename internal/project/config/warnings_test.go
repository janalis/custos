package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// An option a rule does not have is reported, not applied silently; the
// editor's settings add theirs to the project's.
func TestUnknownOptionWarnings(t *testing.T) {
	dir := t.TempDir()
	body := `{"rules": {
		"ForgottenDebugOutput": {"options": {"migratedIntoUserSpace": true, "configurations": [], "@internal": 1}},
		"NestedNotOperators": {"options": {"strict": true}}
	}}`
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	project := []string{
		`config: rule ForgottenDebugOutput has no option "configurations"; its options are configuration, migratedIntoUserSpace`,
		`config: rule NestedNotOperators has no option "strict"; it has no options`,
	}
	if !slices.Equal(c.Warnings, project) {
		t.Fatalf("warnings: %q", c.Warnings)
	}
	merged, err := Overlay(c, File{Rules: map[string]RuleSettings{"StaticClosureCanBeUsed": {Options: map[string]any{"short": true}}}})
	if err != nil {
		t.Fatal(err)
	}
	want := append(slices.Clone(project), `editor settings: rule StaticClosureCanBeUsed has no option "short"; its options are SUGGEST_FOR_SHORT_FUNCTIONS`)
	if !slices.Equal(merged.Warnings, want) {
		t.Fatalf("merged warnings: %q", merged.Warnings)
	}
	if again, err := Overlay(c, File{}); err != nil || !slices.Equal(again.Warnings, project) {
		t.Fatalf("project warnings once: %q, %v", again.Warnings, err)
	}
}

// A rule outside the catalogue reads options it need not declare: setting
// one is no warning.
func TestAddedRuleOptionsNoWarning(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(`{"rules": {"Embedded": {"options": {"limit": 3}}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(dir, embedded{})
	if err != nil || len(c.Warnings) != 0 {
		t.Fatalf("%q, %v", c.Warnings, err)
	}
}

// A key a custom rule does not have is reported, in the rule or one of its
// constraints, from custos.json and from a rule file, once.
func TestUnknownCustomRuleKeyWarnings(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		FileName: `{"customRules": [{"id": "NoDump", "match": "\\dump($X)", "message": "m", "serverity": "error", "where": {"$X": {"typ": "int", "REGEX": "x"}}}],
			"customRuleFiles": ["rules/time.json"]}`,
		"rules/time.json": `[{"id": "UseClock", "match": "\\time()", "message": "m", "excludes": ["src"]}, {"id": "Fine", "match": "\\date()", "message": "m"}]`,
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		`config: custom rule NoDump has no key "serverity"`,
		`config: custom rule NoDump has no key "where.$X.typ"`,
		`rules/time.json: custom rule UseClock has no key "excludes"`,
	}
	if !slices.Equal(c.Warnings, want) {
		t.Errorf("warnings: %q", c.Warnings)
	}
	merged, err := Overlay(c, File{})
	if err != nil || !slices.Equal(merged.Warnings, want) {
		t.Errorf("merged: %q, %v", merged.Warnings, err)
	}
}
