package analysis

import (
	"context"
	"fmt"
	"maps"
	"runtime/pprof"
	"slices"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/meta"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/complexity"
	"github.com/janalis/custos/internal/semantic/flow"
	"github.com/janalis/custos/internal/semantic/index"
)

type activeRule struct {
	rule     Rule
	meta     *meta.Rule
	severity diagnostic.Severity
	// severitySet: the configuration set the severity, which then
	// overrides the one a rule passes to ReportSeverity.
	severitySet bool
	options     map[string]any
	explicit    map[string]bool // options set by the configuration (not defaults)
	file        bool            // a FileRule: its one check covers the file
	partial     bool            // a PartialCallRule: it also checks partial applications
}

// Engine is a configured set of rules. It is safe for concurrent use.
type Engine struct {
	cfg   Config
	rules []activeRule
	// ids maps the ID of each enabled rule to its index in rules.
	ids map[string]int
	// custom holds the IDs of the registered rules outside the catalogue.
	custom     map[string]bool
	byKind     [syntax.NumNodeKinds][]int32
	files      []int32 // indices of FileRule implementations
	walk       bool    // an enabled rule subscribes to a node kind
	index      *index.Index
	flow       *flow.Snapshot
	complexity *complexity.ScanSnapshot
	// recorded tells which findings a baseline hides (see WithRecorded).
	recorded Recorded
	// labels holds, per rule, the profiler labels its checks run under
	// (Config.LabelRules); nil when checks are not labeled.
	labels []context.Context
}

// Recorded returns, for the file at path whose source is src, whether a
// baseline records finding f of it, given the findings reported before f
// with its rule and message (see Context.Suppressed), which take an
// entry's count before f does; nil when it records none of them.
type Recorded func(path string, src []byte) func(f diagnostic.Finding, earlier []diagnostic.Finding) bool

// WithRecorded returns an engine copy whose checks see the findings
// recorded tells a baseline hides as silenced (see Context.Suppressed),
// as they see the findings silenced by a suppression comment. The
// baseline itself is applied by the caller, after analysis.
func (e *Engine) WithRecorded(recorded Recorded) *Engine {
	configured := *e
	configured.recorded = recorded
	return &configured
}

// Recording reports whether the checks see a baseline (see WithRecorded).
func (e *Engine) Recording() bool { return e.recorded != nil }

// Running returns an engine copy that runs rule id alone. Its findings are
// those e gives for that rule: the other rules still count as enabled (see
// Context.RuleChecks). An engine without the rule is returned as it is.
func (e *Engine) Running(id string) *Engine {
	i, ok := e.ids[id]
	if !ok {
		return e
	}
	one := *e
	one.byKind, one.files, one.walk = [syntax.NumNodeKinds][]int32{}, nil, false
	only := []int32{int32(i)}
	for _, k := range e.rules[i].rule.Kinds() {
		one.byKind[k] = only
		one.walk = true
	}
	if e.rules[i].file {
		one.files = only
	}
	return &one
}

// NewEngine builds an engine from the registered rules and cfg.
func NewEngine(registered []Rule, cfg Config) (*Engine, error) {
	if cfg.PHP == 0 {
		cfg.PHP, cfg.PHPAssumed = phpversion.Default, true
	}
	only := map[string]bool{}
	for _, id := range cfg.Only {
		only[id] = true
	}
	e := &Engine{cfg: cfg, ids: map[string]int{}}
	seen := map[string]bool{}
	for _, r := range registered {
		id := strings.ToLower(r.ID()) // IDs are looked up regardless of case
		if seen[id] {
			return nil, fmt.Errorf("analysis: rule %s registered twice", r.ID())
		}
		seen[id] = true
		m, ok := meta.Lookup(r.ID())
		if d, own := r.(Described); own {
			if ok {
				return nil, fmt.Errorf("analysis: rule %s is already a catalogue rule", r.ID())
			}
			facts := d.Facts()
			m, ok = &facts, true
			if e.custom == nil {
				e.custom = map[string]bool{}
			}
			e.custom[m.ID] = true
		}
		if !ok {
			return nil, fmt.Errorf("analysis: rule %s missing from catalogue", r.ID())
		}
		rc := cfg.Rules[m.ID]
		enabled := m.EnabledByDefault
		// Naming rules beats the config; the config's explicit choice
		// beats the typeCheck group and enabling everything.
		switch {
		case len(only) > 0:
			enabled = only[m.ID]
		case rc.Enabled != nil:
			enabled = *rc.Enabled
		case cfg.EnableAll, cfg.TypeCheck.Includes(m.TypeCheck):
			enabled = true
		}
		if !enabled {
			continue
		}
		ar := activeRule{rule: r, meta: m, severity: m.Severity, options: map[string]any{}}
		_, ar.partial = r.(PartialCallRule)
		if rc.Severity != "" {
			ar.severity, ar.severitySet = rc.Severity, true
		}
		for _, o := range m.Options {
			ar.options[o.Name] = o.Default
		}
		for k, v := range rc.Options {
			ar.options[k] = v
			if ar.explicit == nil {
				ar.explicit = map[string]bool{}
			}
			ar.explicit[k] = true
		}
		idx := int32(len(e.rules))
		if cfg.LabelRules {
			e.labels = append(e.labels, pprof.WithLabels(context.Background(), pprof.Labels("rule", m.ID)))
		}
		_, ar.file = r.(FileRule)
		e.rules = append(e.rules, ar)
		e.ids[m.ID] = int(idx)
		for _, k := range r.Kinds() {
			e.byKind[k] = append(e.byKind[k], idx)
			e.walk = true
		}
		if ar.file {
			e.files = append(e.files, idx)
		}
	}
	return e, nil
}

// Rules returns the IDs of the enabled rules.
func (e *Engine) Rules() []string {
	ids := make([]string, len(e.rules))
	for i, r := range e.rules {
		ids[i] = r.meta.ID
	}
	return ids
}

// Fingerprints returns, per enabled rule that has one, its ID and
// fingerprint (see Fingerprinted).
func (e *Engine) Fingerprints() []string {
	var out []string
	for _, r := range e.rules {
		if f, ok := r.rule.(Fingerprinted); ok {
			out = append(out, r.meta.ID+"="+f.Fingerprint())
		}
	}
	return out
}

// NeedsFormat reports whether an enabled rule formats code (see
// FormatRule), so that its findings depend on Config.Format.
func (e *Engine) NeedsFormat() bool {
	for _, r := range e.rules {
		if _, ok := r.rule.(FormatRule); ok {
			return true
		}
	}
	return false
}

// Known reports whether id names a rule of the catalogue (by ID or legacy
// name) or one registered with its own facts.
func (e *Engine) Known(id string) bool {
	if _, ok := meta.Lookup(id); ok {
		return true
	}
	return e.custom[id]
}

// Config returns the engine configuration.
func (e *Engine) Config() Config { return e.cfg }

// Analyze runs all enabled rules on f and returns unsuppressed findings in
// source order. A rule that panics is reported as an "internal" error
// finding and disabled for this file; the remaining rules still run.
func (e *Engine) Analyze(f *syntax.File) []diagnostic.Finding {
	return e.AnalyzeResult(f).Findings
}

// AnalyzeResult also reports incomplete proofs encountered by enabled checks.
func (e *Engine) AnalyzeResult(f *syntax.File) diagnostic.AnalysisResult {
	var disabled map[int]bool
	var internal []diagnostic.Finding
	failed := map[string]envFailure{}
	skipped := map[ruleCheck]bool{}
	// Terminates: each crash disables a distinct rule or records the first
	// failure of shared data (later runs isolate checks from any), each
	// run again for skipped checks adds a check to skipped, and a run with
	// every rule disabled cannot crash.
	for {
		result, crashed, msg := e.analyzeOnce(f, disabled, failed, skipped)
		if crashed == envCrashed || crashed == skipCrashed {
			continue
		}
		if crashed < 0 {
			internal = append(internal, envFindings(failed)...)
			result.Findings = append(internal, result.Findings...)
			reason := "rule-failure"
			if len(failed) > 0 {
				reason = "internal-failure"
			}
			if len(internal) > 0 {
				result.Incomplete = append(result.Incomplete, diagnostic.AnalysisIssue{Reason: reason, Span: f.Span()})
			}
			return result
		}
		if disabled == nil {
			disabled = map[int]bool{}
		}
		disabled[crashed] = true
		internal = append(internal, diagnostic.Finding{
			Rule: "internal", Severity: diagnostic.SeverityError,
			Message: fmt.Sprintf("custos rule %s crashed on this file and was skipped: %s", e.rules[crashed].meta.ID, msg),
		})
	}
}

// envCrashed is analyzeOnce's crashed index for a failure of shared data;
// skipCrashed when a check RuleChecks told running was skipped for lack of
// such data: the next run tells it is not.
const (
	envCrashed  = -2
	skipCrashed = -3
)

// envFindings reports each failed build of shared data once (data built
// from failed data names the failure it inherited).
func envFindings(failed map[string]envFailure) []diagnostic.Finding {
	var out []diagnostic.Finding
	seen := map[string]bool{}
	for _, what := range slices.Sorted(maps.Keys(failed)) {
		f := failed[what]
		if seen[f.what] {
			continue
		}
		seen[f.what] = true
		out = append(out, diagnostic.Finding{
			Rule: "internal", Severity: diagnostic.SeverityError,
			Message: fmt.Sprintf("custos could not complete the %s of this file and skipped the checks needing it: %v", f.what, f.value),
		})
	}
	return out
}

// analyzeOnce runs the rules not in disabled. When a rule panics it returns
// that rule's index (else -1) and the panic message; when building data
// the rules share fails, envCrashed. Once some failed
// (failed is not empty), each check runs isolated: one needing that data
// is skipped and the others go on, the check added to skipped.
func (e *Engine) analyzeOnce(f *syntax.File, disabled map[int]bool, failed map[string]envFailure, skipped map[ruleCheck]bool) (result diagnostic.AnalysisResult, crashed int, msg string) {
	ctx := &Context{File: f, Src: f.Src, PHP: e.cfg.PHP, ComparisonStyle: e.cfg.ComparisonStyle, engine: e, failed: failed, disabled: disabled, skipped: skipped, skippedNow: map[ruleCheck]bool{}}
	isolated := len(failed) > 0
	cur := -1
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(envFailure); ok {
				result, crashed, msg = diagnostic.AnalysisResult{}, envCrashed, ""
				return
			}
			result, crashed, msg = diagnostic.AnalysisResult{}, cur, fmt.Sprint(r)
			if cur < 0 {
				panic(r) // not a rule failure
			}
		}
	}()
	if e.labels != nil {
		// Work outside a check (the walk, suppressions) stays unlabeled.
		defer pprof.SetGoroutineLabels(context.Background())
	}
	for _, i := range e.files {
		if disabled[int(i)] {
			continue
		}
		cur = int(i)
		ctx.cur = &e.rules[i]
		e.label(i)
		rule := e.rules[i].rule.(FileRule)
		if isolated {
			ctx.isolate(ruleCheck{int(i), nil}, func() { rule.CheckFile(ctx) })
		} else {
			rule.CheckFile(ctx)
		}
	}
	if e.walk {
		e.unlabel()
		syntax.InspectFile(f, func(n syntax.Node) bool {
			subscribed := e.byKind[n.Kind()]
			partial := len(subscribed) > 0 && partialCall(n)
			for _, i := range subscribed {
				if disabled != nil && disabled[int(i)] {
					continue
				}
				if partial && !e.rules[i].partial {
					continue
				}
				cur = int(i)
				ctx.cur = &e.rules[i]
				e.label(i)
				if isolated {
					ctx.isolate(ruleCheck{int(i), n}, func() { e.rules[i].rule.Check(ctx, n) })
				} else {
					e.rules[i].rule.Check(ctx, n)
				}
			}
			if len(subscribed) > 0 {
				e.unlabel()
			}
			return true
		})
	}
	cur = -1
	rerun := false
	for k := range ctx.skippedNow {
		rerun = rerun || ctx.relied[k] && !skipped[k]
		skipped[k] = true
	}
	if rerun {
		return diagnostic.AnalysisResult{}, skipCrashed, ""
	}
	if len(ctx.findings) == 0 {
		return diagnostic.AnalysisResult{Incomplete: ctx.incomplete()}, -1, ""
	}
	sup := ctx.suppressions()
	out := ctx.findings[:0]
	for _, fd := range ctx.findings {
		if !sup.suppressed(fd) {
			out = append(out, fd)
		}
	}
	sortFindings(out)
	if ctx.truncated {
		out = append(out, diagnostic.Finding{
			Rule: "internal", Severity: diagnostic.SeverityWarning,
			Message: fmt.Sprintf("more than %d findings in this file; the rest are not reported", MaxFindingsPerFile),
		})
	}
	return diagnostic.AnalysisResult{Findings: out, Incomplete: ctx.incomplete()}, -1, ""
}

// label marks the calling goroutine as running rule i's checks, so CPU
// profile samples taken until the next label or unlabel carry the rule's
// ID. Shared data a check builds first (types, flow) is charged to it.
func (e *Engine) label(i int32) {
	if e.labels != nil {
		pprof.SetGoroutineLabels(e.labels[i])
	}
}

// unlabel ends the current rule label.
func (e *Engine) unlabel() {
	if e.labels != nil {
		pprof.SetGoroutineLabels(context.Background())
	}
}

// isolate runs check k, skipping it when it needs shared data that failed
// to build; any other panic goes on to the rule's crash handling.
func (c *Context) isolate(k ruleCheck, check func()) {
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(envFailure); !ok {
				panic(r)
			}
			c.skippedNow[k] = true
		}
	}()
	check()
}

func sortFindings(fs []diagnostic.Finding) {
	// insertion sort keeps it allocation-free; findings per file are few.
	for i := 1; i < len(fs); i++ {
		for j := i; j > 0 && less(fs[j], fs[j-1]); j-- {
			fs[j], fs[j-1] = fs[j-1], fs[j]
		}
	}
}

func less(a, b diagnostic.Finding) bool {
	if a.Span.Start != b.Span.Start {
		return a.Span.Start < b.Span.Start
	}
	if a.Span.End != b.Span.End {
		return a.Span.End < b.Span.End
	}
	return a.Rule < b.Rule
}

func (c *Context) incomplete() []diagnostic.AnalysisIssue {
	var issues []diagnostic.AnalysisIssue
	if e, ok := c.File.RecoveryError(); ok {
		issues = append(issues, diagnostic.AnalysisIssue{Reason: "syntax-recovery", Span: e.Span})
	}
	if c.types != nil {
		for _, gap := range c.types.Gaps() {
			issues = append(issues, diagnostic.AnalysisIssue{Reason: gap.Reason, Span: gap.Span})
		}
	}
	if c.flow != nil {
		for _, gap := range c.flow.Gaps() {
			issues = append(issues, diagnostic.AnalysisIssue{Reason: gap.Reason, Span: gap.Span})
		}
	}
	issues = append(issues, c.gaps...)
	if c.truncated {
		issues = append(issues, diagnostic.AnalysisIssue{Reason: "finding-limit", Span: c.File.Span()})
	}
	return issues
}
