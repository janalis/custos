package mcp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/growingstringreplacement"
)

func TestGrowingReplacementSetCheckpointDependencyRevision(t *testing.T) {
	root, storage := t.TempDir(), t.TempDir()
	if err := os.Chmod(storage, 0o700); err != nil {
		t.Fatal(err)
	}
	helper := filepath.Join(root, "helper.php")
	writeFile(t, filepath.Join(root, "custos.json"), `{"php":"8.4","rules":{"GrowingStringReplacement":{"enabled":true}}}`)
	writeFile(t, helper, `<?php namespace Review; function decode(string $text){return \str_replace('x','y',$text);}`)
	writeFile(t, filepath.Join(root, "caller.php"), `<?php namespace Review; function walk(array $items){$text='';foreach($items as$item){$text.='x';echo decode($text);}}`)
	s, err := New(Options{Default: "default", Storage: storage, Workspaces: []Workspace{{ID: "default", Root: root, Readers: []string{"local"}, Writers: []string{"local"}}}}, []analysis.Rule{growingstringreplacement.New()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	ctx := context.WithValue(context.Background(), identityKey{}, "local")
	cp := invoke(ctx, t, s, "analyze", Input{})["checkpointId"].(string)
	got := invoke(ctx, t, s, "findings", Input{CheckpointID: cp, Rule: "GrowingStringReplacement"})
	if got["total"] != 1 {
		t.Fatalf("before %+v", got)
	}
	writeFile(t, helper, `<?php namespace Review; function decode(string $text){return \strlen($text);}`)
	if _, err := s.call(ctx, "findings", Input{CheckpointID: cp, Rule: "GrowingStringReplacement"}); err == nil || !strings.Contains(err.Error(), "inputs changed") {
		t.Fatalf("old checkpoint accepted changed helper: %v", err)
	}
	updated := invoke(ctx, t, s, "analyze", Input{})["checkpointId"].(string)
	if got := invoke(ctx, t, s, "findings", Input{CheckpointID: updated, Rule: "GrowingStringReplacement"}); got["total"] != 0 {
		t.Fatalf("after %+v", got)
	}
}
