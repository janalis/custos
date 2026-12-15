package infer_test

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/infer"
	"github.com/janalis/custos/internal/semantic/names"
	"github.com/janalis/custos/internal/semantic/stubs"
)

// HeldType types an assignment target as what it is assigned, unless it is
// a property whose type is known.
func TestHeldType(t *testing.T) {
	src := `<?php
class C {
    public float $f;
    public $u;
    public static ?int $s;
    function m() {
        $v = 'a';
        $a = []; $a['k'] = 1;
        $this->f = 1;
        $this->u = new C();
        self::$s = 2;
        return $v;
    }
}`
	f := syntax.Parse("t.php", []byte(src), syntax.Options{Version: phpversion.PHP84})
	ix := index.New(stubs.Index())
	ix.Add(index.Extract(f))
	env := infer.NewEnv(f, names.New(f), ix, phpversion.PHP84, infer.Options{})
	for marker, want := range map[string]string{
		"$v = ":       "string",
		"$a['k'] = ":  "int",
		"$this->f = ": "float",
		"$this->u = ": `\C`,
		"self::$s = ": "int|null",
		"$v;":         "string",
	} {
		at := uint32(strings.Index(src, marker))
		var target syntax.Expr
		for _, n := range syntax.PathAt(f, at) {
			// The widest expression starting at the marker: the target.
			if e, ok := n.(syntax.Expr); ok && e.Span().Start == at {
				if _, assign := e.(*syntax.Assign); !assign {
					target = e
					break
				}
			}
		}
		if got := env.HeldType(target).String(); got != want {
			t.Errorf("%s: %s, want %s", marker, got, want)
		}
	}
}
