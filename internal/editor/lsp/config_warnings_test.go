package lsp

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// lockedBuffer is a bytes.Buffer safe for the server's writes.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// Configuration warnings are shown once, until they change.
func TestConfigurationWarnings(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "custos.json")
	if err := os.WriteFile(config, []byte(`{"rules":{"NestedNotOperators":{"options":{"strict":true}}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out lockedBuffer
	s := whiteBox(t, dir, &out, testRule{})
	const warning = `custos: config: rule NestedNotOperators has no option \"strict\"; it has no options`
	shown := func() int { return strings.Count(out.String(), warning) }
	if shown() != 1 || !strings.Contains(out.String(), `"type":2`) {
		t.Fatalf("not shown: %s", out.String())
	}
	if err := s.configure(); err != nil || shown() != 1 {
		t.Fatalf("shown again: %v %s", err, out.String())
	}
	if err := os.WriteFile(config, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.configure(); err != nil || shown() != 1 {
		t.Fatalf("fixed: %v %s", err, out.String())
	}
	if err := os.WriteFile(config, []byte(`{"rules":{"NestedNotOperators":{"options":{"strict":true}}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.configure(); err != nil || shown() != 2 {
		t.Fatalf("back: %v %s", err, out.String())
	}
}
