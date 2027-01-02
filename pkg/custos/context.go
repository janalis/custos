package custos

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/pattern"
	"github.com/janalis/custos/internal/semantic/types"
	"github.com/janalis/custos/pkg/custos/ast"
)

// Context gives a rule written in Go the file under analysis, its options,
// resolved names, inferred types and reporting. It is valid during the
// check it is passed to only.
type Context struct{ c *analysis.Context }

// File is the syntax tree of the file under analysis.
func (c *Context) File() *ast.File { return c.c.File }

// Source is the file's source; node spans are byte offsets into it.
func (c *Context) Source() []byte { return c.c.Src }

// PHP is the target PHP version, such as "8.3".
func (c *Context) PHP() string { return c.c.PHP.String() }

// Text is the source of n.
func (c *Context) Text(n ast.Node) string { return c.c.Text(n) }

// SpanText is the source of span.
func (c *Context) SpanText(span ast.Span) string { return c.c.SpanText(span) }

// Report reports a finding over span at the rule's severity, with optional
// quick-fixes.
func (c *Context) Report(span ast.Span, msg string, fixes ...Fix) { c.c.Report(span, msg, fixes...) }

// ReportNode reports a finding over n.
func (c *Context) ReportNode(n ast.Node, msg string, fixes ...Fix) {
	c.c.ReportNode(n, msg, fixes...)
}

// ReportSeverity reports a finding over span at severity rather than the
// rule's; a severity custos.json sets for the rule still takes precedence.
func (c *Context) ReportSeverity(span ast.Span, severity Severity, msg string, fixes ...Fix) {
	c.c.ReportSeverity(span, severity, msg, fixes...)
}

// Bool is the rule option name from custos.json as a boolean; false when
// unset or not a boolean.
func (c *Context) Bool(name string) bool { return c.c.Bool(name) }

// Int is the rule option name as an integer; 0 when unset or not a number.
func (c *Context) Int(name string) int { return c.c.Int(name) }

// String is the rule option name as a string; "" when unset or not a
// string.
func (c *Context) String(name string) string { return c.c.String(name) }

// List is the rule option name as a list of strings; nil when unset or not
// a list.
func (c *Context) List(name string) []string { return c.c.List(name) }

// OptionSet reports whether custos.json sets the rule option name.
func (c *Context) OptionSet(name string) bool { return c.c.OptionSet(name) }

// IsTestFile reports whether the file looks like a test.
func (c *Context) IsTestFile() bool { return c.c.IsTestFile() }

// ClassName is the fully qualified name, without a leading backslash, of
// the class n names where it is written (imports and namespace applied);
// self, static and parent are returned lower-cased.
func (c *Context) ClassName(n *ast.Name) string {
	return c.c.Names().Class(n.Value, n.Span().Start)
}

// FunctionName is the lower-case name of the function call calls; in a
// namespace, an unqualified call not imported gives the global name PHP
// falls back to. "" for a dynamic call.
func (c *Context) FunctionName(call *ast.FuncCall) string { return c.c.FunctionName(call) }

// GlobalFunctionName is FunctionName for a call that reaches a global
// function, as builtins are; "" otherwise.
func (c *Context) GlobalFunctionName(call *ast.FuncCall) string {
	return c.c.GlobalFunctionName(call)
}

// TypeOf is the type inferred for e, reading PHPDoc.
func (c *Context) TypeOf(e ast.Expr) Type { return Type{c.c.TypeOf(e)} }

// Accepts reports whether every value inferred for e is certain to be
// accepted by docType, a PHPDoc type with fully qualified class names such
// as `\App\Model|null`: subclasses and implementations are. It is false
// when the type of e is not known, as a `where` type constraint of a
// pattern is.
func (c *Context) Accepts(docType string, e ast.Expr) bool {
	return pattern.Accepts(c.c, types.FromDoc(docType, nil), e)
}

// Memo returns the value cached under key for this rule and file,
// computing it with fn the first time.
func (c *Context) Memo(key string, fn func() any) any { return c.c.Memo(key, fn) }

// Type is an inferred type: a union of atoms such as int, string, null,
// array or a class name.
type Type struct{ t types.Type }

// Known reports whether anything is known of the type.
func (t Type) Known() bool { return !t.t.IsUnknown() }

// Has reports whether the type includes atom ("int", "null", or a class
// name with its leading backslash).
func (t Type) Has(atom string) bool { return t.t.Has(atom) }

// Nullable reports whether the type includes null.
func (t Type) Nullable() bool { return t.t.IsNullable() }

// Classes lists the classes in the type, with their leading backslash.
func (t Type) Classes() []string { return t.t.Classes() }

// String writes the type as PHPDoc would, such as \App\User|null.
func (t Type) String() string { return t.t.String() }
