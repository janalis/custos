package project

import (
	"context"
	"hash/maphash"
	"iter"
	"maps"
	"runtime"
	"slices"
	"sync"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/flow"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/names"
)

// Incremental updates: a build summarizes again only what an edit reaches.

// Update returns the build for the same files after the sources of the
// changed ones (path → source, now supplied) changed, without changing any
// declaration other files see: the project index is the one the build
// used. The changed files are summarized again first; then, as in
// BuildFlow, every file whose summaries read a contract that changed, from
// its supplied source or else from disk. Files are parsed only when
// summarized again. ok is false when a changed path is not one of the
// build's files, or when ctx is done before the update completes (what it
// summarized is then dropped).
//
// What updates of the builds before this one left owed (see Published) is
// done too, the sources edited with them included: an update not published
// stays owed, so a caller publishing its update calls Published.
func (b *FlowBuild) Update(ctx context.Context, changed map[string][]byte, ix *index.Index) (*FlowBuild, bool) {
	return b.updateOwed(ctx, changed, nil, ix)
}

// UpdateDeclarations is Update after the declarations of the changed files
// changed too, as change describes them (see index.Change), ix holding the
// new ones. The files whose summaries asked the index a question change
// reaches are summarized again too, from their supplied sources or else
// from disk. The dependency answers that asked one are forgotten from the
// provider the build shares with the builds before (see flow.Vendor.Drop),
// and the files that consulted them summarized again. What the change
// reaches stays owed by the builds updated from this one until one that
// did it is published (see Published).
//
// When change may reach any question, or the build does not record what
// its summaries asked or which files read what (see BuildFlowRecorded), the
// update builds every file from none, from a new provider: so do the
// updates of the build after, until one is published. ok is false when the
// build does not record, or a changed file is not the build's (a new one):
// a build of all files summarizes it, and should it not be published, the
// updates of the chain reach what its declarations changed. A nil change
// is Update.
func (b *FlowBuild) UpdateDeclarations(ctx context.Context, changed map[string][]byte, ix *index.Index, change *index.Change) (*FlowBuild, bool) {
	if change == nil {
		return b.Update(ctx, changed, ix)
	}
	return b.updateOwed(ctx, changed, change, ix)
}

// owed is what declaration updates of a chain of builds (each updated from
// the one before) left to do until a build that did it is published: the
// changes, with the sources edited with them, whose reach builds still to
// be published must summarize again, and whether one could not be done
// incrementally, which only a build of all files from none settles. The
// dependency answers the changes made the provider forget are owed by the
// provider (see flow.Vendor.Pending).
type owed struct {
	mu sync.Mutex
	// edits holds, in the order they were made, the edits no published
	// build has done yet: every update records its own before it runs.
	edits   []*owedEdit
	refused bool
}

// owedEdit is an edit owed: the sources edited, and the declaration change
// made with them (nil for a body's, or for one the chain refused).
type owedEdit struct {
	change  *index.Change
	sources map[string][]byte
	// declares is set when the edit changed declarations other files see,
	// its change done incrementally or not.
	declares bool
}

// record appends an edit owed, refusing the chain when the change cannot be
// done incrementally, and returns what is owed now.
func (o *owed) record(e *owedEdit, refuse bool) (edits []*owedEdit, refused bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.edits = append(o.edits, e)
	o.refused = o.refused || refuse
	return slices.Clone(o.edits), o.refused
}

// updateOwed is update after change (nil for none) and everything owed,
// change becoming owed first. When the chain cannot be updated
// incrementally (see UpdateDeclarations), it builds every file from none.
func (b *FlowBuild) updateOwed(ctx context.Context, changed map[string][]byte, change *index.Change, ix *index.Index) (*FlowBuild, bool) {
	v := b.options.Vendor
	if b.owed == nil {
		// A build that does not record: only what it was given is known.
		if change != nil {
			return nil, false
		}
		return b.update(ctx, changed, nil, ix)
	}
	declares := change != nil && (change.All() || len(change.Keys()) > 0)
	if !b.has(changed) {
		// A file the build lacks is summarized by a build of all files,
		// which the caller makes. Should it not be published, the updates
		// of the chain reach what its declarations change.
		if change != nil && !change.All() && b.asked != nil && (v == nil || v.Records() && b.traced) {
			known := maps.Clone(changed)
			maps.DeleteFunc(known, func(path string, _ []byte) bool { _, ok := b.at[path]; return !ok })
			b.owed.record(&owedEdit{change: change, sources: known, declares: declares}, false)
			if v != nil {
				v.Drop(change)
			}
		} else if change != nil {
			b.owed.record(&owedEdit{declares: declares}, true)
		}
		return nil, false
	}
	edit := &owedEdit{sources: maps.Clone(changed), declares: declares}
	// Nothing is forgotten unless the change can be done incrementally.
	refuse := change != nil && (change.All() || b.asked == nil || v != nil && (!v.Records() || !b.traced))
	if change != nil && !refuse {
		edit.change = change
		if v != nil {
			v.Drop(change)
		}
	}
	edits, refused := b.owed.record(edit, refuse)
	var dropped map[string]uint64
	if v != nil {
		dropped = v.Pending()
	}
	if refused || len(dropped) > 0 && !b.traced {
		// A change was not done incrementally, or which files consulted the
		// answers forgotten is unknown.
		return b.fromNone(ctx, edits, ix)
	}
	// The sources edited, the newest last, and what their changes reach.
	sources := map[string][]byte{}
	r := &reach{dropped: map[string]bool{}}
	for _, e := range edits {
		if e.change != nil {
			r.changes = append(r.changes, e.change)
		}
		maps.Copy(sources, e.sources)
	}
	for key := range dropped {
		r.dropped[key] = true
	}
	if len(r.changes) == 0 && len(dropped) == 0 {
		r = nil
	}
	next, ok := b.update(ctx, sources, r, ix)
	if ok {
		next.settles = &settled{edits: edits, dropped: dropped}
	}
	return next, ok
}

// fromNone returns the build of all of b's files from none, with the
// sources of the edits owed (the newest last), a new provider of dependency
// summaries (the one shared may hold answers resting on what was not
// forgotten), and a chain of its own: it owes nothing.
func (b *FlowBuild) fromNone(ctx context.Context, edits []*owedEdit, ix *index.Index) (*FlowBuild, bool) {
	sources := maps.Clone(b.sources)
	for _, e := range edits {
		maps.Copy(sources, e.sources)
	}
	options := b.options
	if options.Vendor != nil {
		options.Vendor = options.Vendor.Recording()
	}
	srcs := make([][]byte, len(b.files))
	for i, path := range b.files {
		srcs[i] = sources[path]
	}
	full := buildFlow(ctx, b.files, srcs, b.opt, ix, options, b.order, nil, nil, b.recording(), nil)
	// What it did of what was owed is reported, though owed by b's chain.
	full.settles = &settled{edits: edits}
	return done(ctx, full)
}

// has reports whether the files of changed are the build's.
func (b *FlowBuild) has(changed map[string][]byte) bool {
	for path := range changed {
		if _, ok := b.at[path]; !ok {
			return false
		}
	}
	return true
}

// settled is what a build updated from an earlier one did of what was owed:
// the edits, and the dependency answers forgotten as Pending told them.
type settled struct {
	edits   []*owedEdit
	dropped map[string]uint64
}

// Settles returns the paths of the edits b, an update of an earlier build,
// did of what was owed, those of the update itself included, and whether
// one of them changed declarations other files see: publishing b makes
// them the build's.
func (b *FlowBuild) Settles() (paths []string, declarations bool) {
	if b.settles == nil {
		return nil, false
	}
	for _, e := range b.settles.edits {
		for path := range e.sources {
			paths = append(paths, path)
		}
		declarations = declarations || e.declares
	}
	slices.Sort(paths)
	return slices.Compact(paths), declarations
}

// Published records that b, an update of an earlier build, is the build in
// use: what it did of what the builds before it owed is no longer owed
// (see UpdateDeclarations). A caller discarding an update does not call it,
// and the next update of the build in use does that work again.
func (b *FlowBuild) Published() {
	if b.settles == nil {
		return
	}
	b.owed.mu.Lock()
	b.owed.edits = slices.DeleteFunc(b.owed.edits, func(e *owedEdit) bool { return slices.Contains(b.settles.edits, e) })
	b.owed.mu.Unlock()
	if v := b.options.Vendor; v != nil {
		v.Settle(b.settles.dropped)
	}
	b.settles = nil
}

// reach is what declaration changes reach: the questions to the index they
// may answer differently, and the keys of the dependency answers they made
// the provider forget (folded).
type reach struct {
	changes []*index.Change
	dropped map[string]bool
}

// meets reports whether summaries that asked the index reads may come out
// differently.
func (r *reach) meets(reads *index.Reads) bool {
	for _, c := range r.changes {
		if reads.Meets(c) {
			return true
		}
	}
	return false
}

// consults reports whether summaries that consulted the contracts named
// (any case) may come out differently.
func (r *reach) consults(consulted iter.Seq[string]) bool {
	for name := range consulted {
		if r.dropped[names.Fold(name)] {
			return true
		}
	}
	return false
}

// step reports whether r reaches a recorded summary.
func (r *reach) step(s flowStep) bool {
	return r.meets(s.reads) || len(r.dropped) > 0 && r.consults(s.result.ConsultedKeys)
}

// update is Update summarizing again, with the changed files, those whose
// recorded reads, or consulted dependency answers, r (when not nil)
// reaches.
func (b *FlowBuild) update(ctx context.Context, changed map[string][]byte, r *reach, ix *index.Index) (*FlowBuild, bool) {
	dirty := make([]int, 0, len(changed))
	edited := make([]bool, len(b.files))
	for path := range changed {
		i, ok := b.at[path]
		if !ok {
			return nil, false
		}
		dirty, edited[i] = append(dirty, i), true
	}
	sourced := slices.Clone(dirty)
	var reached int
	if r != nil {
		dropping := len(r.dropped) > 0
		for i, reads := range b.asked {
			if edited[i] {
				continue
			}
			// A file whose record is only a hint may have read anything: it
			// is summarized again, but not counted as reached.
			hit := r.meets(reads) || dropping && r.consults(maps.Keys(b.seen[i]))
			if hit || dropping && b.stale != nil && b.stale[i] {
				dirty = append(dirty, i)
			}
			if hit {
				reached++
			}
		}
	}
	next := &FlowBuild{files: b.files, at: b.at, results: append([]*flow.File(nil), b.results...), sources: maps.Clone(b.sources), opt: b.opt, options: b.options, order: b.order, sizes: b.sizes, owed: b.owed}
	maps.Copy(next.sources, changed)
	if b.asked != nil {
		next.asked = slices.Clone(b.asked)
	}
	if reached*reachedShare > len(b.files) {
		// Summarizing that many files against b's snapshot, then composing,
		// costs more than a build from none taking the other files' earlier
		// summaries.
		full := b.rebuild(ctx, next.sources, r, ix)
		full.count(r, reached)
		return done(ctx, full)
	}
	var mu sync.Mutex
	trees := map[int]*syntax.File{}
	// read holds the hash of each source read from disk: the steps made
	// from it describe that source, maybe not the one the build read.
	read := map[int]uint64{}
	tree := func(i int) *syntax.File {
		mu.Lock()
		t, ok := trees[i]
		mu.Unlock()
		if !ok {
			src := next.sources[b.files[i]]
			if src == nil {
				// A read that fails partway is no source.
				if disk, err := ReadSource(b.files[i]); err == nil {
					src = disk
					mu.Lock()
					read[i] = maphash.Bytes(sourceSeed, src)
					mu.Unlock()
				}
			}
			if src != nil {
				t = syntax.ParseBest(b.files[i], src, b.opt)
			}
			mu.Lock()
			trees[i] = t
			mu.Unlock()
		}
		return t
	}
	// The changed files are summarized once against the build's snapshot:
	// a file in no recursion keeps that summary, which its unchanged
	// contracts determine.
	probe := make([]*flow.File, len(dirty))
	if parallel(ctx, len(dirty), summaryWorkers(runtime.GOMAXPROCS(0)), func(j int) {
		if file := tree(dirty[j]); file != nil {
			view, reads := ix, (*index.Reads)(nil)
			if next.asked != nil {
				reads = index.NewReads()
				view = ix.Recording(reads)
			}
			probe[j] = extractFlow(file, view, b.opt.Version, b.Snapshot, b.options, nil, nil, nil)
			if next.asked != nil {
				next.asked[dirty[j]] = reads
			}
		}
	}, nil) != nil {
		return nil, false
	}
	for j, i := range dirty {
		next.results[i] = probe[j]
	}
	// Within a recursion, the fixed point depends on where it starts: when
	// one depends on a changed file (reading, maybe through others, a
	// contract it declares itself), the files are summarized again from
	// none, as a full build does (in the order b took, if any): all of them
	// unless rescope can tell which. Otherwise every file is
	// summarized again when a contract it read differs from the snapshot it
	// was computed against, as each summary follows from the contracts it
	// read; retrace tells which records that leaves stale.
	if next.recursive(dirty) {
		if scoped := b.rescope(ctx, next.sources, dirty, probe, ix, r); scoped != nil {
			scoped.count(r, reached)
			return done(ctx, scoped)
		}
		full := b.rebuild(ctx, next.sources, r, ix)
		full.count(r, reached)
		return done(ctx, full)
	}
	against := make([]*flow.Snapshot, len(b.files))
	for i := range against {
		against[i] = b.Snapshot
	}
	next.Snapshot = next.compose(ctx, flow.NewSnapshotWithOptions(b.options, next.results...), against, ix, tree)
	if ctx.Err() != nil {
		return nil, false
	}
	b.retrace(next, dirty, probe)
	b.restep(next, sourced, against)
	if next.hashes != nil {
		for i, hash := range read {
			// Only the steps made again describe the source read; those
			// kept describe the source b read.
			if next.results[i] != b.results[i] {
				next.hashes[i] = hash
			}
		}
	}
	next.dropReached(r, func(i int) bool { return next.results[i] == b.results[i] && !edited[i] })
	next.count(r, reached)
	return next, true
}

// reachedShare is the share of the files (one in reachedShare) above which
// an update after a declaration change summarizes every file from none:
// on laravel, a change reaching 1,538 of 3,189 files took about twice as
// long through the update as through a full build.
const reachedShare = 3

// rebuild returns the build of b's files from none with sources (by path,
// the others read from disk), taking as priors the summaries of b that r
// does not reach.
func (b *FlowBuild) rebuild(ctx context.Context, sources map[string][]byte, r *reach, ix *index.Index) *FlowBuild {
	srcs := make([][]byte, len(b.files))
	for i, path := range b.files {
		srcs[i] = sources[path]
	}
	full := buildFlow(ctx, b.files, srcs, b.opt, ix, b.options, b.order, b, r, b.recording(), nil)
	// The build continues b's chain: what it owes is b's.
	full.owed = b.owed
	return full
}

// count records on b, which an update after the change r made, what r
// reached (see FlowBuild.reached).
func (b *FlowBuild) count(r *reach, reached int) {
	if r != nil {
		b.reached, b.dropped = reached, len(r.dropped)
	}
}

// done returns build, unless ctx was done before it completed.
func done(ctx context.Context, build *FlowBuild) (*FlowBuild, bool) {
	if ctx.Err() != nil {
		return nil, false
	}
	return build, true
}

// retrace carries the record of b over to next, which Update made from b
// summarizing again against b's snapshot after the files of dirty changed
// (probe holds their first summaries). A file that consulted, maybe through
// others, a contract of a changed file may consult others on the way in a
// build of all files from none: its record becomes stale, a hint that
// rescope summarizes again. The others stand.
func (b *FlowBuild) retrace(next *FlowBuild, dirty []int, probe []*flow.File) {
	if !b.traced {
		return
	}
	declares := slices.Clone(b.declares)
	seed := slices.Clone(dirty)
	for j, i := range dirty {
		if probe[j] == nil {
			return // what it declares is unknown
		}
		declares[i] = union(b.declares[i], slices.Collect(maps.Keys(probe[j].Summaries)))
	}
	for i, stale := range b.stale {
		if stale {
			seed = append(seed, i)
		}
	}
	_, readers := b.links(keyOwners(declares))
	seen := slices.Clone(b.seen)
	for i, r := range next.results {
		if r != nil && r != b.results[i] {
			hint := maps.Clone(seen[i])
			if hint == nil {
				hint = map[string]bool{}
			}
			for _, key := range r.Consulted() {
				hint[key] = true
			}
			seen[i] = hint
		}
	}
	next.traced, next.seen, next.declares, next.stale = true, seen, declares, closure(seed, readers)
}

// restep carries the steps b recorded over to next, which Update made from
// b after the sources of the files of edited changed: a file summarized
// again holds its last summary alone, with the source it was made from.
func (b *FlowBuild) restep(next *FlowBuild, edits []int, against []*flow.Snapshot) {
	if b.steps == nil {
		return
	}
	next.steps, next.hashes = slices.Clone(b.steps), slices.Clone(b.hashes)
	edited := make([]bool, len(b.files))
	for _, i := range edits {
		next.hashes[i], edited[i] = maphash.Bytes(sourceSeed, next.sources[b.files[i]]), true
	}
	for i, r := range next.results {
		// The steps of an edited file describe its former source.
		if r != b.results[i] || edited[i] {
			next.steps[i] = nil
			if r != nil {
				step := flowStep{result: r, against: r.Basis(against[i])}
				if next.asked != nil {
					step.reads = next.asked[i]
				}
				next.steps[i] = []flowStep{step}
			}
		}
	}
}

// rescope returns the build of all files from none after the files of dirty
// changed (sources as Update has them; probe holds their summaries), made
// by summarizing from none only the files that build may summarize
// differently and those whose contracts they consult; nil when that cannot
// be told. A file outside them consulted, every time it was summarized, no
// contract of a file the change reaches, and those inside consult only
// contracts declared inside, so each is summarized exactly as the build of
// all files summarizes it.
func (b *FlowBuild) rescope(ctx context.Context, sources map[string][]byte, dirty []int, probe []*flow.File, ix *index.Index, r *reach) *FlowBuild {
	if !b.traced {
		return nil
	}
	declares := slices.Clone(b.declares)
	for j, i := range dirty {
		if probe[j] == nil {
			return nil
		}
		// The keys the file declared, and those it now declares.
		declares[i] = union(b.declares[i], slices.Collect(maps.Keys(probe[j].Summaries)))
	}
	owners := keyOwners(declares)
	reads, readers := b.links(owners)
	// Files with a stale record are summarized again as if the edit
	// reached them.
	seed := slices.Clone(dirty)
	for i, stale := range b.stale {
		if stale {
			seed = append(seed, i)
		}
	}
	reached := closure(seed, readers)
	seed = seed[:0]
	for i, in := range reached {
		if in {
			seed = append(seed, i)
		}
	}
	// The contracts the changed files consult now, as far as the probe
	// tells, are likely consulted on the way too.
	for _, p := range probe {
		for _, key := range p.Consulted() {
			seed = append(seed, owners[key]...)
		}
	}
	scope := closure(seed, reads)
	var files []string
	var srcs [][]byte
	var at []int
	for i, in := range scope {
		if in {
			files, srcs, at = append(files, b.files[i]), append(srcs, sources[b.files[i]]), append(at, i)
		}
	}
	if len(files) == len(b.files) {
		return nil
	}
	part := buildFlow(ctx, files, srcs, b.opt, ix, b.options, b.order, b, r, b.recording(), nil)
	for k, i := range at {
		declares[i] = part.declares[k]
	}
	owners = keyOwners(declares)
	for k, keys := range part.seen {
		for key := range keys {
			for _, j := range owners[key] {
				if !scope[j] {
					return nil // a contract declared outside: unlike the full build
				}
			}
		}
		if i := at[k]; !reached[i] && !sameSummaries(part.results[k], b.results[i]) {
			return nil
		}
	}
	next := &FlowBuild{files: b.files, at: b.at, results: slices.Clone(b.results), sources: sources, opt: b.opt, options: b.options, order: b.order, traced: true, seen: slices.Clone(b.seen), declares: declares, sizes: b.sizes, owed: b.owed}
	for k, i := range at {
		next.results[i], next.seen[i] = part.results[k], part.seen[k]
	}
	if b.steps != nil {
		next.steps, next.hashes = slices.Clone(b.steps), slices.Clone(b.hashes)
		for k, i := range at {
			next.steps[i], next.hashes[i] = part.steps[k], part.hashes[k]
		}
	}
	if b.asked != nil {
		next.asked = slices.Clone(b.asked)
		for k, i := range at {
			next.asked[i] = part.asked[k]
		}
	}
	next.dropReached(r, func(i int) bool { return !scope[i] })
	next.Snapshot = flow.NewSnapshotWithOptions(b.options, next.results...)
	return next
}

// dropReached drops, from the steps of the files carried over from an
// earlier build (those carried tells), the summaries r reaches: a file r
// does not reach may hold earlier summaries made against the declarations
// or dependency answers it changed, which a later build must not take (see
// reuse). A nil r drops nothing.
func (b *FlowBuild) dropReached(r *reach, carried func(int) bool) {
	if r == nil || b.steps == nil {
		return
	}
	for i, steps := range b.steps {
		if !carried(i) {
			continue
		}
		// Each step is judged once; the steps kept are copied only when
		// one goes.
		var kept []flowStep
		for k, step := range steps {
			switch reached := r.step(step); {
			case reached && kept == nil:
				kept = append(make([]flowStep, 0, len(steps)), steps[:k]...)
			case !reached && kept != nil:
				kept = append(kept, step)
			}
		}
		if kept != nil {
			b.steps[i] = kept
		}
	}
}

// links returns, for each file, the files declaring (by owners) a contract
// its record says it consulted, and the files whose record says they
// consulted one it declares.
func (b *FlowBuild) links(owners map[string][]int) (reads, readers [][]int) {
	reads = make([][]int, len(b.files))
	readers = make([][]int, len(b.files))
	for i, keys := range b.seen {
		for key := range keys {
			for _, j := range owners[key] {
				reads[i] = append(reads[i], j)
				readers[j] = append(readers[j], i)
			}
		}
	}
	return reads, readers
}

// union returns the keys of a and b, sorted, each once.
func union(a, b []string) []string {
	keys := slices.Concat(a, b)
	slices.Sort(keys)
	return slices.Compact(keys)
}

// keyOwners returns the files declaring each key.
func keyOwners(declares [][]string) map[string][]int {
	owners := map[string][]int{}
	for i, keys := range declares {
		for _, key := range keys {
			owners[key] = append(owners[key], i)
		}
	}
	return owners
}

// closure returns the nodes reached from seed along edges, seed included.
func closure(seed []int, edges [][]int) []bool {
	in := make([]bool, len(edges))
	stack := slices.Clone(seed)
	for _, i := range seed {
		in[i] = true
	}
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, j := range edges[i] {
			if !in[j] {
				in[j] = true
				stack = append(stack, j)
			}
		}
	}
	return in
}

// sameSummaries reports that a and b (either nil) hold the same summaries.
func sameSummaries(a, b *flow.File) bool {
	if a == nil || b == nil {
		return a == b
	}
	return flow.NewSnapshot(a).Equal(flow.NewSnapshot(b))
}

// recursive reports whether a file of seed, or one whose summaries read,
// directly or through others, a contract a file of seed declares, lies on
// a cycle of the reads relation (possibly reading its own contracts).
func (b *FlowBuild) recursive(seed []int) bool {
	reads := b.reads()
	readers := make([][]int, len(b.results))
	for i, files := range reads {
		for _, j := range files {
			readers[j] = append(readers[j], i)
		}
	}
	affected := make([]bool, len(b.results))
	stack := append([]int(nil), seed...)
	for _, i := range seed {
		affected[i] = true
	}
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, r := range readers[i] {
			if !affected[r] {
				affected[r] = true
				stack = append(stack, r)
			}
		}
	}
	return slices.Contains(cyclicFiles(reads, affected), true)
}
