package lsp

import (
	"io"
	"path/filepath"
	"testing"
)

// A root found above the workspace: a custos.json or composer.json created
// in the workspace folder, or one between it and the root, moves the root
// there.
func TestMarkerCreatedBelowTheRootMovesIt(t *testing.T) {
	for _, tc := range []struct{ name, marker string }{
		{"composer.json in the workspace", "app/pkg/composer.json"},
		{"custos.json in the workspace", "app/pkg/custos.json"},
		{"composer.json between", "app/composer.json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			top := t.TempDir()
			dir := filepath.Join(top, "app", "pkg")
			writeTree(t, top, map[string]string{"custos.json": `{}`, "app/pkg/a.php": "<?php"})
			s := whiteBox(t, dir, io.Discard)
			s.mu.Lock()
			root := s.cfg.Root
			s.mu.Unlock()
			if root != top {
				t.Fatalf("root %s: not the case tested", root)
			}
			writeTree(t, top, map[string]string{tc.marker: `{}`})
			s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(top, tc.marker), Type: 1}})
			want := filepath.Dir(filepath.Join(top, tc.marker))
			waitFor(t, s, tc.marker+" created: root kept", func() bool { return s.cfg.Root == want })
		})
	}
}
