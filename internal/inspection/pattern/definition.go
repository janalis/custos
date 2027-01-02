// Package pattern compiles the custom rules a project declares in its
// configuration: PHP code patterns with metavariables, matched on resolved
// names, with an optional quick-fix template.
package pattern

import (
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// Definition is the JSON shape of one custom rule.
type Definition struct {
	ID    string           `json:"id"`
	Match Patterns         `json:"match"`
	Where map[string]Where `json:"where,omitempty"`
	// Inside lists code the match must lie within (one must match an
	// enclosing node); NotInside, code it must not lie within.
	Inside      Patterns `json:"inside,omitempty"`
	NotInside   Patterns `json:"notInside,omitempty"`
	Message     string   `json:"message"`
	Severity    string   `json:"severity,omitempty"` // error | warning (default) | info
	Enabled     *bool    `json:"enabled,omitempty"`  // default true
	Description string   `json:"description,omitempty"`
	PHP         string   `json:"php,omitempty"` // minimum target PHP version
	Paths       []string `json:"paths,omitempty"`
	Exclude     []string `json:"exclude,omitempty"`
	Fix         *string  `json:"fix,omitempty"`
	FixTitle    string   `json:"fixTitle,omitempty"`
	unknown     []string // see TakeUnknownKeys
}

// TakeUnknownKeys returns the keys of the JSON object d was read from that
// declare nothing, those of its constraints written `where.$X.key`, and
// forgets them: a definition used again is not reported twice.
func (d *Definition) TakeUnknownKeys() []string {
	keys := d.unknown
	d.unknown = nil
	return keys
}

// UnmarshalJSON reads d, noting the keys it does not know.
func (d *Definition) UnmarshalJSON(b []byte) error {
	type plain Definition
	if err := json.Unmarshal(b, (*plain)(d)); err != nil {
		return err
	}
	d.unknown = unknownKeys(b, "", reflect.TypeFor[Definition]())
	var nested struct {
		Where map[string]json.RawMessage `json:"where"`
	}
	_ = json.Unmarshal(b, &nested) // decoded above
	for _, name := range slices.Sorted(maps.Keys(nested.Where)) {
		d.unknown = append(d.unknown, unknownKeys(nested.Where[name], "where."+name+".", reflect.TypeFor[Where]())...)
	}
	return nil
}

// unknownKeys lists the keys of object b, behind prefix, that name no
// field of t; like the decoder, in any case.
func unknownKeys(b []byte, prefix string, t reflect.Type) []string {
	var object map[string]json.RawMessage
	_ = json.Unmarshal(b, &object) // null holds no key
	var out []string
	for _, key := range slices.Sorted(maps.Keys(object)) {
		known := false
		for f := range t.Fields() {
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			known = known || name != "" && strings.EqualFold(name, key)
		}
		if !known {
			out = append(out, prefix+key)
		}
	}
	return out
}

// Where constrains what a metavariable may bind.
type Where struct {
	// Type is a PHPDoc type the bound expression's inferred type must be
	// accepted by, with fully qualified class names.
	Type string `json:"type,omitempty"`
	// Regex must match the bound source text.
	Regex string `json:"regex,omitempty"`
	// Not lists patterns the bound code must not match.
	Not Patterns `json:"not,omitempty"`
}

// Patterns is one pattern or a list of them; JSON accepts both forms.
type Patterns []string

// UnmarshalJSON accepts a string or an array of strings.
func (p *Patterns) UnmarshalJSON(b []byte) error {
	var one string
	if err := json.Unmarshal(b, &one); err == nil {
		*p = Patterns{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(b, &many); err != nil {
		return errors.New("want a pattern or a list of patterns")
	}
	*p = many
	return nil
}
