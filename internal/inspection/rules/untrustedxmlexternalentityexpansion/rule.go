// Package untrustedxmlexternalentityexpansion implements the native UntrustedXmlExternalEntityExpansion inspection.
package untrustedxmlexternalentityexpansion

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Disable external entity expansion for request-controlled XML."

type rule struct{}

// New returns the UntrustedXmlExternalEntityExpansion inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "UntrustedXmlExternalEntityExpansion" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KMethodCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	c := n.(*syntax.MethodCall)
	if !semanticquery.NativeMethod(ctx, c, "DOMDocument", "loadXML") {
		return
	}
	input := semanticquery.CallArgument(c.Args, 0, "source")
	fetch, ok := input.(*syntax.ArrayDimFetch)
	if !ok {
		return
	}
	variable, ok := fetch.Var.(*syntax.Variable)
	if !ok {
		return
	}
	switch variable.Name {
	case "_GET", "_POST", "_REQUEST", "_COOKIE":
	default:
		return
	}
	if !semanticquery.NativeRequestUnwritten(ctx, fetch) || loaderConfigured(ctx, c) {
		return
	}
	options := semanticquery.CallArgument(c.Args, 1, "options")
	entity, known := semanticquery.NativeFlag(ctx, options, 2)
	if !known || !entity {
		return
	}
	dtd, known := semanticquery.NativeFlag(ctx, options, 4)
	if !known || !dtd {
		return
	}
	noxxe, known := semanticquery.NativeFlag(ctx, options, 8388608)
	if !known || noxxe && ctx.PHP.AtLeast(phpversion.PHP84) {
		return
	}
	ctx.ReportNode(c, message)
}

// loaderConfigured reports an earlier call, in the scope of load, that may
// restrict which external entities libxml loads.
func loaderConfigured(ctx *analysis.Context, load *syntax.MethodCall) bool {
	for _, call := range ctx.Flow().Calls(syntax.EnclosingVariableScopeIn(ctx.File, load)) {
		c, ok := call.Node.(*syntax.FuncCall)
		if !ok || c.Span().Start > load.Span().Start {
			continue
		}
		switch semanticquery.NativeBuiltinName(ctx, c) {
		case "libxml_disable_entity_loader", "libxml_set_external_entity_loader":
			return true
		}
	}
	return false
}
