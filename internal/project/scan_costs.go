package project

import (
	"bytes"
	"context"
	"sort"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/complexity"
	"github.com/janalis/custos/internal/semantic/index"
)

// Complexity scope budgets, shared by rule facts and callable estimates.
const (
	complexityMaxFiles = 4096
	complexityMaxBytes = 64 << 20
)

// ComplexityScope is one bounded project view: the trees complexity facts
// were computed from and the immutable snapshot published to rules.
// Estimates reuse it, so they see exactly the bytes and facts the rules saw.
type ComplexityScope struct {
	files      []*syntax.File
	incomplete bool
	snapshot   *complexity.ScanSnapshot
}

// Snapshot returns the published scan-cost snapshot.
func (s *ComplexityScope) Snapshot() *complexity.ScanSnapshot { return s.snapshot }

// LoadComplexityScope overlays exact captured sources on a bounded project
// scope, parsing in parallel. An exceeded budget or an unreadable or
// malformed dependency marks the snapshot's scope incomplete, so rules report
// a gap instead of silently losing facts.
func LoadComplexityScope(scope, exclude []string, sources map[string][]byte, opt syntax.Options, ix *index.Index, php phpversion.Version) *ComplexityScope {
	paths := make([]string, 0, len(sources))
	for path := range sources {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	files := make([]*syntax.File, len(paths))
	_ = Each(context.Background(), len(paths), func(i int) {
		files[i] = syntax.ParseBest(paths[i], sources[paths[i]], opt)
	})
	dependencies, incomplete := complexityScope(scope, exclude, sources, opt, complexityMaxFiles, complexityMaxBytes)
	files = append(files, dependencies...)
	snapshot := complexity.BuildScanSnapshot(files, ix, php)
	if incomplete {
		snapshot = snapshot.WithIncompleteScope()
	}
	return &ComplexityScope{files: files, incomplete: incomplete, snapshot: snapshot}
}

// BuildScanCosts returns the snapshot of LoadComplexityScope.
// Callers publish it before rule dispatch.
func BuildScanCosts(scope, exclude []string, sources map[string][]byte, opt syntax.Options, ix *index.Index, php phpversion.Version) *complexity.ScanSnapshot {
	return LoadComplexityScope(scope, exclude, sources, opt, ix, php).Snapshot()
}

// covers reports whether every source was loaded with exactly these bytes.
func (s *ComplexityScope) covers(sources map[string][]byte) bool {
	loaded := make(map[string][]byte, len(s.files))
	for _, f := range s.files {
		loaded[f.Path] = f.Src
	}
	for path, src := range sources {
		if got, ok := loaded[path]; !ok || !bytes.Equal(got, src) {
			return false
		}
	}
	return true
}
