package lsp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/rules/loopinvariantstringreplacement"
)

func TestInvariantJoinFilterUnsavedCallerRevision(t *testing.T) {
	root := t.TempDir()
	caller := filepath.Join(root, "caller.php")
	const source = `<?php function f(string $text,array $items){foreach($items as$v){str_replace('x','y',$text);}}`
	for path, text := range map[string]string{filepath.Join(root, "custos.json"): `{"php":"8.4","rules":{"LoopInvariantStringReplacement":{"enabled":true}}}`, caller: source} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	useRules(t, loopinvariantstringreplacement.New())
	cl := startServer(t)
	cl.initialize(map[string]any{"rootUri": "file://" + root})
	uri := "file://" + caller
	cl.open(uri, source)
	cl.diagsAt(uri, 1, 1)
	cl.change(uri, 2, `<?php function f(string $text,array $items){foreach($items as$v){$text.='x';str_replace('x','y',$text);}}`)
	cl.diagsAt(uri, 2, 0)
	if disk, err := os.ReadFile(caller); err != nil || string(disk) != source {
		t.Fatal("LSP overlay wrote source", err)
	}
}
