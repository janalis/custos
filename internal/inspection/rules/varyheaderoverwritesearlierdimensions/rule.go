// Package varyheaderoverwritesearlierdimensions implements the native VaryHeaderOverwritesEarlierDimensions inspection.
package varyheaderoverwritesearlierdimensions

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Retain the earlier Vary dimensions."

type rule struct{}

// New returns the VaryHeaderOverwritesEarlierDimensions inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "VaryHeaderOverwritesEarlierDimensions" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if !flowquery.Reachable(ctx.File, n, syntax.EnclosingVariableScopeIn(ctx.File, n)) {
		return
	}
	c := n.(*syntax.FuncCall)
	key, value, replace, known := semanticquery.LiteralHeader(ctx, c)
	if !known || key != "vary" || !replace || value == "*" {
		return
	}
	previous := semanticquery.ResponseStateAt(ctx, c).PreviousVary
	if previous == "" {
		return
	}
	current, known := tokens(value)
	if !known {
		return
	}
	old, known := tokens(previous)
	if !known {
		return
	}
	for name := range old {
		if !current[name] {
			ctx.ReportNode(c, message)
			return
		}
	}
}

func tokens(value string) (map[string]bool, bool) {
	result := map[string]bool{}
	for _, part := range strings.Split(value, ",") {
		name := strings.TrimSpace(part)
		if name == "" {
			return nil, false
		}
		for _, r := range name {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("!#$%&'*+-.^_`|~", r)) {
				return nil, false
			}
		}
		result[strings.ToLower(name)] = true
	}
	return result, true
}
