package cli

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/pattern"
)

// RunWith calls with different rules may run at once: each sees its own.
func TestRunWithConcurrent(t *testing.T) {
	ids := []string{"FirstExtra", "SecondExtra"}
	var wg sync.WaitGroup
	for _, id := range ids {
		rule, err := pattern.Compile(pattern.Definition{ID: id, Match: pattern.Patterns{"f()"}, Message: "m"})
		if err != nil {
			t.Fatal(err)
		}
		for range 20 {
			wg.Go(func() {
				var out, errOut strings.Builder
				if code := RunWith("test", []string{"explain", id}, strings.NewReader(""), &out, &errOut, []analysis.Rule{rule}); code != 0 || !strings.Contains(out.String(), id) {
					t.Errorf("%s: exit %d, %q %q", id, code, out.String(), errOut.String())
				}
			})
		}
	}
	wg.Wait()
}

// Runs that profile at once take turns: each writes its own profiles.
func TestRunWithConcurrentProfiles(t *testing.T) {
	dir := writeProject(t)
	out := t.TempDir()
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Go(func() {
			cpu, mem := filepath.Join(out, strconv.Itoa(i)+".cpu"), filepath.Join(out, strconv.Itoa(i)+".mem")
			var stdout, stderr strings.Builder
			if code := RunWith("test", []string{"analyse", "--no-cache", "--cpuprofile", cpu, "--memprofile", mem, "--rule", "UnnecessarySemicolon", dir}, strings.NewReader(""), &stdout, &stderr, nil); code > 1 {
				t.Errorf("run %d: exit %d %s", i, code, stderr.String())
			}
			for _, p := range []string{cpu, mem} {
				if st, err := os.Stat(p); err != nil || st.Size() == 0 {
					t.Errorf("run %d: %s not written: %v", i, p, err)
				}
			}
		})
	}
	wg.Wait()
}

// A profiled run that panics releases its turn: the next one profiles.
func TestProfileTurnSurvivesPanic(t *testing.T) {
	out := t.TempDir()
	c := &common{profile: filepath.Join(out, "a.cpu")}
	func() {
		defer func() { _ = recover() }()
		stop, err := c.startProfile()
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		panic("rule")
	}()
	c.profile = filepath.Join(out, "b.cpu")
	stop, err := c.startProfile()
	if err != nil {
		t.Fatal(err)
	}
	stop()
	stop()
}
