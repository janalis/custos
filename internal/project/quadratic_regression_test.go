package project

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/catalogue"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/complexity"
)

func TestQuadraticRegressionCrossFileOverlayRevision(t *testing.T) {
	root := t.TempDir()
	helper := filepath.Join(root, "helper.php")
	caller := filepath.Join(root, "caller.php")
	const dependency = `<?php namespace Review; function decode(string $text){return \mb_strlen($text);}`
	const source = `<?php namespace Review; function walk(string $text){for($cursor=0;$cursor<strlen($text);$cursor++){echo route(substr($text,0,$cursor));}}`
	writeFile(t, helper, dependency)
	writeFile(t, filepath.Join(root, "bridge.php"), `<?php namespace Review; function route(string $text){return decode($text);}`)
	writeFile(t, caller, source)
	parsed := syntax.ParseBest(caller, []byte(source), syntax.Options{})
	snap := BuildScanCosts([]string{root}, nil, map[string][]byte{caller: []byte(source)}, syntax.Options{}, nil, phpversion.PHP84)
	var hits int
	for _, fact := range snap.Facts(parsed) {
		if fact.Kind == complexity.RepeatedUnicodePrefixScan {
			hits++
		}
	}
	if hits != 1 {
		t.Fatalf("cross-file Unicode helper facts: %+v", snap.Facts(parsed))
	}
	overlay := `<?php namespace Review; function decode(string $text){return \strlen($text);}`
	updated := BuildScanCosts([]string{root}, nil, map[string][]byte{caller: []byte(source), helper: []byte(overlay)}, syntax.Options{}, nil, phpversion.PHP84)
	for _, fact := range updated.Facts(parsed) {
		if fact.Kind == complexity.RepeatedUnicodePrefixScan {
			t.Fatal("disk body overrode captured buffer", fact)
		}
	}
	if got, err := os.ReadFile(helper); err != nil || string(got) != dependency {
		t.Fatal("overlay mutated disk", err, string(got))
	}
	if facts := snap.Facts(syntax.ParseBest(caller, []byte(source+" // revision"), syntax.Options{})); facts != nil {
		t.Fatal("snapshot accepted another caller revision", facts)
	}
}

func TestQuadraticRegressionProjectReanalysisUsesDependencyBody(t *testing.T) {
	root := t.TempDir()
	helper := filepath.Join(root, "helper.php")
	caller := filepath.Join(root, "caller.php")
	writeFile(t, helper, `<?php namespace Review; function decode(string $text){return \mb_strlen($text);}`)
	writeFile(t, filepath.Join(root, "bridge.php"), `<?php namespace Review; function route(string $text){return decode($text);}`)
	writeFile(t, caller, `<?php namespace Review; function walk(string $text){for($cursor=0;$cursor<strlen($text);$cursor++){echo route(substr($text,0,$cursor));}}`)
	p, err := Open(catalogue.All(), Options{Root: root, Paths: []string{caller}, Scope: []string{root}, Analysis: analysis.Config{PHP: phpversion.PHP84, Only: []string{"RepeatedUnicodePrefixScan"}}})
	if err != nil {
		t.Fatal(err)
	}
	check := func(want int) {
		t.Helper()
		reports := p.AnalyzeReport()
		count := 0
		for _, report := range reports {
			if report.Err != nil {
				t.Fatal(report.Err)
			}
			for _, finding := range report.Findings {
				if finding.Rule == "RepeatedUnicodePrefixScan" {
					count++
					if len(finding.Fixes) > 0 {
						t.Fatal("model finding offered fix")
					}
				}
			}
		}
		if count != want {
			t.Fatalf("got %d Unicode findings, want %d: %+v", count, want, reports)
		}
	}
	check(1)
	writeFile(t, helper, `<?php namespace Review; function decode(string $text){return \strlen($text);}`)
	check(0)
}
