// Package diff renders unified line diffs (Myers algorithm).
package diff

import (
	"fmt"
	"strings"
)

type opKind byte

const (
	opEqual opKind = ' '
	opDel   opKind = '-'
	opIns   opKind = '+'
)

type op struct {
	kind opKind
	a, b int // line indexes in a / b
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	lines := strings.SplitAfter(s, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// maxEditLines bounds the lines an edit script adds and removes one by one,
// whose search keeps memory growing with their square: past it, everything
// between the first and the last difference is one replacement.
const maxEditLines = 4000

// reached holds, for a step d of the search, the lines of a consumed on each
// diagonal the step before could end on: -(d-1), -(d-3), …, d-1.
type reached []int32

// at returns the lines of a consumed on diagonal k.
func (r reached) at(k int) int { return int(r[(k+len(r)-1)/2]) }

// script computes an edit script with the Myers O(ND) algorithm.
func script(a, b []string) []op {
	n, m := len(a), len(b)
	// The path reaches (n, m) by d = n+m at the latest.
	limit := min(n+m, maxEditLines)
	v := make([]int, 2*limit+3)
	var trace []reached
	off := limit + 1
	for d := 0; d <= limit; d++ {
		before := make(reached, d)
		for i := range before {
			before[i] = int32(v[off-(d-1)+2*i])
		}
		trace = append(trace, before)
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[off+k-1] < v[off+k+1]) {
				x = v[off+k+1]
			} else {
				x = v[off+k-1] + 1
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[off+k] = x
			if x >= n && y >= m {
				return backtrack(trace, a, b, d, k)
			}
		}
	}
	return replacement(a, b)
}

// replacement is the script replacing everything between the first and the
// last difference of a and b.
func replacement(a, b []string) []op {
	shorter := min(len(a), len(b))
	head := 0
	for head < shorter && a[head] == b[head] {
		head++
	}
	tail := 0
	for tail < shorter-head && a[len(a)-1-tail] == b[len(b)-1-tail] {
		tail++
	}
	var ops []op
	for i := range head {
		ops = append(ops, op{opEqual, i, i})
	}
	for i := head; i < len(a)-tail; i++ {
		ops = append(ops, op{opDel, i, head})
	}
	for j := head; j < len(b)-tail; j++ {
		ops = append(ops, op{opIns, len(a) - tail, j})
	}
	for i := tail; i > 0; i-- {
		ops = append(ops, op{opEqual, len(a) - i, len(b) - i})
	}
	return ops
}

func backtrack(trace []reached, a, b []string, d, k int) []op {
	x, y := len(a), len(b)
	var ops []op
	for ; d > 0; d-- {
		v := trace[d]
		var prevK int
		if k == -d || (k != d && v.at(k-1) < v.at(k+1)) {
			prevK = k + 1
		} else {
			prevK = k - 1
		}
		prevX := v.at(prevK)
		prevY := prevX - prevK
		for x > prevX && y > prevY {
			x--
			y--
			ops = append(ops, op{opEqual, x, y})
		}
		if x == prevX {
			y--
			ops = append(ops, op{opIns, x, y})
		} else {
			x--
			ops = append(ops, op{opDel, x, y})
		}
		k = prevK
	}
	for x > 0 && y > 0 {
		x--
		y--
		ops = append(ops, op{opEqual, x, y})
	}
	for i, j := 0, len(ops)-1; i < j; i, j = i+1, j-1 {
		ops[i], ops[j] = ops[j], ops[i]
	}
	return ops
}

// Unified returns a unified diff of old and new (empty when equal).
func Unified(path, oldText, newText string, context int) string {
	if oldText == newText {
		return ""
	}
	a, b := splitLines(oldText), splitLines(newText)
	ops := script(a, b)
	var sb strings.Builder
	path = strings.TrimLeft(path, "/") // absolute paths: `a/tmp/x`, not `a//tmp/x`
	fmt.Fprintf(&sb, "--- a/%s\n+++ b/%s\n", path, path)
	for i := 0; i < len(ops); {
		if ops[i].kind == opEqual {
			i++
			continue
		}
		// Hunk: extend backwards/forwards by context.
		start := i - context
		if start < 0 {
			start = 0
		}
		end := i
		for end < len(ops) {
			if ops[end].kind != opEqual {
				end++
				continue
			}
			j := end
			for j < len(ops) && ops[j].kind == opEqual {
				j++
			}
			if j == len(ops) || j-end > 2*context {
				end += min(context, j-end)
				break
			}
			end = j
		}
		aStart, bStart, aLen, bLen := -1, -1, 0, 0
		for _, o := range ops[start:end] {
			if aStart < 0 {
				aStart, bStart = o.a, o.b
			}
			if o.kind != opIns {
				aLen++
			}
			if o.kind != opDel {
				bLen++
			}
		}
		fmt.Fprintf(&sb, "@@ -%d,%d +%d,%d @@\n", hunkStart(aStart, aLen), aLen, hunkStart(bStart, bLen), bLen)
		for _, o := range ops[start:end] {
			line := ""
			switch o.kind {
			case opDel, opEqual:
				line = a[o.a]
			case opIns:
				line = b[o.b]
			}
			sb.WriteByte(byte(o.kind))
			sb.WriteString(line)
			if !strings.HasSuffix(line, "\n") {
				sb.WriteString("\n\\ No newline at end of file\n")
			}
		}
		i = end
	}
	return sb.String()
}

// hunkStart is the 1-based start line of a hunk range; an empty range names
// the line after which it applies (0 at the start of the file), as diff -u.
func hunkStart(start, n int) int {
	if n == 0 {
		return start
	}
	return start + 1
}

// Edit replaces the bytes [Start, End) of the old text with Text.
type Edit struct {
	Start, End int
	Text       string
}

// Edits returns the line-granular replacements that turn oldText into
// newText, in order and without overlap (none when equal). More than
// maxEditLines lines left between the common head and tail become one.
func Edits(oldText, newText string) []Edit {
	a, b := splitLines(oldText), splitLines(newText)
	offset := 0
	for len(a) > 0 && len(b) > 0 && a[0] == b[0] {
		offset += len(a[0])
		a, b = a[1:], b[1:]
	}
	for len(a) > 0 && len(b) > 0 && a[len(a)-1] == b[len(b)-1] {
		a, b = a[:len(a)-1], b[:len(b)-1]
	}
	if len(a)+len(b) == 0 {
		return nil
	}
	if len(a)+len(b) > maxEditLines {
		return []Edit{{Start: offset, End: offset + len(strings.Join(a, "")), Text: strings.Join(b, "")}}
	}
	var out []Edit
	open := false
	for _, o := range script(a, b) {
		if o.kind == opEqual {
			offset += len(a[o.a])
			open = false
			continue
		}
		if !open {
			out = append(out, Edit{Start: offset, End: offset})
			open = true
		}
		e := &out[len(out)-1]
		if o.kind == opDel {
			offset += len(a[o.a])
			e.End = offset
		} else {
			e.Text += b[o.b]
		}
	}
	return out
}
