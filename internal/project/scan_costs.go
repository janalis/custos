package project

import (
	"sort"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/complexity"
	"github.com/janalis/custos/internal/semantic/index"
)

// BuildScanCosts overlays exact captured sources on a bounded project scope.
// Callers publish the returned immutable snapshot before rule dispatch.
func BuildScanCosts(scope, exclude []string, sources map[string][]byte, opt syntax.Options, ix *index.Index, php phpversion.Version) *complexity.ScanSnapshot {
	paths := make([]string, 0, len(sources))
	for path := range sources {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	files := make([]*syntax.File, 0, len(paths))
	for _, path := range paths {
		files = append(files, syntax.ParseBest(path, sources[path], opt))
	}
	dependencies, _ := complexityScope(scope, exclude, sources, opt, 4096, 64<<20)
	return complexity.BuildScanSnapshot(append(files, dependencies...), ix, php)
}
