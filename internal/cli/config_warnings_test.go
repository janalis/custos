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

func TestConfigFlagNamesProject(t *testing.T) {
	dir := writeProject(t)
	if err := os.WriteFile(filepath.Join(dir, "custos.json"), []byte(`{"php": "8.1"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, where := range []string{dir, filepath.Join(dir, "custos.json")} {
		if code, _, stderr := runCLI(t, "analyse", "--no-cache", "--stats", "--fail-on", "never", "--config", where, dir); code != 0 || !strings.Contains(stderr, "PHP 8.1") {
			t.Errorf("--config %s: %d %s", where, code, stderr)
		}
	}
	for where, want := range map[string]string{
		filepath.Join(dir, "nope"):          "--config: ",
		filepath.Join(dir, "composer.json"): "--config must be a directory or its custos.json, got ",
	} {
		for _, command := range []string{"analyse", "fix", "format", "test-rules"} {
			if code, _, stderr := runCLI(t, command, "--config", where, dir); code != 2 || !strings.Contains(stderr, want) {
				t.Errorf("%s --config %s: %d %s", command, where, code, stderr)
			}
		}
	}
}
