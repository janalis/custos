package complexity

import (
	"slices"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// A serialization fact lists the reasons its growth path is unproven in one
// fixed order, once each, however often the snapshot is rebuilt: full and
// incremental builds must agree.
func TestSerializationUnknownReasonsHaveOneOrder(t *testing.T) {
	src := `<?php
class Collector {
    protected function keyFor($state) {
        foreach ($state['excluded'] as $key) {
            unset($state[$key]);
        }
        foreach ($state['skipped'] as $key) {
            unset($state[$key]);
        }
        return serialize($state);
    }
    public function collect($items) {
        $state = [];
        foreach ($items as $item) {
            $state['errors'][] = $item;
            echo $this->keyFor($state);
        }
    }
}
`
	want := []string{
		"work follows the sum of retained state sizes; payload sizes and iteration count are not proven",
		"overridable helper dispatch is not proven",
		"configured exclusions may remove the growth path",
	}
	for range 40 {
		f := syntax.ParseBest("c.php", []byte(src), syntax.Options{})
		facts := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f)
		i := slices.IndexFunc(facts, func(f ScanFact) bool { return f.Kind == GrowingStateSerialization })
		if i < 0 {
			t.Fatalf("no serialization fact: %+v", facts)
		}
		if !slices.Equal(facts[i].Unknown, want) {
			t.Fatalf("unknown reasons %q, want %q", facts[i].Unknown, want)
		}
	}
}
