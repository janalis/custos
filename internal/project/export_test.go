package project

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/complexity"
	"github.com/janalis/custos/internal/semantic/index"
)

// Test-only entry points over the production functions.

// IndexSources returns files to index: the analyzed files first, then the
// other PHP files under the project paths, then those of the project's vendor
// directory (symbols only; neither is analyzed). Discovery applies exclude
// everywhere; vendor also leaves out test directories and the custos package.
// Each file appears once, so a project path that holds vendor adds nothing
// twice.
func IndexSources(root string, files, paths, exclude []string) []string {
	out, _ := IndexSourcesSkipping(root, files, paths, exclude)
	return out
}

// BuildScanCosts returns the snapshot of LoadComplexityScope.
// Callers publish it before rule dispatch.
func BuildScanCosts(scope, exclude []string, sources map[string][]byte, opt syntax.Options, ix *index.Index, php phpversion.Version) *complexity.ScanSnapshot {
	return LoadComplexityScope(scope, exclude, sources, nil, opt, ix, php).Snapshot()
}

// PrepareFixes fixes every file with one worker per CPU (files are independent;
// the engine is safe for concurrent use). sources holds bytes already read
// for the first files (nil where unread); the rest are read here. Outcomes
// are in input order so diffs and messages stay deterministic.
func PrepareFixes(engine *analysis.Engine, files []string, sources [][]byte, parse syntax.Options) []PreparedFix {
	return prepareFixes(engine, files, sources, parse, false, nil)
}
