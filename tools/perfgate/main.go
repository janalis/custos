// Command perfgate decides whether a build of custos costs more CPU than
// the one it replaces, from the measurements of the perf-isolated workflow
// (.github/workflows/perf-isolated.yml), which times both in alternation.
//
// A command on a corpus got slower when its median CPU time rose by more
// than -max percent and its cheapest run cost more than the dearest run of
// the other build: below either, a shared machine cannot tell. It prints a
// table and exits with 1 when any got slower, with 2 when the measurements
// cannot be judged.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// minRuns is the number of measured runs of each build a verdict needs.
const minRuns = 5

// measurement is one run recorded by perf-isolated. Run 0 warms up.
type measurement struct {
	Corpus string  `json:"corpus"`
	Mode   string  `json:"mode"`
	Run    int     `json:"run"`
	Binary string  `json:"binary"` // "base" or "head"
	CPU    float64 `json:"cpu"`    // seconds
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("perfgate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	results := fs.String("results", ".cache/perf-isolated/results.json", "measurements of perf-isolated")
	limit := fs.Float64("max", 5, "accepted rise of the median CPU time, in percent")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		fmt.Fprintln(stderr, "usage: perfgate [-results path] [-max percent]")
		return 2
	}
	slower, err := judge(*results, *limit, stdout)
	if err != nil {
		fmt.Fprintln(stderr, "perfgate:", err)
		return 2
	}
	if slower > 0 {
		fmt.Fprintf(stderr, "perfgate: %d measurement(s) rose by more than %g%%\n", slower, *limit)
		return 1
	}
	return 0
}

// judge prints the comparison of every corpus and mode in the file at path
// and counts those that got slower.
func judge(path string, limit float64, out io.Writer) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	var all []measurement
	if err := json.Unmarshal(data, &all); err != nil {
		return 0, fmt.Errorf("%s: %w", path, err)
	}
	type key struct{ corpus, mode string }
	var order []key
	runs := map[key]map[string][]float64{}
	for _, m := range all {
		k := key{m.Corpus, m.Mode}
		if runs[k] == nil {
			runs[k] = map[string][]float64{}
			order = append(order, k)
		}
		if m.Run > 0 {
			runs[k][m.Binary] = append(runs[k][m.Binary], m.CPU)
		}
	}
	if len(order) == 0 {
		return 0, errors.New("no measurement")
	}
	slower := 0
	fmt.Fprintln(out, "| Project | Mode | Before (CPU) | After (CPU) | Change | |")
	fmt.Fprintln(out, "| :--- | :--- | ---: | ---: | ---: | :--- |")
	for _, k := range order {
		base, head := runs[k]["base"], runs[k]["head"]
		if len(base) < minRuns || len(head) < minRuns {
			return 0, fmt.Errorf("%s %s: %d and %d measured runs, want at least %d of each", k.corpus, k.mode, len(base), len(head), minRuns)
		}
		slices.Sort(base)
		slices.Sort(head)
		before, after := median(base), median(head)
		if before <= 0 {
			return 0, fmt.Errorf("%s %s: no CPU time measured", k.corpus, k.mode)
		}
		change, verdict := 100*(after/before-1), ""
		if change > limit {
			verdict = "within noise"
			if head[0] > base[len(base)-1] {
				verdict = "**slower**"
				slower++
			}
		}
		fmt.Fprintf(out, "| %s | %s | %.2f s | %.2f s | %+.1f%% | %s |\n", k.corpus, k.mode, before, after, change, verdict)
	}
	return slower, nil
}

// median of sorted values.
func median(v []float64) float64 {
	return (v[(len(v)-1)/2] + v[len(v)/2]) / 2
}
