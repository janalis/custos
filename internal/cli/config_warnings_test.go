package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An option a rule does not have is reported on stderr, and the run goes on.
func TestCLIConfigWarnings(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "main.php"), []byte("<?php\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"rules":{"NestedNotOperators":{"options":{"strict":true}}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := runCLI(t, "analyse", "--config", root, "--fail-on=never", root)
	if code != 0 || !strings.Contains(stderr, `custos: config: rule NestedNotOperators has no option "strict"; it has no options`) {
		t.Fatalf("exit=%d stderr=%s", code, stderr)
	}
}
