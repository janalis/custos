package complexity

import (
	"bytes"
	"slices"
	"sort"
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
)

// scanRetained is what Update reuses from the build it belongs to: the
// sources (an edited file's declarations are compared with them), the
// syntax trees growth summaries point into, the callables declared per
// file, the calls between callables, and the summaries, budget overflows and
// facts every callable ended with.
type scanRetained struct {
	php            phpversion.Version
	order          []string
	sources        map[string][]byte
	trees          map[string]*syntax.File
	counts         map[string]int
	declared       map[string][]string
	edges          map[string][]string
	summaries      map[string][]helperScan
	walkOverflow   map[string]bool
	sinks, returns map[string][]growthSink
	appends        map[string][]growthAppend
	early, late    map[string]int
	scanFacts      map[string][]ScanFact
	growthFacts    map[string][]ScanFact
	// incremental records that this build walked only what an edit reached.
	incremental bool
}

// BuildRetainedScanSnapshot is BuildScanSnapshot keeping what Update reuses.
func BuildRetainedScanSnapshot(files []*syntax.File, ix *index.Index, php phpversion.Version) *ScanSnapshot {
	return buildScan(files, ix, php, nil, true)
}

// Update returns the snapshot of files, which must be the files s was built
// from, in the same order, with the same declarations: only function and
// method bodies may differ. The callables no edited body can reach, through
// calls or constructors, keep their summaries and facts; the others are
// walked again. Any other difference, or a snapshot built without
// retention, rebuilds in full.
func (s *ScanSnapshot) Update(files []*syntax.File, ix *index.Index, php phpversion.Version) *ScanSnapshot {
	var prev *scanRetained
	if s != nil {
		prev = s.retained
	}
	if prev == nil || prev.php != php || len(files) != len(prev.order) {
		return buildScan(files, ix, php, nil, true)
	}
	use := make([]*syntax.File, len(files))
	changed := map[string]bool{}
	for i, f := range files {
		if prev.order[i] != f.Path {
			return buildScan(files, ix, php, nil, true)
		}
		use[i] = f
		old, ok := prev.sources[f.Path]
		if ok && bytes.Equal(old, f.Src) {
			// Summaries kept for its callables point into the tree they were
			// built from.
			if tree, ok := prev.trees[f.Path]; ok {
				use[i] = tree
			}
			continue
		}
		declarations := func(src []byte) *index.FileSymbols {
			return index.Extract(syntax.ParseBest(f.Path, src, syntax.Options{Version: f.Version}))
		}
		if !ok || !index.SameDeclarations(declarations(old), declarations(f.Src)) {
			return buildScan(files, ix, php, nil, true)
		}
		changed[f.Path] = true
	}
	if len(changed) == 0 {
		// The caller records afresh whether the scope is complete.
		same := *s
		same.incomplete = false
		return &same
	}
	return buildScan(use, ix, php, &scanPlan{prev: prev, changed: changed}, true)
}

// scanPlan is an incremental build: the callables walked in the summary
// passes (the edited files' and, transitively, their callers), and the files
// whose facts are published again. A nil plan builds in full.
type scanPlan struct {
	prev     *scanRetained
	changed  map[string]bool
	affected map[string]bool
	files    map[string]bool
	edges    map[string][]string
	walkKeys []string
	pubKeys  []string
}

// resolve checks that the build declares what prev did, then selects the
// callables to walk and seeds the scan state of the others. It returns nil,
// building in full, when the declarations differ.
func (p *scanPlan) resolve(m *scanModel, keys []string, declared map[string][]string) *scanPlan {
	if p == nil {
		return nil
	}
	// Equal declarations everywhere also give every key its count. They can
	// differ although the edited files declare the same symbols: a body past
	// the declaration budget hides what follows it.
	for path, own := range p.prev.declared {
		if !slices.Equal(own, declared[path]) {
			return nil
		}
	}
	p.edges = map[string][]string{}
	for path := range p.changed {
		for _, key := range declared[path] {
			if cs := m.calls[key]; len(cs) == 1 {
				p.edges[key] = m.callEdges(cs[0])
			}
		}
	}
	callers := map[string][]string{}
	for caller, callees := range p.prev.edges {
		if _, edited := p.edges[caller]; edited {
			continue
		}
		for _, callee := range callees {
			callers[callee] = append(callers[callee], caller)
		}
	}
	for caller, callees := range p.edges {
		for _, callee := range callees {
			callers[callee] = append(callers[callee], caller)
		}
	}
	p.affected = map[string]bool{}
	var stack []string
	for path := range p.changed {
		stack = append(stack, declared[path]...)
	}
	for len(stack) > 0 {
		key := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if p.affected[key] {
			continue
		}
		p.affected[key] = true
		stack = append(stack, callers[key]...)
	}
	p.files = map[string]bool{}
	for path := range p.changed {
		p.files[path] = true
	}
	for key := range p.affected {
		if cs := m.calls[key]; len(cs) == 1 {
			p.files[cs[0].file.Path] = true
		}
	}
	for _, key := range keys {
		if p.affected[key] {
			p.walkKeys = append(p.walkKeys, key)
		}
		if cs := m.calls[key]; len(cs) == 1 && p.files[cs[0].file.Path] {
			p.pubKeys = append(p.pubKeys, key)
		}
	}
	for key, summary := range p.prev.summaries {
		if !p.affected[key] {
			m.summaries[key] = slices.Clone(summary)
		}
	}
	for key := range p.prev.walkOverflow {
		if !p.affected[key] {
			m.walkOverflow[key] = true
			if cs := m.calls[key]; len(cs) == 1 {
				m.unknown[cs[0].file.Path] = []string{scanWalkBudget}
			}
		}
	}
	return p
}

// walk returns the callables a summary pass walks.
func (p *scanPlan) walk(keys []string) []string {
	if p == nil {
		return keys
	}
	return p.walkKeys
}

// publish returns the callables whose facts are published.
func (p *scanPlan) publish(keys []string) []string {
	if p == nil {
		return keys
	}
	return p.pubKeys
}

// restoreScans keeps the scan facts of the files published in prev only.
func (p *scanPlan) restoreScans(m *scanModel) {
	if p == nil {
		return
	}
	for path, facts := range p.prev.scanFacts {
		if !p.files[path] {
			m.facts[path] = facts
		}
	}
}

// seedGrowth starts the growth passes from the summaries of the callables
// not walked again. Entries are copied: a publishing walk may merge into
// them in place.
func (p *scanPlan) seedGrowth(g *growthModel) {
	if p == nil {
		return
	}
	copySinks := func(in []growthSink) []growthSink {
		out := make([]growthSink, len(in))
		for i, sink := range in {
			sink.separators = slices.Clone(sink.separators)
			sink.needles = slices.Clone(sink.needles)
			sink.sets = slices.Clone(sink.sets)
			sink.excluded = slices.Clone(sink.excluded)
			out[i] = sink
		}
		return out
	}
	for key, sinks := range p.prev.sinks {
		if !p.affected[key] {
			g.sinks[key] = copySinks(sinks)
		}
	}
	for key, returns := range p.prev.returns {
		if !p.affected[key] {
			g.returns[key] = copySinks(returns)
		}
	}
	for key, appends := range p.prev.appends {
		if !p.affected[key] {
			g.appends[key] = slices.Clone(appends)
		}
	}
}

// restoreGrowth keeps the growth facts and budget overflows prev recorded
// for what was not walked again, then reports every overflow as an unknown
// reason of its file, as the full passes do.
func (p *scanPlan) restoreGrowth(m *scanModel, g *growthModel, out growthResult) {
	if p == nil {
		return
	}
	for path, facts := range p.prev.growthFacts {
		if !p.files[path] {
			g.facts[path] = facts
		}
	}
	for key, n := range p.prev.early {
		if !p.affected[key] {
			out.early[key] = n
		}
	}
	for key, n := range p.prev.late {
		if cs := m.calls[key]; len(cs) == 1 && !p.files[cs[0].file.Path] {
			out.late[key] = n
		}
	}
	// Every overflow adds the same reason: only the count per file matters.
	overflows := map[string]int{}
	for key, n := range out.early {
		overflows[key] += n
	}
	for key, n := range out.late {
		overflows[key] += n
	}
	for key, n := range overflows {
		path := m.calls[key][0].file.Path
		for range n {
			m.unknown[path] = append(m.unknown[path], growthBudget)
		}
	}
}

// callEdges lists the callables c's walks can read: the calls they resolve,
// including dispatch on $this and parent, and the constructors of the
// classes c instantiates.
func (m *scanModel) callEdges(c *scanCallable) []string {
	if c.body == nil {
		return nil
	}
	g := &growthModel{scan: m}
	seen := map[string]bool{}
	var out []string
	add := func(key string) {
		if key != "" && key != c.key && !seen[key] {
			seen[key] = true
			out = append(out, key)
		}
	}
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.FuncCall:
			if t := g.target(c, x); t != nil {
				add(t.key)
			}
		case *syntax.StaticCall:
			if t := g.target(c, x); t != nil {
				add(t.key)
			}
		case *syntax.MethodCall:
			if t := g.target(c, x); t != nil {
				add(t.key)
			}
		case *syntax.New:
			if class, ok := x.Class.(*syntax.Name); ok {
				add(strings.ToLower(c.resolver.Class(class.Value, class.Span().Start) + "::__construct"))
			}
		}
		return true
	})
	sort.Strings(out)
	return out
}

// retainScan records what a later Update of this build reuses.
func retainScan(m *scanModel, php phpversion.Version, files []*syntax.File, keys []string, declared map[string][]string, plan *scanPlan, growth growthResult) *scanRetained {
	r := &scanRetained{php: php, sources: map[string][]byte{}, trees: map[string]*syntax.File{}, counts: map[string]int{}, declared: declared, edges: map[string][]string{}, summaries: m.summaries, walkOverflow: m.walkOverflow, sinks: growth.sinks, returns: growth.returns, appends: growth.appends, early: growth.early, late: growth.late, scanFacts: m.facts, growthFacts: growth.facts}
	for _, f := range files {
		r.order = append(r.order, f.Path)
		r.sources[f.Path] = f.Src
	}
	// Only appends hold syntax: keep the trees they point into.
	for key, appends := range growth.appends {
		if cs := m.calls[key]; len(appends) > 0 && len(cs) == 1 {
			r.trees[cs[0].file.Path] = cs[0].file
		}
	}
	for _, key := range keys {
		r.counts[key] = len(m.calls[key])
	}
	if plan != nil {
		r.incremental = true
		for key, callees := range plan.prev.edges {
			r.edges[key] = callees
		}
		for key, callees := range plan.edges {
			r.edges[key] = callees
		}
		return r
	}
	for _, key := range keys {
		if cs := m.calls[key]; len(cs) == 1 {
			r.edges[key] = m.callEdges(cs[0])
		}
	}
	return r
}
