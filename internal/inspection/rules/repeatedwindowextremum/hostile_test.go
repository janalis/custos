package repeatedwindowextremum

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/testbudget"
)

func TestFreshPrefixLongIdentifier(t *testing.T) {
	// A single matching variable must not cause one rescan per underscore.
	name := "$__custosWindowExtremum" + strings.Repeat("_", 1<<17) + "Result"
	src := strings.ReplaceAll(original, "$result", name)
	f := syntax.Parse("hostile.php", []byte(src), syntax.Options{})
	if len(f.Errors) > 0 {
		t.Fatal(f.Errors)
	}
	e := engine(t, phpversion.PHP80)
	start := testbudget.CPU()
	got := e.Analyze(f)
	if len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal(got)
	}
	edit := got[0].Fixes[0].Edits()[0]
	if !strings.Contains(edit.NewText, "$__custosWindowExtremumResult = array();") {
		t.Fatal("unexpected private prefix")
	}
	if elapsed := testbudget.CPU() - start; elapsed > testbudget.Of(2*time.Second) {
		t.Fatalf("long identifier used %v CPU", elapsed)
	}
}

func TestFreshPrefixMultipleCollisions(t *testing.T) {
	src := strings.NewReplacer("$result", "$__custosWindowExtremumResult", "$values", "$__custosWindowExtremum1Values", "$width", "$__custosWindowExtremum2Count", "$i", "$__custosWindowExtremum3Index").Replace(original)
	got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("collisions.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, "$__custosWindowExtremum4Result = array();") {
		t.Fatal(got)
	}
}

func TestTicksMemoAndStrictTypes(t *testing.T) {
	strict := strings.Replace(original, "<?php ", "<?php declare(strict_types=1);", 1)
	f := syntax.Parse("strict.php", []byte(strict), syntax.Options{})
	got := engine(t, phpversion.PHP80).Analyze(f)
	if len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal(got)
	}
	var workers sync.WaitGroup
	for range 8 {
		workers.Go(func() {
			for range 10 {
				if fileHasTicks(f) {
					t.Error("strict_types is not ticks")
				}
			}
		})
	}
	workers.Wait()
	// A cached result is retained even if a fresh computation would differ.
	f.Memo(ticksMemo{}, func() any { return true })
	if fileHasTicks(f) {
		t.Fatal("per-file result was recomputed")
	}
}
