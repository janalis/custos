package lsp

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/project/config"
	"github.com/janalis/custos/internal/semantic/index"
)

// fileChange is one workspace/didChangeWatchedFiles event.
type fileChange struct {
	URI  string `json:"uri"`
	Type int    `json:"type"` // 1 created, 2 changed, 3 deleted
	// closed marks the change a document's close queues: the index takes
	// its file from disk, or, when the document opened again since, its
	// buffer.
	closed bool
	// path, when set, names the file in place of URI: a file the index held
	// under a folder deleted (see applyChanges).
	path string
}

// What a file change names, for the index (see changedKind).
const (
	otherPath   = iota
	indexedFile // a PHP file, or another file a project path names
	folder      // a folder that exists
)

// changedKind tells what the change ch at path names: a file the index
// build reads (were it in scope), a folder, or anything else.
func changedKind(ix *index.Index, scope *project.Scope, ch fileChange, path string) int {
	if strings.HasSuffix(strings.ToLower(path), ".php") {
		return indexedFile
	}
	info, err := os.Stat(path)
	switch {
	case err == nil && info.IsDir():
		return folder
	case scope.Holds(path) && (err == nil || ch.Type == 3 && ix != nil && ix.Symbols(path) != nil):
		return indexedFile // listed, as a file
	}
	return otherPath
}

// filesUnder returns the files the index build reads under the folders
// created, walking each one not created with its parent, as far as the
// build would.
func filesUnder(scope *project.Scope, created map[string]bool) []string {
	var files []string
	for _, dir := range slices.Sorted(maps.Keys(created)) {
		if !createdAbove(created, dir) && scope.Reaches(dir) {
			files = append(files, walkCreated(scope, dir)...)
		}
	}
	return files
}

// createsProjectPath reports whether changes create a project path, or a
// folder holding one, in any case (a filesystem may ignore it).
func createsProjectPath(cfg *config.Config, changes []fileChange) bool {
	for _, ch := range changes {
		path := filepath.Clean(uriToPath(ch.URI))
		// Created, or a folder deleted and created merged into one change
		// (a file saved retries nothing).
		if (ch.Type == 1 || ch.Type == 2) && namesAPath(path) && slices.ContainsFunc(cfg.Paths, func(p string) bool {
			return project.AtOrBelow(filepath.Join(cfg.Root, p), path)
		}) && (ch.Type == 1 || isDir(path)) {
			// Every project path there now: the build may succeed.
			return !slices.ContainsFunc(cfg.Paths, func(p string) bool {
				_, err := os.Stat(filepath.Join(cfg.Root, p))
				return err != nil
			})
		}
	}
	return false
}

// createdAbove reports whether a folder holding path is among created.
func createdAbove(created map[string]bool, path string) bool {
	for dir := filepath.Dir(filepath.Clean(path)); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if created[dir] {
			return true
		}
	}
	return false
}

// file returns the path of the file the change names.
func (ch fileChange) file() string {
	if ch.path != "" {
		return ch.path
	}
	return uriToPath(ch.URI)
}

// watchedFilesChanged updates the project index for files changed on disk
// and re-analyzes open documents (their semantic findings may depend on them).
// Changes arriving while the initial index is built are queued and replayed.
func (s *Server) watchedFilesChanged(changes []fileChange) {
	refresh, reflow, configured := s.applyChanges(changes)
	s.refreshAfter(refresh, reflow || configured, configured, nil)
}

// refreshAfter rebuilds the flow summaries (reflow) and analyzes the open
// documents again (refresh) after file changes applied. With early (a
// configuration enabling a flow rule owes them), the documents are
// analyzed before the build as well, as when the configuration begins an
// index build: a rule it disables shows at once, not seconds later.
func (s *Server) refreshAfter(refresh, reflow, early bool, fresh *freshAnalysis) {
	if early && refresh && reflow && s.flowBuilds() {
		s.reanalyzeBut(fresh)
	}
	if reflow {
		s.refreshFlow()
	}
	if refresh {
		s.reanalyzeBut(fresh)
	}
}

// applyChanges applies file changes to the index and the views' inputs,
// and reports whether the open documents need analyzing again and the flow
// summaries a build (see watchedFilesChanged), and whether a configuration
// enabling a flow rule owes them (see refreshAfter).
func (s *Server) applyChanges(changes []fileChange) (refresh, reflow, configured bool) {
	refresh, rebuild, began := s.applyInputs(changes)
	s.mu.Lock()
	starts := s.indexStarts
	s.mu.Unlock()
	changed, reflow := s.applyOrHold(changes, began, true)
	s.mu.Lock()
	retried := s.indexStarts != starts
	s.mu.Unlock()
	// A failed build tried again builds the summaries a flow rule enabled
	// needs once it ends (over the index kept if it fails again: see
	// abandonIndex), not first over the index it replaces.
	return refresh || changed, reflow, rebuild && !retried
}

// applyInputs applies file changes to the views' inputs: the format
// settings, the configuration, the project roots, the baseline and the
// index world. It reports whether the open documents need analyzing again,
// whether the flow summaries need a build first (see reconfigure), and
// whether an index build began, which reads the changes from disk.
func (s *Server) applyInputs(changes []fileChange) (refresh, reflow, began bool) {
	s.mu.Lock()
	reads := s.cfg != nil && s.cfg.ReadsEditorConfig()
	s.mu.Unlock()
	// With no .editorconfig read, no look runs (see formatEpoch).
	look := reads && slices.ContainsFunc(changes, changesALook) // stats: no lock held
	s.mu.Lock()
	if look {
		s.formatEpoch++
	}
	cfg, root := s.cfg, s.root
	open := make([]string, 0, len(s.docs))
	for _, d := range s.docs {
		open = append(open, filepath.Clean(d.path))
	}
	// Only a folder deleted reads them (see formatConfigChanged).
	var held []string
	if cfg != nil && cfg.ReadsEditorConfig() && slices.ContainsFunc(changes, func(ch fileChange) bool { return ch.Type == 3 }) {
		for dir, ec := range s.formatRead {
			if ec {
				held = append(held, dir)
			}
		}
	}
	s.mu.Unlock()
	// Formatting, and the rules formatting code, read the format settings:
	// .editorconfig files and the files of the other tools custos imports.
	formatChanged, unread, unheld := false, []string(nil), []string(nil)
	if cfg != nil {
		formatChanged, unread, unheld = formatConfigChanged(cfg, open, held, changes)
	}
	if !formatChanged && len(unread)+len(unheld) > 0 {
		formatChanged = s.markUnread(unread, unheld)
	}
	// None loaded: what failed (a custom rule file, custos.json above the
	// workspace) is unknown, so any change tries it again.
	inputs := cfg == nil && len(changes) > 0 || touches(ownInputs(cfg, root), changes)
	if !inputs && !formatChanged && touches(versionInputs(cfg, root), changes) {
		// Composer's metadata changes far more often than the versions
		// it sets: configured again only when they moved (or, below, for
		// the format settings anyway).
		inputs = s.versionsMoved(cfg, changes)
	}
	if formatChanged && !inputs {
		// The format settings alone: an index build running would start
		// again for nothing; they are taken once it ends (see afterIndex).
		s.mu.Lock()
		if s.indexing {
			s.reconfigureLater, s.formatLater, formatChanged = true, true, false
		}
		s.mu.Unlock()
	}
	started := false // an index build, by configure
	if inputs || formatChanged {
		s.mu.Lock()
		if s.engine == nil && touches(ownInputs(nil, root), changes) {
			// custos.json saved again: its error, the same or not, is
			// shown again (any other change retries it silently).
			s.shownFailure = ""
		}
		starts := s.indexStarts
		s.mu.Unlock()
		var err error
		if reflow, err = s.reconfigure(); err != nil {
			s.configurationFailed(err)
		}
		// Analyzed again once, with the rest of the batch applied.
		defer func() { refresh = true }()
		s.mu.Lock()
		cfg = s.cfg
		started = s.indexStarts != starts // ended already or not: it read these
		s.mu.Unlock()
	}
	if s.projectRootsMoved(changes) {
		// Whatever the rest of the batch does: during an index build, the
		// open documents are analyzed now and once it ends (a root moving
		// as an index builds is rare).
		defer func() { refresh = true }()
	}
	if bl := baselinePath(cfg); bl != "" && touches([]string{bl}, changes) {
		s.reloadBaseline()
	}
	// The index world follows Composer's metadata: build the index again,
	// which reads every other change from disk too (the world included, in
	// a build the configuration started).
	if started {
		return false, false, true // the build builds the summaries
	}
	if cfg != nil && s.needsIndex() && s.worldChanged(cfg.Root, changes) && s.beginIndexing() {
		go s.buildIndex()
		return false, false, true // the build builds the summaries
	}
	return false, reflow, false
}

// applyToIndex applies file changes to the index and the complexity view
// (queued while an index builds), and reports whether the open documents
// need analyzing again and the flow summaries a build.
func (s *Server) applyToIndex(changes []fileChange, retry bool) (refresh, reflow bool) {
	s.mu.Lock()
	if s.indexing {
		s.pending = append(s.pending, changes...)
		s.mu.Unlock()
		return false, false
	}
	ix, cfg, root, failed := s.index, s.cfg, s.root, s.indexFailed
	// An open document's buffer, not the disk, holds its declarations.
	opened := make(map[string]bool, len(s.docs))
	for _, d := range s.docs {
		opened[d.path] = true
	}
	s.mu.Unlock()
	// A build that failed (a project path missing) is tried again once a
	// project path comes; the changes are held for it as for any build
	// (see applyOrHold), and its failure replays them without retry.
	if retry && failed && createsProjectPath(cfg, changes) && s.beginIndexing() {
		s.mu.Lock()
		s.unread = slices.Concat(s.unread, s.pending, changes)
		s.pending = nil
		s.mu.Unlock()
		go s.buildIndex() // reads every other change from disk too
		return false, false
	}
	// Without an index (its build failed or has not started), PHP files on
	// disk still feed the complexity view.
	if ix == nil && !s.complexityEnabled() || len(changes) == 0 {
		return false, false
	}
	// Saving an open document changes nothing the views read: its buffer
	// overrides the disk. Other files the index build reads are indexed
	// again, and what it leaves out (an excluded folder, a vendor test)
	// stays out: a change to it only drops what the index holds of it. A
	// folder removed or created is one event: the files under it go or come
	// too. Any other watched file may change which files the views read, so
	// it is counted too; the rest (a log file deleted) is not.
	var touched []fileChange
	other := false
	scope := indexScope(cfg)
	bases := watchedBases(cfg, root)
	// The folders deleted: the files the index holds under them, all in one
	// pass. The folders created: one created with its parent is walked with
	// it.
	kinds := make([]int, len(changes))
	var gone []string
	created := map[string]bool{}
	for i, ch := range changes {
		path := uriToPath(ch.URI)
		kinds[i] = changedKind(ix, scope, ch, path)
		if ch.Type == 3 && kinds[i] != indexedFile {
			gone = append(gone, path)
		}
		// A folder there now, deleted first in the batch or not, holds what
		// the walk finds in it.
		if kinds[i] == folder && ch.Type != 2 {
			created[filepath.Clean(path)] = true
		}
	}
	var under map[string][]string
	if ix != nil && len(gone) > 0 {
		under = ix.PathsUnder(gone)
	}
	for i, ch := range changes {
		path := uriToPath(ch.URI)
		switch kind := kinds[i]; {
		case kind == indexedFile && !scope.Holds(path):
			if ch.closed || !opened[path] && ix != nil && ix.Symbols(path) != nil {
				touched = append(touched, fileChange{URI: ch.URI, Type: 3, closed: ch.closed})
			}
		case kind == indexedFile:
			if !opened[path] || ch.closed {
				touched = append(touched, ch)
			}
		case ch.Type == 3 && len(under[filepath.Clean(path)]) > 0:
			other = true
			for _, file := range under[filepath.Clean(path)] {
				touched = append(touched, fileChange{Type: 3, path: file})
			}
		case ch.Type == 1 && kind == folder:
			// Below: the files the build reads under the folders created.
		case ch.Type == 2 || ix == nil || watchedName(bases, path):
			other = true
		}
	}
	// A file reported on its own as well (by two watchers, or with its
	// folder) is read once; a deletion before it does not count.
	listed := map[string]bool{}
	touched = slices.DeleteFunc(touched, func(ch fileChange) bool {
		key := ch.file()
		if ch.Type == 3 {
			delete(listed, key)
			return false
		}
		seen := listed[key]
		listed[key] = true
		return seen
	})
	for _, file := range filesUnder(scope, created) {
		other = true
		if !listed[file] {
			touched = append(touched, fileChange{Type: 1, path: file})
		}
	}
	var installed [][2]*index.FileSymbols
	for _, ch := range touched {
		if ix == nil {
			continue
		}
		installed = append(installed, s.installChange(ix, cfg, ch, ch.file()))
	}
	// Once the batch is installed, the files resting on it are read with
	// their own changes applied; the batch builds the summaries again and
	// analyzes every document.
	if len(installed) > 0 {
		s.installing(func() { s.resettle(ix, cfg, installed...) })
	}
	if len(touched) > 0 {
		// The index changed in place, which no update is told: a build or
		// update that started before, which read none or part of it, is no
		// longer updated or published, until refreshFlow's build is.
		s.mu.Lock()
		s.flowEpoch++
		s.mu.Unlock()
	}
	if len(touched) == 0 && !other {
		return false, false
	}
	// Counted once the index holds the change: a view built against it is
	// then never recorded as older.
	s.mu.Lock()
	s.diskGeneration++
	if s.diskTouched == nil {
		s.diskTouched = map[string]uint64{}
	}
	for _, ch := range touched {
		s.diskTouched[ch.file()] = s.diskGeneration
	}
	s.mu.Unlock()
	return len(touched) > 0, len(touched) > 0 && ix != nil
}

// reconfigureStale configures again for a document opened below a folder
// formatStale holds, unless a configuration since dropped every record, or,
// forced, for a format change an index build put off (it recorded
// nothing). During a build it waits for it (see afterIndex). A failure is
// logged, and the records dropped: the next configuration built reads
// every .editorconfig again. It reports whether the open documents need
// the flow summaries built before they are analyzed again (see
// reconfigure): this worker pass analyzes them.
func (s *Server) reconfigureStale(force bool) (reflow bool) {
	s.mu.Lock()
	// Configured since a stale open asked for it: every record dropped.
	done := !force && len(s.formatStale) == 0
	later := !done && s.indexing
	s.reconfigureLater = s.reconfigureLater || later
	s.formatLater = s.formatLater || later && force // still forced after it
	s.mu.Unlock()
	if done || later {
		return false // later: after the build (see afterIndex)
	}
	reflow, err := s.reconfigure()
	if err != nil {
		s.logf("configuration: %v", err)
		s.mu.Lock()
		s.formatStale = nil
		s.mu.Unlock()
	}
	return reflow
}

// projectRootsMoved forgets the project roots found when changes may move
// one, and reports whether the project path of a document open now moved,
// or one was opened since (analyzed with the roots before maybe).
func (s *Server) projectRootsMoved(changes []fileChange) bool {
	below := rootChanges(changes)
	if len(below) == 0 {
		return false
	}
	s.mu.Lock()
	roots := s.roots
	paths := make([]string, 0, len(s.docs))
	for _, d := range s.docs {
		paths = append(paths, d.path)
	}
	s.mu.Unlock()
	if roots == nil {
		return false // never configured
	}
	before := make(map[string]string, len(paths))
	for _, path := range paths {
		before[path] = roots.Path(path)
	}
	// An open document whose folder is gone lay below a folder deleted,
	// however the event spelled it (a link to the workspace resolved).
	for _, path := range paths {
		if !rooted(path) {
			continue // not a file on disk (a diff view)
		}
		if _, err := os.Stat(filepath.Dir(path)); err != nil {
			below = append(below, filepath.Dir(path))
		}
	}
	roots.Forget(below...)
	s.mu.Lock()
	now := make([]string, 0, len(s.docs))
	for _, d := range s.docs {
		now = append(now, d.path)
	}
	s.mu.Unlock()
	for _, path := range now {
		if old, listed := before[path]; !listed || roots.Path(path) != old {
			return true
		}
	}
	return false
}

// rootChanges returns the paths below which changes may move project
// roots, looking at each change once (a root lies above its folder, and a
// marker in a folder moves the roots at or below it only): the folder of a
// custos.json or composer.json created, changed (a watcher may report one
// created in place so) or deleted, in any case (a filesystem may ignore
// it); a path deleted; a folder created, in any case. One spelled outside
// the workspace forgets every root (see ProjectRoots.Forget).
func rootChanges(changes []fileChange) (below []string) {
	for _, ch := range changes {
		path := uriToPath(ch.URI)
		if base := filepath.Base(path); strings.EqualFold(base, config.FileName) || strings.EqualFold(base, "composer.json") {
			below = append(below, filepath.Dir(path))
			continue
		}
		switch ch.Type {
		case 1:
			if strings.HasSuffix(strings.ToLower(path), ".php") {
				continue // a PHP file, not a folder (see changedKind)
			}
			if info, err := os.Stat(path); err == nil && info.IsDir() {
				below = append(below, path)
			}
		case 3:
			below = append(below, path)
		}
	}
	return below
}

// changesALook reports whether ch may change what a look in a folder
// found (see formatEpoch): an .editorconfig changed, or a folder created
// (one replaced, with an .editorconfig maybe). A folder deleted alone
// cannot: gone before the look, the look holds it; after, nothing read it.
func changesALook(ch fileChange) bool {
	path := uriToPath(ch.URI)
	if editorConfigName(filepath.Base(path)) {
		return true
	}
	if ch.Type != 1 {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// markUnread records the folders of .editorconfig files changed where no
// file analyzed read them (see formatStale), and reports whether a document
// lies below one now: opened since the documents were listed, it saw no
// record (open checks under the same lock), and the change is read now.
// The folders gone, deleted above open documents and holding no
// .editorconfig they read, are recorded whatever lies below: a file closed
// since may have read one below them, which a folder created again in
// their place may hold.
func (s *Server) markUnread(unread, gone []string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Never read since the configuration was built (open reads the folders
	// above a document first): no setting rests on it.
	// Recorded as the documents spell them, every spelling (see
	// formatStaleAbove), found in any case through one index of the
	// folders read.
	var spellings map[uint64][]string
	readAs := func(dir string) []string {
		if len(s.formatRead) == 0 {
			return nil
		}
		if spellings == nil {
			spellings = make(map[uint64][]string, len(s.formatRead))
			for key := range s.formatRead {
				h := foldHashOf(key)
				spellings[h] = append(spellings[h], key)
			}
		}
		return spellings[foldHashOf(dir)] // to check: a hash may collide
	}
	var read []string
	for _, dir := range unread {
		for _, key := range readAs(dir) {
			if sameFolder(key, dir) {
				read = append(read, key)
			}
		}
	}
	for _, dir := range gone {
		for _, key := range readAs(dir) {
			if sameFolder(key, dir) {
				if s.formatStale == nil {
					s.formatStale = map[string]bool{}
				}
				s.formatStale[key] = true
			}
		}
	}
	for _, d := range s.docs {
		path := filepath.Clean(d.path)
		if slices.ContainsFunc(read, func(dir string) bool { return below(path, dir) }) {
			return true
		}
	}
	for _, dir := range read {
		if s.formatStale == nil {
			s.formatStale = map[string]bool{}
		}
		s.formatStale[dir] = true
	}
	return false
}

// foldHashOf is foldHash (a test seam: collisions).
var foldHashOf = foldHash

// foldedRune returns the first letter of path, not ASCII, as the smallest
// of its cases (a byte not UTF-8 apart from every letter), and its length.
func foldedRune(path string) (uint32, int) {
	r, n := utf8.DecodeRuneInString(path)
	if r == utf8.RuneError && n == 1 {
		return uint32(path[0]) | 1<<31, 1
	}
	least := r
	for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
		least = min(least, f)
	}
	return uint32(least), n
}

// foldHash returns a hash of path with every letter as the smallest of
// its cases (Unicode simple folding; an ASCII letter's is its upper case):
// two clean paths naming one folder in any case (see sameFolder) hash
// alike. Bytes not UTF-8 hash apart from every letter. No allocation.
func foldHash(path string) uint64 {
	const prime = 1099511628211
	h := uint64(14695981039346656037) // FNV-1a
	for i := 0; i < len(path); {
		if c := path[i]; c < utf8.RuneSelf { // ASCII, inline
			if 'a' <= c && c <= 'z' {
				c -= 'a' - 'A'
			}
			h = (h ^ uint64(c)) * prime
			i++
			continue
		}
		v, n := foldedRune(path[i:])
		h = (h ^ uint64(v)) * prime
		i += n
	}
	return h
}

// afterIndex configures again, once an index build ended, when a stale
// open asked for it meanwhile (see reconfigureStale).
func (s *Server) afterIndex() {
	s.mu.Lock()
	later, force := s.reconfigureLater, s.formatLater
	s.reconfigureLater, s.formatLater = false, false
	s.mu.Unlock()
	if later {
		s.queueReconfigure(force) // forced for a format change put off, else only while a stale open's records stand
	}
}

// below reports whether path lies below the folder dir (the filesystem or
// a drive root included), in any case (a filesystem may ignore it; see
// project.AtOrBelow).
func below(path, dir string) bool {
	return project.AtOrBelow(path, dir) && !project.AtOrBelow(dir, path)
}

// reaches reports whether the change ch, at the clean path, may change the
// input file: it names the input, in any case, or a folder holding it
// deleted or changed (a watcher may merge a folder deleted and created
// into one change, the input in it or not), or created with the input
// there now (moved into place). A missed reload leaves stale settings; a
// folder reported created or changed for nothing costs one reload more.
func reaches(ch fileChange, path, input string) bool {
	switch {
	case !project.AtOrBelow(input, path): // most changes: cheapest first
		return false
	case project.AtOrBelow(path, input): // the input itself
		return true
	case !namesAPath(path):
		return false
	}
	return ch.Type != 1 || exists(input)
}

// isDir reports whether a folder is at path.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// exists reports whether a file is at path.
func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// namesAPath reports whether the clean path an event gives names a file or
// a folder below a root: "." (a URI naming nothing) and a volume root,
// which holds every path, do not.
func namesAPath(path string) bool {
	return filepath.Dir(path) != path && path != filepath.VolumeName(path) // a bare drive (C:) too
}

// sameFolder reports whether a and b name one folder (or file), in any
// case.
func sameFolder(a, b string) bool {
	return project.AtOrBelow(a, b) && project.AtOrBelow(b, a)
}

// editorConfigName reports whether a file named base is an .editorconfig,
// in any case (created or deleted, every name is reported; changed, a
// client matching the watched name exactly reports only .editorconfig).
func editorConfigName(base string) bool {
	return strings.EqualFold(base, ".editorconfig")
}

// formatConfigChanged reports whether changes touch a file the format
// settings read: another formatter's configuration at the configuration
// root, or, when .editorconfig files are read, one where a file analyzed
// may read it, an open document (wherever it lies) or a file the analysis
// walk reaches, or a folder deleted above an open document when it, or a
// folder below it, held an .editorconfig when read (one above a document
// closed since counts too: a rare extra configuring). Else it returns the
// folders of the .editorconfig files changed, and the paths created or
// deleted (folders maybe), where nothing open reads them, then the folders
// deleted above open documents holding none (see markUnread).
func formatConfigChanged(cfg *config.Config, open, held []string, changes []fileChange) (bool, []string, []string) {
	var scope *project.Scope // built when a change may need it
	applies := func(dir string) bool {
		if scope == nil {
			scope = indexScope(cfg)
		}
		return scope.Formats(dir) || slices.ContainsFunc(open, func(doc string) bool {
			return below(doc, dir)
		})
	}
	editor := cfg.ReadsEditorConfig()
	created := map[string]bool{}
	var unread, gone []string
	for _, ch := range changes {
		path := filepath.Clean(uriToPath(ch.URI))
		switch base := filepath.Base(path); {
		case editorConfigName(base):
			if !editor {
				continue
			}
			if applies(filepath.Dir(path)) {
				return true, nil, nil
			}
			unread = append(unread, filepath.Dir(path))
		case otherFormatterName(base):
			if sameFolder(filepath.Dir(path), cfg.Root) {
				return true, nil, nil
			}
		case !editor:
		case ch.Type == 3 && slices.ContainsFunc(open, func(doc string) bool { return below(doc, path) }):
			// Gone with its folder, an .editorconfig above the document
			// held when it was opened changes its settings; with none, they
			// stay (and a document opened below later configures again).
			if slices.ContainsFunc(held, func(dir string) bool { return project.AtOrBelow(dir, path) }) {
				return true, nil, nil
			}
			gone = append(gone, path)
		case ch.Type == 1 && applies(path):
			if info, err := os.Stat(path); err == nil && info.IsDir() {
				created[path] = true
			}
		case ch.Type == 1 || ch.Type == 3:
			// A folder created or deleted as one event (a deleted path
			// cannot tell), with nothing open below: settings resolved
			// there before may be stale. markUnread keeps the folders read.
			unread = append(unread, path)
		}
	}
	// A folder created as one event, with such a file in it; one created
	// with its parent is walked with it.
	for dir := range created {
		if !createdAbove(created, dir) && holdsFormatConfig(dir, applies) {
			return true, nil, nil
		}
	}
	return false, unread, gone
}

// otherFormatterName reports whether a file named base configures another
// formatter, whose settings custos imports from the configuration root.
func otherFormatterName(base string) bool {
	switch strings.ToLower(base) {
	case "pint.json", ".php-cs-fixer.php", ".php-cs-fixer.dist.php", "mago.toml", "mago.dist.toml":
		return true
	}
	return false
}

// holdsFormatConfig reports whether an .editorconfig lies below dir where
// applies holds, entering only the folders it holds for.
func holdsFormatConfig(dir string, applies func(string) bool) bool {
	found := false
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err == nil && !d.IsDir() && editorConfigName(d.Name()):
			found = true
			return filepath.SkipAll
		case err == nil && d.IsDir() && path != dir && !applies(path):
			return filepath.SkipDir
		}
		return err // an unreadable folder ends the walk
	})
	return found
}

// touches reports whether changes may change one of paths (see reaches).
func touches(paths []string, changes []fileChange) bool {
	for _, ch := range changes {
		changed := filepath.Clean(uriToPath(ch.URI))
		if slices.ContainsFunc(paths, func(p string) bool { return reaches(ch, changed, p) }) {
			return true
		}
	}
	return false
}

// worldChanged reports whether changes touch what the index world reads:
// the vendor directory's installed.json, or the part of composer.json
// project.ComposerWorldKey summarizes (another field, such as the
// description, changes nothing).
func (s *Server) worldChanged(root string, changes []fileChange) bool {
	return s.worldMoved(root, changes, false)
}

// worldMoved is worldChanged; replayed, the changes were looked at as they
// arrived, and only a difference with the world the index holds counts
// (see replay): its composer.json key, its installed.json stamp.
func (s *Server) worldMoved(root string, changes []fileChange, replayed bool) bool {
	composer, installedJSON := project.WorldInputs(root)
	keyRead, stampRead := false, false // each compared once a call
	for _, ch := range changes {
		path := filepath.Clean(uriToPath(ch.URI))
		// A folder above it deleted, else the file the world read changed
		// (a folder changed or created for nothing, as some watchers
		// report, rebuilds nothing).
		if reaches(ch, path, installedJSON) {
			if !replayed && (ch.Type == 3 || sameFolder(path, installedJSON)) {
				return true // whatever the order in the batch
			}
			if !stampRead {
				stampRead = true
				if s.stampMoved(root) {
					return true
				}
			}
		}
		if !keyRead && reaches(ch, path, composer) {
			keyRead = true
			s.mu.Lock()
			key := s.worldKey
			if s.indexing || s.index == nil {
				// The build running reads it, or a later one; none published,
				// the last one begun read it.
				key = s.buildKey
			}
			s.mu.Unlock()
			if project.ComposerWorldKey(root) != key {
				return true
			}
		}
	}
	return false
}

// needsIndex reports whether the engine reads a project index: without,
// no world is built, nor its inputs compared (or hashed).
func (s *Server) needsIndex() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine != nil && s.engine.NeedsIndex()
}

// stampMoved reports whether installed.json under root differs from the
// one the index world read, or, while an index builds, from the one there
// as it began: it reads that one or a later one.
func (s *Server) stampMoved(root string) bool {
	stamp := project.InstalledStamp(root)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.indexing || s.index == nil { // as for the world key (see worldMoved)
		return stamp != s.buildStamp
	}
	return stamp != s.worldStamp
}
