package analysis

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// reportingFileRule reports the whole file.
type reportingFileRule struct{ patternRule }

func (reportingFileRule) CheckFile(ctx *Context) { ctx.ReportNode(ctx.File, "file") }

// TestRunning: one rule's findings alone, as the whole engine gives them:
// a rule leaving a node to another still does.
func TestRunning(t *testing.T) {
	e, err := NewEngine([]Rule{crashRule{}, deferRule{}, reportingFileRule{patternRule{"SecurityAdvisories"}}}, Config{EnableAll: true})
	if err != nil {
		t.Fatal(err)
	}
	f := syntax.Parse("x.php", []byte("<?php $a = !$b;"), syntax.Options{Version: phpversion.PHP84})
	if got := e.Running("NestedNotOperators").Analyze(f); len(got) != 0 {
		t.Errorf("the rule it defers to is not enabled: %+v", got)
	}
	if got := e.Running("SecurityAdvisories").Analyze(f); len(got) != 1 || got[0].Message != "file" {
		t.Errorf("file rule: %+v", got)
	}
	if e.Running("internal") != e {
		t.Error("an unknown rule changes the engine")
	}
	if got := e.Analyze(f); len(got) != 1 {
		t.Errorf("the engine changed: %+v", got)
	}
}
