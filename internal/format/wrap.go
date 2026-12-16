package format

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/janalis/custos/internal/php/syntax"
)

// operatorLinebreaks moves operators that end a line to the start of the
// next one.
func (e *engine) operatorLinebreaks() {
	mode := e.s.OperatorLinebreak
	if mode == "keep" {
		return
	}
	for k := 1; k+1 < len(e.sig); k++ {
		r := e.role[e.sig[k]]
		switch {
		case r == roleBoolean:
		case mode == "start" && (r == roleBinary || r == roleConcat || r == roleTernaryQ || r == roleTernaryColon || r == roleAssign):
			if e.kind(k) == syntax.TInstanceof {
				continue
			}
		default:
			continue
		}
		if r == roleTernaryQ && e.role[e.sig[k+1]] == roleTernaryColon {
			continue // ?: moves with its colon
		}
		op := k // where the operator starts
		if r == roleTernaryColon && e.role[e.sig[k-1]] == roleTernaryQ {
			op = k - 1
			if e.leadBreaks(&e.gaps[k]) > 0 || e.gaps[k].comment {
				continue
			}
		}
		before, after := &e.gaps[op], &e.gaps[k+1]
		if before.frozen || after.frozen || after.comment {
			continue // a comment after the operator stays with it
		}
		n := e.leadBreaks(after)
		if n == 0 {
			continue
		}
		switch last := before.pieces; {
		case !before.comment:
			if e.leadBreaks(before) > 0 {
				continue
			}
			e.setNL(op, n, "operator_linebreak")
		case !last[len(last)-1].comment && e.tailBreaks(before) == 0 && !e.commentEndsLine(last[len(last)-2]):
			// The operand ends with a comment: the operator follows it on the next line.
			e.setTail(op, n, "operator_linebreak")
		default:
			continue
		}
		e.setNL(k+1, 0, "operator_linebreak")
		after.sp = -1
	}
}

// items returns the units starting the items of the list opened at o. The
// conditions of a match arm, separated by commas, belong to one item.
func (e *engine) items(o int) []int {
	c := e.match[o]
	var out []int
	next := o + 1
	arm := e.br[e.sig[o]] != brMatch // whether the item may end at a comma
	fns := 0                         // arrow functions whose => is still ahead
	for k := o + 1; k < c; k++ {
		if k == next {
			if e.kind(k) == syntax.TComma {
				return nil // empty slot
			}
			out = append(out, k)
		}
		switch kd := e.kind(k); {
		case opener(kd) && e.match[k] > k:
			k = e.match[k]
		case kd == syntax.TDoubleArrow || e.role[e.sig[k]] == roleArrowKeyword:
			arm = e.armArrow(k, &fns) || arm
		case kd == syntax.TComma && arm:
			next = k + 1
			arm = e.br[e.sig[o]] != brMatch
		}
	}
	return out
}

// armConditions returns the units that follow a comma between the
// conditions of a match arm in the match opened at o. Splitting keeps them
// where they are; joining puts them on the line of the arm.
func (e *engine) armConditions(o int) []int {
	if e.br[e.sig[o]] != brMatch {
		return nil
	}
	var out []int
	arm := false
	fns := 0
	for k := o + 1; k < e.match[o]; k++ {
		switch kd := e.kind(k); {
		case opener(kd) && e.match[k] > k:
			k = e.match[k]
		case kd == syntax.TDoubleArrow || e.role[e.sig[k]] == roleArrowKeyword:
			arm = e.armArrow(k, &fns) || arm
		case kd == syntax.TComma && arm:
			arm = false
		case kd == syntax.TComma && k+1 < e.match[o]:
			out = append(out, k+1)
		}
	}
	return out
}

// armArrow reports whether unit k, an fn keyword or a =>, is the arrow of a
// match arm. fns counts the arrow functions whose own => is still ahead.
func (e *engine) armArrow(k int, fns *int) bool {
	switch {
	case e.kind(k) != syntax.TDoubleArrow:
		*fns++
	case *fns > 0:
		*fns--
	default:
		return true
	}
	return false
}

// splittable reports whether the list opened at o may be laid out one
// item per line: a list bracket holding items, with no comment between them.
func (e *engine) splittable(o int) bool {
	b := e.br[e.sig[o]]
	if !b.list() || b == brGroupUse || e.match[o] <= o+1 || e.frozenUnit(o) || e.inRegions(e.noWrap, e.toks[e.sig[o]].Start) {
		return false
	}
	for k := o + 1; k <= e.match[o]; k++ {
		if e.gaps[k].comment || e.gaps[k].frozen {
			return false
		}
	}
	return len(e.items(o)) > 0
}

// itemGapsFree reports whether the list opened at o holds items and no
// comment or frozen text before them or its closing bracket: the gaps a
// split writes. Comments nested in its items do not matter.
func (e *engine) itemGapsFree(o int) bool {
	its := e.items(o)
	if len(its) == 0 || e.frozenUnit(o) || e.inRegions(e.noWrap, e.toks[e.sig[o]].Start) {
		return false
	}
	for _, k := range append(its, e.match[o]) {
		if e.gaps[k].comment || e.gaps[k].frozen {
			return false
		}
	}
	return true
}

// split puts every item of the list opened at o, and its closing bracket,
// on a line of its own.
func (e *engine) split(o int, rule string) bool {
	changed := false
	for _, it := range append(e.items(o), e.match[o]) {
		if e.leadBreaks(&e.gaps[it]) == 0 {
			e.setNL(it, 1, rule)
			changed = true
		}
	}
	return changed
}

// partlySplit reports whether some item of the list at o starts a line
// while the list is not one item per line.
func (e *engine) partlySplit(o int) bool {
	its := e.items(o)
	broken, all := false, true
	for _, it := range append(its, e.match[o]) {
		if e.leadBreaks(&e.gaps[it]) > 0 {
			broken = true
		} else {
			all = false
		}
	}
	for _, k := range e.armConditions(o) {
		if e.leadBreaks(&e.gaps[k]) > 0 {
			broken = true // an arm split between its conditions
		}
	}
	return broken && !all
}

// countSplits reports whether a setting splits lists by their item count.
func (e *engine) countSplits() bool {
	return e.s.MaxArrayItemsOnLine > 0 || e.s.MaxArgumentsOnLine > 0 || e.s.MaxParametersOnLine > 0 ||
		e.s.MaxMatchArmsOnLine > 0 || e.s.PromotedParameterLine
}

// forcedSplit returns the setting that requires the list opened at o to be
// written one item per line whatever its width, if any.
func (e *engine) forcedSplit(o int) string {
	kind, _ := e.listKind(o)
	limit, rule := 0, ""
	switch kind {
	case "arrays":
		limit, rule = e.s.MaxArrayItemsOnLine, "max_array_items_on_line"
	case "arguments":
		if e.callOf == nil || !slices.Contains(e.s.MaxArgumentsScope, e.callOf[e.sig[o]].String()) {
			return ""
		}
		limit, rule = e.s.MaxArgumentsOnLine, "max_arguments_on_line"
	case "match":
		limit, rule = e.s.MaxMatchArmsOnLine, "max_match_arms_on_line"
	case "parameters":
		if e.arrowParams(o) {
			return ""
		}
		if e.promoted != nil && e.promoted[e.sig[o]] {
			return "promoted_parameter_line"
		}
		limit, rule = e.s.MaxParametersOnLine, "max_parameters_on_line"
	}
	if limit > 0 && len(e.items(o)) > limit {
		return rule
	}
	return ""
}

// arrowParams reports whether the parenthesis o opens the parameters of an
// arrow function: fn ( or fn & (.
func (e *engine) arrowParams(o int) bool {
	k := o - 1
	if e.kind(k) == syntax.TAmpersand {
		k--
	}
	return e.role[e.sig[k]] == roleArrowKeyword
}

// wrapPartial normalizes lists split over several lines to one item per line.
func (e *engine) wrapPartial() {
	counts := e.countSplits()
	if e.s.Wrap != "long" && !e.s.SplitMultilineArrays && !counts {
		return
	}
	if counts {
		// Before the other splits, which look at the lines lists span.
		for o := range e.sig {
			if opener(e.kind(o)) && e.itemGapsFree(o) {
				if rule := e.forcedSplit(o); rule != "" {
					e.split(o, rule)
				}
			}
		}
	}
	for o := range e.sig {
		switch {
		case e.kind(o) == syntax.TLParen && e.br[e.sig[o]] == brControl:
			if e.s.Wrap == "long" {
				e.splitControl(o)
			}
		case !opener(e.kind(o)):
		case e.s.Wrap == "long" && e.splittable(o) && e.partlySplit(o):
			e.split(o, "wrap")
		case e.s.SplitMultilineArrays && (e.br[e.sig[o]] == brArray || e.br[e.sig[o]] == brShortArray) && e.itemGapsFree(o) && !e.oneLine(o, e.match[o]):
			e.split(o, "split_multiline_arrays")
		}
	}
}

// splitControl gives a condition split over several lines lines of its
// own: the first after the opening parenthesis, the closing one alone.
func (e *engine) splitControl(o int) {
	c := e.match[o]
	broken := false
	for k := o + 1; k <= c; k++ {
		if e.gaps[k].comment || e.gaps[k].frozen {
			return
		}
		if opener(e.kind(k)) && e.match[k] > k {
			k = e.match[k] // inner brackets may span lines
			continue
		}
		broken = broken || e.leadBreaks(&e.gaps[k]) > 0
	}
	if !broken || c <= o+1 {
		return
	}
	e.setNL(o+1, 1, "wrap")
	e.setNL(c, 1, "wrap")
}

// width returns the display width of s.
func textWidth(s string, tab int) int {
	w := 0
	for _, r := range s {
		if r == '\t' {
			w += tab - w%max(tab, 1)
			continue
		}
		w++
	}
	if w == 0 {
		return utf8.RuneCountInString(s)
	}
	return w
}

// longLines returns, for each output line wider than the line length, the
// first unit on it.
func (e *engine) longLines(out []byte) []int {
	limit := e.s.LineLength
	var firsts []int
	k := 0
	start := 0
	for i := 0; i <= len(out); i++ {
		if i < len(out) && out[i] != '\n' {
			continue
		}
		line := string(out[start:i])
		line = strings.TrimRight(line, "\r")
		for k < len(e.sig) && e.outPos[k] < start {
			k++
		}
		if textWidth(line, e.s.TabWidth) > limit && k < len(e.sig) && e.outPos[k] < i && !e.inHeredocLine(k, start) {
			firsts = append(firsts, k)
		}
		start = i + 1
	}
	return firsts
}

// inHeredocLine reports whether the line starting at output offset start
// begins inside a string unit.
func (e *engine) inHeredocLine(k, start int) bool {
	return k > 0 && e.outPos[k-1] < start && e.outPos[k-1]+len(e.text[k-1]) > start
}

// lineUnits returns the units on the output line of unit first, which
// ends at a line break or inside a multi-line string.
func (e *engine) lineUnits(first int) []int {
	out := []int{first}
	for k := first + 1; k < len(e.sig) && !e.startsLine(k) && !strings.ContainsAny(e.text[k-1], "\n\r"); k++ {
		out = append(out, k)
	}
	return out
}

// wrapLong splits lists on lines exceeding the line length, outermost
// first, and reports whether anything changed.
func (e *engine) wrapLong(out []byte) bool {
	changed := false
	for _, first := range e.longLines(out) {
		units := e.lineUnits(first)
		// The widest list on the line shortens it most; a short one, such
		// as the single argument of isset(), hardly helps.
		best, width := -1, 0
		for _, k := range units {
			if e.kind(k) == syntax.TLParen && e.br[e.sig[k]] == brControl && e.splitCondition(k) {
				best = -2
				break
			}
			if opener(e.kind(k)) && e.splittable(k) && !e.alreadySplit(k) {
				if w := e.outPos[e.match[k]] - e.outPos[k]; w > width {
					best, width = k, w
				}
			}
		}
		switch {
		case best == -2:
			changed = true
		case best >= 0 && e.split(best, "wrap"):
			changed = true
		}
	}
	return changed
}

// alreadySplit reports whether every item of the list at o starts a line.
func (e *engine) alreadySplit(o int) bool {
	for _, it := range append(e.items(o), e.match[o]) {
		if e.leadBreaks(&e.gaps[it]) == 0 {
			return false
		}
	}
	return true
}

// splitCondition puts a condition of boolean operands on lines of its own,
// one operand per line, operators first.
func (e *engine) splitCondition(o int) bool {
	c := e.match[o]
	var ops []int
	for k := o + 1; k < c; k++ {
		if e.gaps[k].comment || e.gaps[k].frozen {
			return false
		}
		switch kd := e.kind(k); {
		case opener(kd) && e.match[k] > k:
			k = e.match[k]
		case e.role[e.sig[k]] == roleBoolean:
			ops = append(ops, k)
		}
	}
	if len(ops) == 0 || e.leadBreaks(&e.gaps[o+1]) > 0 {
		return false
	}
	e.setNL(o+1, 1, "wrap")
	for _, op := range ops {
		e.setNL(op, 1, "wrap")
		e.setNL(op+1, 0, "wrap")
		e.gaps[op+1].sp = -1
	}
	e.setNL(c, 1, "wrap")
	return true
}

// joinFitting writes a list split one item per line on one line when it
// fits within the line length.
func (e *engine) joinFitting(out []byte) bool {
	changed := false
	for o := range e.sig {
		if opener(e.kind(o)) && e.alreadySplit(o) {
			changed = e.joinList(o, o, out, "join_fitting_lists") || changed
		}
	}
	return changed
}

// joinList writes the list opened at o on one line when it fits, holds no
// comment and no line break of its own, and reports whether it did.
func (e *engine) joinList(o, lead int, out []byte, rule string) bool {
	if !e.splittable(o) || e.countSplits() && e.forcedSplit(o) != "" {
		return false
	}
	c := e.match[o]
	its := append(append(e.items(o), c), e.armConditions(o)...)
	if lead < o {
		its = append(its, o) // o goes on the line of lead too
	}
	for k := o + 1; k < c; k++ {
		if e.startsLine(k) && !slices.Contains(its, k) {
			return false // a nested line break
		}
	}
	trailing := -1
	if e.kind(c-1) == syntax.TComma {
		trailing = c - 1
	}
	if e.joinedWidth(lead, c, trailing, out) > e.s.LineLength {
		return false
	}
	return e.join(its, trailing, rule)
}

// anonClassParen reports whether the parenthesis k opens the arguments of
// an anonymous class: new, attributes and readonly may come before class.
func (e *engine) anonClassParen(k int) bool {
	if e.kind(k-1) != syntax.TClass {
		return false
	}
	for j := k - 2; ; j-- { // stops at the opening tag at the latest
		switch kd := e.kind(j); {
		case kd == syntax.TReadonly:
		case closer(kd) && e.match[j] >= 0 && e.kind(e.match[j]) == syntax.TAttribute:
			j = e.match[j]
		default:
			return kd == syntax.TNew
		}
	}
}

// join puts units on the line before them, removing the unit drop when it
// is not negative, and reports whether anything changed.
func (e *engine) join(units []int, drop int, rule string) bool {
	changed := false
	for _, it := range units {
		if e.startsLine(it) {
			e.setNL(it, 0, rule)
			e.gaps[it].sp = -1
			changed = true
		}
	}
	if drop >= 0 && !e.deleted[drop] {
		e.remove(drop, rule)
		e.gaps[drop+1].drop = false // the space before the closing bracket follows the spacing rules
	}
	return changed
}

// classDefinitions writes the extends or implements list and the
// arguments of an anonymous class on the line of their class, when it fits.
func (e *engine) classDefinitions(out []byte) bool {
	changed := false
	for k := range e.sig {
		switch kd := e.kind(k); {
		case kd == syntax.TImplements || kd == syntax.TExtends:
			last := k + 1
			for last+1 < len(e.sig) && (e.kind(last+1) == syntax.TComma || e.kind(last+1) != syntax.TLBrace && e.kind(last) == syntax.TComma) {
				last++
			}
			if e.commentIn(k, last) || e.joinedWidth(k-1, last, -1, out) > e.s.LineLength {
				continue
			}
			changed = e.join(e.span(k, last), -1, "single_line_class_definition") || changed
		case kd == syntax.TLParen && e.anonClassParen(k) && !e.gaps[k].comment:
			changed = e.joinList(k, k-1, out, "single_line_class_definition") || changed
		}
	}
	return changed
}

// hasClassDefinition reports whether the file holds extends, implements or
// the arguments of an anonymous class, which single_line_class_definition
// lays out.
func (e *engine) hasClassDefinition() bool {
	for k := range e.sig {
		if kd := e.kind(k); kd == syntax.TImplements || kd == syntax.TExtends || kd == syntax.TLParen && e.anonClassParen(k) {
			return true
		}
	}
	return false
}

// commentIn reports whether a gap before units a to b holds a comment.
func (e *engine) commentIn(a, b int) bool {
	for k := a; k <= b; k++ {
		if e.gaps[k].comment || e.gaps[k].frozen {
			return true
		}
	}
	return false
}

// span returns the units a to b.
func (e *engine) span(a, b int) []int {
	out := make([]int, 0, b-a+1)
	for k := a; k <= b; k++ {
		out = append(out, k)
	}
	return out
}

// joinedWidth estimates the width of the line holding o once the units up
// to c are joined, without the unit skip.
func (e *engine) joinedWidth(o, c, skip int, out []byte) int {
	lineStart := e.outPos[o]
	for lineStart > 0 && out[lineStart-1] != '\n' {
		lineStart--
	}
	w := textWidth(string(out[lineStart:e.outPos[o]]), e.s.TabWidth) + len(e.text[o])
	for k := o + 1; k <= c; k++ {
		if k == skip {
			continue
		}
		sp, _ := e.spacing(k-1, k)
		w += max(sp, 0) + utf8.RuneCountInString(e.text[k])
	}
	for k := c + 1; k < len(e.sig) && !e.startsLine(k); k++ {
		sp, _ := e.spacing(k-1, k)
		w += max(sp, 0) + utf8.RuneCountInString(e.text[k])
	}
	return w
}

// layout wraps long lines and joins fitting lists, rendering the file to
// measure lines after each round. The last rendering is kept: a step that
// changes anything after it drops it.
func (e *engine) layout() {
	if e.s.Wrap == "long" && e.s.LineLength > 0 {
		for range 8 {
			e.trailingCommas()
			if !e.wrapLong(e.render()) {
				break
			}
			e.rendered = nil
			e.signatureBraces()
			e.indentation()
		}
	}
	if e.s.ParameterAttributeLine && e.parameterAttributes() {
		e.rendered = nil
		e.indentation()
	}
	if e.s.SingleLineClassDefinition && e.hasClassDefinition() {
		if e.classDefinitions(e.render()) {
			e.rendered = nil
			e.indentation()
		}
	}
	if e.s.JoinFittingLists && e.s.LineLength > 0 {
		for range 8 { // joining an inner list can make the outer one fit
			if !e.joinFitting(e.render()) {
				break
			}
			e.rendered = nil
			e.indentation()
		}
	}
}

// longLineReports reports the lines still wider than the line length.
func (e *engine) longLineReports(out []byte) []Change {
	if !e.s.ReportLongLines || e.template || e.s.LineLength <= 0 {
		return nil
	}
	var reports []Change
	for _, k := range e.longLines(out) {
		off := e.toks[e.sig[k]].Start
		reports = append(reports, Change{Rule: "line_length", Start: off, End: off, Report: true})
	}
	return reports
}

// signatureBraces places the opening brace of functions again once their
// signature may have been split.
func (e *engine) signatureBraces() {
	if e.s.FunctionBrace == "keep" {
		return
	}
	for k := range e.sig {
		if e.kind(k) != syntax.TLBrace || e.br[e.sig[k]] != brFunction || e.gaps[k].comment || e.match[k] == k+1 && !e.gaps[k+1].comment && e.s.EmptyBody == "inline" {
			continue
		}
		switch {
		case e.multilineSignature(k):
			e.setNL(k, 0, "function_brace")
		case e.s.FunctionBrace == "next_line":
			e.setNL(k, 1, "function_brace")
		}
	}
}

// parameterAttributes puts each attribute of a parameter on a line of its
// own in parameter lists written one parameter per line.
func (e *engine) parameterAttributes() bool {
	changed := false
	for o := range e.sig {
		if e.kind(o) != syntax.TLParen || e.br[e.sig[o]] != brParams || e.match[o] <= o+1 || !e.alreadySplit(o) {
			continue
		}
		for k := o + 1; k < e.match[o]; k++ {
			if e.role[e.sig[k]] == roleAttrClose && !e.gaps[k+1].comment && e.leadBreaks(&e.gaps[k+1]) == 0 {
				e.setNL(k+1, 1, "parameter_attribute_line")
				changed = true
			}
		}
	}
	return changed
}
