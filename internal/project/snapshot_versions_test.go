package project

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/nestednotoperators"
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
