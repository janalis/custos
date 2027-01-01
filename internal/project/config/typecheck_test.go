package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
)

func TestTypeCheckSetting(t *testing.T) {
	root := t.TempDir()
	for in, want := range map[string]analysis.TypeCheck{
		"": analysis.TypeCheckProven, "off": analysis.TypeCheckOff, "OFF": analysis.TypeCheckOff, "proven": analysis.TypeCheckProven,
		"documented": analysis.TypeCheckDocumented, "DOCUMENTED": analysis.TypeCheckDocumented,
	} {
		c, err := Resolve(root, File{TypeCheck: in})
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		if c.TypeCheck != want || c.Analysis().TypeCheck != want {
			t.Errorf("%q: TypeCheck = %v, want %v", in, c.TypeCheck, want)
		}
	}
	if _, err := Resolve(root, File{TypeCheck: "strict"}); err == nil || !strings.Contains(err.Error(), "typeCheck") {
		t.Errorf("invalid level: err = %v", err)
	}
}

func TestTypeCheckOverlay(t *testing.T) {
	base, err := Resolve(t.TempDir(), File{TypeCheck: "proven"})
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]analysis.TypeCheck{
		"": analysis.TypeCheckProven, "off": analysis.TypeCheckOff, "documented": analysis.TypeCheckDocumented,
	} {
		c, err := Overlay(base, File{TypeCheck: in})
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		if c.TypeCheck != want {
			t.Errorf("client %q: TypeCheck = %v, want %v", in, c.TypeCheck, want)
		}
	}
}

func TestAnalysisPHPAssumed(t *testing.T) {
	for php, want := range map[string]bool{"": true, "7.4": false} {
		c, err := Resolve(t.TempDir(), File{PHP: php})
		if err != nil {
			t.Fatal(err)
		}
		if got := c.Analysis().PHPAssumed; got != want {
			t.Errorf("%q: PHPAssumed = %v", php, got)
		}
	}
}

// An explicit "regular" in custos.json holds under editor settings that set
// no style: the other tools' files are not read again.
func TestComparisonStyleOverlay(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".php-cs-fixer.php"), []byte("<?php return (new PhpCsFixer\\Config())->setRules(['yoda_style' => true]);"), 0o600); err != nil {
		t.Fatal(err)
	}
	for own, want := range map[string]analysis.ComparisonStyle{"": analysis.StyleYoda, "regular": analysis.StyleRegular} {
		base, err := Resolve(dir, File{ComparisonStyle: own})
		if err != nil || base.ComparisonStyle != want {
			t.Fatalf("project %q: %v %v", own, base, err)
		}
		if merged, err := Overlay(base, File{PHP: "8.3"}); err != nil || merged.ComparisonStyle != want {
			t.Errorf("editor settings over %q: %v %v", own, merged, err)
		}
	}
}

// Errors and warnings of editor settings name them, not the configuration.
func TestOverlayErrorsNameTheEditor(t *testing.T) {
	base, err := Resolve(t.TempDir(), File{})
	if err != nil {
		t.Fatal(err)
	}
	for _, over := range []File{{PHP: "x"}, {ComparisonStyle: "x"}, {TypeCheck: "x"}, {Rules: map[string]RuleSettings{"Nope": {}}}, {Rules: map[string]RuleSettings{"UnnecessarySemicolon": {Severity: "x"}}}} {
		if _, err := Overlay(base, over); err == nil || !strings.HasPrefix(err.Error(), "editor settings: ") {
			t.Errorf("%+v: %v", over, err)
		}
	}
	merged, err := Overlay(base, File{Rules: map[string]RuleSettings{"UnnecessarySemicolon": {Options: map[string]any{"x": 1}}}})
	if err != nil || len(merged.Warnings) != 1 || !strings.HasPrefix(merged.Warnings[0], "editor settings: rule UnnecessarySemicolon has no option") {
		t.Errorf("warning: %v %v", merged, err)
	}
}
