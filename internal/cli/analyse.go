package cli

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/output/report"
	"github.com/janalis/custos/internal/project/baseline"
)

// applyBaseline loads the baseline at path, or else the one custos.json
// names, and applies it to the project; nil without either. An explicit
// path must exist.
func (s *setup) applyBaseline(path string) (*baseline.Baseline, error) {
	load := baseline.Load
	if path == "" && s.cfg.Baseline != "" {
		path, load = s.cfg.BaselinePath(), baseline.LoadConfigured
	}
	if path == "" {
		return nil, nil
	}
	b, err := load(path)
	if err != nil {
		return nil, err
	}
	s.project.WithBaseline(b)
	return b, nil
}

// buffers gives the text of the analyzed files the disk does not hold, by
// path.
func (s *setup) buffers() map[string][]byte {
	out := map[string][]byte{}
	if opt := s.project.Options; opt.Buffer != nil {
		out[opt.Paths[0]] = opt.Buffer
	}
	return out
}

func cmdAnalyse(args []string, stdin io.Reader, stdout, stderr io.Writer, extra []analysis.Rule) (int, error) {
	c := newCommon("analyse", stdout, stderr, extra)
	c.stdin = stdin
	c.input.register(c.fs, "analyze standard input")
	format := c.fs.String("format", "text", "output format: "+strings.Join(report.Formats, ", "))
	failOn := c.fs.String("fail-on", "warning", "exit 1 when a finding has at least this severity: info, warning, error, never")
	stats := c.fs.Bool("stats", false, "print run statistics to stderr (files, rules, PHP version and its source, time, baseline-suppressed count)")
	baselinePath := c.fs.String("baseline", "", "ignore findings recorded in this baseline file (default: custos.json \"baseline\")")
	genBaseline := c.fs.String("generate-baseline", "", "write all current findings to this baseline file and exit 0")
	s, err := c.prepare(args)
	if err != nil {
		return 2, err
	}
	if _, ok := failRank[*failOn]; !ok && *failOn != "never" {
		return 2, fmt.Errorf("--fail-on must be info, warning, error or never, got %q", *failOn)
	}
	if !slices.Contains(report.Formats, *format) {
		return 2, fmt.Errorf("unknown format %q (want one of %s)", *format, strings.Join(report.Formats, ", "))
	}
	if c.input.on {
		if *genBaseline != "" {
			return 2, errors.New("--generate-baseline records files: it cannot be combined with standard input")
		}
		if len(s.project.Files) == 0 {
			fmt.Fprintf(stderr, "custos: %s is excluded, not analyzed\n", filepath.ToSlash(c.input.name()))
		}
	}
	var b *baseline.Baseline
	if *genBaseline != "" {
		// Every finding is recorded: a check that leaves a finding out
		// because an earlier one is reported must report it too.
		s.project.WithRecorded(func(string, []byte) func(diagnostic.Finding, []diagnostic.Finding) bool {
			return func(diagnostic.Finding, []diagnostic.Finding) bool { return true }
		}, "every finding")
	} else if b, err = s.applyBaseline(*baselinePath); err != nil {
		return 2, err
	}
	stop, err := c.startProfile()
	if err != nil {
		return 2, err
	}
	defer stop() // after a panic; the profile ends below otherwise
	start := time.Now()
	results := s.project.AnalyzeReport()
	// Estimates belong to the measured run: profile and time them too.
	var estimates []diagnostic.Item
	var estimateIssues []diagnostic.AnalysisLocation
	if c.complexity {
		estimates, estimateIssues = s.project.Complexity(results)
	}
	stop()
	elapsed := time.Since(start)
	items := diagnostic.Items(results)
	if *genBaseline != "" {
		n, err := baseline.Write(*genBaseline, items)
		if err != nil {
			return 2, err
		}
		warnUnrecorded(stderr, items)
		fmt.Fprintf(stderr, "custos: baseline %s written (%d entries)\n", *genBaseline, n)
		return 0, nil
	}
	if b != nil {
		var suppressed int
		items, suppressed = b.Filter(items, s.buffers())
		if *stats {
			fmt.Fprintf(stderr, "custos: %d finding(s) suppressed by baseline\n", suppressed)
		}
	}
	status := diagnostic.Status(results)
	var docs []report.RuleDoc
	own := s.cfg.Registry(extra)
	for _, r := range own {
		m, _ := analysis.FactsOf(r)
		d, _ := analysis.Describe(own, m.ID)
		docs = append(docs, report.RuleDoc{ID: m.ID, Group: m.Group, Summary: d.Summary})
	}
	exit := exitCode(items, *failOn)
	if c.complexity {
		items = append(items, estimates...)
		status.Add(estimateIssues)
	}
	if err := report.WriteWithAnalysis(stdout, *format, items, len(s.project.Files), status, docs...); err != nil {
		return 2, err
	}
	if !status.Complete {
		files, reasons := map[string]bool{}, map[string]bool{}
		for _, issue := range status.Issues {
			files[issue.Path] = true
			reasons[issue.Reason] = true
		}
		names := make([]string, 0, len(reasons))
		for reason := range reasons {
			names = append(names, reason)
		}
		sort.Strings(names)
		fmt.Fprintf(stderr, "custos: analysis incomplete in %d file(s): %s\n", len(files), strings.Join(names, ", "))
	}

	if *stats {
		fmt.Fprintf(stderr, "custos: %d files, %d rules, PHP %s (%s), %v\n", len(s.project.Files), len(s.project.Engine.Rules()), s.cfg.PHP, s.cfg.PHPSource, elapsed.Round(time.Millisecond))
	}
	return exit, nil
}

// warnUnrecorded names the files with a finding that no baseline records,
// the first of each: the baseline may lack what such a file hides.
func warnUnrecorded(w io.Writer, items []diagnostic.Item) {
	seen := map[string]bool{}
	for _, it := range items {
		if !baseline.Recordable(it.Rule) && !seen[it.Path] {
			seen[it.Path] = true
			fmt.Fprintf(w, "custos: %s:%d: %s [%s], not recorded\n", it.Path, it.Line, it.Message, it.Rule)
		}
	}
}

var failRank = map[string]int{"info": 1, "warning": 2, "error": 3}

func exitCode(items []diagnostic.Item, failOn string) int {
	threshold, ok := failRank[failOn]
	if !ok {
		return 0 // never
	}
	for _, it := range items {
		if failRank[it.Severity] >= threshold {
			return 1
		}
	}
	return 0
}
