package lsp

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/rules/unescapedhtmloutput"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/semantic/flow"
	"github.com/janalis/custos/internal/semantic/index"
)

func TestIndexBuildComposesFlowOnce(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "source.php"), []byte("<?php function f($x) { return $x; }"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, unescapedhtmloutput.New())
	old := project.BuildFlowOrdered
	defer s.setFlowBuilder(nil)
	builds := 0
	s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		builds++
		return old(ctx, files, srcs, opt, ix, options, order)
	})
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	if builds != 1 || s.flow == nil {
		t.Fatalf("flow builds=%d snapshot=%v", builds, s.flow != nil)
	}
}

// TestFlowOrderSavedBetweenBuilds: with flow.order, a flow build saves its
// order and the next one summarizes in it; without a cache directory the
// builds go on without one.
func TestFlowOrderSavedBetweenBuilds(t *testing.T) {
	root := t.TempDir()
	for name, src := range map[string]string{
		"a.php": "<?php function a($x) { return b($x); }",
		"b.php": "<?php function b($x) { return $x; }",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("CUSTOS_CACHE_DIR", t.TempDir())
	s := whiteBox(t, root, io.Discard, unescapedhtmloutput.New())
	s.cfg.FlowOrder = true
	old := project.BuildFlowOrdered
	defer s.setFlowBuilder(nil)
	var orders []map[string]int
	s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		orders = append(orders, order)
		return old(ctx, files, srcs, opt, ix, options, order)
	})
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	s.refreshFlow()
	if len(orders) != 2 || len(orders[0]) != 0 || orders[1][filepath.Join(root, "a.php")] <= orders[1][filepath.Join(root, "b.php")] {
		t.Fatalf("orders: %v", orders)
	}
	t.Setenv("CUSTOS_CACHE_DIR", "")
	t.Setenv("HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	s.refreshFlow()
	if len(orders) != 3 || orders[2] != nil || s.flow == nil {
		t.Fatalf("orders without a cache directory: %v", orders)
	}
}

// TestFullFlowBuildYieldsToNewerPublication: a full build finishing after an
// incremental update of newer text published meanwhile is discarded.
func TestFullFlowBuildYieldsToNewerPublication(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "source.php"), []byte("<?php function f($x) { return $x; }"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, unescapedhtmloutput.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	old := project.BuildFlowOrdered
	defer s.setFlowBuilder(nil)
	newer := &project.FlowBuild{}
	s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		build := old(ctx, files, srcs, opt, ix, options, order)
		s.mu.Lock()
		s.flowBuild = newer // an incremental update landed meanwhile
		s.mu.Unlock()
		return build
	})
	s.refreshFlow()
	if s.flowBuild != newer {
		t.Fatal("older full build overwrote a newer flow publication")
	}
}
