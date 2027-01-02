package infer

import (
	"strconv"
	"strings"
)

// Conversion characters of each family; printf gained `h`/`H` in PHP 8.0.
const (
	printfConversions = "sducoxXbgGeEfF"
	scanfConversions  = "ndDiouxXfeEgsc"
)

// ArgumentFormat is what a format of the printf or scanf family asks of
// the arguments that follow it.
type ArgumentFormat struct {
	// sequential counts the arguments taken in order, highest is the
	// highest `N$` number.
	sequential, highest int
	// conversions holds the conversion letters of a printf format.
	conversions []byte
}

// Arguments returns how many arguments the format needs.
func (f ArgumentFormat) Arguments() int { return max(f.sequential, f.highest) }

// Numeric reports whether a printf format writes nothing of its arguments
// but numbers: no `%s`, and no `%c`, which writes any byte.
func (f ArgumentFormat) Numeric() bool {
	return !strings.ContainsAny(string(f.conversions), "sc")
}

// ParsePrintf parses a format of sprintf() and its family; php8 enables
// the additions of PHP 8.0. ok is false when a `%` starts no valid
// specification.
func ParsePrintf(format string, php8 bool) (_ ArgumentFormat, ok bool) {
	c := formatCursor{s: strings.ReplaceAll(format, "%%", "")}
	ok = c.printf(php8)
	return ArgumentFormat{c.plain, c.maxArg, c.conversions}, ok
}

// ParseScanf parses a format of sscanf() and fscanf(); ok is false when a
// `%` starts no valid specification.
func ParseScanf(format string) (_ ArgumentFormat, ok bool) {
	c := formatCursor{s: format}
	ok = c.scanf()
	return ArgumentFormat{sequential: c.plain, highest: c.maxArg}, ok
}

// formatCursor walks a format string and counts the arguments its
// conversions consume: plain sequential ones and the highest `N$` number.
// It collects the conversion letters of printf formats.
type formatCursor struct {
	s             string
	i             int
	plain, maxArg int
	conversions   []byte
}

// peek returns the byte under the cursor, 0 at the end of the format.
func (c *formatCursor) peek() byte {
	if c.i < len(c.s) {
		return c.s[c.i]
	}
	return 0
}

func (c *formatCursor) digits() {
	for b := c.peek(); b >= '0' && b <= '9'; b = c.peek() {
		c.i++
	}
}

// argnum consumes an `N$` argument number and records it; without one the
// cursor does not move.
func (c *formatCursor) argnum() bool {
	start := c.i
	c.digits()
	if c.i == start || c.peek() != '$' {
		c.i = start
		return false
	}
	if k, err := strconv.Atoi(c.s[start:c.i]); err == nil && k > c.maxArg {
		c.maxArg = k
	}
	c.i++
	return true
}

// amount consumes a printf width or precision: digits or, when star is
// set, `*` / `*N$`, which reads the amount from an argument.
func (c *formatCursor) amount(star bool) {
	if !star || c.peek() != '*' {
		c.digits()
		return
	}
	c.i++
	if !c.argnum() {
		c.plain++
	}
}

// printf applies the printf-family grammar to a format whose `%%`
// are already removed; false means a `%` starts no valid specification.
func (c *formatCursor) printf(php8 bool) bool {
	conversions := printfConversions
	if php8 {
		conversions += "hH"
	}
	for ; c.i < len(c.s); c.i++ {
		if c.s[c.i] != '%' {
			continue
		}
		c.i++
		positional := c.argnum()
		for flags := true; flags; {
			switch c.peek() {
			case ' ', '0', '-', '+':
				c.i++
			case '\'':
				c.i += 2 // the quote and its padding character
			default:
				flags = false
			}
		}
		c.amount(php8)
		if c.peek() == '.' {
			c.i++
			c.amount(php8)
		}
		if c.peek() == 'l' {
			c.i++
		}
		if strings.IndexByte(conversions, c.peek()) < 0 {
			return false
		}
		c.conversions = append(c.conversions, c.peek())
		if !positional {
			c.plain++
		}
	}
	return true
}

// scanf applies the scanf-family grammar; false means a `%` starts
// no valid specification.
func (c *formatCursor) scanf() bool {
	for ; c.i < len(c.s); c.i++ {
		if c.s[c.i] != '%' {
			continue
		}
		c.i++
		if c.peek() == '%' {
			continue
		}
		assigned, positional := true, false
		if c.peek() == '*' {
			c.i++
			assigned = false
		} else {
			positional = c.argnum()
		}
		c.digits()
		if b := c.peek(); b == 'h' || b == 'l' || b == 'L' {
			c.i++
		}
		if c.peek() == '[' {
			// A set runs to its closing bracket; a `]` right after the
			// opening (or after `^`) is a member, as is any `%`.
			c.i++
			if c.peek() == '^' {
				c.i++
			}
			if c.peek() == ']' {
				c.i++
			}
			end := strings.IndexByte(c.s[c.i:], ']')
			if end < 0 {
				return false
			}
			c.i += end
		} else if strings.IndexByte(scanfConversions, c.peek()) < 0 {
			return false
		}
		if assigned && !positional {
			c.plain++
		}
	}
	return true
}
