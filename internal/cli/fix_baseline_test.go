package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestFixLeavesBaselinedFindings: fix applies no quick-fix to a finding
// the baseline hides, whether named by --baseline or by custos.json, and
// fixes the findings it does not record.
func TestFixLeavesBaselinedFindings(t *testing.T) {
	dir := writeProject(t)
	bl := filepath.Join(dir, "bl.json")
	if code, _, stderr := runCLI(t, "analyse", "--rule", "UnnecessarySemicolon", "--generate-baseline", bl, dir); code != 0 {
		t.Fatalf("baseline: %d %s", code, stderr)
	}
	a := filepath.Join(dir, "a.php")
	if err := os.WriteFile(a, []byte("<?php\n$x = !!$y;;\n$z = 1;;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, stderr := runCLI(t, "fix", "--dry-run", "--diff", "--rule", "UnnecessarySemicolon", "--baseline", bl, dir)
	if code != 0 || strings.Contains(out, "-$x = !!$y;;") || !strings.Contains(out, "-$z = 1;;") {
		t.Fatalf("--baseline: %d %s %s", code, out, stderr)
	}
	if err := os.WriteFile(filepath.Join(dir, "custos.json"), []byte(`{"baseline": "bl.json"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, stderr = runCLI(t, "fix", "--dry-run", "--diff", "--rule", "UnnecessarySemicolon", dir)
	if code != 0 || strings.Contains(out, "-$x = !!$y;;") || !strings.Contains(out, "-$z = 1;;") {
		t.Fatalf("custos.json: %d %s %s", code, out, stderr)
	}
	if code, _, stderr := runCLI(t, "fix", "--baseline", filepath.Join(dir, "none.json"), dir); code != 2 || !strings.Contains(stderr, "no such file") {
		t.Fatalf("missing baseline: %d %s", code, stderr)
	}
}
