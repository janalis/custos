package cli

import (
	"strings"
	"testing"
)

func TestDefaultPathsRelativeToWorkingDirectory(t *testing.T) {
	dir := writeProject(t)
	t.Chdir(dir)
	_, out, stderr := runCLI(t, "analyse", "--no-cache", "--rule", "UnnecessarySemicolon")
	if !strings.HasPrefix(out, "a.php:2:") {
		t.Fatalf("analyse: %q %s", out, stderr)
	}
	_, out, stderr = runCLI(t, "format", "--check", "--no-cache")
	if strings.Contains(out, dir) || !strings.Contains(out, "a.php") {
		t.Fatalf("format: %q %s", out, stderr)
	}
}

func TestRuleIDsIgnoreCase(t *testing.T) {
	dir := writeProject(t)
	if code, out, stderr := runCLI(t, "analyse", "--no-cache", "--rule", "unnecessarysemicolon", dir); code != 0 || !strings.Contains(out, "[UnnecessarySemicolon]") {
		t.Fatalf("--rule: %d %q %s", code, out, stderr)
	}
	if code, out, _ := runCLI(t, "explain", "unnecessarysemicoloninspection"); code != 0 || !strings.Contains(out, "UnnecessarySemicolon") {
		t.Fatalf("explain: %d %q", code, out)
	}
	if code, _, stderr := runCLI(t, "explain", "Semicolon"); code != 2 || !strings.Contains(stderr, `unknown rule "Semicolon"; did you mean `) {
		t.Fatalf("suggestion: %d %s", code, stderr)
	}
}

// Blanks and empty items of a comma-separated flag do not count: a trailing
// comma once ran the first rule without a PhpStorm name, and a blank hid an
// excluded directory from the walk.
func TestCommaSeparatedFlags(t *testing.T) {
	dir := writeProject(t)
	if code, _, stderr := runCLI(t, "analyse", "--no-cache", "--stats", "--rule", "UnnecessarySemicolon, ,", dir); code != 0 || !strings.Contains(stderr, ", 1 rules,") {
		t.Fatalf("trailing comma: %d %s", code, stderr)
	}
	if code, _, stderr := runCLI(t, "analyse", "--no-cache", "--rule", " ,", dir); code != 2 || !strings.Contains(stderr, `--rule names no rule, got " ,"`) {
		t.Fatalf("no rule: %d %s", code, stderr)
	}
	if code, _, stderr := runCLI(t, "explain", ""); code != 2 || !strings.Contains(stderr, `unknown rule ""`) {
		t.Fatalf("explain: %d %s", code, stderr)
	}
	for _, exclude := range []string{"none, sub", "./sub", "sub/,"} {
		if _, out, stderr := runCLI(t, "analyse", "--no-cache", "--exclude", exclude, "--rule", "UnnecessarySemicolon", dir); !strings.Contains(out, "1 file(s) analyzed") {
			t.Errorf("analyse --exclude %q: %s %s", exclude, out, stderr)
		}
		if _, out, stderr := runCLI(t, "format", "--check", "--no-cache", "--exclude", exclude, dir); strings.Contains(out, "sub/") {
			t.Errorf("format --exclude %q: %s %s", exclude, out, stderr)
		}
	}
}
