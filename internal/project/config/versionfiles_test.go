package config

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// VersionFiles and ToolFiles list every file a configuration reads besides
// custos.json and its rule files: the editor follows their edits, and
// snapshots capture them, by these lists.
func TestVersionFilesListsTheFilesRead(t *testing.T) {
	var names []string
	read := func(name string) ([]byte, error) {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
		return nil, os.ErrNotExist
	}
	c, err := resolve("config", t.TempDir(), File{}, read, nil)
	if err != nil {
		t.Fatal(err)
	}
	c.Format.imported() // the other tools' format settings, read once used
	slices.Sort(names)
	want := slices.Sorted(slices.Values(slices.Concat(VersionFiles, ToolFiles)))
	if !slices.Equal(names, want) {
		t.Fatalf("read %q, listed %q", names, want)
	}
}

// Editor settings naming no PHP version keep where the project's came from:
// one nothing set stays assumed.
func TestOverlayKeepsThePHPSource(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"default", nil, "default"},
		{"composer", map[string]string{"composer.json": `{"require": {"php": "^8.1"}}`}, "composer"},
		{".php-version", map[string]string{".php-version": "8.2\n"}, ".php-version"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, text := range tc.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			base, err := Load(dir)
			if err != nil {
				t.Fatal(err)
			}
			merged, err := Overlay(base, File{TypeCheck: "off"})
			if err != nil {
				t.Fatal(err)
			}
			if merged.PHPSource != tc.want || merged.PHP != base.PHP || merged.Analysis().PHPAssumed != (tc.want == "default") {
				t.Fatalf("source %q, PHP %s, assumed %v", merged.PHPSource, merged.PHP, merged.Analysis().PHPAssumed)
			}
		})
	}
	base, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if merged, err := Overlay(base, File{PHP: "8.0"}); err != nil || merged.PHPSource != "config" {
		t.Fatalf("named: source %q, %v", merged.PHPSource, err)
	}
}

// PHPUnit 10 and later read phpunit.dist.xml too, after phpunit.xml and
// before phpunit.xml.dist.
func TestSchemaPHPUnitDistXML(t *testing.T) {
	const xsd = `<phpunit xsi:noNamespaceSchemaLocation="https://schema.phpunit.de/%s/phpunit.xsd">`
	for _, tc := range []struct {
		files map[string]string
		want  int
	}{
		{map[string]string{"phpunit.dist.xml": "9.6"}, 96},
		{map[string]string{"phpunit.dist.xml": "9.6", "phpunit.xml": "9.3"}, 93},
		{map[string]string{"phpunit.dist.xml": "9.6", "phpunit.xml.dist": "8.5"}, 96},
	} {
		dir := t.TempDir()
		for name, v := range tc.files {
			if err := os.WriteFile(filepath.Join(dir, name), fmt.Appendf(nil, xsd, v), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		c, err := Resolve(dir, File{})
		if err != nil {
			t.Fatal(err)
		}
		if c.PHPUnit != tc.want {
			t.Errorf("%v: %d want %d", tc.files, c.PHPUnit, tc.want)
		}
	}
}
