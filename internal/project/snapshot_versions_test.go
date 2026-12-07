package project

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/nestednotoperators"
	"github.com/janalis/custos/internal/project/config"
)

// Every file the configuration reads is captured: the configuration
// resolved from the capture is the one read, and an edit to one of them
// makes the snapshot stale.
func TestSnapshotCapturesTheConfigurationFiles(t *testing.T) {
	for _, tc := range []struct{ name, before, after string }{
		{"composer.json", `{"require": {"php": "^7.4"}}`, `{"require": {"php": "^8.3"}}`},
		{".php-version", "7.4\n", "8.3\n"},
		{"phpunit.xml", `<phpunit xsi:noNamespaceSchemaLocation="https://schema.phpunit.de/9.5/phpunit.xsd"/>`, `<phpunit xsi:noNamespaceSchemaLocation="https://schema.phpunit.de/10.5/phpunit.xsd"/>`},
		{"mago.toml", "[linter.rules]\nyoda-conditions = { enabled = true }\n", "[linter.rules]\nyoda-conditions = { enabled = true, mode = \"deny\" }\n"},
		{".php-cs-fixer.dist.php", "<?php return (new PhpCsFixer\\Config())->setRules(['@Symfony' => true]);", "<?php return (new PhpCsFixer\\Config())->setRules([]);"},
		{"pint.json", `{"preset": "psr12"}`, `{"preset": "per"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for n, text := range map[string]string{"src/a.php": "<?php $ok=!!!$x;", tc.name: tc.before} {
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
			s, err := BuildSnapshot(context.Background(), root, []analysis.Rule{nestednotoperators.New()}, []string{"src/a.php"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, tc.name), []byte(tc.after), 0o600); err != nil {
				t.Fatal(err)
			}
			changed, err := ChangedInputs(context.Background(), s)
			if err != nil {
				t.Fatal(err)
			}
			if len(changed) != 1 || changed[0] != tc.name {
				t.Fatalf("changed %q", changed)
			}
		})
	}
}

// A tool or version file the configuration cannot read (too large) is
// skipped as the configuration skips it, captured as such, and one becoming
// readable makes the snapshot stale.
func TestSnapshotSkipsUnreadableConfigurationFiles(t *testing.T) {
	for _, name := range []string{".php-version", "pint.json", "mago.toml", "phpunit.xml.dist"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for n, text := range map[string]string{"src/a.php": "<?php $ok=!!!$x;", name: strings.Repeat(" ", config.MaxFileSize+1)} {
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
			s, err := BuildSnapshot(context.Background(), root, []analysis.Rule{nestednotoperators.New()}, []string{"src/a.php"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if changed, err := ChangedInputs(context.Background(), s); err != nil || len(changed) != 0 {
				t.Fatalf("changed %q, %v", changed, err)
			}
			if err := os.WriteFile(filepath.Join(dir, name), []byte("8.3\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if changed, err := ChangedInputs(context.Background(), s); err != nil || len(changed) != 1 || changed[0] != name {
				t.Fatalf("readable: changed %q, %v", changed, err)
			}
		})
	}
}
