package mcp

import (
	"fmt"
	"path/filepath"
	"testing"
)

// TestIterativeFixesLeaveBaselinedFindings: an iterative plan applies no
// quick-fix to a finding the project baseline hides.
func TestIterativeFixesLeaveBaselinedFindings(t *testing.T) {
	s, ctx, root := fixture(t)
	first := invoke(ctx, t, s, "analyze", Input{})["checkpointId"].(string)
	msg := s.checkpoints[first].Findings[0].Message
	writeFile(t, filepath.Join(root, "b.php"), "<?php\n$y = !!!$z;\n")
	writeFile(t, filepath.Join(root, "custos.json"), `{"php":"8.2","baseline":"baseline.json"}`)
	writeFile(t, filepath.Join(root, "baseline.json"), fmt.Sprintf(`{"version":1,"entries":[{"path":"a.php","rule":"NestedNotOperators","message":%q,"line":"$x = !!!$token; function sample(): int { return 1; }","count":1}]}`, msg))
	cp := invoke(ctx, t, s, "analyze", Input{})["checkpointId"].(string)
	if n := len(s.checkpoints[cp].Findings); n != 1 {
		t.Fatalf("findings: %d", n)
	}
	plan := invoke(ctx, t, s, "prepare_fixes", Input{CheckpointID: cp, Iterative: true})
	files := map[string]bool{}
	for _, it := range plan["items"].([]any) {
		files[it.(Output)["path"].(string)] = true
	}
	if !files["b.php"] || files["a.php"] {
		t.Fatal(plan)
	}
}
