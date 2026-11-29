package mcp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/loopinvariantstringreplacement"
)

func TestInvariantJoinFilterCheckpointCallerRevision(t *testing.T) {
	root, storage := t.TempDir(), t.TempDir()
	if err := os.Chmod(storage, 0o700); err != nil {
		t.Fatal(err)
	}
	caller := filepath.Join(root, "caller.php")
	writeFile(t, filepath.Join(root, "custos.json"), `{"php":"8.4","rules":{"LoopInvariantStringReplacement":{"enabled":true}}}`)
	writeFile(t, caller, `<?php function f(string $text,array $items){foreach($items as$v){str_replace('x','y',$text);}}`)
	s, err := New(Options{Default: "default", Storage: storage, Workspaces: []Workspace{{ID: "default", Root: root, Readers: []string{"local"}, Writers: []string{"local"}}}}, []analysis.Rule{loopinvariantstringreplacement.New()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	ctx := context.WithValue(context.Background(), identityKey{}, "local")
	cp := invoke(ctx, t, s, "analyze", Input{})["checkpointId"].(string)
	if got := invoke(ctx, t, s, "findings", Input{CheckpointID: cp, Rule: "LoopInvariantStringReplacement"}); got["total"] != 1 {
		t.Fatalf("before %+v", got)
	}
	writeFile(t, caller, `<?php function f(string $text,array $items){foreach($items as$v){$text.='x';str_replace('x','y',$text);}}`)
	if _, err := s.call(ctx, "findings", Input{CheckpointID: cp, Rule: "LoopInvariantStringReplacement"}); err == nil || !strings.Contains(err.Error(), "inputs changed") {
		t.Fatalf("stale checkpoint accepted: %v", err)
	}
	updated := invoke(ctx, t, s, "analyze", Input{})["checkpointId"].(string)
	if got := invoke(ctx, t, s, "findings", Input{CheckpointID: updated, Rule: "LoopInvariantStringReplacement"}); got["total"] != 0 {
		t.Fatalf("after %+v", got)
	}
}
