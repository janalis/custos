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
class Base { protected int $n; }
/** @phpstan-require-extends Base */
trait R {
    function r() { $this->n = '5'; }
}
trait T {
    public int $t;
    public static string $ts;
    function tr() { $this->t = 1.5; self::$ts = 1; }
}
class C {
    public float $f;
    public $u;
    private $p = 1;
    /** @var int */
    public $d;
    public static ?int $s;
    public ?C $c;
    /** @var list<C> */
    public array $items;
    /** @var array<string, int> */
    public ?array $na;
    function mixed(): mixed { return 1; }
    function m(\ArrayAccess $o, string $str, $x, C&\Countable $both) {
        $both->f = 2;
        $z = null; $z[] = 1;
        $this->items = [];
        $this->na = null;
        $m = $this->mixed(); $m['k'] = 1;
        $v = 'a';
        $a = []; $a['k'] = 1;
        $n['k'] = true;
        $o['k'] = 1;
        $str[0] = 5;
        $this->f = 1;
        $this->u = new C();
        $this->p = new C();
        $this->d = 'x';
        self::$s = 2;
        if ($this->c === null) { $this->c = new C(); }
        $this->{$x} = 1;
        $x->q = 1;
        static::${$x} = 1;
        [$l] = [1];
        return $v;
    }
}`
	f := syntax.Parse("t.php", []byte(src), syntax.Options{Version: phpversion.PHP84})
	ix := index.New(stubs.Index())
	ix.Add(index.Extract(f))
	env := infer.NewEnv(f, names.New(f), ix, phpversion.PHP84, infer.Options{})
	for marker, want := range map[string]string{
		"$v = ":            "string",
		"$a['k'] = ":       "int",
		"$n['k'] = ":       "true",
		"$o['k'] = ":       "mixed",
		"$str[0] = ":       "string",
		"$this->f = ":      "float",
		"$this->u = ":      `\C`,
		"$this->p = ":      `\C`,
		"$this->d = ":      "string",
		"self::$s = ":      "int|null",
		"$this->c = new":   `\C|null`,
		"$this->t = ":      "int",
		"$this->{$x} = ":   "int",
		"$x->q = ":         "int",
		"static::${$x} = ": "int",
		"$v;":              "string",
		"$this->na = ":     "int[]|null",
		"$z[] = ":          "int",
		"$m['k'] = ":       "int",
		"$this->items = ":  `\C[]`,
		"$this->n = ":      "int",
		"self::$ts = ":     "string",
		"$both->f = ":      "float",
		"[$l] = ":          "array",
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
		// The native environment ignores PHPDoc: the refinement of a
		// property, and the classes a trait requires.
		if native, ok := map[string]string{"$this->items = ": "array", "$this->n = ": "string"}[marker]; ok {
			if got := env.Native().HeldType(target).String(); got != native {
				t.Errorf("native %s: %s, want %s", marker, got, native)
			}
		}
	}
}
