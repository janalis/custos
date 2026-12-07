package project

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/nestednotoperators"
	"github.com/janalis/custos/internal/inspection/rules/securityadvisories"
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
// skipped as the configuration skips it (composer.lock, read for staleness
// only, too), captured as such, and one becoming
// readable makes the snapshot stale.
func TestSnapshotSkipsUnreadableConfigurationFiles(t *testing.T) {
	for _, name := range []string{".php-version", "pint.json", "mago.toml", "phpunit.xml.dist", "composer.lock"} {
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

// A PHP-CS-Fixer configuration outside the project paths is captured for
// the comparison style it sets, not indexed as project code.
func TestSnapshotIndexesNoToolFileOutsideThePaths(t *testing.T) {
	dir := t.TempDir()
	for n, text := range map[string]string{
		"custos.json":            `{"paths": ["src"]}`,
		"src/a.php":              "<?php $ok=!!!$x;",
		".php-cs-fixer.dist.php": "<?php function fixer_helper() {} return (new PhpCsFixer\\Config())->setRules(['@Symfony' => true]);",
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
	s, err := BuildSnapshot(context.Background(), root, []analysis.Rule{nestednotoperators.New()}, []string{"src/a.php"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.Config.ComparisonStyle != analysis.StyleYoda {
		t.Fatal("comparison style not read: not the case tested")
	}
	if s.Index.Symbols(".php-cs-fixer.dist.php") != nil || s.Index.Function("fixer_helper", s.Config.PHP) != nil {
		t.Fatal("tool file indexed")
	}
}

// Configuration files past the snapshot budget together fail the capture.
func TestSnapshotConfigurationFilesWithinTheBudget(t *testing.T) {
	dir := t.TempDir()
	rule := "[" + strings.Repeat(" ", config.MaxFileSize-2) + "]"
	var names []string
	for i := range MaxSnapshotBytes/config.MaxFileSize + 1 {
		name := filepath.Join(dir, "r"+string(rune('a'+i))+".json")
		if err := os.WriteFile(name, []byte(rule), 0o600); err != nil {
			t.Fatal(err)
		}
		names = append(names, `"`+filepath.Base(name)+`"`)
	}
	if err := os.WriteFile(filepath.Join(dir, "custos.json"), []byte(`{"customRuleFiles": [`+strings.Join(names, ",")+`]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if _, err := BuildSnapshot(context.Background(), root, []analysis.Rule{nestednotoperators.New()}, nil, nil); err == nil || !strings.Contains(err.Error(), "snapshot input budget exceeded") {
		t.Fatalf("%v", err)
	}
}

// A PHP-CS-Fixer configuration too large for the configuration, and a
// project file too (under the paths): checked as the project file it is,
// the snapshot is not stale from the start.
func TestSnapshotLargeToolFileAmongTheSources(t *testing.T) {
	dir := t.TempDir()
	for n, text := range map[string]string{"a.php": "<?php $ok=!!!$x;", ".php-cs-fixer.php": "<?php" + strings.Repeat(" ", config.MaxFileSize)} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	s, err := BuildSnapshot(context.Background(), root, []analysis.Rule{nestednotoperators.New()}, []string{"."}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if changed, err := ChangedInputs(context.Background(), s); err != nil || len(changed) != 0 {
		t.Fatalf("changed %q, %v", changed, err)
	}
}

// composer.json, a project file too for a rule reading it, is hashed as a
// configuration input: a rewrite keeping its size and time is seen.
func TestSnapshotHashesComposerJSONAsAConfigurationFile(t *testing.T) {
	dir := t.TempDir()
	composer := filepath.Join(dir, "composer.json")
	for n, text := range map[string]string{"a.php": "<?php $ok=!!!$x;", "composer.json": `{"require": {"php": "^7.4"}}`} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(composer, old, old); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	s, err := BuildSnapshot(context.Background(), root, []analysis.Rule{nestednotoperators.New(), securityadvisories.New()}, []string{"."}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, own := s.Stats["composer.json"]; !own {
		t.Fatal("composer.json no project file: not the case tested")
	}
	if err := os.WriteFile(composer, []byte(`{"require": {"php": "^8.3"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(composer, old, old); err != nil {
		t.Fatal(err)
	}
	if changed, err := ChangedInputs(context.Background(), s); err != nil || len(changed) != 1 || changed[0] != "composer.json" {
		t.Fatalf("changed %q, %v", changed, err)
	}
}

// A rule file custos.json lists twice is captured once.
func TestSnapshotCapturesARuleFileListedTwiceOnce(t *testing.T) {
	dir := t.TempDir()
	rule := "[" + strings.Repeat(" ", config.MaxFileSize-2) + "]"
	files := map[string]string{"a.php": "<?php $ok=!!!$x;"}
	var names []string
	// Listed twice, they fit in the budget only counted once.
	for i := range MaxSnapshotBytes/config.MaxFileSize/2 + 1 {
		name := "r" + string(rune('a'+i)) + ".json"
		files[name] = rule
		names = append(names, `"`+name+`"`, `"`+name+`"`)
	}
	files["custos.json"] = `{"customRuleFiles": [` + strings.Join(names, ",") + `]}`
	for n, text := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if _, err := BuildSnapshot(context.Background(), root, []analysis.Rule{nestednotoperators.New()}, []string{"a.php"}, nil); err != nil {
		t.Fatal(err)
	}
}

// A rule file custos.json lists twice, changed, is named once.
func TestChangedInputsNamesARuleFileListedTwiceOnce(t *testing.T) {
	dir := t.TempDir()
	for n, text := range map[string]string{"a.php": "<?php $ok=!!!$x;", "r.json": "[]", "custos.json": `{"customRuleFiles": ["r.json", "./r.json"]}`} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	s, err := BuildSnapshot(context.Background(), root, []analysis.Rule{nestednotoperators.New()}, []string{"a.php"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "r.json"), []byte("[ ]"), 0o600); err != nil {
		t.Fatal(err)
	}
	if changed, err := ChangedInputs(context.Background(), s); err != nil || len(changed) != 1 || changed[0] != "r.json" {
		t.Fatalf("changed %q, %v", changed, err)
	}
}

// composer.lock is only compared: its hash is recorded, its bytes neither
// kept nor counted against the snapshot budget; an edit makes it stale.
func TestSnapshotHashesComposerLockOnly(t *testing.T) {
	dir := t.TempDir()
	for n, text := range map[string]string{"composer.lock": `{"packages":[]}`, "src/a.php": "<?php\n"} {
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
	s, err := CaptureSnapshot(context.Background(), root, nil, []string{"src"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, kept := s.Sources["composer.lock"]; kept || s.Hashes["composer.lock"] != Fingerprint([]byte(`{"packages":[]}`)) {
		t.Fatalf("kept %v, hash %q", kept, s.Hashes["composer.lock"])
	}
	if err := os.WriteFile(filepath.Join(dir, "composer.lock"), []byte(`{"packages":[1]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if changed, err := ChangedInputs(context.Background(), s); err != nil || !slices.Contains(changed, "composer.lock") {
		t.Fatalf("changed %q, %v", changed, err)
	}
}
