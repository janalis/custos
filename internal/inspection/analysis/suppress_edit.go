package analysis

import (
	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/php/syntax"
)

// SuppressEdit returns the edit that suppresses rule for the finding at span:
// a `// @custos-ignore <rule>` line inserted before the innermost statement
// containing span that starts its own line, or follows a sibling that does
// (same indentation). ok is false
// when no such statement exists (e.g. code on the opening-tag line).
//
// The comment applies to the whole statement. A comment before the first
// statement of a file would apply to the whole file, so that statement is
// never annotated. Callers should re-analyze the edited source to confirm
// only the intended finding goes away.
func SuppressEdit(f *syntax.File, rule string, span syntax.Span) (diagnostic.TextEdit, bool) {
	var inner syntax.Stmt
	syntax.InspectFile(f, func(n syntax.Node) bool {
		if !n.Span().Contains(span) {
			return false
		}
		if s, ok := n.(syntax.Stmt); ok {
			inner = s
		}
		return true
	})
	for n := syntax.Node(inner); n != nil; n = n.Parent() {
		s, ok := n.(syntax.Stmt)
		if !ok {
			continue
		}
		if l := lineLeader(f, s); l != nil {
			s = l // a comment before the line's first statement covers s
		}
		if len(f.Stmts) > 0 && s.Span().Start == f.Stmts[0].Span().Start {
			break // file-level position
		}
		if lineStart, indent, ok := ownLine(f.Src, s.Span().Start); ok {
			return diagnostic.TextEdit{
				Span:    syntax.Span{Start: lineStart, End: lineStart},
				NewText: indent + "// @custos-ignore " + rule + "\n",
			}, true
		}
	}
	return diagnostic.TextEdit{}, false
}

// lineLeader returns the statement that starts the line s starts on, when
// that statement is s or a sibling of s (the same enclosing node), else nil.
// A suppression comment before the leader also covers the statements that
// follow it on its line.
func lineLeader(f *syntax.File, s syntax.Stmt) syntax.Stmt {
	start := s.Span().Start
	first := start
	for first > 0 && (f.Src[first-1] == ' ' || f.Src[first-1] == '\t') {
		first--
	}
	if first == 0 || f.Src[first-1] == '\n' || f.Src[first-1] == '\r' {
		return s
	}
	for first > 0 && f.Src[first-1] != '\n' && f.Src[first-1] != '\r' {
		first--
	}
	for first < start && (f.Src[first] == ' ' || f.Src[first] == '\t') {
		first++
	}
	var leader syntax.Stmt
	pick := func(n syntax.Node) {
		if l, ok := n.(syntax.Stmt); ok && l.Span().Start == first {
			leader = l
		}
	}
	if p := s.Parent(); p != nil { // the file's statements have a parent too
		syntax.Children(p, pick)
	}
	return leader
}

// ownLine reports whether only spaces and tabs precede offset on its line,
// returning the line start and that indentation.
func ownLine(src []byte, offset uint32) (lineStart uint32, indent string, ok bool) {
	i := offset
	for i > 0 && (src[i-1] == ' ' || src[i-1] == '\t') {
		i--
	}
	if i > 0 && src[i-1] != '\n' && src[i-1] != '\r' {
		return 0, "", false
	}
	return i, string(src[i:offset]), true
}
