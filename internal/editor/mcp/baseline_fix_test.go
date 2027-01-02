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

// TestChoicesInOneFile: a plan holds every fix chosen in a file.
func TestChoicesInOneFile(t *testing.T) {
	s, ctx, root := fixture(t)
	writeFile(t, filepath.Join(root, "a.php"), "<?php\n$x = !!!$a;\n$y = !!!$b;\n$z = !!!$c;\n")
	cp := invoke(ctx, t, s, "analyze", Input{})["checkpointId"].(string)
	found := s.checkpoints[cp].Findings
	if len(found) != 3 {
		t.Fatalf("findings: %d", len(found))
	}
	plan := invoke(ctx, t, s, "prepare_fixes", Input{CheckpointID: cp, Choices: []Choice{{FindingID: found[0].ID}, {FindingID: found[2].ID}}})
	changes := s.plans[plan["planId"].(string)].Changes
	if len(changes) != 1 || string(changes[0].Output) != "<?php\n$x = !$a;\n$y = !!!$b;\n$z = !$c;\n" {
		t.Fatalf("plan: %+v", changes)
	}
}
