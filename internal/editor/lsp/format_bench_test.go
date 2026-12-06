package lsp

import (
	"fmt"
	"path/filepath"
	"testing"
)

// The format check of a batch a running application sends: a thousand
// log files created outside the project paths, fifty documents open.
func BenchmarkFormatConfigChanged(b *testing.B) {
	root := b.TempDir()
	cfg := testConfig(root, "src")
	open := make([]string, 50)
	for i := range open {
		open[i] = filepath.Join(root, "src", "Module", fmt.Sprintf("M%d", i), "A.php")
	}
	changes := make([]fileChange, 1000)
	for i := range changes {
		changes[i] = fileChange{URI: "file://" + filepath.Join(root, "var", "log", fmt.Sprintf("app%d.log", i)), Type: 1}
	}
	b.ReportAllocs()
	for b.Loop() {
		formatConfigChanged(cfg, open, nil, changes)
	}
}
