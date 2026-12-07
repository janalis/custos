package project

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/formatting"
	"github.com/janalis/custos/internal/inspection/rules/nestednotoperators"
	"github.com/janalis/custos/internal/project/config"
)

// The .editorconfig files above an analyzed file are inputs: one edited,
// created or deleted makes the snapshot stale.
func TestSnapshotFollowsTheEditorConfigFiles(t *testing.T) {
	for _, tc := range []struct{ name, edit string }{
		{"edited", "src/.editorconfig"},
		{"created", "src/sub/.editorconfig"},
		{"deleted", ".editorconfig"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for n, text := range map[string]string{
				"custos.json":       `{"rules": {"Formatting": {"enabled": true}}}`,
				".editorconfig":     "root = true\n[*]\nindent_size = 4\n",
				"src/.editorconfig": "[*]\nindent_style = space\n",
				"src/sub/a.php":     "<?php\n$a = 1;\n",
			} {
				p := filepath.Join(dir, n)
				if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			s, err := BuildSnapshot(context.Background(), root, []analysis.Rule{formatting.New()}, []string{"src"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if changed, err := ChangedInputs(context.Background(), s); err != nil || len(changed) != 0 {
				t.Fatalf("unchanged: %q, %v", changed, err)
			}
			p := filepath.Join(dir, tc.edit)
			if tc.name == "deleted" {
				err = os.Remove(p)
			} else {
				err = os.WriteFile(p, []byte("[*]\nindent_size = 2\n"), 0o600)
			}
			if err != nil {
				t.Fatal(err)
			}
			if changed, err := ChangedInputs(context.Background(), s); err != nil || len(changed) != 1 || changed[0] != tc.edit {
				t.Fatalf("changed %q, %v", changed, err)
			}
		})
	}
}

// With no format rule, nothing reads the format settings: no .editorconfig
// is an input (each costs a read per folder analyzed).
func TestSnapshotWithoutAFormatRuleReadsNoEditorConfig(t *testing.T) {
	dir := t.TempDir()
	for n, text := range map[string]string{".editorconfig": "root = true\n", "src/a.php": "<?php\n"} {
		p := filepath.Join(dir, n)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	s, err := BuildSnapshot(context.Background(), root, []analysis.Rule{nestednotoperators.New()}, []string{"src"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Hashes[".editorconfig"]; ok || len(s.editorConfigs) != 0 {
		t.Fatalf("editorconfig inputs %q", s.editorConfigs)
	}
}

// An .editorconfig the format settings cannot read (too large) is skipped
// as they skip it: the snapshot holds, and is not stale for it.
func TestSnapshotSkipsAnUnreadableEditorConfig(t *testing.T) {
	dir := t.TempDir()
	for n, text := range map[string]string{
		"custos.json":   `{"rules": {"Formatting": {"enabled": true}}}`,
		".editorconfig": "root = true\n" + strings.Repeat("#", config.MaxFileSize),
		"src/a.php":     "<?php\n",
	} {
		p := filepath.Join(dir, n)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	s, err := BuildSnapshot(context.Background(), root, []analysis.Rule{formatting.New()}, []string{"src"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.Hashes[".editorconfig"] != "unreadable" {
		t.Fatalf("hash %q", s.Hashes[".editorconfig"])
	}
	if changed, err := ChangedInputs(context.Background(), s); err != nil || len(changed) != 0 {
		t.Fatalf("changed %q, %v", changed, err)
	}
}
