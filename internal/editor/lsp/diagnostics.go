package lsp

import (
	"sort"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/project"
)

func (s *Server) reanalyzeAll() { s.reanalyzeBut(nil) }

// reanalyzeBut analyzes every document again but the one fresh holds, when
// its analysis is still the one published, of the text, with the engine in
// use.
func (s *Server) reanalyzeBut(fresh *freshAnalysis) {
	s.refreshComplexity()
	s.mu.Lock()
	s.complexityUnseen = false
	uris := make([]string, 0, len(s.docs))
	for u, d := range s.docs {
		if fresh != nil && u == fresh.uri && d == fresh.doc && d.snapshot == fresh.snapshot && d.analyzed == d.version && d.analysisEngine == s.engine && fresh.baseline == s.baseline {
			continue
		}
		uris = append(uris, u)
	}
	s.mu.Unlock()
	for _, u := range uris {
		s.analyzeNow(u)
	}
}

// acquireSlot waits for one of the concurrent analysis slots (a test seam).
var acquireSlot = func(s *Server) { s.sem <- struct{}{} }

// analyzeNow analyzes the current text of uri and publishes diagnostics if
// the document did not change meanwhile; it returns the snapshot published,
// 0 for none.
func (s *Server) analyzeNow(uri string) uint64 {
	s.mu.Lock()
	d, ok := s.docs[uri]
	if !ok || s.engine == nil {
		s.mu.Unlock()
		return 0
	}
	original, revision := d, d.revision
	text, version, path, e, cfg, bl, lines := d.text, d.version, d.path, s.engine, s.cfg, s.baseline, d.lines
	s.mu.Unlock()

	// current reports (under s.mu) that the analysis still describes the
	// document: neither it, the engine nor the baseline changed meanwhile.
	current := func() bool {
		d, ok := s.docs[uri]
		return ok && d == original && d.revision == revision && d.version == version && s.engine == e && s.baseline == bl
	}
	acquireSlot(s)
	s.mu.Lock()
	waited := !current()
	s.analyses++
	begun := s.analyses
	s.mu.Unlock()
	if waited {
		// Changed while waiting for a slot: a later analysis covers it.
		<-s.sem
		return 0
	}
	analyzer := withBaseline(e, bl)
	result := s.guardedAnalysis(path, func() diagnostic.FileResult {
		return project.AnalyzeBuffer(analyzer, path, text, cfg.Parse())
	})
	<-s.sem

	findings := result.Findings
	if bl != nil {
		findings = bl.FilterFindings(path, text, findings)
	}
	status := analysisStatus(result.Incomplete)
	diags := make([]protocolDiagnostic, 0, len(findings))
	for _, f := range findings {
		diags = append(diags, toDiagnostic(lines, f))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// An analysis begun later, which read the index as it is since,
	// published already: this one would put older findings back.
	if !current() || d.begun > begun {
		return 0
	}
	d.begun = begun
	statusChanged := d.analysisStatus != status
	d.analysisStatus = status
	s.nextSnapshot++
	d.snapshot, d.analysisEngine = s.nextSnapshot, e
	d.findings, d.analyzed = findings, version
	if statusChanged {
		if status == "" {
			s.logf("analysis complete for %s", path)
		} else {
			s.logf("analysis incomplete for %s: %s", path, status)
		}
	}
	// Keep validation and publication ordered with document/model replacement.
	v := version
	_ = s.c.notify("textDocument/publishDiagnostics", publishDiagnosticsParams{URI: uri, Version: &v, Diagnostics: diags})
	return d.snapshot
}

func toRange(lines *syntax.LineIndex, sp syntax.Span) lspRange {
	l1, c1 := lines.UTF16Column(sp.Start)
	l2, c2 := lines.UTF16Column(sp.End)
	return lspRange{Start: position{l1, c1}, End: position{l2, c2}}
}

func toDiagnostic(lines *syntax.LineIndex, f diagnostic.Finding) protocolDiagnostic {
	sev := 3
	switch f.Severity {
	case diagnostic.SeverityError:
		sev = 1
	case diagnostic.SeverityWarning:
		sev = 2
	}
	return protocolDiagnostic{
		Range: toRange(lines, f.Span), Severity: sev, Code: f.Rule, Source: "custos", Message: f.Message,
		Data: &diagData{Rule: f.Rule, Start: f.Span.Start, End: f.Span.End},
	}
}

func analysisStatus(issues []diagnostic.AnalysisIssue) string {
	reasons := map[string]bool{}
	for _, issue := range issues {
		reasons[issue.Reason] = true
	}
	names := make([]string, 0, len(reasons))
	for reason := range reasons {
		names = append(names, reason)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// guardedAnalysis preserves an explicit incomplete result after an unexpected
// adapter or engine failure, so recovery cannot publish a complete status.
func (s *Server) guardedAnalysis(path string, run func() diagnostic.FileResult) (result diagnostic.FileResult) {
	defer s.guard("analysis of "+path, func() {
		result.Incomplete = []diagnostic.AnalysisIssue{{Reason: "internal-failure"}}
	})
	return run()
}
