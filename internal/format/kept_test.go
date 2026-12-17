package format

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"
)

// Every test of the package checks that a kept rendering is what a new
// one would be; benchmarks turn the check off (shippedPath).
func init() {
	keptCheck = func(e *engine, k *rendering) {
		out, changes := e.emit()
		if !bytes.Equal(out, k.out) || !reflect.DeepEqual(changes, k.changes) {
			panic(fmt.Sprintf("kept rendering differs:\n%s\nfresh:\n%s", k.out, out))
		}
	}
}

// TestKeptRenderingDroppedByJoin: joining a one-line anonymous class's
// arguments removes their trailing comma without moving a unit; the
// rendering kept before it must not become the output.
func TestKeptRenderingDroppedByJoin(t *testing.T) {
	r, err := Resolve("laravel", false)
	if err != nil {
		t.Fatal(err)
	}
	res := Source("a.php", []byte("<?php\n\n$x = new class($a, $b,) {};\n"), Options{Settings: &r.Settings})
	if got, want := string(res.Output), "<?php\n\n$x = new class($a, $b) {};\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// shippedPath turns the kept-rendering check off for the rest of b, so
// that a benchmark measures what the binary runs.
func shippedPath(b *testing.B) {
	check := keptCheck
	keptCheck = nil
	b.Cleanup(func() { keptCheck = check })
}
