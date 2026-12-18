// Package ast exposes the PHP syntax tree that custom rules written in Go
// inspect: node types and kinds, token kinds and navigation helpers. Nodes
// carry byte offsets into the file's source.
//
// The API is unstable until custos 1.0: node shapes follow the parser.
package ast

import "github.com/janalis/custos/internal/php/syntax"

// Children calls fn for each direct child of n, in source order.
func Children(n Node, fn func(Node)) { syntax.Children(n, fn) }

// Inspect walks the tree below n depth first; fn returning false skips a
// node's children.
func Inspect(n Node, fn func(Node) bool) { syntax.Inspect(n, fn) }

// UnwrapParens returns e without its enclosing parentheses.
func UnwrapParens(e Expr) Expr { return syntax.UnwrapParens(e) }

// EnclosingClass returns the class-like declaration around n, or nil.
func EnclosingClass(n Node) *ClassLike { return syntax.EnclosingClass(n) }

// EnclosingFuncLike returns the function, method, closure or arrow function
// around n, or nil.
func EnclosingFuncLike(n Node) Node { return syntax.EnclosingFuncLike(n) }

// IsNullConst reports whether e is the constant null.
func IsNullConst(e Expr) bool { return syntax.IsNullConst(e) }

// LiteralStringValue returns the value of a string literal.
func LiteralStringValue(literal *Literal) (string, bool) { return syntax.LiteralStringValue(literal) }
