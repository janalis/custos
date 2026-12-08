package phpexample

import (
	"bytes"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

var highlights = regexp.MustCompile(`\{([0-9, -]+)\}`)

// Markdown formats PHP fences while preserving intentional before-examples.
// Before and After fix fences keep their constructs: they show the code a
// rule reports and the code its quick-fix writes.
// A preceding custos-example: preserve comment opts out one fence. A preceding
// custos-example: php=5.3 comment selects the syntax target for one fence.
func Markdown(src []byte, php phpversion.Version) []byte {
	lines := strings.SplitAfter(string(src), "\n")
	var out strings.Builder
	preserve := false
	target := php
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "<!-- custos-example: preserve -->" {
			preserve = true
		}
		if strings.HasPrefix(trimmed, "<!-- custos-example: php=") && strings.HasSuffix(trimmed, " -->") {
			value := strings.TrimSuffix(strings.TrimPrefix(trimmed, "<!-- custos-example: php="), " -->")
			if parsed, err := phpversion.Parse(value); err == nil {
				target = parsed
			}
		}

		indent, marker, info, isFence := fence(line)
		if !isFence {
			out.WriteString(line)
			continue
		}
		end := i + 1
		for end < len(lines) {
			closing := strings.TrimSpace(lines[end])
			if len(closing) >= len(marker) && strings.Trim(closing, string(marker[0])) == "" {
				break
			}
			end++
		}
		if end == len(lines) {
			out.WriteString(strings.Join(lines[i:], ""))
			break
		}
		phpFence := len(info) >= 3 && strings.EqualFold(info[:3], "php") && (len(info) == 3 || info[3] == ' ' || info[3] == '{')
		if !phpFence {
			out.WriteString(strings.Join(lines[i:end+1], ""))
			i = end
			preserve = false
			target = php
			continue
		}

		var body strings.Builder
		for _, part := range lines[i+1 : end] {
			body.WriteString(strings.TrimPrefix(part, indent))
		}
		raw := []byte(body.String())
		formatted := raw
		fence := line
		if !preserve {
			ranges, valid := highlightRanges(raw, line)
			if valid {
				var mapped []syntax.Span
				formatted, mapped = source(raw, target, ranges, len(ranges) > 0 || strings.Contains(info, "[Before]") || strings.Contains(info, "[After fix]"))
				if len(mapped) > 0 {
					fence = highlights.ReplaceAllString(line, lineMarks(formatted, mapped))
				}
			}
		}
		out.WriteString(fence)
		if bytes.Equal(formatted, raw) {
			for _, part := range lines[i+1 : end] {
				out.WriteString(part)
			}
		} else {
			for _, part := range strings.SplitAfter(string(formatted), "\n") {
				if part != "" {
					if part != "\n" {
						out.WriteString(indent)
					}
					out.WriteString(part)
				}
			}
		}
		out.WriteString(lines[end])
		i = end
		preserve = false
		target = php
	}
	return []byte(out.String())
}

func highlightRanges(src []byte, fence string) ([]syntax.Span, bool) {
	match := highlights.FindStringSubmatch(fence)
	if match == nil {
		return nil, true
	}
	starts := []int{0}
	for i, c := range src {
		if c == '\n' {
			starts = append(starts, i+1)
		}
	}
	ranges := []syntax.Span{}
	for _, piece := range strings.Split(match[1], ",") {
		bounds := strings.Split(strings.TrimSpace(piece), "-")
		first, err := strconv.Atoi(bounds[0])
		if err != nil || first < 1 || first > len(starts) || len(bounds) > 2 {
			return nil, false
		}
		last := first
		if len(bounds) == 2 {
			last, err = strconv.Atoi(bounds[1])
			if err != nil || last < first || last > len(starts) {
				return nil, false
			}
		}
		end := len(src)
		if last < len(starts) {
			end = starts[last] - 1
		}
		ranges = append(ranges, syntax.Span{Start: uint32(starts[first-1]), End: uint32(end)})
	}
	return ranges, true
}

func lineMarks(src []byte, ranges []syntax.Span) string {
	seen := map[int]bool{}
	for _, span := range ranges {
		first, last := Lines(src, span)
		for line := first; line <= last; line++ {
			seen[line] = true
		}
	}
	values := make([]int, 0, len(seen))
	for value := range seen {
		values = append(values, value)
	}
	sort.Ints(values)
	marks := make([]string, len(values))
	for i, value := range values {
		marks[i] = fmt.Sprint(value)
	}
	return "{" + strings.Join(marks, ",") + "}"
}

func fence(line string) (string, string, string, bool) {
	left := strings.TrimLeft(line, " \t")
	if len(left) < 3 || left[0] != '`' && left[0] != '~' {
		return "", "", "", false
	}
	count := 0
	for count < len(left) && left[count] == left[0] {
		count++
	}
	if count < 3 {
		return "", "", "", false
	}
	return line[:len(line)-len(left)], left[:count], strings.TrimSpace(left[count:]), true
}
