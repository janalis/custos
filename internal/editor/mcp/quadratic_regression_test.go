package mcp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/repeatedunicodeprefixscan"
)

func TestQuadraticRegressionCheckpointDependencyRevision(t *testing.T) {
	root, storage := t.TempDir(), t.TempDir()
	if err := os.Chmod(storage, 0o700); err != nil {
		t.Fatal(err)
	}
	helper := filepath.Join(root, "helper.php")
	writeFile(t, filepath.Join(root, "custos.json"), `{"php":"8.4","rules":{"RepeatedUnicodePrefixScan":{"enabled":true}}}`)
	writeFile(t, helper, `<?php namespace Review; function decode(string $text){return \mb_strlen($text);}`)
	writeFile(t, filepath.Join(root, "caller.php"), `<?php namespace Review; function walk(string $text){for($cursor=0;$cursor<strlen($text);$cursor++){echo decode(substr($text,0,$cursor));}}`)
	s, err := New(Options{Default: "default", Storage: storage, Workspaces: []Workspace{{ID: "default", Root: root, Readers: []string{"local"}, Writers: []string{"local"}}}}, []analysis.Rule{repeatedunicodeprefixscan.New()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	ctx := context.WithValue(context.Background(), identityKey{}, "local")
	cp := invoke(ctx, t, s, "analyze", Input{})["checkpointId"].(string)
	got := invoke(ctx, t, s, "findings", Input{CheckpointID: cp, Rule: "RepeatedUnicodePrefixScan"})
	if got["total"] != 1 {
		t.Fatalf("before %+v", got)
	}
	writeFile(t, helper, `<?php namespace Review; function decode(string $text){return \strlen($text);}`)
	if _, err := s.call(ctx, "findings", Input{CheckpointID: cp, Rule: "RepeatedUnicodePrefixScan"}); err == nil || !strings.Contains(err.Error(), "inputs changed") {
		t.Fatalf("old checkpoint accepted changed helper: %v", err)
	}
	updated := invoke(ctx, t, s, "analyze", Input{})["checkpointId"].(string)
	if got := invoke(ctx, t, s, "findings", Input{CheckpointID: updated, Rule: "RepeatedUnicodePrefixScan"}); got["total"] != 0 {
		t.Fatalf("after %+v", got)
	}
}
