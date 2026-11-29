package complexity

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
)

// DiagnosticDigest identifies the published diagnostic facts, independent of
// comments or dependency edits that preserve those facts. Source identity is
// separately enforced by Facts and Digest.
func (s *ScanSnapshot) DiagnosticDigest() string {
	if s == nil {
		return ""
	}
	type entry struct {
		Path    string
		Fact    ScanFact
		Unknown []string
	}
	var entries []entry
	for path, file := range s.files {
		if len(file.unknown) > 0 {
			entries = append(entries, entry{Path: path, Unknown: file.unknown})
		}
		for _, fact := range file.facts {
			entries = append(entries, entry{Path: path, Fact: fact})
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Fact.Span.Start != b.Fact.Span.Start {
			return a.Fact.Span.Start < b.Fact.Span.Start
		}
		if a.Fact.Span.End != b.Fact.Span.End {
			return a.Fact.Span.End < b.Fact.Span.End
		}
		return a.Fact.Kind < b.Fact.Kind
	})
	data, _ := json.Marshal(entries)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}
