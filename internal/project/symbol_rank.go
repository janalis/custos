package project

import "strings"

// SymbolRank orders a declaration named name (a FQN, or Class::method) for
// a lower-case search query: 0 for the exact name, 1 for a whole trailing
// segment (a short class or method name), 2 for another suffix, 3 for any
// other match; -1 when it does not match.
func SymbolRank(name, query string) int {
	name = strings.ToLower(name)
	switch {
	case name == query:
		return 0
	case strings.HasSuffix(name, `\`+query) || strings.HasSuffix(name, "::"+query):
		return 1
	case strings.HasSuffix(name, query):
		return 2
	case strings.Contains(name, query):
		return 3
	}
	return -1
}
