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
	opt            syntax.Options
	order          []string
	sources        map[string][]byte
	trees          map[string]*syntax.File
	declared       map[string][]string
	edges          map[string][]string
	summaries      map[string][]helperScan
	walkOverflow   map[string]bool
	sinks, returns map[string][]growthSink
	appends        map[string][]growthAppend
	overflowed     map[string]bool
	// settled records that both summary loops reached a fixed point: only
	// then does an update, which starts from settled summaries, end where a
	// full build does.
	settled     bool
	scanFacts   map[string][]ScanFact
	growthFacts map[string][]ScanFact
	// incremental records that this build walked only what an edit reached.
	incremental bool
}

// BuildRetainedScanSnapshot is BuildScanSnapshot keeping what Update reuses.
// opt is the options files were parsed with; an update compares an edited
// file's declarations with those of its earlier source parsed alike.
func BuildRetainedScanSnapshot(files []*syntax.File, ix *index.Index, php phpversion.Version, opt syntax.Options) *ScanSnapshot {
	return buildScan(files, ix, php, nil, true, opt)
}

// Update returns the snapshot of files. When they are the files s was built
// from, matched by path in any order, with the declarations the analysis
// reads unchanged (function and method bodies may differ), the update is
// incremental. The callables no edited body can reach, through
// calls or constructors, keep their summaries and facts; the others are
// walked again. Any other difference, or a snapshot built without
// retention, rebuilds in full.
func (s *ScanSnapshot) Update(files []*syntax.File, ix *index.Index, php phpversion.Version, opt syntax.Options) *ScanSnapshot {
	var prev *scanRetained
	if s != nil {
		prev = s.retained
	}
	if prev == nil || !prev.settled || prev.php != php || prev.opt != opt || len(files) != len(prev.order) {
		return buildScan(files, ix, php, nil, true, opt)
	}
	use := make([]*syntax.File, len(files))
	changed := map[string]bool{}
	// Files are matched by path: an editor lists open documents first, so
	// opening one reorders them. No fact depends on their order.
	seen := make(map[string]bool, len(files))
	for i, f := range files {
		if seen[f.Path] {
			return buildScan(files, ix, php, nil, true, opt)
		}
		seen[f.Path] = true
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
		// The files are parsed with opt: so is the source they replace.
		if !ok || scanDeclarations(index.Extract(syntax.ParseBest(f.Path, old, opt))) != scanDeclarations(index.Extract(f)) {
			return buildScan(files, ix, php, nil, true, opt)
		}
		changed[f.Path] = true
	}
	if len(changed) == 0 {
		// The caller records afresh whether the scope is complete.
		same := *s
		same.incomplete = false
		return &same
	}
	updated := buildScan(use, ix, php, &scanPlan{prev: prev, changed: changed}, true, opt)
	if !updated.retained.settled {
		// The edit lengthened a chain past the passes: a full build is
		// truncated where the update is not.
		return buildScan(files, ix, php, nil, true, opt)
	}
	return updated
}

// scanDeclarations fingerprints what the analysis reads of a file's
// declarations: all but the facts extraction derives from function and
// method bodies (see index.Method), which neither this analysis nor the
// index lookups it makes read. An edit changing only those, such as whether
// a method returns a value, keeps every answer the analysis gets.
func scanDeclarations(fs *index.FileSymbols) [32]byte {
	x := *fs
	x.Functions = make([]*index.Function, len(fs.Functions))
	for i, f := range fs.Functions {
		c := *f
		c.ReadsArgs, c.CSPRNG = false, false
		x.Functions[i] = &c
	}
	x.Classes = make([]*index.Class, len(fs.Classes))
	for i, class := range fs.Classes {
		c := *class
		c.Methods = make(map[string]*index.Method, len(class.Methods))
		for name, m := range class.Methods {
			copied := *m
			copied.ReturnsValue, copied.EmptyBody, copied.StoresParams, copied.ForwardsMessage = false, false, false, false
			copied.ReadsArgs, copied.CSPRNG = false, false
			copied.Inits, copied.Stores, copied.ParentCalls = nil, nil, nil
			c.Methods[name] = &copied
		}
		x.Classes[i] = &c
	}
	return index.Fingerprint(&x)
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
	if len(declared) != len(p.prev.declared) {
		return nil
	}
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
	for key, sinks := range p.prev.sinks {
		if !p.affected[key] {
			g.sinks[key] = cloneSinks(sinks)
		}
	}
	for key, returns := range p.prev.returns {
		if !p.affected[key] {
			g.returns[key] = cloneSinks(returns)
		}
	}
	for key, appends := range p.prev.appends {
		if !p.affected[key] {
			g.appends[key] = slices.Clone(appends)
		}
	}
}

// restoreGrowth keeps the budget overflows prev recorded for the callables
// not walked again: their summaries, and so their walks, are unchanged.
func (p *scanPlan) restoreGrowth(m *scanModel, out growthResult) {
	if p == nil {
		return
	}
	for key := range p.prev.overflowed {
		if !p.affected[key] {
			out.overflowed[key] = true
		}
	}
}

// restoreGrowthFacts keeps the growth facts of the files not published again.
func (p *scanPlan) restoreGrowthFacts(g *growthModel) {
	if p == nil {
		return
	}
	for path, facts := range p.prev.growthFacts {
		if !p.files[path] {
			g.facts[path] = facts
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
			// The constructor that runs, possibly inherited, as constructed
			// resolves it.
			if class, ok := x.Class.(*syntax.Name); ok {
				if ctor := m.ix.FindMethod(c.resolver.Class(class.Value, class.Span().Start), "__construct", m.php); ctor != nil {
					add(strings.ToLower(ctor.Class + "::__construct"))
				}
			}
		}
		return true
	})
	sort.Strings(out)
	return out
}

// retainScan records what a later Update of this build reuses.
func retainScan(m *scanModel, php phpversion.Version, opt syntax.Options, files []*syntax.File, declared map[string][]string, plan *scanPlan, growth growthResult) *scanRetained {
	r := &scanRetained{php: php, opt: opt, sources: map[string][]byte{}, trees: map[string]*syntax.File{}, declared: declared, edges: map[string][]string{}, summaries: m.summaries, walkOverflow: m.walkOverflow, sinks: growth.sinks, returns: growth.returns, appends: growth.appends, overflowed: growth.overflowed, settled: m.settled && growth.settled, scanFacts: m.facts, growthFacts: growth.facts}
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
	for key, cs := range m.calls {
		if len(cs) == 1 {
			r.edges[key] = m.callEdges(cs[0])
		}
	}
	return r
}
