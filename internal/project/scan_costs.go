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

// Complexity scope budgets, shared by rule facts and callable estimates;
// tests lower them.
var (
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
// scope, parsing in parallel. Requested files that could not be read are
// already reported: they are never loaded again as dependencies. An exceeded
// budget or an unreadable or malformed dependency marks the snapshot's scope
// incomplete, so rules report a gap instead of silently losing facts.
func LoadComplexityScope(scope, exclude []string, sources map[string][]byte, unreadable []string, opt syntax.Options, ix *index.Index, php phpversion.Version) *ComplexityScope {
	requested := make(map[string]bool, len(sources)+len(unreadable))
	for path := range sources {
		requested[path] = true
	}
	for _, path := range unreadable {
		requested[path] = true
	}
	dependencies, incomplete := complexityScope(scope, exclude, requested, opt, complexityMaxFiles, complexityMaxBytes)
	return newComplexityScope(sources, dependencies, incomplete, opt, func(files []*syntax.File) *complexity.ScanSnapshot {
		return complexity.BuildScanSnapshot(files, ix, php)
	})
}

// capturedComplexityScope bounds a snapshot's captured sources as
// LoadComplexityScope bounds a project on disk: the requested sources are
// always loaded, the other captured PHP files within the scope budgets.
func capturedComplexityScope(sources map[string][]byte, requested, others []string, opt syntax.Options, ix *index.Index, php phpversion.Version) *ComplexityScope {
	own := make(map[string][]byte, len(requested))
	for _, path := range requested {
		own[path] = sources[path]
	}
	accepted, incomplete := complexityBudget(others, func(path string) int { return len(sources[path]) }, complexityMaxFiles, complexityMaxBytes)
	dependencies, malformed := complexityDependencies(accepted, func(path string) ([]byte, error) { return sources[path], nil }, opt)
	return newComplexityScope(own, dependencies, incomplete || malformed, opt, func(files []*syntax.File) *complexity.ScanSnapshot {
		return complexity.BuildScanSnapshot(files, ix, php)
	})
}

// newComplexityScope parses the requested sources in parallel, in path
// order, ahead of the dependencies, and publishes the snapshot build makes
// of them all.
func newComplexityScope(sources map[string][]byte, dependencies []*syntax.File, incomplete bool, opt syntax.Options, build func([]*syntax.File) *complexity.ScanSnapshot) *ComplexityScope {
	paths := make([]string, 0, len(sources))
	for path := range sources {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	parsed := make([]*syntax.File, len(paths))
	// A parser crash leaves its tree nil: the file is left out and the scope
	// reported incomplete instead of failing the run.
	_ = Each(context.Background(), len(paths), func(i int) {
		parsed[i] = complexityParse(paths[i], sources[paths[i]], opt)
	})
	files := make([]*syntax.File, 0, len(parsed)+len(dependencies))
	for _, f := range parsed {
		if f == nil {
			incomplete = true
			continue
		}
		files = append(files, f)
	}
	files = append(files, dependencies...)
	snapshot := build(files)
	if incomplete {
		snapshot = snapshot.WithIncompleteScope()
	}
	return &ComplexityScope{files: files, incomplete: incomplete, snapshot: snapshot}
}

// BuildScanCosts returns the snapshot of LoadComplexityScope.
// Callers publish it before rule dispatch.
func BuildScanCosts(scope, exclude []string, sources map[string][]byte, opt syntax.Options, ix *index.Index, php phpversion.Version) *complexity.ScanSnapshot {
	return LoadComplexityScope(scope, exclude, sources, nil, opt, ix, php).Snapshot()
}

// UpdateScanCosts is BuildScanCosts for an editor, which builds again after
// each edit: the snapshot keeps what a later update reuses, and reuses what
// prev, an earlier result, holds for the files whose function bodies alone
// changed. An open buffer declaring a name another file declares too gets
// index answers that depend on the order buffers were indexed in: the
// snapshot is then built in full.
func UpdateScanCosts(prev *complexity.ScanSnapshot, scope, exclude []string, sources map[string][]byte, opt syntax.Options, ix *index.Index, php phpversion.Version) *complexity.ScanSnapshot {
	requested := make(map[string]bool, len(sources))
	for path := range sources {
		requested[path] = true
	}
	dependencies, incomplete := complexityScope(scope, exclude, requested, opt, complexityMaxFiles, complexityMaxBytes)
	return newComplexityScope(sources, dependencies, incomplete, opt, func(files []*syntax.File) *complexity.ScanSnapshot {
		// An open buffer, or a file changed on disk since prev, was indexed
		// again: its names must have no other declaration.
		for _, f := range files {
			if prev != nil && (requested[f.Path] || !prev.Same(f)) && (ix == nil || !ix.Holds(f.Path, index.Digest(f))) {
				prev = nil
			}
		}
		return prev.Update(files, ix, php, opt)
	}).Snapshot()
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

// complexityParse is syntax.ParseBest; tests simulate a parser crash.
var complexityParse = syntax.ParseBest
