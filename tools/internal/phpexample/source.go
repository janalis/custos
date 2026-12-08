// Package phpexample applies the Symfony presentation style to documented PHP.
// It never changes runtime fixtures or enables risky formatting rewrites.
package phpexample

import (
	"bytes"
	"sort"

	"github.com/janalis/custos/internal/format"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// Source formats an executable example and remaps byte ranges to its output.
// Fragments get a temporary opening tag; malformed examples remain verbatim.
func Source(src []byte, php phpversion.Version, ranges []syntax.Span) ([]byte, []syntax.Span) {
	return source(src, php, ranges, len(ranges) > 0)
}

// Layout applies the Symfony layout to src but keeps its constructs (token
// spellings, array syntax, imports, visibility), as for a Before example: a
// quick-fix result must show the code the fix writes.
func Layout(src []byte, php phpversion.Version) []byte {
	out, _ := source(src, php, nil, true)
	return out
}

func source(src []byte, php phpversion.Version, ranges []syntax.Span, before bool) ([]byte, []syntax.Span) {
	if len(bytes.TrimSpace(src)) == 0 {
		return src, append([]syntax.Span(nil), ranges...)
	}
	if php == 0 {
		php = phpversion.Max
	}
	prefix := 0
	working := src
	if !bytes.HasPrefix(bytes.TrimSpace(src), []byte("<?")) {
		working = append([]byte("<?php\n"), src...)
		prefix = 6
	}
	settings, _ := format.Resolve("symfony", false)
	if before {
		preserveConstructs(&settings.Settings)
	}
	result := format.Source("documentation.php", working, format.Options{Settings: &settings.Settings, PHP: php})
	if result.Skipped != "" {
		return src, append([]syntax.Span(nil), ranges...)
	}
	output := result.Output
	clip := 0
	if prefix != 0 {
		clip = bytes.IndexByte(output, '\n') + 1
		for clip < len(output) && output[clip] == '\n' {
			clip++
		}
	}
	changes := append([]format.Change(nil), result.Changes...)
	sort.SliceStable(changes, func(i, j int) bool { return changes[i].Start < changes[j].Start })
	mapped := make([]syntax.Span, len(ranges))
	for i, span := range ranges {
		original := syntax.Span{Start: span.Start + uint32(prefix), End: span.End + uint32(prefix)}
		start := position(int(original.Start), true, changes)
		end := position(int(original.End), false, changes)
		if span.Start == span.End {
			end = start
		}
		selected := syntax.Span{Start: uint32(clamp(start, len(output))), End: uint32(clamp(end, len(output)))}

		mapped[i] = syntax.Span{Start: uint32(clamp(int(selected.Start)-clip, len(output)-clip)), End: uint32(clamp(int(selected.End)-clip, len(output)-clip))}
	}
	return output[clip:], mapped
}

func clamp(n, max int) int {
	if n < 0 {
		return 0
	}
	if n > max {
		return max
	}
	return n
}

func position(offset int, right bool, changes []format.Change) int {
	delta := 0
	for _, change := range changes {
		if change.Report {
			continue
		}
		start, end := int(change.Start), int(change.End)
		if offset < start {
			break
		}
		if start == end {
			if offset > start || right {
				delta += len(change.New)
			}
			continue
		}
		if offset >= end {
			delta += len(change.New) - (end - start)
			continue
		}
		if offset == start || !right {
			return start + delta
		}
		return start + delta + len(change.New)
	}
	return offset + delta
}

// Lines describes the lines touched by an exclusive byte range.
func Lines(src []byte, span syntax.Span) (int, int) {
	start := clamp(int(span.Start), len(src))
	end := clamp(int(span.End), len(src))
	if end > start {
		end--
	}
	return bytes.Count(src[:start], []byte("\n")) + 1, bytes.Count(src[:end], []byte("\n")) + 1
}

// Version chooses a declared target without upgrading examples of older syntax.
func Version(min, max string) phpversion.Version {
	for _, value := range []string{min, max} {
		if value != "" {
			if parsed, err := phpversion.Parse(value); err == nil {
				return parsed
			}
		}
	}
	return phpversion.Max
}

// Before examples must still demonstrate their diagnostic. Keep Symfony layout
// while retaining original syntax, token spellings, imports, and visibility.
func preserveConstructs(s *format.Settings) {
	s.RemoveBOM = false
	s.ClosingTag = "keep"
	s.KeywordCase, s.ConstantCase, s.TypeCase, s.MagicConstantCase = "keep", "keep", "keep", "keep"
	s.ShortCast = false
	s.TrailingComma = nil
	s.SingleLineTrailingComma = true
	s.ArraySyntax, s.ListSyntax = "keep", "keep"
	s.ElseIf = false
	s.NewParentheses = "keep"
	s.StandardizeNotEquals = false
	s.HashComment = false
	s.ImportOrder, s.ImportGroups = "none", "none"
	s.NoLeadingImportSlash = false
	s.SingleImportPerStatement, s.SingleTraitPerStatement = false, false
	s.Visibility = "keep"
	s.NullTypeLast = false
	s.CommentSpacing = false
}
