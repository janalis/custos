package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// series records one run per CPU time, the first as the warm-up.
func series(mode, binary string, cpu ...float64) []measurement {
	var out []measurement
	for i, c := range cpu {
		out = append(out, measurement{Corpus: "app", Mode: mode, Run: i, Binary: binary, CPU: c})
	}
	return out
}

func TestRun(t *testing.T) {
	base := series("analyse", "base", 9, 1, 1.02, 1.01, 0.99, 1)
	for _, tc := range []struct {
		name  string
		runs  []measurement
		args  []string
		code  int
		wants string
	}{
		{"same", append(series("analyse", "head", 9, 1, 1.01, 1, 1.02, 0.99), base...), nil, 0, "| app | analyse | 1.00 s | 1.00 s | +0.0% |  |"},
		{"faster", append(series("analyse", "head", 1, 0.5, 0.5, 0.5, 0.5, 0.5), base...), nil, 0, "-50.0%"},
		{"small rise, every run dearer", append(series("analyse", "head", 1, 1.04, 1.04, 1.04, 1.04, 1.04), base...), nil, 0, "+4.0% |  |"},
		{"large rise, one run as cheap", append(series("analyse", "head", 1, 1.2, 1.2, 1.2, 1.2, 1.01), base...), nil, 0, "+20.0% | within noise |"},
		{"slower", append(series("analyse", "head", 1, 1.1, 1.2, 1.1, 1.1, 1.1), base...), nil, 1, "+10.0% | **slower** |"},
		{"accepted rise", append(series("analyse", "head", 1, 1.1, 1.2, 1.1, 1.1, 1.1), base...), []string{"-max", "15"}, 0, "+10.0% |  |"},
		{"one mode of two", append(append(series("fix", "base", 1, 1, 1, 1, 1, 1), series("fix", "head", 1, 2, 2, 2, 2, 2, 2)...), append(base, series("analyse", "head", 1, 1, 1, 1, 1, 1)...)...), nil, 1, "| app | fix | 1.00 s | 2.00 s | +100.0% | **slower** |"},
		{"no measurement", nil, nil, 2, "no measurement"},
		{"one build only", base, nil, 2, "5 and 0 measured runs"},
		{"no time", append(series("fix", "base", 0, 0, 0, 0, 0, 0), series("fix", "head", 1, 1, 1, 1, 1, 1)...), nil, 2, "no CPU time"},
		{"argument", base, []string{"extra"}, 2, "usage"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "results.json")
			data, err := json.Marshal(tc.runs)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, data, 0o644); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			if code := run(append([]string{"-results", path}, tc.args...), &out, &out); code != tc.code || !strings.Contains(out.String(), tc.wants) {
				t.Errorf("code %d, want %d with %q:\n%s", code, tc.code, tc.wants, out.String())
			}
		})
	}
	var out bytes.Buffer
	bad := filepath.Join(t.TempDir(), "bad.json")
	if code := run([]string{"-results", bad}, &out, &out); code != 2 {
		t.Errorf("missing file: %d", code)
	}
	if err := os.WriteFile(bad, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"-results", bad}, &out, &out); code != 2 {
		t.Errorf("bad JSON: %d", code)
	}
}
