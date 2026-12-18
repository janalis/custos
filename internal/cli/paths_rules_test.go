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
