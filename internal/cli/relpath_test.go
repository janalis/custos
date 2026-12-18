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
