package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestQuadraticRegressionCLIReportsNoFixAndRefreshesDependencies(t *testing.T) {
	root := t.TempDir()
	helper := filepath.Join(root, "helper.php")
	caller := filepath.Join(root, "caller.php")
	write := func(path, src string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(root, "custos.json"), `{"php":"8.4"}`)
	write(caller, `<?php namespace Review; function walk(string $text){for($cursor=0;$cursor<strlen($text);$cursor++){echo decode(substr($text,0,$cursor));}}`)
	write(helper, `<?php namespace Review; function decode(string $text){return \mb_strlen($text);}`)
	check := func(want int) {
		t.Helper()
		code, out, stderr := runCLI(t, "analyse", "--rule", "RepeatedUnicodePrefixScan", "--format", "json", "--no-cache", "--fail-on", "never", caller)
		if code != 0 {
			t.Fatalf("%d %s %s", code, out, stderr)
		}
		var result struct {
			Findings []struct {
				Rule    string `json:"rule"`
				Fixable bool   `json:"fixable"`
			}
		}
		if err := json.Unmarshal([]byte(out), &result); err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, finding := range result.Findings {
			if finding.Rule == "RepeatedUnicodePrefixScan" {
				count++
				if finding.Fixable {
					t.Fatal("scan diagnostic is fixable")
				}
			}
		}
		if count != want {
			t.Fatalf("want %d, got %d: %s", want, count, out)
		}
	}
	check(1)
	write(helper, `<?php namespace Review; function decode(string $text){return \strlen($text);}`)
	check(0)
}
