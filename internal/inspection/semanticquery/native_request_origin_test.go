package semanticquery

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

func TestNativeRequestSourceBoundaries(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want bool
	}{
		{`probe($_POST["x"]);`, true},
		{`probe("text"[0]);`, false},
		{`function read(){probe($_POST["x"]);}`, true},
		{`$f=function(){$_POST["x"]="derived";};probe($_POST["x"]);`, true},
		{`$_POST["x"]++;probe($_POST["x"]);`, false},
		{`unset($_POST["x"]);probe($_POST["x"]);`, false},
		{`$alias=&$_POST;probe($_POST["x"]);`, false},
		{`strlen("a");probe($_POST["x"]);`, true},
		{`sanitizeRequest();probe($_POST["x"]);`, false},
		{`$l=ldap_connect("h");probe($_POST["x"]);`, true},
		{`$w=new XMLWriter();$w->openMemory();probe($_POST["x"]);`, true},
		{`$w->$m();probe($_POST["x"]);`, false},
		{`$d=new D;probe($_POST["x"]);`, true},
		{`$d=new class {};probe($_POST["x"]);`, true},
		{`$d=new class($_POST["x"]) {};probe($_POST["x"]);`, false},
		{`session_start();probe($_POST["x"]);`, true},
		{`$c=connect();$d=$c->open();$e=C::make();$n=new D();probe($_POST["x"]);`, true},
		{`if(!preg_match("/a/",$_POST["x"])){return;}probe($_POST["x"]);`, false},
		{`$ok=valid($_POST);probe($_POST["x"]);`, false},
		{`$ok=$v->valid($_POST["x"]);probe($_POST["x"]);`, false},
		{`$v=new Validator($GLOBALS);probe($_POST["x"]);`, false},
		{`$r=call_user_func("clean");probe($_POST["x"]);`, false},
		{`include "clean.php";probe($_POST["x"]);`, false},
		{`eval($code);probe($_POST["x"]);`, false},
		{`foreach($_POST as &$v){$v="a";}probe($_POST["x"]);`, false},
		{`foreach($rows as $_POST["x"]){}probe($_POST["x"]);`, false},
		{`foreach($_POST as $k=>$v){$l=$v;}probe($_POST["x"]);`, true},
		{`probe($_POST["x"]);$_POST["x"]="a";`, true},
		{`$s->sanitize();probe($_POST["x"]);`, false},
		{`Sanitizer::sanitize();probe($_POST["x"]);`, false},
		{`new Sanitizer();probe($_POST["x"]);`, false},
		{`$GLOBALS["_POST"]=["x"=>"derived"];probe($_POST["x"]);`, false},
		{strings.Repeat(`$x=1;`, 1400) + `probe($_POST["x"]);`, false},
	} {
		t.Run(tc.src, func(t *testing.T) {
			ran := false
			probeNative(t, tc.src, func(ctx *analysis.Context, c *syntax.FuncCall) {
				source, ok := CallArgument(c.Args, 0, "value").(*syntax.ArrayDimFetch)
				if !ok {
					t.Fatal("missing source access")
				}
				if got := NativeRequestUnwritten(ctx, source); got != tc.want {
					t.Fatalf("got %v want %v", got, tc.want)
				}
				if got := NativeRequestUnwritten(ctx, source); got != tc.want {
					t.Fatal("memo changed source proof")
				}
				ran = true // the engine recovers from a panic of the query
			})
			if !ran {
				t.Fatal("no answer")
			}
		})
	}
}
