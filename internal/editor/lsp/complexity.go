package lsp

import (
	"bytes"
	"path/filepath"

	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/project/config"
	"github.com/janalis/custos/internal/semantic/complexity"
	"github.com/janalis/custos/internal/semantic/index"
)

// buildScanCosts isolates snapshot construction for publication-race tests.
var buildScanCosts = project.UpdateScanCosts

// complexityInputs identifies what a published scope was built from: the
// index state, the configuration, the open buffers and the files on disk.
type complexityInputs struct {
	ix       *index.Index
	revision uint64
	cfg      *config.Config
	disk     uint64
	sources  map[string][]byte
	snapshot *complexity.ScanSnapshot
}

// same reports whether in was built from the inputs of current.
func (in *complexityInputs) same(current complexityInputs) bool {
	if in == nil || in.ix != current.ix || in.revision != current.revision || in.cfg != current.cfg || in.disk != current.disk || len(in.sources) != len(current.sources) {
		return false
	}
	for path, src := range current.sources {
		if built, ok := in.sources[path]; !ok || !bytes.Equal(built, src) {
			return false
		}
	}
	return true
}

// diskWithin reports, under the server lock, whether every file changed on
// disk since built was built is a file of its view.
func (s *Server) diskWithin(built *complexityInputs) bool {
	if built.disk == s.diskGeneration {
		return true
	}
	for path, generation := range s.diskTouched {
		if generation > built.disk && !built.snapshot.Has(path) {
			return false
		}
	}
	return true
}

// refreshComplexity publishes one immutable project view including unsaved
// buffers. Dependency edits rebuild facts, whether or not they change
// declarations. A view whose inputs did not change since it was published is
// kept; it reports a change until reanalyzeAll has analyzed every document
// with it.
func (s *Server) refreshComplexity() bool {
	s.mu.Lock()
	e, cfg, ix := s.engine, s.cfg, s.index
	if e == nil || cfg == nil || !e.NeedsComplexity() || s.indexing {
		s.mu.Unlock()
		return false
	}
	// A path open under several URIs: the buffer the index takes.
	sources := map[string][]byte{}
	for path, uri := range s.bufferURIs() {
		sources[path] = s.docs[uri].text
	}
	inputs := complexityInputs{ix: ix, cfg: cfg, disk: s.diskGeneration, sources: sources}
	if ix != nil {
		inputs.revision = ix.Revision()
	}
	if s.complexityBuilt.same(inputs) && e.ComplexitySnapshot() == s.complexityBuilt.snapshot {
		// A view published for one document is still news to the others.
		unseen := s.complexityUnseen
		s.mu.Unlock()
		return unseen
	}
	// Edits to open buffers, and changes on disk to files of the view, update
	// the published view: a file outside it may change the answers of the
	// index without being one of its files, and a new configuration or index
	// builds it in full. Update itself builds in full when the files
	// differ.
	var prev *complexity.ScanSnapshot
	if built := s.complexityBuilt; built != nil && built.ix == ix && built.cfg == cfg && s.diskWithin(built) {
		prev = built.snapshot
	}
	s.mu.Unlock()
	scope := make([]string, 0, len(cfg.Paths))
	for _, path := range cfg.Paths {
		scope = append(scope, filepath.Join(cfg.Root, path))
	}
	snapshot := buildScanCosts(prev, scope, cfg.Exclude, sources, cfg.Parse(), ix, cfg.PHP)
	s.mu.Lock()
	defer s.mu.Unlock()
	// Layer onto the current engine: a flow publication meanwhile shares the
	// index and config the costs were built against.
	// A disk change counted meanwhile may have landed partly in this build:
	// the refresh that follows it builds again.
	uris := s.bufferURIs()
	if s.engine == nil || s.index != ix || s.cfg != cfg || s.diskGeneration != inputs.disk || len(uris) != len(sources) {
		return false
	}
	for path, uri := range uris {
		if captured, ok := sources[path]; !ok || !bytes.Equal(captured, s.docs[uri].text) {
			return false
		}
	}
	s.engine = s.engine.WithComplexity(snapshot)
	inputs.snapshot = snapshot
	s.complexityBuilt = &inputs
	s.complexityUnseen = true
	for path, generation := range s.diskTouched {
		if generation <= inputs.disk {
			delete(s.diskTouched, path)
		}
	}
	return true
}
