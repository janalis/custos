package lsp

import (
	"bytes"
	"path/filepath"

	"github.com/janalis/custos/internal/project"
)

// buildScanCosts isolates snapshot construction for publication-race tests.
var buildScanCosts = project.BuildScanCosts

// refreshComplexity publishes one immutable project view including unsaved
// buffers. Dependency edits rebuild facts even when declarations are unchanged.
func (s *Server) refreshComplexity() bool {
	s.mu.Lock()
	e, cfg, ix := s.engine, s.cfg, s.index
	if e == nil || cfg == nil || !e.NeedsComplexity() || s.indexing {
		s.mu.Unlock()
		return false
	}
	sources := map[string][]byte{}
	for _, d := range s.docs {
		sources[d.path] = d.text
	}
	s.mu.Unlock()
	scope := make([]string, 0, len(cfg.Paths))
	for _, path := range cfg.Paths {
		scope = append(scope, filepath.Join(cfg.Root, path))
	}
	snapshot := buildScanCosts(scope, cfg.Exclude, sources, cfg.Parse(), ix, cfg.PHP)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine != e || s.cfg != cfg || len(s.docs) != len(sources) {
		return false
	}
	for _, d := range s.docs {
		if captured, ok := sources[d.path]; !ok || !bytes.Equal(captured, d.text) {
			return false
		}
	}
	s.engine = e.WithComplexity(snapshot)
	return true
}
