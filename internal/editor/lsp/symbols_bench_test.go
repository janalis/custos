package lsp

import (
	"io"
	"os"
	"testing"
)

// BenchmarkWorkspaceSymbols times one-letter workspace/symbol queries, the
// widest ones, on the project CUSTOS_SYMBOLS_ROOT names (a corpus with its
// vendor directory).
func BenchmarkWorkspaceSymbols(b *testing.B) {
	root := os.Getenv("CUSTOS_SYMBOLS_ROOT")
	if root == "" {
		b.Skip("CUSTOS_SYMBOLS_ROOT is not set")
	}
	s := whiteBox(b, root, io.Discard, unknownFuncRule{})
	if !s.beginIndexing() {
		b.Fatal("no index wanted")
	}
	s.buildIndex()
	b.Logf("%d declarations", len(s.symbolEntries(s.index)))
	b.ResetTimer()
	for i := range b.N {
		if got := s.workspaceSymbols(string(rune('a' + i%26))); len(got) == 0 {
			b.Fatal("no symbol")
		}
	}
}
