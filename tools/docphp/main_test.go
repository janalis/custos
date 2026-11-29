package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCheckWriteAndExclusions(t *testing.T) {
	root := t.TempDir()
	source := "```php\nfunction answer(){return 1;}\n```\n"
	path := filepath.Join(root, "guide.md")
	put(t, path, source)
	put(t, filepath.Join(root, "ignored.txt"), source)
	for _, ignored := range []string{"specs/Rule.md", "testdata/fixture.md", ".cache/local.md", "docs/rules/group/Rule.md", "CHANGELOG.md", ".claude/worktrees/other/docs/guide.md", ".worktrees/other/docs/guide.md"} {
		put(t, filepath.Join(root, ignored), source)
	}
	put(t, filepath.Join(root, "nested/.git"), "gitdir: elsewhere")
	put(t, filepath.Join(root, "nested/guide.md"), source)
	var out, stderr bytes.Buffer
	if code := run([]string{root}, false, &out, &stderr); code != 1 || !strings.Contains(out.String(), "guide.md: PHP examples need Symfony formatting") || stderr.Len() != 0 {
		t.Fatal(code, out.String(), stderr.String())
	}
	out.Reset()
	if code := run([]string{root}, true, &out, &stderr); code != 0 || strings.TrimSpace(out.String()) != path {
		t.Fatal(code, out.String(), stderr.String())
	}
	result, _ := os.ReadFile(path)
	if !bytes.Contains(result, []byte("function answer()\n{")) {
		t.Fatal(string(result))
	}
	out.Reset()
	if code := run([]string{root}, false, &out, &stderr); code != 0 || out.Len() != 0 {
		t.Fatal(code, out.String())
	}
	if content, _ := os.ReadFile(filepath.Join(root, "CHANGELOG.md")); string(content) != source {
		t.Fatal("changelog was changed")
	}
	target := filepath.Join(root, "linked.md")
	if err := os.Symlink(path, target); err == nil {
		if code := run([]string{target}, false, &out, &stderr); code != 0 {
			t.Fatal(code, stderr.String())
		}
	}
}

func TestCommandAndErrors(t *testing.T) {
	root := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
	put(t, filepath.Join(root, "README.md"), "# Readme\n")
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "examples"), 0o755); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if code := entry(nil, &out, &stderr); code != 0 {
		t.Fatal(code, stderr.String())
	}
	if code := entry([]string{"-unknown"}, &out, &stderr); code != 2 {
		t.Fatal(code)
	}
	stderr.Reset()
	if code := run([]string{"missing.md"}, false, &out, &stderr); code != 1 || stderr.Len() == 0 {
		t.Fatal(code, stderr.String())
	}
	path := filepath.Join(root, "guide.md")
	put(t, path, "```php\nf( 1 );\n```\n")
	beforeRead, beforeWrite := readFile, writeFile
	t.Cleanup(func() { readFile = beforeRead; writeFile = beforeWrite })
	readFile = func(string) ([]byte, error) { return nil, errors.New("read failed") }
	stderr.Reset()
	if code := run([]string{path}, false, &out, &stderr); code != 1 || !strings.Contains(stderr.String(), "read failed") {
		t.Fatal(code, stderr.String())
	}
	readFile = beforeRead
	writeFile = func(string, []byte, os.FileMode) error { return errors.New("write failed") }
	stderr.Reset()
	if code := entry([]string{"-write", path}, &out, &stderr); code != 1 || !strings.Contains(stderr.String(), "write failed") {
		t.Fatal(code, stderr.String())
	}
}
