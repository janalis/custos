package lsp

import (
	"io"
	"path/filepath"
	"testing"

	phpversion "github.com/janalis/custos/internal/php/version"
)

// The PHP version composer.json or .php-version sets, and the PHPUnit
// version composer.json or phpunit.xml names, follow their edits.
func TestProjectVersionFilesConfigure(t *testing.T) {
	v := func(s string) phpversion.Version {
		t.Helper()
		out, err := phpversion.Parse(s)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	phpunit := func(s *Server) any { return s.cfg.Rules["PhpUnitTests"].Options["@composerPHPUnit"] }
	for _, tc := range []struct {
		name         string
		before, edit map[string]string
		changed      string
		holds        func(s *Server) bool
	}{
		{
			name:    "composer require.php",
			before:  map[string]string{"composer.json": `{"require": {"php": "^7.4"}}`},
			edit:    map[string]string{"composer.json": `{"require": {"php": "^8.2"}}`},
			changed: "composer.json",
			holds:   func(s *Server) bool { return s.cfg.PHP == v("8.2") },
		},
		{
			name:    "composer platform",
			before:  map[string]string{"composer.json": `{"config": {"platform": {"php": "7.4"}}}`},
			edit:    map[string]string{"composer.json": `{"config": {"platform": {"php": "8.1"}}}`},
			changed: "composer.json",
			holds:   func(s *Server) bool { return s.cfg.PHP == v("8.1") },
		},
		{
			name:    ".php-version",
			before:  map[string]string{"custos.json": `{}`, ".php-version": "7.4\n"},
			edit:    map[string]string{".php-version": "8.3\n"},
			changed: ".php-version",
			holds:   func(s *Server) bool { return s.cfg.PHP == v("8.3") },
		},
		{
			name:    "composer phpunit",
			before:  map[string]string{"composer.json": `{"require-dev": {"phpunit/phpunit": "^9.5"}}`},
			edit:    map[string]string{"composer.json": `{"require-dev": {"phpunit/phpunit": "^10"}}`},
			changed: "composer.json",
			holds:   func(s *Server) bool { return phpunit(s) == 100 },
		},
		{
			name:    "phpunit.xml.dist",
			before:  map[string]string{"custos.json": `{}`, "phpunit.xml.dist": `<phpunit xsi:noNamespaceSchemaLocation="https://schema.phpunit.de/9.5/phpunit.xsd"/>`},
			edit:    map[string]string{"phpunit.xml.dist": `<phpunit xsi:noNamespaceSchemaLocation="https://schema.phpunit.de/10.5/phpunit.xsd"/>`},
			changed: "phpunit.xml.dist",
			holds:   func(s *Server) bool { return phpunit(s) == 100 },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeTree(t, dir, tc.before)
			s := whiteBox(t, dir, io.Discard)
			s.mu.Lock()
			held := tc.holds(s)
			s.mu.Unlock()
			if held {
				t.Fatal("the edit's value before it: not the case tested")
			}
			writeTree(t, dir, tc.edit)
			s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(dir, tc.changed), Type: 2}})
			waitFor(t, s, tc.changed+" edited: configuration not taken again", func() bool { return tc.holds(s) })
		})
	}
}

// A composer.json edit moving no version (a script, a dependency) keeps
// the configuration: configuring again drops the summaries the next edit
// builds from.
func TestComposerEditKeepingTheVersionsKeepsTheConfiguration(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"composer.json": `{"require": {"php": "^8.1"}}`})
	s := whiteBox(t, dir, io.Discard)
	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()
	writeTree(t, dir, map[string]string{"composer.json": `{"require": {"php": "^8.1"}, "scripts": {"test": "phpunit"}}`})
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(dir, "composer.json"), Type: 2}})
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg != cfg {
		t.Fatal("configured again for an edit moving no version")
	}
}

// The version files are watched, whichever exists.
func TestVersionFilesAreWatched(t *testing.T) {
	dir := t.TempDir()
	bases := watchedBases(nil, dir)
	for _, name := range []string{".php-version", "phpunit.xml", "phpunit.xml.dist"} {
		if !watchedName(bases, filepath.Join(dir, name)) {
			t.Errorf("%s not watched: %q", name, bases)
		}
	}
}
