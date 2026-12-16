package format

import (
	"bytes"
	"fmt"
	"reflect"
)

// Every test of the package checks that a kept rendering is what a new
// one would be.
func init() {
	keptCheck = func(e *engine, k *rendering) {
		out, changes := e.emit()
		if !bytes.Equal(out, k.out) || !reflect.DeepEqual(changes, k.changes) {
			panic(fmt.Sprintf("kept rendering differs:\n%s\nfresh:\n%s", k.out, out))
		}
	}
}
