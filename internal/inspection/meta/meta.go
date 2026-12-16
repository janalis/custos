// Package meta holds the catalogue of rule facts: identifiers, groups,
// default severities and option schemas. Upstream-modeled facts are generated
// by tools/extract; native facts are authored independently. Both catalogues
// contain facts only — never descriptions or messages.
package meta

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"sync"

	"github.com/janalis/custos/internal/diagnostic"
)

// Option describes one configurable rule option.
type Option struct {
	Name    string `json:"name"`
	Type    string `json:"type"` // bool | int | string | enum | list
	Default any    `json:"default,omitempty"`
}

// Rule is the fact sheet of one rule.
type Rule struct {
	Native           bool                `json:"-"` // authored for custos; no upstream counterpart
	ID               string              `json:"id"`
	LegacyID         string              `json:"legacyId"` // PhpStorm short name, honored by @noinspection
	Group            string              `json:"group"`
	Severity         diagnostic.Severity `json:"severity"`
	EnabledByDefault bool                `json:"enabledByDefault"`
	// HasFix is, for a rule modeled on EA, the upstream catalogue's fact;
	// whether custos offers a fix is the spec's (Describe(id).Fix).
	HasFix       bool     `json:"hasFix"`
	Experimental bool     `json:"experimental,omitempty"` // disabled upstream; off by default
	Options      []Option `json:"options,omitempty"`
	// TypeCheck is the group of the typeCheck setting that enables this rule:
	// "proven" or "documented"; "" for a rule outside it. EnabledByDefault
	// stays false for such a rule: the level decides (see OnByDefault).
	TypeCheck string `json:"typeCheck,omitempty"`
	// SuppressedBy names rules whose suppressions also suppress this
	// rule's findings: rules that leave to this one what both would report.
	SuppressedBy []string `json:"suppressedBy,omitempty"`
}

//go:embed rules.json
var rulesJSON []byte

//go:embed native-rules.json
var nativeRulesJSON []byte

var (
	loadOnce sync.Once
	rules    []Rule
	byID     map[string]*Rule
	loadErr  error
)

func load() {
	rules, byID, loadErr = decodeCatalogues(rulesJSON, nativeRulesJSON)
}

func decodeCatalogues(extracted, native []byte) ([]Rule, map[string]*Rule, error) {
	var combined []Rule
	for i, raw := range [][]byte{extracted, native} {
		var entries []Rule
		if err := json.Unmarshal(raw, &entries); err != nil {
			return nil, nil, fmt.Errorf("meta: decode catalogue %d: %w", i, err)
		}
		for j := range entries {
			entries[j].Native = i == 1
		}
		combined = append(combined, entries...)
	}
	sort.Slice(combined, func(i, j int) bool { return combined[i].ID < combined[j].ID })
	lookup := make(map[string]*Rule, len(combined)*2)
	for i := range combined {
		r := &combined[i]
		if r.ID == "" {
			return nil, nil, fmt.Errorf("meta: empty rule ID")
		}
		for _, id := range []string{r.ID, r.LegacyID} {
			if id == "" {
				continue
			}
			if _, exists := lookup[id]; exists {
				return nil, nil, fmt.Errorf("meta: duplicate rule ID or alias %q", id)
			}
			lookup[id] = r
		}
	}
	for _, r := range combined {
		for _, id := range r.SuppressedBy {
			if _, ok := lookup[id]; !ok {
				return nil, nil, fmt.Errorf("meta: rule %s suppressed by unknown rule %q", r.ID, id)
			}
		}
	}
	return combined, lookup, nil
}

// All returns every rule, sorted by ID.
func All() ([]Rule, error) {
	loadOnce.Do(load)
	return rules, loadErr
}

// Lookup finds a rule by custos ID or legacy PhpStorm short name.
func Lookup(id string) (*Rule, bool) {
	loadOnce.Do(load)
	r, ok := byID[id]
	return r, ok
}

// DefaultTypeCheck is the typeCheck level of a project that sets none.
const DefaultTypeCheck = "proven"

// OnByDefault reports whether the rule runs in a project that configures
// nothing: it is enabled by default, or part of the default typeCheck level.
func (r Rule) OnByDefault() bool {
	return r.EnabledByDefault || r.TypeCheck == DefaultTypeCheck
}
