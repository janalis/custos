package complexity

import (
	"slices"
	"strings"

	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
)

// The summary and growth passes read the index, and which callable a key
// names, only through the methods of this file. A retaining build records,
// for every callable, the questions it asked and their answers, reduced to
// what the analysis reads of them: an update asks them again against the
// updated index, and walks again the callables whose answers changed (see
// scanPlan.resolve).

type queryKind uint8

const (
	queryMethod queryKind = iota
	queryProperty
	queryFunction
	queryFunctionDecls
	queryClass
	queryConstant
	querySubclasses
	queryClassDecls
)

// query is a question to the index: a kind and its arguments.
type query struct {
	kind queryKind
	a, b string
}

// answer is what the analysis reads of an index answer.
type answer struct {
	ok bool
	// class and name are a method's or a property's declaring class and
	// name; name is a function's or a constant's FQN, and the file
	// declaring the only callable of a key.
	class, name                             string
	static, final, private, builtin         bool
	magic, hooked, readsRunCode, writesCode bool
	count                                   int
}

// queryLog is the questions a retaining build asked: each question once,
// with its answer, and the questions every callable asked.
type queryLog struct {
	ids     map[query]int32
	queries []query
	answers []answer
	// last is the callable that last asked each question: one asking
	// again in a row is not listed again.
	last []*scanCallable
	// global holds the questions of the passes run in full on every build
	// (string splits, regular expressions): they decide no walk, but an
	// update with no file changed asks them again too.
	global map[int32]struct{}
}

func newQueryLog() *queryLog {
	return &queryLog{ids: map[query]int32{}, global: map[int32]struct{}{}}
}

// ask answers q, recording that c asked it.
func (m *scanModel) ask(c *scanCallable, q query) answer {
	if m.rec == nil {
		return m.answer(q)
	}
	id, ok := m.rec.ids[q]
	if !ok {
		id = int32(len(m.rec.queries))
		m.rec.ids[q] = id
		m.rec.queries = append(m.rec.queries, q)
		m.rec.answers = append(m.rec.answers, m.answer(q))
		m.rec.last = append(m.rec.last, nil)
	}
	m.note(c, id)
	return m.rec.answers[id]
}

// note records that c asked the question id, or, in a pass run in full on
// every build, that the pass did.
func (m *scanModel) note(c *scanCallable, id int32) {
	if m.global {
		m.rec.global[id] = struct{}{}
		return
	}
	if m.rec.last[id] != c {
		m.rec.last[id] = c
		c.asked = append(c.asked, id)
	}
}

// answer asks the index, and the callables of this build, q.
func (m *scanModel) answer(q query) answer {
	switch q.kind {
	case queryMethod:
		if d := m.ix.FindMethod(q.a, q.b, m.php); d != nil {
			return answer{ok: true, class: d.Class, name: d.Name, static: d.Static, final: d.Final, private: d.Visibility == index.Private}
		}
	case queryProperty:
		if d := m.ix.FindProperty(q.a, q.b, m.php); d != nil {
			return answer{ok: true, class: d.Class, name: d.Name, magic: d.Magic, hooked: d.Hooked, readsRunCode: d.ReadsRunCode, writesCode: d.WritesRunCode}
		}
	case queryFunction:
		if d := m.ix.ResolveFunction(q.a, q.b, m.php); d != nil {
			return answer{ok: true, name: d.FQN, builtin: d.Builtin}
		}
	case queryFunctionDecls:
		return answer{count: len(m.ix.FunctionDecls(q.a, m.php))}
	case queryClass:
		if d := m.ix.Class(q.a, m.php); d != nil {
			return answer{ok: true, final: d.Final}
		}
	case querySubclasses:
		return answer{name: strings.Join(m.ix.Subclasses(q.a), "\x00")}
	case queryClassDecls:
		return answer{count: len(m.ix.ClassDecls(q.a, m.php))}
	case queryConstant:
		if d := m.ix.Constant(q.a, m.php); d != nil {
			return answer{ok: true, name: d.FQN, builtin: d.Builtin}
		}
	}
	return answer{}
}

func (m *scanModel) findMethod(c *scanCallable, class, name string) answer {
	return m.ask(c, query{queryMethod, class, name})
}

func (m *scanModel) findProperty(c *scanCallable, class, name string) answer {
	return m.ask(c, query{queryProperty, class, name})
}

func (m *scanModel) resolveFunction(c *scanCallable, fqn, fallback string) answer {
	return m.ask(c, query{kind: queryFunction, a: fqn, b: fallback})
}

func (m *scanModel) functionDecls(c *scanCallable, fqn string) int {
	return m.ask(c, query{kind: queryFunctionDecls, a: fqn}).count
}

func (m *scanModel) class(c *scanCallable, fqn string) answer {
	return m.ask(c, query{kind: queryClass, a: fqn})
}

// subclasses lists the classes extending fqn, directly or not.
func (m *scanModel) subclasses(c *scanCallable, fqn string) []string {
	if list := m.ask(c, query{kind: querySubclasses, a: fqn}).name; list != "" {
		return strings.Split(list, "\x00")
	}
	return nil
}

func (m *scanModel) classDecls(c *scanCallable, fqn string) int {
	return m.ask(c, query{kind: queryClassDecls, a: fqn}).count
}

func (m *scanModel) constant(c *scanCallable, fqn string) answer {
	return m.ask(c, query{kind: queryConstant, a: fqn})
}

// callable returns the only callable declaring key, or nil. It is not a
// recorded question: key comes from the answer to one (a method's class and
// name, a function's name), and an update walks again the askers of the
// answers naming a key whose callable changed (see reask).
func (m *scanModel) callable(key string) *scanCallable {
	if cs := m.calls[key]; len(cs) == 1 {
		return cs[0]
	}
	return nil
}

// reask starts the log of an update from the questions prev asked, answered
// by this build, and reports the ones answered differently, or naming a
// callable key in moved, whose callable the asker looked up. Their ids stay.
func (l *queryLog) reask(m *scanModel, prev *scanRetained, moved map[string]bool) map[int32]bool {
	changed := map[int32]bool{}
	l.queries = slices.Clone(prev.queries)
	l.answers = make([]answer, len(prev.queries))
	l.last = make([]*scanCallable, len(prev.queries))
	for i, q := range prev.queries {
		l.ids[q] = int32(i)
		l.answers[i] = m.answer(q)
		if l.answers[i] != prev.answers[i] || len(moved) > 0 && moved[prev.answers[i].key(q.kind)] {
			changed[int32(i)] = true
		}
	}
	return changed
}

// key is the callable key an answer to a question of kind names, if any.
func (a answer) key(kind queryKind) string {
	switch {
	case !a.ok:
		return ""
	case kind == queryMethod:
		return strings.ToLower(a.class + "::" + a.name)
	case kind == queryFunction:
		return strings.ToLower(a.name)
	}
	return ""
}

// queryCompactSlack is how many questions no callable asks any more a log
// keeps; tests compact every log.
var queryCompactSlack = 4096

// retain records the log in r: the questions every callable of the build
// asked, with those prev recorded for the callables not walked again. The
// questions no callable asks any more are dropped once there are more than
// queryCompactSlack.
func (l *queryLog) retain(m *scanModel, r *scanRetained, plan *scanPlan) {
	r.asked = map[string][]int32{}
	live := make([]bool, len(l.queries))
	unused := len(l.queries)
	for key, cs := range m.calls {
		if len(cs) != 1 {
			continue
		}
		// A callable whose edges were not computed again keeps the
		// questions they asked, with those of its earlier walks.
		var ids []int32
		if !plan.edgesAgain(key) {
			ids = plan.prev.asked[key]
		}
		if len(cs[0].asked) > 0 {
			// A list kept from prev is shared: it is never changed in place.
			ids = append(slices.Clone(ids), cs[0].asked...)
			slices.Sort(ids)
			ids = slices.Compact(ids)
		}
		if len(ids) > 0 {
			r.asked[key] = ids
		}
		for _, id := range ids {
			if !live[id] {
				live[id] = true
				unused--
			}
		}
	}
	for id := range l.global {
		r.global = append(r.global, id)
		if !live[id] {
			live[id] = true
			unused--
		}
	}
	slices.Sort(r.global)
	r.queries, r.answers = l.queries, l.answers
	if unused <= queryCompactSlack {
		return
	}
	remap := make([]int32, len(r.queries))
	for i := range remap {
		remap[i] = -1
	}
	r.queries, r.answers = nil, nil
	keys := make([]string, 0, len(r.asked))
	for key := range r.asked {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		ids := slices.Clone(r.asked[key])
		r.asked[key] = ids
		for i, id := range ids {
			if remap[id] < 0 {
				remap[id] = int32(len(r.queries))
				r.queries = append(r.queries, l.queries[id])
				r.answers = append(r.answers, l.answers[id])
			}
			ids[i] = remap[id]
		}
		slices.Sort(ids)
	}
	for i, id := range r.global {
		if remap[id] < 0 {
			remap[id] = int32(len(r.queries))
			r.queries = append(r.queries, l.queries[id])
			r.answers = append(r.answers, l.answers[id])
		}
		r.global[i] = remap[id]
	}
	slices.Sort(r.global)
}

// answersChanged reports whether ix answers a question r recorded
// differently, the files being the same: a file outside them, or the order
// duplicate names are indexed in, changed. Without an index each build
// indexes the same files alike.
func (r *scanRetained) answersChanged(ix *index.Index, php phpversion.Version) bool {
	if ix == nil {
		return false
	}
	m := &scanModel{ix: ix, php: php}
	for i, q := range r.queries {
		if m.answer(q) != r.answers[i] {
			return true
		}
	}
	return false
}

// edgesAgain reports whether the update computed key's edges again; a nil
// plan, a full build, computes all of them.
func (p *scanPlan) edgesAgain(key string) bool {
	if p == nil {
		return true
	}
	_, ok := p.edges[key]
	return ok
}
