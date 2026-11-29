package complexity

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

func TestScanDiagnosticDigest(t *testing.T) {
	var absent *ScanSnapshot
	if absent.DiagnosticDigest() != "" {
		t.Fatal("nil")
	}
	unknown := &ScanSnapshot{files: map[string]scanFile{"x.php": {unknown: []string{"budget"}}}}
	empty := &ScanSnapshot{files: map[string]scanFile{}}
	if empty.DiagnosticDigest() == unknown.DiagnosticDigest() {
		t.Fatal("budget state omitted")
	}
	if empty.DiagnosticDigest() == "" {
		t.Fatal("empty identity")
	}
	pairs := [][2]ScanFact{
		{{Kind: UnboundedSuffixProcessing, Span: syntax.Span{Start: 1, End: 2}}, {Kind: UnboundedSuffixProcessing, Span: syntax.Span{Start: 2, End: 3}}},
		{{Kind: UnboundedSuffixProcessing, Span: syntax.Span{Start: 1, End: 2}}, {Kind: UnboundedSuffixProcessing, Span: syntax.Span{Start: 1, End: 3}}},
		{{Kind: UnboundedSuffixProcessing, Span: syntax.Span{Start: 1, End: 2}}, {Kind: RepeatedCursorHelperScan, Span: syntax.Span{Start: 1, End: 2}}},
	}
	for _, pair := range pairs {
		a := &ScanSnapshot{files: map[string]scanFile{"a.php": {facts: []ScanFact{pair[0], pair[1]}}}}
		b := &ScanSnapshot{files: map[string]scanFile{"a.php": {facts: []ScanFact{pair[1], pair[0]}}}}
		if a.DiagnosticDigest() != b.DiagnosticDigest() || a.DiagnosticDigest() == empty.DiagnosticDigest() {
			t.Fatal("unstable fact ordering")
		}
	}
	a := &ScanSnapshot{files: map[string]scanFile{"a.php": {facts: []ScanFact{pairs[0][0]}}, "b.php": {facts: []ScanFact{pairs[0][1]}}}}
	b := &ScanSnapshot{files: map[string]scanFile{"b.php": {facts: []ScanFact{pairs[0][1]}}, "a.php": {facts: []ScanFact{pairs[0][0]}}}}
	if a.DiagnosticDigest() != b.DiagnosticDigest() {
		t.Fatal("path order")
	}
}
