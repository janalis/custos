// Command docphp checks or formats handwritten Markdown PHP examples.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/tools/internal/phpexample"
)

var (
	readFile  = os.ReadFile
	writeFile = os.WriteFile
)

func main() { os.Exit(entry(os.Args[1:], os.Stdout, os.Stderr)) }

func entry(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("docphp", flag.ContinueOnError)
	flags.SetOutput(stderr)
	write := flags.Bool("write", false, "format handwritten PHP examples")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	return run(flags.Args(), *write, stdout, stderr)
}

func run(paths []string, write bool, stdout, stderr io.Writer) int {
	if len(paths) == 0 {
		paths = []string{"README.md", "docs", "examples"}
	}
	dirty := false
	for _, root := range paths {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				switch entry.Name() {
				case ".git", ".cache", ".claude", ".worktrees", "node_modules", "vendor", "bin", "dist", "testdata", "specs":
					return filepath.SkipDir
				}
				if filepath.Clean(path) != filepath.Clean(root) {
					if _, err := os.Lstat(filepath.Join(path, ".git")); err == nil {
						return filepath.SkipDir
					}
				}
				normalized := "/" + filepath.ToSlash(filepath.Clean(path)) + "/"
				if strings.HasSuffix(normalized, "/docs/rules/") {
					return filepath.SkipDir
				}
				return nil
			}
			if entry.Type()&fs.ModeSymlink != 0 {
				return nil
			}
			if filepath.Ext(path) != ".md" || entry.Name() == "CHANGELOG.md" {
				return nil
			}
			source, err := readFile(path)
			if err != nil {
				return err
			}
			formatted := phpexample.Markdown(source, phpversion.Max)
			if bytes.Equal(source, formatted) {
				return nil
			}
			dirty = true
			if !write {
				fmt.Fprintf(stdout, "%s: PHP examples need Symfony formatting\n", path)
				return nil
			}
			if err := writeFile(path, formatted, 0o644); err != nil {
				return err
			}
			fmt.Fprintln(stdout, path)
			return nil
		})
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	if dirty && !write {
		return 1
	}
	return 0
}
