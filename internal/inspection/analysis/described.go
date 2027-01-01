package analysis

import (
	"fmt"
	"strings"

	"github.com/janalis/custos/internal/inspection/meta"
)

// Described is implemented by rules defined outside the embedded catalogue,
// such as the custom rules of a project: they carry their own facts and
// documentation instead of a catalogue entry. Their IDs must not name a
// catalogue rule.
type Described interface {
	Facts() meta.Rule
	Description() meta.Description
}

// Fingerprinted is implemented by rules whose behavior depends on data
// outside the binary (a project's custom rule definitions): Fingerprint
// changes whenever that data does, so cached findings are not reused.
type Fingerprinted interface {
	Fingerprint() string
}

// FactsOf returns the facts of r: its catalogue entry, else the facts it
// carries.
func FactsOf(r Rule) (*meta.Rule, bool) {
	if m, ok := meta.Lookup(r.ID()); ok {
		return m, true
	}
	if d, ok := r.(Described); ok {
		m := d.Facts()
		return &m, true
	}
	return nil, false
}

// Lookup finds the facts of the rule named id, by ID or legacy name: a
// catalogue rule, else one of rules that carries its own facts.
func Lookup(rules []Rule, id string) (*meta.Rule, bool) {
	if m, ok := meta.Lookup(id); ok {
		return m, true
	}
	for _, r := range rules {
		if d, ok := r.(Described); ok && r.ID() == id {
			m := d.Facts()
			return &m, true
		}
	}
	return nil, false
}

// UnknownRuleError reports a rule name that Resolve cannot match, with
// the IDs that contain it (at most five).
type UnknownRuleError struct {
	ID   string
	Near []string
}

func (e *UnknownRuleError) Error() string {
	if len(e.Near) == 0 {
		return fmt.Sprintf("unknown rule %q", e.ID)
	}
	return fmt.Sprintf("unknown rule %q; did you mean %s?", e.ID, strings.Join(e.Near, ", "))
}

// Resolve finds the facts of the rule named id like Lookup, then
// regardless of case. Failing that, it returns an *UnknownRuleError naming
// the rules whose ID contains id.
func Resolve(rules []Rule, id string) (*meta.Rule, error) {
	if id == "" { // what a rule without a PhpStorm name has as one
		return nil, &UnknownRuleError{}
	}
	if m, ok := Lookup(rules, id); ok {
		return m, nil
	}
	all, _ := meta.All() // the embedded catalogue decodes (meta's tests)
	all = all[:len(all):len(all)]
	for _, r := range rules {
		if d, ok := r.(Described); ok {
			if _, catalogue := meta.Lookup(r.ID()); !catalogue {
				all = append(all, d.Facts())
			}
		}
	}
	var near []string
	lower := strings.ToLower(id)
	for i := range all {
		if strings.EqualFold(id, all[i].ID) || strings.EqualFold(id, all[i].LegacyID) {
			return &all[i], nil
		}
		if len(near) < 5 && strings.Contains(strings.ToLower(all[i].ID), lower) {
			near = append(near, all[i].ID)
		}
	}
	return nil, &UnknownRuleError{ID: id, Near: near}
}

// Describe returns the documentation of the rule named id (see Lookup).
func Describe(rules []Rule, id string) (meta.Description, bool) {
	if m, ok := meta.Lookup(id); ok {
		return meta.Describe(m.ID)
	}
	for _, r := range rules {
		if d, ok := r.(Described); ok && r.ID() == id {
			return d.Description(), true
		}
	}
	return meta.Description{}, false
}

// Offered returns m, the facts of one of rules, as users see them: HasFix
// tells whether custos offers a quick-fix for it (its description), rather
// than whether the upstream catalogue lists one, and EnabledByDefault
// whether it runs in a project that configures nothing (OnByDefault, which
// counts the default typeCheck level).
func Offered(rules []Rule, m meta.Rule) meta.Rule {
	d, _ := Describe(rules, m.ID)
	m.HasFix = d.Fix
	m.EnabledByDefault = m.OnByDefault()
	return m
}

// AllFacts returns the facts of catalogue followed by those of custom, the
// rules outside it, each as users see them (see Offered).
func AllFacts(catalogue []meta.Rule, custom []Rule) []meta.Rule {
	out := make([]meta.Rule, 0, len(catalogue)+len(custom))
	for _, m := range catalogue {
		out = append(out, Offered(custom, m))
	}
	for _, r := range custom {
		m, _ := FactsOf(r)
		out = append(out, Offered(custom, *m))
	}
	return out
}
