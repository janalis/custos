package analysis

import (
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/flow"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/infer"
	"github.com/janalis/custos/internal/semantic/names"
)

// Context is handed to rules; it is valid for one file.
type Context struct {
	File            *syntax.File
	Src             []byte
	PHP             phpversion.Version
	ComparisonStyle ComparisonStyle

	engine      *Engine
	cur         *activeRule
	findings    []diagnostic.Finding
	names       *names.Resolver
	index       *index.Index
	types       *infer.Env
	flow        *flow.Env
	memo        map[memoKey]any
	shared      map[any]any
	globalCalls map[*syntax.FuncCall]globalCallResolution
	// truncated is set once MaxFindingsPerFile findings were collected.
	truncated bool
	// gaps are the bounded queries that ran out of work, once per reason
	// and range, at most MaxGaps.
	gaps []diagnostic.AnalysisIssue
	// failed holds the shared data whose build crashed on this file, kept
	// across the engine's runs over it; once one did, checks run isolated.
	failed map[string]envFailure
	// disabled holds the rules skipped on this file after crashing on it.
	disabled map[int]bool
	// skipped holds the isolated checks an earlier run over the file
	// skipped; skippedNow those of this run, and relied the checks
	// RuleChecks told running (see Engine.AnalyzeResult).
	skipped, skippedNow, relied map[ruleCheck]bool
	// recorded tells the findings of the file the engine's baseline
	// records (see Engine.WithRecorded), set on first use (recordedSet).
	recorded    func(f diagnostic.Finding, earlier []diagnostic.Finding) bool
	recordedSet bool
	// sup holds the file's suppression comments, built on first use.
	sup *suppressions
}

// ProjectPath returns the file's path relative to its project root, with
// forward slashes (see Config.ProjectPath).
func (c *Context) ProjectPath() string {
	if c.engine.cfg.ProjectPath == nil {
		return filepath.ToSlash(c.File.Path)
	}
	return c.engine.cfg.ProjectPath(c.File.Path)
}

// KnownRule reports whether id names a rule custos knows: a catalogue rule
// or a custom rule registered with the engine.
func (c *Context) KnownRule(id string) bool { return c.engine.Known(id) }

// MaxGaps bounds the analysis gaps a file records from its queries.
const MaxGaps = 128

// Gap records that a query stopped at its work bound for the node at span
// and answered conservatively: the file's analysis is then incomplete.
func (c *Context) Gap(reason string, span syntax.Span) {
	issue := diagnostic.AnalysisIssue{Reason: reason, Span: span}
	if len(c.gaps) >= MaxGaps || slices.Contains(c.gaps, issue) {
		return
	}
	c.gaps = append(c.gaps, issue)
}

type globalCallResolution struct {
	revision uint64
	php      phpversion.Version
	name     string
}

// Text returns the source text of n ("" for a nil node).
func (c *Context) Text(n syntax.Node) string {
	if n == nil || reflectNil(n) {
		return ""
	}
	return c.SpanText(n.Span())
}

// SpanText returns the source text of s ("" for an empty, inverted or
// out-of-range span, which error recovery or rule arithmetic can produce).
func (c *Context) SpanText(s syntax.Span) string {
	if s.End <= s.Start || int(s.End) > len(c.Src) {
		return ""
	}
	return string(c.Src[s.Start:s.End])
}

// Report records a finding at span with the rule's configured severity.
func (c *Context) Report(span syntax.Span, msg string, fixes ...diagnostic.Fix) {
	c.ReportSeverity(span, c.cur.severity, msg, fixes...)
}

// ReportNode records a finding covering node n.
func (c *Context) ReportNode(n syntax.Node, msg string, fixes ...diagnostic.Fix) {
	c.Report(n.Span(), msg, fixes...)
}

// ReportSeverity records a finding with an explicit severity (for rules that
// report several problem classes). A severity the configuration sets for
// the rule takes precedence over sev.
func (c *Context) ReportSeverity(span syntax.Span, sev diagnostic.Severity, msg string, fixes ...diagnostic.Fix) {
	if c.cur.severitySet {
		sev = c.cur.severity
	}
	if len(c.findings) >= MaxFindingsPerFile {
		c.truncated = true
		return
	}
	c.findings = append(c.findings, diagnostic.Finding{Rule: c.cur.meta.ID, Severity: sev, Span: span, Message: msg, Fixes: fixes})
}

// MaxFindingsPerFile caps the findings collected for one file. Generated,
// minified or hostile files can otherwise yield millions of findings
// (gigabytes of memory and output, e.g. 20 MB of `;`); beyond the cap the
// rest are dropped and one "internal" note says so.
const MaxFindingsPerFile = 10000

// RuleID returns the ID of the rule currently running.
func (c *Context) RuleID() string { return c.cur.meta.ID }

// ruleCheck is the check of rule (an index in the engine's rules) on
// node, nil for a FileRule's check of the whole file.
type ruleCheck struct {
	rule int
	node syntax.Node
}

// RuleChecks reports whether the run enables rule id and its check on n
// runs on this file: the rule not skipped after crashing on it, and that
// check not skipped for lack of shared data that failed to build, so that
// a rule can leave n to it when both would report it. n is the node the
// engine hands that rule's check (ignored for a FileRule, whose one check
// covers the file).
func (c *Context) RuleChecks(id string, n syntax.Node) bool {
	i, ok := c.engine.ids[id]
	if !ok || c.disabled[i] {
		return false
	}
	k := ruleCheck{i, n}
	if c.engine.rules[i].file {
		k.node = nil
	}
	if c.skipped[k] {
		return false
	}
	// Only a run isolating its checks (once shared data failed) skips
	// some, and asks whether one it skips was relied on.
	if len(c.failed) == 0 {
		return true
	}
	if c.relied == nil {
		c.relied = map[ruleCheck]bool{}
	}
	c.relied[k] = true
	return true
}

// RuleBool returns boolean option name of rule id, false when the run
// does not enable that rule.
func (c *Context) RuleBool(id, name string) bool {
	i, ok := c.engine.ids[id]
	return ok && boolOption(c.engine.rules[i].options, name)
}

// Suppressed reports whether a finding of rule at span with message would
// be hidden: suppressed by a comment of the file (see the suppression
// comments) or recorded in the baseline the engine was given (see
// Engine.WithRecorded), so that a check deciding from another finding's
// report can tell that it is silenced.
func (c *Context) Suppressed(rule string, span syntax.Span, message string) bool {
	f := diagnostic.Finding{Rule: rule, Span: span, Message: message}
	if c.suppressions().suppressed(f) {
		return true
	}
	if !c.recordedSet {
		c.recordedSet = true
		if c.engine.recorded != nil {
			c.recorded = c.engine.recorded(c.File.Path, c.Src)
		}
	}
	if c.recorded == nil {
		return false
	}
	// The findings of rule with message reported so far before span and
	// not suppressed by a comment come first in the baseline's count. A
	// rule checks nodes in source order, so they are the ones before it.
	var earlier []diagnostic.Finding
	for _, e := range c.findings {
		if e.Rule == rule && e.Message == message && e.Span.Start < span.Start && !c.sup.suppressed(e) {
			earlier = append(earlier, e)
		}
	}
	return c.recorded(f, earlier)
}

func (c *Context) suppressions() *suppressions {
	if c.sup == nil {
		c.sup = newSuppressions(c.File)
	}
	return c.sup
}

// OptionSet reports whether the configuration sets option name of the
// current rule explicitly (false when the catalogue default applies).
func (c *Context) OptionSet(name string) bool { return c.cur.explicit[name] }

// PHPAssumed reports whether the target version is the fallback rather
// than one the project configured (see Config.PHPAssumed).
func (c *Context) PHPAssumed() bool { return c.engine.cfg.PHPAssumed }

// Bool returns a boolean option of the current rule.
func (c *Context) Bool(name string) bool { return boolOption(c.cur.options, name) }

func boolOption(options map[string]any, name string) bool {
	switch v := options[name].(type) {
	case bool:
		return v
	case string:
		b, _ := strconv.ParseBool(v)
		return b
	}
	return false
}

// Int returns an integer option of the current rule.
func (c *Context) Int(name string) int {
	switch v := c.cur.options[name].(type) {
	case int:
		return v
	case float64:
		return int(v)
	case string:
		n, _ := strconv.Atoi(v)
		return n
	}
	return 0
}

// String returns a string/enum option of the current rule.
func (c *Context) String(name string) string {
	if v, ok := c.cur.options[name].(string); ok {
		return v
	}
	return ""
}

// List returns a list option of the current rule.
func (c *Context) List(name string) []string {
	switch v := c.cur.options[name].(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, x := range v {
			out = append(out, fmt.Sprint(x))
		}
		return out
	}
	return nil
}

// FormatSettings returns the formatter settings of the file (see
// Config.Format): nil for the default settings, and false when the file is
// not to be formatted.
func (c *Context) FormatSettings() (settings any, ok bool) {
	if c.engine.cfg.Format == nil {
		return nil, true
	}
	return c.engine.cfg.Format(c.File.Path)
}

// IsTestFile reports whether the file looks like a test (IsTestPath).
func (c *Context) IsTestFile() bool { return IsTestPath(c.File.Path) }

// IsTestPath reports whether a file path denotes a test context: it ends
// with Test.php, Spec.php or .phpt, or contains a /Fixtures/ directory
// (case-sensitive; `\` separators accepted).
func IsTestPath(path string) bool {
	p := strings.ReplaceAll(path, `\`, "/")
	return strings.HasSuffix(p, "Test.php") || strings.HasSuffix(p, "Spec.php") ||
		strings.HasSuffix(p, ".phpt") || strings.Contains(p, "/Fixtures/")
}

// reflectNil detects typed-nil nodes (e.g. a nil *Literal stored in an Expr).
func reflectNil(n syntax.Node) bool {
	v := reflect.ValueOf(n)
	return v.Kind() == reflect.Pointer && v.IsNil()
}
