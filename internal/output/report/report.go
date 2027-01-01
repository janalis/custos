// Package report renders analysis results (text, json, checkstyle, github).
package report

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/meta"
)

// Formats lists the supported output formats.
var Formats = []string{"text", "json", "checkstyle", "github", "sarif"}

// Write renders items in the given format.
func Write(w io.Writer, format string, items []diagnostic.Item, files int) error {
	switch format {
	case "text":
		return writeText(w, items, files)
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if items == nil {
			items = []diagnostic.Item{}
		}
		return enc.Encode(map[string]any{"files": files, "findings": items})
	case "checkstyle":
		return writeCheckstyle(w, items)
	case "sarif":
		return writeSARIF(w, items)
	case "github":
		// GitHub matches a relative path to a file only with slashes, also
		// on a Windows runner.
		for _, it := range items {
			level := map[string]string{"error": "error", "warning": "warning"}[it.Severity]
			if level == "" {
				level = "notice"
			}
			if _, err := fmt.Fprintf(w, "::%s file=%s,line=%d,col=%d,endLine=%d,endColumn=%d,title=%s::%s\n",
				level, escapeGitHubProperty(filepath.ToSlash(it.Path)), it.Line, it.Column, it.EndLine, it.EndColumn, escapeGitHubProperty(it.Rule), escapeGitHub(it.Message)); err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("unknown format %q (want one of %s)", format, strings.Join(Formats, ", "))
}

// RuleDoc documents a rule outside the catalogue (a custom rule) for the
// SARIF rule descriptors.
type RuleDoc struct {
	ID, Group, Summary string
}

// WriteWithAnalysis adds independent completion metadata to JSON and SARIF.
// Other formats retain their established diagnostic encoding. custom
// documents the rules the catalogue does not hold.
func WriteWithAnalysis(w io.Writer, format string, items []diagnostic.Item, files int, status diagnostic.AnalysisStatus, custom ...RuleDoc) error {
	switch format {
	case "json":
		if items == nil {
			items = []diagnostic.Item{}
		}
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(map[string]any{"files": files, "findings": items, "analysis": status})
	case "sarif":
		return writeSARIFStatus(w, items, &status, custom...)
	default:
		return Write(w, format, items, files)
	}
}

func writeText(w io.Writer, items []diagnostic.Item, files int) error {
	counts := map[string]int{}
	for _, it := range items {
		fix := ""
		switch {
		case it.Fixable:
			fix = " (fixable)"
		case it.Risky:
			fix = " (risky fix)"
		}
		if _, err := fmt.Fprintf(w, "%s:%d:%d: %s: %s [%s]%s\n", it.Path, it.Line, it.Column, it.Severity, it.Message, it.Rule, fix); err != nil {
			return err
		}
		counts[it.Severity]++
	}
	_, err := fmt.Fprintf(w, "\n%d file(s) analyzed: %d error(s), %d warning(s), %d info\n", files, counts["error"], counts["warning"], counts["info"])
	return err
}

var (
	gitHubData     = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")
	gitHubProperty = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C")
)

// escapeGitHub escapes a workflow command's message.
func escapeGitHub(s string) string { return gitHubData.Replace(s) }

// escapeGitHubProperty escapes a workflow command's property value, where
// a comma or a colon would end the value.
func escapeGitHubProperty(s string) string { return gitHubProperty.Replace(s) }

type csError struct {
	Line     int    `xml:"line,attr"`
	Column   int    `xml:"column,attr"`
	Severity string `xml:"severity,attr"`
	Message  string `xml:"message,attr"`
	Source   string `xml:"source,attr"`
}

type csFile struct {
	Name   string    `xml:"name,attr"`
	Errors []csError `xml:"error"`
}

func writeCheckstyle(w io.Writer, items []diagnostic.Item) error {
	type root struct {
		XMLName xml.Name `xml:"checkstyle"`
		Version string   `xml:"version,attr"`
		Files   []csFile `xml:"file"`
	}
	r := root{Version: "4.3"}
	idx := map[string]int{}
	for _, it := range items {
		i, ok := idx[it.Path]
		if !ok {
			i = len(r.Files)
			idx[it.Path] = i
			r.Files = append(r.Files, csFile{Name: it.Path})
		}
		sev := it.Severity
		if sev != "warning" && sev != "error" {
			sev = "info"
		}
		r.Files[i].Errors = append(r.Files[i].Errors, csError{Line: it.Line, Column: it.Column, Severity: sev, Message: it.Message, Source: "custos." + it.Rule})
	}
	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	if err := enc.Encode(r); err != nil {
		return err
	}
	_, err := io.WriteString(w, "\n")
	return err
}

// writeSARIF emits SARIF 2.1.0 (GitHub code scanning and most CI viewers).
func writeSARIF(w io.Writer, items []diagnostic.Item) error {
	return writeSARIFStatus(w, items, nil)
}

func writeSARIFStatus(w io.Writer, items []diagnostic.Item, status *diagnostic.AnalysisStatus, custom ...RuleDoc) error {
	docs := map[string]RuleDoc{}
	for _, d := range custom {
		docs[d.ID] = d
	}
	level := map[string]string{"error": "error", "warning": "warning", "info": "note"}
	ruleIdx := map[string]int{}
	rules := []map[string]any{}
	results := []map[string]any{}
	for _, it := range items {
		if _, ok := ruleIdx[it.Rule]; !ok {
			ruleIdx[it.Rule] = len(rules)
			r := map[string]any{"id": it.Rule}
			if m, ok := meta.Lookup(it.Rule); ok {
				r["properties"] = map[string]any{"tags": []string{m.Group}}
				if d, ok := meta.Describe(m.ID); ok && d.Summary != "" {
					r["shortDescription"] = map[string]any{"text": strings.SplitN(d.Summary, "\n\n", 2)[0]}
				}
			} else if d, ok := docs[it.Rule]; ok {
				r["properties"] = map[string]any{"tags": []string{d.Group}}
				if d.Summary != "" {
					r["shortDescription"] = map[string]any{"text": strings.SplitN(d.Summary, "\n\n", 2)[0]}
				}
			}
			rules = append(rules, r)
		}
		lv := level[it.Severity]
		if lv == "" {
			lv = "warning"
		}
		results = append(results, map[string]any{
			"ruleId": it.Rule, "ruleIndex": ruleIdx[it.Rule], "level": lv,
			"message": map[string]any{"text": it.Message},
			"locations": []any{map[string]any{"physicalLocation": map[string]any{
				"artifactLocation": map[string]any{"uri": filepathToURI(it.Path)},
				"region":           map[string]any{"startLine": it.Line, "startColumn": it.Column, "endLine": it.EndLine, "endColumn": it.EndColumn},
			}}},
		})
	}
	run := map[string]any{
		"tool":    map[string]any{"driver": map[string]any{"name": "custos", "rules": rules}},
		"results": results,
		// Columns count Unicode code points, not SARIF's default UTF-16 units.
		"columnKind": "unicodeCodePoints",
	}
	if status != nil {
		run["properties"] = map[string]any{"analysis": status}
	}
	doc := map[string]any{"$schema": "https://json.schemastore.org/sarif-2.1.0.json", "version": "2.1.0", "runs": []any{run}}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}

// filepathToURI turns a report path into a SARIF artifact URI: a relative
// reference for relative paths, a file URI for absolute ones, percent-encoded.
func filepathToURI(p string) string {
	p = strings.TrimPrefix(strings.ReplaceAll(p, "\\", "/"), "./")
	if strings.HasPrefix(p, "/") {
		return (&url.URL{Scheme: "file", Path: p}).String()
	}
	if len(p) > 2 && p[1] == ':' && p[2] == '/' && ('a' <= p[0]|0x20 && p[0]|0x20 <= 'z') { // a Windows volume
		return (&url.URL{Scheme: "file", Path: "/" + p}).String()
	}
	return (&url.URL{Path: p}).String()
}
