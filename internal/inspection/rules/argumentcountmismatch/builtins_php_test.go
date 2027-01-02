package argumentcountmismatch

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/stubs"
	"github.com/janalis/custos/internal/testing/phpcache"
)

// reflectCounts prints PHP's version, then each builtin function and method
// with its required and total parameter counts (-1 for a variadic one).
const reflectCounts = `
echo PHP_MAJOR_VERSION, ".", PHP_MINOR_VERSION, "\n";
function counts($name, $f) {
    echo strtolower($name), " ", $f->getNumberOfRequiredParameters(), " ", $f->isVariadic() ? -1 : $f->getNumberOfParameters(), "\n";
}
foreach (get_defined_functions()["internal"] as $name) {
    counts($name, new ReflectionFunction($name));
}
foreach (get_declared_classes() as $class) {
    $c = new ReflectionClass($class);
    foreach ($c->isInternal() ? $c->getMethods() : [] as $m) {
        if ($m->class === $c->name) {
            counts($m->class . "::" . $m->name, $m);
        }
    }
}`

// TestStubsCountParametersAsPHPDoes: a builtin whose stub declares other
// parameter counts than PHP enforces is listed in driftedStubs, or valid
// calls are reported.
func TestStubsCountParametersAsPHPDoes(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	out, err := phpcache.Run(php, "-d", "error_reporting=0", "-r", reflectCounts)
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	ver, err := phpversion.Parse(lines[0])
	if err != nil || ver.Below(phpversion.PHP85) || !phpversion.Max.AtLeast(ver) {
		t.Skipf("the list describes PHP 8.5 to %s, not %s", phpversion.Max, lines[0])
	}
	ix := stubs.Index()
	compared := 0
	for _, line := range lines[1:] {
		var name string
		var required, total int
		if _, err := fmt.Sscan(line, &name, &required, &total); err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		file, params, known := declared(ix, name, ver)
		if !known || !trustedBuiltin(file, name, ver) {
			continue
		}
		compared++
		missing, _ := bind(params, written{})
		accepted, capped := maximum(params)
		if !capped {
			accepted = -1
		}
		if len(missing) != required || accepted != total {
			t.Errorf("%s: the stub requires %d of %d parameters, PHP %d of %d: list it in driftedStubs", name, len(missing), accepted, required, total)
		}
	}
	if compared < 1000 {
		t.Errorf("only %d builtins compared", compared)
	}
}

// declared returns the stub declaration of a function or `class::method`.
func declared(ix *index.Index, name string, ver phpversion.Version) (file string, params []index.Param, ok bool) {
	class, method, isMethod := strings.Cut(name, "::")
	if !isMethod {
		f := ix.Function(name, ver)
		if f == nil {
			return "", nil, false
		}
		return f.File, f.Params, true
	}
	c := ix.Class(class, ver)
	if c == nil {
		return "", nil, false
	}
	for _, m := range c.Methods {
		if strings.EqualFold(m.Name, method) {
			if v := ix.FindMethod(class, method, ver); v != nil && strings.EqualFold(v.Class, c.FQN) {
				return c.File, v.Params, true
			}
		}
	}
	return "", nil, false
}
