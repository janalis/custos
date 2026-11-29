// Package regexcost recognizes bounded, engine-independent regex cost motifs.
package regexcost

import "strings"

type atom struct {
	class    byte
	repeated bool
}

// RestartOverlap proves a narrow unanchored greedy-run/overlap/rejection motif.
// False includes unsupported syntax; it never asserts a general regex bound.
func RestartOverlap(pattern string) bool {
	if len(pattern) < 3 || len(pattern) > 4096 {
		return false
	}
	delimiter := pattern[0]
	if !strings.ContainsRune("/~#%!;", rune(delimiter)) {
		return false
	}
	end := strings.LastIndexByte(pattern[1:], delimiter) + 1
	if end <= 1 {
		return false
	}
	flags := pattern[end+1:]
	if flags != "" && flags != "u" {
		return false
	}
	p := parser{text: pattern[1:end], unicode: flags == "u"}
	atoms, ok := p.sequence(0)
	if !ok || p.at != len(p.text) {
		return false
	}
	if len(atoms) >= 3 {
		a, b, c := atoms[0], atoms[1], atoms[2]
		return a.repeated && !b.repeated && !c.repeated && overlap(a.class, b.class) && !overlap(a.class, c.class)
	}
	return false
}

type parser struct {
	text    string
	at      int
	unicode bool
	count   int
}

func (p *parser) sequence(depth int) ([]atom, bool) {
	if depth > 8 {
		return nil, false
	}
	var out []atom
	for p.at < len(p.text) && p.text[p.at] != ')' {
		var chunk []atom
		if p.text[p.at] == '(' {
			p.at++
			if strings.HasPrefix(p.text[p.at:], "?:") {
				p.at += 2
			}
			var ok bool
			chunk, ok = p.sequence(depth + 1)
			if !ok || p.at >= len(p.text) || p.text[p.at] != ')' || len(chunk) == 0 {
				return nil, false
			}
			p.at++
		} else {
			class, ok := p.character()
			if !ok {
				return nil, false
			}
			chunk = []atom{{class: class}}
		}
		if p.at < len(p.text) && p.text[p.at] == '+' {
			if len(chunk) != 1 || chunk[0].repeated {
				return nil, false
			}
			chunk[0].repeated = true
			p.at++
			if p.at < len(p.text) && (p.text[p.at] == '+' || p.text[p.at] == '?') {
				return nil, false
			}
		}
		out = append(out, chunk...)
		p.count++
		if p.count > 128 {
			return nil, false
		}
	}
	return out, true
}

func (p *parser) character() (byte, bool) {
	tail := p.text[p.at:]
	for _, c := range []struct {
		text    string
		class   byte
		unicode bool
	}{{"[A-Z]", 1, false}, {"[a-z]", 2, false}, {`\p{Lu}`, 1, true}, {`\p{Ll}`, 2, true}} {
		if strings.HasPrefix(tail, c.text) {
			if c.unicode && !p.unicode {
				return 0, false
			}
			p.at += len(c.text)
			return c.class, true
		}
	}
	b := p.text[p.at]
	if b >= 'A' && b <= 'Z' {
		p.at++
		return b, true
	}
	if b >= 'a' && b <= 'z' {
		p.at++
		return b, true
	}
	return 0, false
}

func overlap(a, b byte) bool {
	if a == 1 {
		return b == 1 || (b >= 'A' && b <= 'Z')
	}
	if a == 2 {
		return b == 2 || (b >= 'a' && b <= 'z')
	}
	if b == 1 || b == 2 {
		return overlap(b, a)
	}
	return a == b
}
