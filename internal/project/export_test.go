package project

import (
	"context"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/complexity"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/infer"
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

// RunSources is Run with sources already read (srcs[i] for files[i]; a nil
// or missing entry is read from disk).
func RunSources(e *analysis.Engine, files []string, srcs [][]byte, opt syntax.Options) []diagnostic.FileResult {
	return runSources(e, files, srcs, nil, opt, false, nil)
}

// BuildIndexCached is BuildIndex returning the sources it read for the
// first keep files, and taking the declarations of the files past keep from
// cache while they are unchanged (recording the others in it and saving it).
func BuildIndexCached(files []string, keep int, opt syntax.Options, options infer.Options, cache *SymbolCache) (*index.Index, [][]byte) {
	ix, srcs, _, _ := buildIndex(context.Background(), files, keep, nil, opt, options, cache, false)
	return ix, srcs
}
