package complexity

import (
	"cmp"
	"slices"
	"strings"
)

// Summaries and facts are kept in a canonical order and merged
// deterministically, so that what a callable learns does not depend on the
// order its callees were summarized in: an incremental update, which walks
// callers against settled callees, then ends where a full build does.

func compareInts(a, b []int) int { return slices.Compare(a, b) }

func compareSink(a, b growthSink) int {
	return cmp.Or(
		cmp.Compare(a.kind, b.kind),
		cmp.Compare(a.param, b.param),
		cmp.Compare(a.path, b.path),
		compareBool(a.conditional, b.conditional),
		compareBool(a.stringOnly, b.stringOnly),
		cmp.Compare(a.location, b.location),
		slices.Compare(a.excluded, b.excluded),
		compareBool(a.nonempty, b.nonempty),
		compareBool(a.setSkipEmpty, b.setSkipEmpty),
		compareInts(a.separators, b.separators),
		compareInts(a.needles, b.needles),
		compareInts(a.sets, b.sets),
		cmp.Compare(a.via, b.via),
	)
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case !a:
		return -1
	}
	return 1
}

// insertSink adds s to list in canonical order.
func insertSink(list []growthSink, s growthSink) []growthSink {
	i, _ := slices.BinarySearchFunc(list, s, compareSink)
	return slices.Insert(list, i, s)
}

func compareAppend(a, b growthAppend) int {
	return cmp.Or(
		cmp.Compare(a.site.Span().Start, b.site.Span().Start),
		cmp.Compare(a.site.Span().End, b.site.Span().End),
		cmp.Compare(a.param, b.param),
		cmp.Compare(a.path, b.path),
		compareBool(a.nonempty, b.nonempty),
	)
}

func compareHelper(a, b helperScan) int {
	return cmp.Or(
		cmp.Compare(a.source, b.source),
		cmp.Compare(a.offset, b.offset),
		cmp.Compare(a.next, b.next),
		cmp.Compare(a.property, b.property),
		compareBool(a.unicode, b.unicode),
	)
}

// compareFact orders facts by position, then by every field.
func compareFact(a, b ScanFact) int {
	return cmp.Or(
		cmp.Compare(a.Span.Start, b.Span.Start),
		cmp.Compare(a.Kind, b.Kind),
		cmp.Compare(a.Span.End, b.Span.End),
		cmp.Compare(a.Source, b.Source),
		cmp.Compare(a.Offset, b.Offset),
		cmp.Compare(a.Via, b.Via),
		compareBool(a.Bounded, b.Bounded),
		compareBool(a.CursorProgress, b.CursorProgress),
		compareBool(a.Repeated, b.Repeated),
		compareBool(a.RegexScan, b.RegexScan),
		compareBool(a.Conditional, b.Conditional),
		cmp.Compare(strings.Join(a.Unknown, "\x00"), strings.Join(b.Unknown, "\x00")),
	)
}

// minFact keeps, of two facts about the same operation, the one first in
// canonical order, whichever was found first.
func minFact(a, b ScanFact) ScanFact {
	if compareFact(b, a) < 0 {
		return b
	}
	return a
}
