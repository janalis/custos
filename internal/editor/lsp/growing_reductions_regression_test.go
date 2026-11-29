package lsp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/rules/growingcollectionaggregate"
)

func TestGrowingReductionsUnsavedDependencyBodyRefreshesCaller(t *testing.T) {
	root := t.TempDir()
	helper := filepath.Join(root, "helper.php")
	caller := filepath.Join(root, "caller.php")
	const dependency = `<?php namespace Review; function decode(array $text){return \array_sum($text);}`
	const source = `<?php namespace Review; function walk(array $items){$text=[];foreach($items as$item){if(is_int($item)){$text[]=$item;echo decode($text);}}}`
	for path, text := range map[string]string{filepath.Join(root, "custos.json"): `{"php":"8.4","rules":{"GrowingCollectionAggregate":{"enabled":true}}}`, helper: dependency, caller: source} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	useRules(t, growingcollectionaggregate.New())
	cl := startServer(t)
	cl.initialize(map[string]any{"rootUri": "file://" + root})
	callerURI, helperURI := "file://"+caller, "file://"+helper
	cl.open(helperURI, dependency)
	cl.open(callerURI, source)
	cl.diagsAt(callerURI, 1, 1)
	cl.change(helperURI, 2, `<?php namespace Review; function decode(array $text){return \count($text);}`)
	cl.diagsAt(callerURI, 1, 0)
	if disk, err := os.ReadFile(helper); err != nil || string(disk) != dependency {
		t.Fatal("LSP overlay wrote source", err, string(disk))
	}
}
