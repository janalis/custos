package project

import (
	"context"
	"fmt"
	"maps"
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

// A buffer analyzed in a folder holding no file captured: the
// .editorconfig files above it are inputs too.
func TestOverlayFollowsTheBuffersEditorConfig(t *testing.T) {
	dir := editorConfigTree(t, map[string]string{"tests/.editorconfig": "[*]\nindent_size = 2\n"})
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	s, err := BuildSnapshot(context.Background(), root, []analysis.Rule{formatting.New()}, []string{"src"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s, err = OverlaySnapshot(context.Background(), s, "tests/FooTest.php", []byte("<?php\n")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tests/.editorconfig"), []byte("[*]\nindent_size = 8\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if changed, err := ChangedInputs(context.Background(), s); err != nil || len(changed) != 1 || changed[0] != "tests/.editorconfig" {
		t.Fatalf("changed %q, %v", changed, err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ChangedInputs(canceled, s); err == nil {
		t.Fatal("canceled check")
	}
	if _, err := OverlaySnapshot(canceled, s, "other/Bar.php", []byte("<?php\n")); err == nil {
		t.Fatal("canceled overlay")
	}
}

// editorConfigTree writes a project with Formatting enabled, src/a.php and
// files, and returns its folder.
func editorConfigTree(t testing.TB, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	all := map[string]string{
		"custos.json":   `{"rules": {"Formatting": {"enabled": true}}}`,
		".editorconfig": "root = true\n[*]\nindent_size = 4\n",
		"src/a.php":     "<?php\n",
	}
	maps.Copy(all, files)
	for n, text := range all {
		p := filepath.Join(dir, n)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// BenchmarkChangedInputsEditorConfigs checks a snapshot of 500 folders
// with a format rule (one .editorconfig read per folder) and without.
func BenchmarkChangedInputsEditorConfigs(b *testing.B) {
	files := map[string]string{}
	for i := range 500 {
		files[fmt.Sprintf("src/d%03d/a.php", i)] = "<?php\n"
	}
	dir := editorConfigTree(b, files)
	root, err := os.OpenRoot(dir)
	if err != nil {
		b.Fatal(err)
	}
	defer root.Close()
	for _, tc := range []struct {
		name string
		rule analysis.Rule
	}{{"format", formatting.New()}, {"none", nestednotoperators.New()}} {
		b.Run(tc.name, func(b *testing.B) {
			s, err := CaptureSnapshot(context.Background(), root, []analysis.Rule{tc.rule}, []string{"src"}, nil)
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				if changed, err := ChangedInputs(context.Background(), s); err != nil || len(changed) != 0 {
					b.Fatal(changed, err)
				}
			}
		})
	}
}

// A capture canceled at any step, the .editorconfig reads included, fails.
func TestCaptureCanceledAmongTheEditorConfigs(t *testing.T) {
	root, err := os.OpenRoot(editorConfigTree(t, map[string]string{"src/b/c.php": "<?php\n"}))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	for stop := 1; stop < 40; stop++ {
		ctx := &stepContext{Context: context.Background(), stop: stop}
		if _, err := CaptureSnapshot(ctx, root, []analysis.Rule{formatting.New()}, []string{"src"}, nil); err == nil {
			return // past every step: each before failed
		}
	}
	t.Fatal("never past the steps")
}
