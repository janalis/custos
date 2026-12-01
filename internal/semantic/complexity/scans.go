package complexity

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/names"
)

// ScanKind identifies a model-based string-processing diagnostic.
type ScanKind string

const (
	SuffixCopyCost            ScanKind = "SuffixCopyCost"
	UnboundedSuffixProcessing ScanKind = "UnboundedSuffixProcessing"
	RepeatedCursorHelperScan  ScanKind = "RepeatedCursorHelperScan"
	RepeatedUnicodePrefixScan ScanKind = "RepeatedUnicodePrefixScan"
)

// ScanFact separates a copied suffix from the potentially independent scan cost.
// Unknown records proof limits; a regex match is never assumed linear or bounded
// merely because its match count is bounded.
type ScanFact struct {
	Kind                                         ScanKind
	Span                                         syntax.Span
	Source, Offset, Via                          string
	Bounded, CursorProgress, Repeated, RegexScan bool
	Conditional                                  bool
	Unknown                                      []string
}
type scanFile struct {
	digest  [32]byte
	facts   []ScanFact
	unknown []string
}

// ScanSnapshot is immutable and belongs to the complete supplied source revision.
type ScanSnapshot struct {
	files      map[string]scanFile
	incomplete bool
	// retained is what Update reuses; nil unless built to be updated.
	retained *scanRetained
}

// WithIncompleteScope returns a copy recording that the project scope it was
// built from was truncated or partly unreadable: facts may be missing.
func (s *ScanSnapshot) WithIncompleteScope() *ScanSnapshot {
	c := *s
	c.incomplete = true
	return &c
}

// Has reports whether the snapshot holds a file at path.
func (s *ScanSnapshot) Has(path string) bool {
	if s == nil {
		return false
	}
	_, ok := s.files[path]
	return ok
}

// IncompleteScope reports whether facts may be missing from a truncated scope.
func (s *ScanSnapshot) IncompleteScope() bool { return s != nil && s.incomplete }

// Digest identifies the complete immutable source set in a cache key.
func (s *ScanSnapshot) Digest() string {
	if s == nil {
		return ""
	}
	h := sha256.New()
	paths := make([]string, 0, len(s.files))
	for path := range s.files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		h.Write([]byte(strconv.Itoa(len(path)) + ":" + path))
		digest := s.files[path].digest
		h.Write(digest[:])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Unknown returns bounded-analysis limitations for this exact source revision.
func (s *ScanSnapshot) Unknown(file *syntax.File) []string {
	_, unknown := s.FileFacts(file)
	return unknown
}

// Facts returns owned copies only for exactly the source used to build the snapshot.
func (s *ScanSnapshot) Facts(file *syntax.File) []ScanFact {
	facts, _ := s.FileFacts(file)
	return facts
}

// FileFacts returns owned copies of a file's facts and unknown reasons,
// verifying the source digest once for both.
func (s *ScanSnapshot) FileFacts(file *syntax.File) ([]ScanFact, []string) {
	facts, unknown, _ := s.MatchedFacts(file)
	return facts, unknown
}

// MatchedFacts is FileFacts, and reports whether the snapshot holds the
// file's exact bytes: facts of another revision are never returned.
func (s *ScanSnapshot) MatchedFacts(file *syntax.File) ([]ScanFact, []string, bool) {
	if s == nil || file == nil {
		return nil, nil, false
	}
	f, ok := s.files[file.Path]
	if !ok || f.digest != sha256.Sum256(file.Src) {
		return nil, nil, false
	}
	out := append([]ScanFact(nil), f.facts...)
	for i := range out {
		out[i].Unknown = append([]string(nil), out[i].Unknown...)
	}
	return out, append([]string(nil), f.unknown...), true
}

type scanCallable struct {
	file       *syntax.File
	node       syntax.Node
	resolver   *names.Resolver
	key, class string
	params     []*syntax.Param
	body       *syntax.Block
	// asked lists the questions the callable asked (see queryLog).
	asked []int32
}
type scanModel struct {
	arrayProofs  map[*stringLoopSummary]*arrayInvariantState
	ix           *index.Index
	php          phpversion.Version
	calls        map[string][]*scanCallable
	summaries    map[string][]helperScan
	facts        map[string][]ScanFact
	unknown      map[string][]string
	advances     map[syntax.Node]map[string]bool
	nextProgress map[string]map[[2]int]bool
	nextUsed     map[syntax.Node]map[[2]string]bool
	// names memoizes how each call's name resolves: the fixed-point passes ask
	// the same call about many builtins.
	names map[*syntax.FuncCall]callName
	// rec records the questions callables ask the index (see queryLog); nil
	// in a build that is not retained.
	rec *queryLog
	// grew records that the current pass added a helper summary.
	grew bool
	// settled records that a summary pass added nothing.
	settled bool
	// walkOverflow records the callables whose walk ran out of budget.
	walkOverflow map[string]bool
}

// callName is a call's resolved name, with the global fallback of an
// unqualified name in a namespace, and the function the index binds to it.
type callName struct {
	fqn, fallback string
	resolved      answer
	id            int32
}
type helperScan struct {
	source, offset, next int
	property             string
	unicode              bool
}
type provenance struct {
	source, offset        string
	suffix, prefix, empty bool
	copy                  syntax.Span
}
type scanState map[string]provenance

// scanEarlyExit ends the summary passes once one adds nothing; tests compare
// with the full passes.
var scanEarlyExit = true

// scanMaxPasses bounds the summary passes; a fixed point is reached well
// before on real code.
const scanMaxPasses = 64

// scanWalkBudget is the unknown reason of a callable walk out of budget.
const scanWalkBudget = "string-processing analysis budget"

// BuildScanSnapshot computes bounded source-provenance facts without retaining
// the mutable index or input syntax trees in the published result.
func BuildScanSnapshot(files []*syntax.File, ix *index.Index, php phpversion.Version) *ScanSnapshot {
	return buildScan(files, ix, php, nil, false, syntax.Options{})
}

// buildScan builds the snapshot of files. With prev, only the callables an
// edit can affect are walked again (see Update); with retain, the result
// keeps what a later Update reuses.
func buildScan(files []*syntax.File, ix *index.Index, php phpversion.Version, prev *scanPlan, retain bool, opt syntax.Options) *ScanSnapshot {
	if ix == nil {
		ix = index.New(nil)
		for _, f := range files {
			ix.Add(index.Extract(f))
		}
	}
	m := scanModel{ix: ix, php: php, calls: map[string][]*scanCallable{}, summaries: map[string][]helperScan{}, facts: map[string][]ScanFact{}, unknown: map[string][]string{}, advances: map[syntax.Node]map[string]bool{}, nextProgress: map[string]map[[2]int]bool{}, nextUsed: map[syntax.Node]map[[2]string]bool{}, walkOverflow: map[string]bool{}}
	if retain {
		m.rec = newQueryLog()
	}
	s := &ScanSnapshot{files: map[string]scanFile{}}
	declared := map[string][]string{}
	for _, f := range files {
		s.files[f.Path] = scanFile{digest: sha256.Sum256(f.Src)}
		r := names.New(f)
		budget := 16384
		syntax.Inspect(f, func(n syntax.Node) bool {
			budget--
			if budget < 0 {
				m.unknown[f.Path] = []string{"string-processing declaration budget"}
				return false
			}
			var key, class string
			switch x := n.(type) {
			case *syntax.Function:
				key, _ = r.Function(x.Name.Value, x.Span().Start)
			case *syntax.Method:
				if c, ok := x.Parent().(*syntax.ClassLike); ok {
					class = r.DeclFQN(c)
					key = class + "::" + x.Name.Value
				}
			default:
				return true
			}
			if key != "" {
				c := &scanCallable{file: f, node: n, resolver: r, key: strings.ToLower(key), class: class, params: syntax.FuncLikeParams(n), body: syntax.FuncLikeBody(n)}
				m.calls[c.key] = append(m.calls[c.key], c)
				declared[f.Path] = append(declared[f.Path], c.key)
			}
			return true
		})
	}
	// Fixed-point propagation has an explicit depth cap. Cycles and unavailable
	// bodies therefore never manufacture a helper cost.
	keys := make([]string, 0, len(m.calls))
	for key := range m.calls {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	plan := prev.resolve(&m, keys, declared)
	for pass := 0; pass < scanMaxPasses; pass++ {
		m.grew = false
		for _, key := range plan.walk(keys) {
			cs := m.calls[key]
			if len(cs) != 1 {
				continue
			}
			c := cs[0]
			m.walkCallable(c, false)
			_ = key
		}
		// Helper summaries are the only state a pass leaves to the next (the
		// other caches hold syntax-only results): a pass adding none would be
		// repeated exactly.
		if !m.grew {
			m.settled = true
			if scanEarlyExit {
				break
			}
		}
	}
	m.facts = map[string][]ScanFact{}
	for _, key := range plan.publish(keys) {
		cs := m.calls[key]
		if len(cs) == 1 {
			m.walkCallable(cs[0], true)
		}
	}
	plan.restoreScans(&m)
	// The split pass runs in full on every build: its questions decide no
	// walk.
	rec := m.rec
	m.rec = nil
	split := stringSplitFacts(&m, files)
	m.rec = rec
	growth := growthRun(&m, plan, keys)
	regex, regexUnknown := regexFacts(files, ix, php)
	for path, reasons := range regexUnknown {
		m.unknown[path] = append(m.unknown[path], reasons...)
	}
	for path, f := range s.files {
		f.facts = append(f.facts, m.facts[path]...)
		f.facts = append(f.facts, growth.facts[path]...)
		f.facts = append(f.facts, regex[path]...)
		f.facts = append(f.facts, split[path]...)
		slices.SortStableFunc(f.facts, compareFact)
		f.unknown = m.unknown[path]
		s.files[path] = f
	}
	if retain {
		s.retained = retainScan(&m, php, opt, files, declared, plan, growth)
	}
	return s
}

func (m *scanModel) builtin(c *scanCallable, call *syntax.FuncCall, want string) bool {
	n, ok := call.Name.(*syntax.Name)
	if !ok {
		return false
	}
	name, ok := m.names[call]
	if !ok {
		name.fqn, name.fallback = c.resolver.Function(n.Value, n.Span().Start)
		name.resolved = m.resolveFunction(c, name.fqn, name.fallback)
		// A question asked while nothing records is recorded when asked
		// again.
		name.id = -1
		if m.rec != nil {
			name.id = m.rec.ids[query{kind: queryFunction, a: name.fqn, b: name.fallback}]
		}
		if m.names == nil {
			m.names = map[*syntax.FuncCall]callName{}
		}
		m.names[call] = name
	} else if m.rec != nil {
		if name.id < 0 {
			m.resolveFunction(c, name.fqn, name.fallback)
			name.id = m.rec.ids[query{kind: queryFunction, a: name.fqn, b: name.fallback}]
			m.names[call] = name
		}
		m.note(c, name.id)
	}
	if name.resolved.ok && !name.resolved.builtin {
		return false
	}
	return (name.resolved.ok && strings.EqualFold(name.resolved.name, want)) || strings.EqualFold(name.fqn, want) || name.fallback != "" && strings.EqualFold(name.fallback, want)
}

func scanArgs(args *syntax.ArgList) []syntax.Expr {
	if args == nil {
		return nil
	}
	out := make([]syntax.Expr, 0, len(args.Args))
	for _, a := range args.Args {
		v, ok := a.(*syntax.Arg)
		if !ok || v.Name != nil || v.ByRef || v.Unpack {
			return nil
		}
		out = append(out, v.Value)
	}
	return out
}

func scanRoot(e syntax.Expr) string {
	switch x := syntax.UnwrapParens(e).(type) {
	case *syntax.Variable:
		if x.NameExpr == nil {
			return "$" + x.Name
		}
	case *syntax.PropertyFetch:
		if v, ok := x.Var.(*syntax.Variable); ok && v.Name == "this" {
			if p, ok := x.Name.(*syntax.Identifier); ok {
				return "$this->" + p.Value
			}
		}
	}
	return ""
}

func scanConstant(e syntax.Expr) bool { _, ok := syntax.UnwrapParens(e).(*syntax.Literal); return ok }

func scanZero(e syntax.Expr) bool {
	v, ok := syntax.UnwrapParens(e).(*syntax.Literal)
	return ok && v.LitKind == syntax.LitInt && v.Raw == "0"
}

func scanClone(s scanState) scanState {
	out := scanState{}
	for k, v := range s {
		out[k] = v
	}
	return out
}

func scanJoin(a, b scanState) scanState {
	out := scanState{}
	for k, v := range a {
		other, ok := b[k]
		if !ok {
			continue
		}
		if v == other {
			out[k] = v
			continue
		}
		if v.empty {
			out[k] = other
			continue
		}
		if other.empty {
			out[k] = v
			continue
		}
		if v.source == other.source && v.offset == other.offset && v.suffix == other.suffix && v.prefix == other.prefix {
			v.copy = syntax.Span{}
			out[k] = v
		}
	}
	return out
}

func (m *scanModel) value(c *scanCallable, e syntax.Expr, state scanState) provenance {
	if e == nil {
		return provenance{}
	}
	e = syntax.UnwrapParens(e)
	if scanEmpty(e) {
		return provenance{empty: true}
	}
	if key := scanRoot(e); key != "" {
		return state[key]
	}
	switch x := e.(type) {
	case *syntax.Unary:
		if x.Op.Kind == syntax.TStringCast {
			return m.value(c, x.Expr, state)
		}
	case *syntax.Binary:
		if x.Op.Kind == syntax.TDot {
			if scanConstant(x.Left) {
				return m.value(c, x.Right, state)
			}
			if scanConstant(x.Right) {
				return m.value(c, x.Left, state)
			}
		}
	case *syntax.FuncCall:
		args := scanArgs(x.Args)
		if m.builtin(c, x, "substr") && len(args) >= 2 && len(args) <= 3 {
			p := m.value(c, args[0], state)
			if p.source == "" {
				return p
			}
			if len(args) == 2 && !m.fixed(c, args[1], 0) {
				p.suffix = true
				p.prefix = false
				p.offset = scanRoot(args[1])
				p.copy = x.Span()
				return p
			}
			if len(args) == 3 && scanZero(args[1]) && !m.fixed(c, args[2], 0) {
				p.prefix = true
				p.suffix = false
				p.offset = scanRoot(args[2])
				p.copy = x.Span()
				return p
			}
		}
	}
	return provenance{}
}

func (m *scanModel) fixed(c *scanCallable, e syntax.Expr, depth int) bool {
	if depth > 8 {
		return false
	}
	e = syntax.UnwrapParens(e)
	if scanConstant(e) {
		return true
	}
	switch x := e.(type) {
	case *syntax.Unary:
		if x.Op.Kind == syntax.TPlus || x.Op.Kind == syntax.TMinus || x.Op.Kind == syntax.TIntCast {
			return m.fixed(c, x.Expr, depth+1)
		}
	case *syntax.Binary:
		switch x.Op.Kind {
		case syntax.TPlus, syntax.TMinus, syntax.TMul, syntax.TDot:
			return m.fixed(c, x.Left, depth+1) && m.fixed(c, x.Right, depth+1)
		}
	case *syntax.FuncCall:
		args := scanArgs(x.Args)
		return m.builtin(c, x, "strlen") && len(args) == 1 && scanConstant(args[0])
	}
	return false
}

func (m *scanModel) target(c *scanCallable, e syntax.Expr) *scanCallable {
	key := ""
	switch x := e.(type) {
	case *syntax.FuncCall:
		n, ok := x.Name.(*syntax.Name)
		if !ok {
			return nil
		}
		f, b := c.resolver.Function(n.Value, n.Span().Start)
		decl := m.resolveFunction(c, f, b)
		if !decl.ok || decl.builtin || m.functionDecls(c, decl.name) != 1 {
			return nil
		}
		key = decl.name
	case *syntax.StaticCall:
		class, ok := x.Class.(*syntax.Name)
		if !ok {
			return nil
		}
		method, ok := x.Name.(*syntax.Identifier)
		if !ok {
			return nil
		}
		owner := c.resolver.Class(class.Value, class.Span().Start)
		if strings.EqualFold(class.Value, "self") {
			owner = c.class
		}
		decl := m.findMethod(c, owner, method.Value)
		if !decl.ok || !decl.static {
			return nil
		}
		key = decl.class + "::" + decl.name
	case *syntax.MethodCall:
		method, ok := x.Name.(*syntax.Identifier)
		if !ok {
			return nil
		}
		owner := ""
		concrete := false
		switch receiver := syntax.UnwrapParens(x.Var).(type) {
		case *syntax.Variable:
			if receiver.Name == "this" && receiver.NameExpr == nil {
				owner = c.class
			}
		case *syntax.New:
			if class, ok := receiver.Class.(*syntax.Name); ok {
				owner = c.resolver.Class(class.Value, class.Span().Start)
				concrete = true
			}
		}
		if owner == "" {
			return nil
		}
		decl := m.findMethod(c, owner, method.Value)
		if !decl.ok {
			return nil
		}
		if !concrete && !decl.final && !decl.private {
			if cls := m.class(c, owner); !cls.ok || !cls.final {
				return nil
			}
		}
		key = decl.class + "::" + decl.name
	}
	return m.callable(strings.ToLower(key))
}

func scanCallArgs(e syntax.Expr) []syntax.Expr {
	switch x := e.(type) {
	case *syntax.FuncCall:
		return scanArgs(x.Args)
	case *syntax.StaticCall:
		return scanArgs(x.Args)
	case *syntax.MethodCall:
		return scanArgs(x.Args)
	}
	return nil
}

func scanParam(c *scanCallable, root string) int {
	for i, p := range c.params {
		if p.Var != nil && root == "$"+p.Var.Name {
			return i
		}
	}
	return -1
}

func (m *scanModel) emit(c *scanCallable, f ScanFact) {
	facts := m.facts[c.file.Path]
	for i, old := range facts {
		if old.Kind != f.Kind || old.Span != f.Span {
			continue
		}
		regex := old.RegexScan || f.RegexScan
		facts[i] = minFact(old, f)
		facts[i].RegexScan = regex
		m.facts[c.file.Path] = facts
		return
	}
	m.facts[c.file.Path] = append(facts, f)
}

func (m *scanModel) remember(c *scanCallable, h helperScan) {
	for _, old := range m.summaries[c.key] {
		if old == h {
			return
		}
	}
	i, _ := slices.BinarySearchFunc(m.summaries[c.key], h, compareHelper)
	m.summaries[c.key] = slices.Insert(m.summaries[c.key], i, h)
	m.grew = true
}

func scanAdvance(loop syntax.Node, root string) bool {
	if root == "" {
		return false
	}
	expressions := []syntax.Expr{}
	var body syntax.Stmt
	switch x := loop.(type) {
	case *syntax.For:
		expressions = append(expressions, x.Loop...)
		body = x.Body
	case *syntax.While:
		body = x.Body
	case *syntax.DoWhile:
		body = x.Body
	case *syntax.Foreach:
		body = x.Body
	}
	if block, ok := body.(*syntax.Block); ok {
		for _, st := range block.Stmts {
			if e, ok := st.(*syntax.ExprStmt); ok {
				expressions = append(expressions, e.Expr)
			}
		}
	}
	for _, e := range expressions {
		switch x := e.(type) {
		case *syntax.IncDec:
			if scanRoot(x.Var) == root && x.Op.Kind == syntax.TInc {
				return true
			}
		case *syntax.Assign:
			if scanRoot(x.Var) == root && x.Op.Kind == syntax.TPlusEqual {
				if v, ok := x.Value.(*syntax.Literal); ok && v.LitKind == syntax.LitInt {
					n, err := strconv.ParseInt(strings.ReplaceAll(v.Raw, "_", ""), 0, 64)
					if err == nil && n > 0 {
						return true
					}
				}
			}
		}
	}
	return false
}

// scanInvalidate discards aliases of a potentially rebound source as well.
func scanInvalidate(s scanState, root string) {
	p := s[root]
	delete(s, root)
	if p.source != "" {
		for key, v := range s {
			if v.source == p.source {
				delete(s, key)
			}
		}
	}
}

func scanLoopState(n syntax.Node, s scanState) scanState {
	out := scanClone(s)
	syntax.Inspect(n, func(ch syntax.Node) bool {
		switch x := ch.(type) {
		case *syntax.Function, *syntax.Closure, *syntax.ArrowFunction:
			return false
		case *syntax.Assign:
			scanInvalidate(out, scanRoot(x.Var))
			if x.ByRef {
				clear(out)
			}
		case *syntax.IncDec:
			scanInvalidate(out, scanRoot(x.Var))
		case *syntax.Foreach:
			scanInvalidate(out, scanRoot(x.Value))
			scanInvalidate(out, scanRoot(x.Key))
		}
		return true
	})
	return out
}

func scanNextProgress(c *scanCallable, next, offset int) bool {
	if next < 0 || offset < 0 || c.params[next].Var == nil || c.params[offset].Var == nil {
		return false
	}
	nextRoot := "$" + c.params[next].Var.Name
	offsetRoot := "$" + c.params[offset].Var.Name
	initialized, advanced := false, false
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Assign); ok && scanRoot(a.Var) == nextRoot {
			if a.Op.Kind == syntax.TEqual && scanRoot(a.Value) == offsetRoot {
				initialized = true
			}
			if a.Op.Kind == syntax.TPlusEqual {
				if call, ok := a.Value.(*syntax.FuncCall); ok {
					if name, ok := call.Name.(*syntax.Name); ok && strings.EqualFold(strings.TrimPrefix(name.Value, "\\"), "strlen") {
						advanced = true
					}
				}
			}
		}
		return true
	})
	return initialized && advanced
}

func scanNextUsed(loop syntax.Node, offset, next string) bool {
	found := false
	syntax.Inspect(loop, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Assign); ok && a.Op.Kind == syntax.TEqual && !a.ByRef && scanRoot(a.Var) == offset && scanRoot(a.Value) == next {
			found = true
		}
		return !found
	})
	return found
}

func (m *scanModel) walkCallable(c *scanCallable, publish bool) {
	if c.body == nil {
		return
	}
	state := scanState{}
	for _, p := range c.params {
		if p.Var != nil && !p.ByRef {
			root := "$" + p.Var.Name
			state[root] = provenance{source: root}
		}
	}
	// Property identity is local to this callable; writes invalidate it just as
	// local writes do. Dynamic access never becomes a source identity.
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		if n != c.body {
			switch n.(type) {
			case *syntax.Function, *syntax.Method, *syntax.Closure, *syntax.ArrowFunction:
				return false
			}
		}
		if e, ok := n.(syntax.Expr); ok {
			root := scanRoot(e)
			if strings.HasPrefix(root, "$this->") {
				property := m.findProperty(c, c.class, strings.TrimPrefix(root, "$this->"))
				if !m.findMethod(c, c.class, "__get").ok && !m.findMethod(c, c.class, "__set").ok && (!property.ok || (!property.magic && !property.hooked && !property.readsRunCode && !property.writesCode)) {
					state[root] = provenance{source: root}
				}
			}
		}
		return true
	})
	budget := 8192
	var walk func(syntax.Node, scanState, syntax.Node) scanState
	walk = func(n syntax.Node, s scanState, loop syntax.Node) scanState {
		if n == nil {
			return s
		}
		budget--
		if budget < 0 {
			m.unknown[c.file.Path] = []string{scanWalkBudget}
			m.walkOverflow[c.key] = true
			return scanState{}
		}
		switch x := n.(type) {
		case *syntax.Function, *syntax.Method, *syntax.ArrowFunction:
			return s
		case *syntax.Closure:
			for _, capture := range x.Uses {
				if capture.ByRef && capture.Var != nil {
					scanInvalidate(s, "$"+capture.Var.Name)
				}
			}
			return s
		case *syntax.Block:
			for _, st := range x.Stmts {
				s = walk(st, s, loop)
			}
			return s
		case *syntax.If:
			s = walk(x.Cond, s, loop)
			left := walk(x.Body, scanClone(s), loop)
			right := scanClone(s)
			for _, branch := range x.ElseIfs {
				right = scanJoin(right, walk(branch.Body, scanClone(s), loop))
			}
			if x.Else != nil {
				right = walk(x.Else, scanClone(s), loop)
			}
			return scanJoin(left, right)
		case *syntax.For:
			s = scanLoopState(x, s)
			for _, e := range x.Init {
				s = walk(e, s, loop)
			}
			for _, e := range x.Cond {
				s = walk(e, s, x)
			}
			before := scanClone(s)
			s = walk(x.Body, s, x)
			for _, e := range x.Loop {
				s = walk(e, s, x)
			}
			return scanJoin(before, s)
		case *syntax.Foreach:
			s = scanLoopState(x, s)
			s = walk(x.Expr, s, loop)
			before := scanClone(s)
			delete(s, scanRoot(x.Value))
			delete(s, scanRoot(x.Key))
			s = walk(x.Body, s, x)
			return scanJoin(before, s)
		case *syntax.While:
			s = scanLoopState(x, s)
			s = walk(x.Cond, s, x)
			return scanJoin(s, walk(x.Body, scanClone(s), x))
		case *syntax.DoWhile:
			s = scanLoopState(x, s)
			s = walk(x.Body, s, x)
			return walk(x.Cond, s, x)
		case *syntax.Assign:
			p := m.value(c, x.Value, s)
			s = walk(x.Value, s, loop)
			root := scanRoot(x.Var)
			if x.ByRef || root == "" {
				return scanState{}
			}
			if x.Op.Kind == syntax.TCoalesceEqual && root != "" && scanEmpty(x.Value) {
				return s
			}
			if x.Op.Kind == syntax.TEqual && root != "" {
				if p.source != "" || p.empty {
					s[root] = p
				} else {
					delete(s, root)
				}
			} else {
				delete(s, root)
			}
			return s
		case *syntax.IncDec:
			delete(s, scanRoot(x.Var))
			return s
		case *syntax.Global, *syntax.Unset, *syntax.Eval, *syntax.Include:
			return scanState{}
		case *syntax.FuncCall:
			args := scanArgs(x.Args)
			if m.builtin(c, x, "substr") && len(args) == 2 {
				p := m.value(c, x, s)
				if p.suffix && publish {
					m.emit(c, ScanFact{Kind: SuffixCopyCost, Span: x.Span(), Source: p.source, Offset: p.offset, Repeated: loop != nil, Unknown: []string{"suffix length depends on the cursor"}})
				}
			}
			if len(args) >= 2 && (m.builtin(c, x, "preg_match") || m.builtin(c, x, "preg_match_all") || m.builtin(c, x, "preg_split")) {
				p := m.value(c, args[1], s)
				if p.suffix {
					source, offset := scanParam(c, p.source), scanParam(c, p.offset)
					if source >= 0 && offset >= 0 {
						next := -1
						for i, param := range c.params {
							if param.ByRef {
								next = i
							}
						}
						m.remember(c, helperScan{source: source, offset: offset, next: next})
					}
				}
				if p.suffix && publish {
					if p.copy.End == 0 {
						p.copy = x.Span()
					}
					m.emit(c, ScanFact{Kind: UnboundedSuffixProcessing, Span: p.copy, Source: p.source, Offset: p.offset, Repeated: loop != nil, RegexScan: true, Unknown: []string{"regex engine work is pattern dependent; match-count limits do not bound copied bytes"}})
				}
			}
			if len(args) >= 1 && (m.builtin(c, x, "grapheme_strlen") || m.builtin(c, x, "mb_strlen") || m.builtin(c, x, "iconv_strlen")) {
				p := m.value(c, args[0], s)
				if p.prefix && loop != nil && publish {
					m.emit(c, ScanFact{Kind: RepeatedUnicodePrefixScan, Span: x.Span(), Source: p.source, Offset: p.offset, Repeated: true, Unknown: []string{"Unicode decoding scans the growing byte prefix; cursor range is not proven"}})
				}
				if pi := scanParam(c, p.source); pi >= 0 {
					m.remember(c, helperScan{source: pi, offset: -1, next: -1, unicode: true})
				} else if strings.HasPrefix(p.source, "$this->") {
					m.remember(c, helperScan{source: -1, offset: -1, next: -1, property: p.source, unicode: true})
				}
			}
		}
		if e, ok := n.(syntax.Expr); ok {
			if target := m.target(c, e); target != nil {
				args := scanCallArgs(e)
				for _, h := range m.summaries[target.key] {
					var p provenance
					if h.property != "" {
						p = m.constructed(c, e, h.property, s)
					} else {
						if h.source >= len(args) || h.source < 0 {
							continue
						}
						p = m.value(c, args[h.source], s)
					}
					if p.source == "" {
						continue
					}
					if h.unicode {
						if p.prefix && loop != nil && publish {
							m.emit(c, ScanFact{Kind: RepeatedUnicodePrefixScan, Span: n.Span(), Source: p.source, Offset: p.offset, Via: target.key, Repeated: true})
						}
						if pi := scanParam(c, p.source); pi >= 0 {
							m.remember(c, helperScan{source: pi, offset: -1, next: -1, unicode: true})
						}
						continue
					}
					if h.offset >= len(args) || h.offset < 0 {
						continue
					}
					offset := scanRoot(args[h.offset])
					progress := loop != nil && m.advance(loop, offset)
					if loop != nil && h.next >= 0 && h.next < len(args) && m.nextAdvances(target, h.next, h.offset) {
						next := scanRoot(args[h.next])
						progress = progress || next == offset || (next != "" && m.nextIsUsed(loop, offset, next))
					}
					if loop != nil && progress && publish {
						m.emit(c, ScanFact{Kind: RepeatedCursorHelperScan, Span: n.Span(), Source: p.source, Offset: offset, Via: target.key, Repeated: true, CursorProgress: true, Unknown: []string{"helper copies an unbounded suffix; total cursor iterations are input dependent"}})
					}
				}
			}
		}
		syntax.Children(n, func(child syntax.Node) { s = walk(child, s, loop) })
		if e, ok := n.(syntax.Expr); ok {
			args := scanCallArgs(e)
			if args != nil {
				pure := false
				if call, ok := e.(*syntax.FuncCall); ok {
					for _, name := range []string{"substr", "strlen", "count", "is_scalar", "is_string", "is_int", "grapheme_strlen", "mb_strlen", "iconv_strlen", "mb_detect_encoding", "normalizer_is_normalized", "normalizer_normalize", "preg_split", "preg_match", "preg_match_all"} {
						pure = pure || m.builtin(c, call, name)
					}
				}
				if call, ok := e.(*syntax.FuncCall); ok && (m.builtin(c, call, "preg_match") || m.builtin(c, call, "preg_match_all")) && len(args) > 2 {
					scanInvalidate(s, scanRoot(args[2]))
				}
				if !pure {
					target := m.target(c, e)
					for key := range s {
						if strings.HasPrefix(key, "$this->") {
							scanInvalidate(s, key)
						}
					}
					for i, arg := range args {
						if target == nil || i >= len(target.params) || target.params[i].ByRef {
							scanInvalidate(s, scanRoot(arg))
						}
					}
				}
			}
		}
		return s
	}
	walk(c.body, state, nil)
}

func scanEmpty(e syntax.Expr) bool {
	literal, ok := syntax.UnwrapParens(e).(*syntax.Literal)
	return ok && literal.LitKind == syntax.LitString && (literal.Raw == "''" || literal.Raw == "\"\"")
}

func (m *scanModel) constructed(c *scanCallable, e syntax.Expr, property string, s scanState) provenance {
	call, ok := e.(*syntax.MethodCall)
	if !ok {
		return provenance{}
	}
	created, ok := syntax.UnwrapParens(call.Var).(*syntax.New)
	if !ok {
		return provenance{}
	}
	class, ok := created.Class.(*syntax.Name)
	if !ok {
		return provenance{}
	}
	owner := c.resolver.Class(class.Value, class.Span().Start)
	declared := m.findProperty(c, owner, strings.TrimPrefix(property, "$this->"))
	if m.findMethod(c, owner, "__get").ok || m.findMethod(c, owner, "__set").ok || (declared.ok && (declared.magic || declared.hooked || declared.readsRunCode || declared.writesCode)) {
		return provenance{}
	}
	constructor := m.findMethod(c, owner, "__construct")
	if !constructor.ok {
		return provenance{}
	}
	ctor := m.callable(strings.ToLower(constructor.class + "::__construct"))
	if ctor == nil {
		return provenance{}
	}
	args := scanArgs(created.Args)
	found := -1
	conflict := false
	syntax.Inspect(ctor.body, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Assign); ok && scanRoot(a.Var) == property {
			i := scanParam(ctor, scanRoot(a.Value))
			if a.ByRef || a.Op.Kind != syntax.TEqual || i < 0 {
				conflict = true
			} else if found < 0 {
				found = i
			} else if found != i {
				conflict = true
			}
		}
		return true
	})
	if conflict || found < 0 || found >= len(args) {
		return provenance{}
	}
	return m.value(c, args[found], s)
}

func (m *scanModel) advance(loop syntax.Node, root string) bool {
	cache := m.advances[loop]
	if cache == nil {
		cache = map[string]bool{}
		m.advances[loop] = cache
	}
	if result, ok := cache[root]; ok {
		return result
	}
	result := scanAdvance(loop, root)
	cache[root] = result
	return result
}

func (m *scanModel) nextAdvances(c *scanCallable, next, offset int) bool {
	cache := m.nextProgress[c.key]
	if cache == nil {
		cache = map[[2]int]bool{}
		m.nextProgress[c.key] = cache
	}
	key := [2]int{next, offset}
	if result, ok := cache[key]; ok {
		return result
	}
	result := scanNextProgress(c, next, offset)
	if result {
		resolved := false
		root := "$" + c.params[next].Var.Name
		syntax.Inspect(c.body, func(n syntax.Node) bool {
			if a, ok := n.(*syntax.Assign); ok && scanRoot(a.Var) == root && a.Op.Kind == syntax.TPlusEqual {
				if call, ok := a.Value.(*syntax.FuncCall); ok && m.builtin(c, call, "strlen") {
					resolved = true
				}
			}
			return true
		})
		result = resolved
	}
	cache[key] = result
	return result
}

func (m *scanModel) nextIsUsed(loop syntax.Node, offset, next string) bool {
	cache := m.nextUsed[loop]
	if cache == nil {
		cache = map[[2]string]bool{}
		m.nextUsed[loop] = cache
	}
	key := [2]string{offset, next}
	if result, ok := cache[key]; ok {
		return result
	}
	result := scanNextUsed(loop, offset, next)
	cache[key] = result
	return result
}
