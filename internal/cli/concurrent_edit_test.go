package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// editingWriter saves text in path at the first write, like an editor
// saving a file between the moment custos read it and the moment it writes
// the result: the diff is printed just before.
type editingWriter struct {
	t          *testing.T
	path, text string
}

func (w *editingWriter) Write(b []byte) (int, error) {
	if w.text != "" {
		if err := os.WriteFile(w.path, []byte(w.text), 0o644); err != nil {
			w.t.Fatal(err)
		}
		w.text = ""
	}
	return len(b), nil
}

// TestWritesKeepConcurrentEdits: fix and format leave a file alone that
// changed since they read it, say so and fail.
func TestWritesKeepConcurrentEdits(t *testing.T) {
	const edited = "<?php\n$edited = 1;;\n"
	for command, args := range map[string][]string{
		"fix":    {"fix", "--diff", "--rule", "UnnecessarySemicolon"},
		"format": {"format", "--diff", "--no-cache"},
	} {
		path := filepath.Join(t.TempDir(), "a.php")
		if err := os.WriteFile(path, []byte("<?php\n$x=1;;\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		var stderr bytes.Buffer
		code := Run("dev", append(args, path), strings.NewReader(""), &editingWriter{t, path, edited}, &stderr)
		if code != 2 || !strings.Contains(stderr.String(), "a.php: the file changed meanwhile") || !strings.Contains(stderr.String(), "1 file(s) could not be") {
			t.Errorf("%s: exit %d: %s", command, code, stderr.String())
		}
		if b, err := os.ReadFile(path); err != nil || string(b) != edited {
			t.Errorf("%s overwrote the edit: %q %v", command, b, err)
		}
	}
}
