package analysis

import (
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/flow"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/infer"
	"github.com/janalis/custos/internal/semantic/names"
	"github.com/janalis/custos/internal/semantic/stubs"
	"github.com/janalis/custos/internal/semantic/types"
)

// SemanticRule marks rules that need the project symbol index (classes and
// functions declared in other files). When any enabled rule implements it,
// the runner builds the project index before analysis.
type SemanticRule interface {
	Semantic()
}

// FlowRule marks inspections requiring project-local callable summaries.
// Local Context.Flow queries remain available without implementing it.
type FlowRule interface{ Flow() }

// NeedsFlow reports whether an enabled inspection requires wrapper summaries.
func (e *Engine) NeedsFlow() bool {
	for _, r := range e.rules {
		if _, ok := r.rule.(FlowRule); ok {
			return true
		}
	}
	return false
}

// WithFlow returns an engine copy using an immutable summary snapshot.
func (e *Engine) WithFlow(snapshot *flow.Snapshot) *Engine {
	configured := *e
	configured.flow = snapshot
	// Local analysis answers dependency contracts as the snapshot does.
	if snapshot != nil {
		configured.cfg.Flow.Vendor = snapshot.Options().Vendor
	}
	return &configured
}

// Flow returns the shared lazy, file-local control-flow environment.
func (c *Context) Flow() *flow.Env {
	if failure, failed := c.failed["flow analysis"]; failed {
		panic(failure)
	}
	if c.flow == nil {
		snapshot := c.engine.flow
		// The buffer's declarations shadow the indexed copy of its path.
		// Local contracts and their dependencies are computed only when queried.
		c.build("flow analysis", func() {
			c.flow = newLocalFlow(c.File, c.Types(), snapshot, c.engine.cfg.Flow, func(build func()) { c.build("flow analysis", build) })
		})
	}
	return c.flow
}

// envFailure is a panic while building data the rules of a file share
// (names, symbols, types, flow). No rule is to blame: the engine skips the
// checks needing it instead of disabling whichever rule asked first, and
// does not build it again for the file.
type envFailure struct {
	what  string
	value any
}

// build runs make, which builds the shared data what. A panic in it, or a
// request for data whose build failed before, panics with an envFailure.
func (c *Context) build(what string, make func()) {
	if f, ok := c.failed[what]; ok {
		panic(f)
	}
	defer func() {
		if r := recover(); r != nil {
			f, ok := r.(envFailure)
			if !ok {
				f = envFailure{what, r}
			}
			// Data built from failed data fails too.
			if c.failed == nil {
				c.failed = map[string]envFailure{} // NewTestContext
			}
			c.failed[what] = f
			panic(f)
		}
	}()
	make()
}

// NeedsIndex reports whether an enabled rule requires the project index.
func (e *Engine) NeedsIndex() bool {
	if e.NeedsFlow() || e.NeedsComplexity() {
		return true
	}
	for _, r := range e.rules {
		if _, ok := r.rule.(SemanticRule); ok {
			return true
		}
	}
	return false
}

// WithIndex returns an engine copy configured with ix; nil selects builtins only.
// The original engine remains safe for concurrent analyses.
func (e *Engine) WithIndex(ix *index.Index) *Engine {
	configured := *e
	configured.index = ix
	configured.complexity = nil
	return &configured
}

// projectIndex returns the configured project index or the stubs.
func (e *Engine) projectIndex() *index.Index {
	if e.index != nil {
		return e.index
	}
	return stubs.Index()
}

// newResolver is names.New; tests replace it to simulate a crash.
var newResolver = names.New

// newLocalFlow is flow.NewLocal; tests replace it to simulate a crash.
var newLocalFlow = flow.NewLocal

// Names returns the file's name resolver (built on first use).
func (c *Context) Names() *names.Resolver {
	if c.names == nil {
		c.build("name resolution", func() { c.names = newResolver(c.File) })
	}
	return c.names
}

// Index returns a symbol index containing this file's own declarations
// layered over the project index and the PHP stubs (built on first use).
// A file the project index holds as it is reads that index itself: its
// lookups then share what other files' analyses already resolved.
func (c *Context) Index() *index.Index {
	if c.index == nil {
		c.build("symbol index", func() {
			project := c.engine.projectIndex()
			if project.Holds(c.File.Path, index.Digest(c.File)) {
				c.index = project
				return
			}
			ix := index.New(project)
			ix.Add(index.Extract(c.File))
			c.index = ix
		})
	}
	return c.index
}

// Types returns the type inference environment for this file.
func (c *Context) Types() *infer.Env {
	if c.types == nil {
		c.build("type inference", func() {
			c.types = infer.NewEnv(c.File, c.Names(), c.Index(), c.PHP, c.InferOptions())
		})
	}
	return c.types
}

// InferOptions returns the inference options the engine is configured
// with, for a rule building another environment of the file (another PHP
// version, say) that must reason the same way.
func (c *Context) InferOptions() infer.Options {
	return c.engine.cfg.Flow.Infer()
}

// TypeOf is shorthand for c.Types().TypeOf(x).
func (c *Context) TypeOf(x syntax.Expr) types.Type { return c.Types().TypeOf(x) }

// IsGlobalFunctionCall reports whether call is a call to the global function
// `global` (case-insensitive), honoring namespaces, `use function` and
// same-named functions declared in the current namespace (this file or the
// project index), which PHP prefers over the global fallback.
func (c *Context) IsGlobalFunctionCall(call *syntax.FuncCall, global string) bool {
	name := c.GlobalFunctionName(call)
	return name != "" && strings.EqualFold(name, global)
}

// GlobalFunctionName returns the lower-case name of the global function a
// named call targets, or "" when it is dynamic or targets a namespaced
// function: a qualified non-global name, a non-global `use function`
// import, or an unqualified call in a namespace where a function of that
// name is declared (it wins over PHP's global fallback). Rules matching
// builtins switch on it instead of on the written name.
func (c *Context) GlobalFunctionName(call *syntax.FuncCall) string {
	if cached, ok := c.globalCalls[call]; ok && cached.php == c.PHP && cached.revision == c.Index().Revision() {
		return cached.name
	}
	name, ok := call.Name.(*syntax.Name)
	if !ok {
		return ""
	}
	fqn, fallback := c.Names().Function(name.Value, name.Span().Start)
	if fallback != "" {
		resolved := lower(fallback)
		if c.Index().Function(fqn, c.PHP) != nil {
			resolved = ""
		}
		if c.globalCalls == nil {
			c.globalCalls = map[*syntax.FuncCall]globalCallResolution{}
		}
		c.globalCalls[call] = globalCallResolution{revision: c.Index().Revision(), php: c.PHP, name: resolved}
		return resolved
	}
	if strings.Contains(fqn, `\`) {
		return ""
	}
	return lower(fqn)
}

// FunctionName returns the resolved global-fallback name of a call to a
// named function (lower-case FQN without leading backslash), or "" for
// dynamic calls. In a namespace, an unqualified call resolves to the global
// function name (PHP's runtime fallback) unless imported.
func (c *Context) FunctionName(call *syntax.FuncCall) string {
	name, ok := call.Name.(*syntax.Name)
	if !ok {
		return ""
	}
	fqn, fallback := c.Names().Function(name.Value, name.Span().Start)
	if fallback != "" {
		return lower(fallback)
	}
	return lower(fqn)
}

func lower(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if b[j] >= 'A' && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}

// NewTestContext returns a context for running a rule directly (tests and
// debugging only; bypasses suppression and panic isolation).
func NewTestContext(e *Engine, f *syntax.File) *Context {
	c := &Context{File: f, Src: f.Src, PHP: e.cfg.PHP, ComparisonStyle: e.cfg.ComparisonStyle, engine: e}
	if len(e.rules) > 0 {
		c.cur = &e.rules[0]
	}
	return c
}

// Shared returns the value cached under key for every rule of this analysis
// of the file, computing it with fn on first use. Shared queries use it for
// answers many rules ask about the same nodes.
func (c *Context) Shared(key any, fn func() any) any {
	if v, ok := c.shared[key]; ok {
		return v
	}
	if c.shared == nil {
		c.shared = map[any]any{}
	}
	v := fn()
	c.shared[key] = v
	return v
}

// memoKey is a Memo key: the rule's ID and the key it gave. A struct
// rather than a joined string, which costs an allocation per call.
type memoKey struct{ rule, key string }

// Memo returns the value cached under key for the current rule and file,
// computing it with fn on first use. Rules use it for per-file derived data
// (parsed options, lookup tables) instead of recomputing it per node.
func (c *Context) Memo(key string, fn func() any) any {
	k := memoKey{c.cur.meta.ID, key}
	if v, ok := c.memo[k]; ok {
		return v
	}
	if c.memo == nil {
		c.memo = map[memoKey]any{}
	}
	v := fn()
	c.memo[k] = v
	return v
}
