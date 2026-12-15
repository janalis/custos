package catalogue

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// fixtureMessage matches the message a fixture expects at a finding.
var fixtureMessage = regexp.MustCompile(`descr="([^"]*)"`)

// TestMessagesEndAsSentences checks, over every rule's fixtures, that a
// finding's message is a sentence: it ends with a period, a question mark or
// an exclamation mark. Formatting's messages are short change labels, as its
// specification says, and keep no end punctuation.
func TestMessagesEndAsSentences(t *testing.T) {
	root := filepath.Join("..", "rules")
	seen := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() && rel == "formatting" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".php") || !strings.Contains(filepath.ToSlash(rel), "/testdata/") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range fixtureMessage.FindAllStringSubmatch(string(src), -1) {
			seen++
			if !strings.HasSuffix(m[1], ".") && !strings.HasSuffix(m[1], "?") && !strings.HasSuffix(m[1], "!") {
				t.Errorf("%s: message %q does not end as a sentence", rel, m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen == 0 {
		t.Fatal("no fixture messages found")
	}
}
