package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

// stdinProject holds a class another file uses and a configuration.
func stdinProject(t *testing.T, config string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{
		"custos.json":    config,
		"composer.json":  `{"require": {"php": ">=8.2"}}`,
		"src/Dep.php":    "<?php\nfunction dep(array $a): int { return count($a); }\n",
		"src/Use.php":    "<?php\nfunction total(array $a): int { foreach ($a as $b) { echo $b; } return dep(1); }\necho total([]);;\n",
		"gen/Ignore.php": "<?php\n;;\n",
	} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	return dir
}

func TestAnalyseStdin(t *testing.T) {
	stdinProject(t, `{"exclude": ["gen"]}`)
	src, err := os.ReadFile("src/Use.php")
	if err != nil {
		t.Fatal(err)
	}
	// The same bytes report the same as the file, cross-file facts included.
	for cross, runs := range map[string][][]string{"[InvalidArgumentType]": {{"--no-cache"}, {"--no-cache", "--parse-once"}, {}, {}}, "ComplexityEstimate": {{"--no-cache", "--format", "json", "--complexity"}}} {
		for _, more := range runs {
			wantCode, want, wantErr := runCLI(t, append(append([]string{"analyse"}, more...), "src/Use.php")...)
			code, out, stderr := runStdin(t, string(src), append(append([]string{"analyse", "--stdin", "--stdin-path", "src/Use.php"}, more...), "-")...)
			if code != wantCode || out != want || stderr != wantErr || !strings.Contains(out, cross) {
				t.Errorf("%v: %d, want %d\n%s%s\nwant\n%s", more, code, wantCode, out, stderr, want)
			}
		}
	}
	// The buffer replaces the file, which need not exist.
	for _, name := range []string{"src/Use.php", "src/New.php"} {
		if code, out, stderr := runStdin(t, "<?php\n\n\n;;\n", "analyse", "--no-cache", "--rule", "UnnecessarySemicolon", "--stdin-path", name, "-"); code != 0 || !strings.HasPrefix(out, name+":4:") {
			t.Errorf("%s: %d %s %s", name, code, out, stderr)
		}
	}
	if code, out, stderr := runStdin(t, "", "analyse", "--no-cache", "-"); code != 0 || !strings.Contains(out, "1 file(s) analyzed") {
		t.Errorf("empty: %d %s %s", code, out, stderr)
	}
	// A rule without an index, a file that is not PHP, and an excluded one.
	if _, out, _ := runStdin(t, `{"require": {"a/b": "*"}}`, "analyse", "--no-cache", "--all", "--stdin-path", "composer.json", "-"); !strings.Contains(out, "1 file(s) analyzed") || strings.Contains(out, "InlineHtml") {
		t.Errorf("composer.json: %s", out)
	}
	if code, out, stderr := runStdin(t, "<?php ;;", "analyse", "--no-cache", "--stdin-path", "gen/Ignore.php", "-"); code != 0 || !strings.Contains(out, "0 file(s) analyzed") || stderr != "custos: gen/Ignore.php is excluded, not analyzed\n" {
		t.Errorf("excluded: %d %s %s", code, out, stderr)
	}
}

// The baseline matches the text of the buffer's lines, not the file's.
func TestAnalyseStdinBaseline(t *testing.T) {
	stdinProject(t, `{}`)
	args := []string{"analyse", "--no-cache", "--fail-on", "info", "--rule", "UnnecessarySemicolon"}
	if code, _, stderr := runCLI(t, append(args, "--generate-baseline", "bl.json", "src")...); code != 0 {
		t.Fatal(stderr)
	}
	args = append(args, "--baseline", "bl.json", "--stdin", "--stdin-path", "src/Use.php")
	if code, out, _ := runStdin(t, "<?php\n\n\n\necho total([]);;\n", args...); code != 0 {
		t.Errorf("moved line: %d %s", code, out)
	}
	if code, out, _ := runStdin(t, "<?php\n\necho 1;;\n", args...); code != 1 {
		t.Errorf("new line: %d %s", code, out)
	}
}

func TestAnalyseStdinErrors(t *testing.T) {
	stdinProject(t, `{}`)
	for want, args := range map[string][]string{
		"cannot be analyzed with other paths":         {"--stdin", "src"},
		"cannot be combined with standard input":      {"--generate-baseline", "bl.json", "-"},
		"add --stdin or the path":                     {"--stdin-path", "src/Use.php"},
		"flag provided but not defined: -stdin-paths": {"--stdin-paths", "x"},
	} {
		if code, _, stderr := runStdin(t, "<?php", append([]string{"analyse"}, args...)...); code != 2 || !strings.Contains(stderr, want) {
			t.Errorf("%v: %d %s", args, code, stderr)
		}
	}
	if _, err := os.Stat("bl.json"); !os.IsNotExist(err) {
		t.Errorf("baseline written: %v", err)
	}
	if code, _, stderr := runStdin(t, strings.Repeat(" ", syntax.MaxFileSize+1), "analyse", "-"); code != 2 || !strings.Contains(stderr, "standard input exceeds") {
		t.Errorf("large: %d %s", code, stderr)
	}
	if code, _, stderr := runStdin(t, "<?php", "fix", "--stdin"); code != 2 || !strings.Contains(stderr, "-stdin") {
		t.Errorf("fix: %d %s", code, stderr)
	}
}
