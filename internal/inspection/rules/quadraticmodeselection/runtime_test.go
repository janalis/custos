package quadraticmodeselection

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/testing/phpcache"
)

func TestMixedIdentityAndRandomCases(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	fixed := rewritten(t, example)
	for _, prefix := range []string{"", "declare(strict_types=1);", "namespace IndexProof; function is_int($v){throw new \\RuntimeException('shadow');} function is_string($v){throw new \\RuntimeException('shadow');}"} {
		program := prefix + strings.TrimPrefix(strings.Replace(example, "function mode(", "function beforeProof(", 1), "<?php ") + strings.TrimPrefix(strings.Replace(fixed, "function mode(", "function afterProof(", 1), "<?php ") + `mt_srand(617);$pool=[0,1,-1,PHP_INT_MIN,PHP_INT_MAX,'0','1','-1','','01','i:1','s:1',"\0","x\0y","é"];for($case=0;$case<1500;$case++){$values=[];$queries=[];for($i=0,$n=mt_rand(0,35);$i<$n;$i++){$values[$i%2?'v'.$i:$i*3]=$pool[mt_rand(0,count($pool)-1)];}for($i=0,$n=mt_rand(0,35);$i<$n;$i++){$queries[$i%2?'q'.$i:$i*3]=$pool[mt_rand(0,count($pool)-1)];}if(beforeProof($values)!==afterProof($values)){throw new \RuntimeException('case '.$case);}}echo 'ok';`
		out, err := phpcache.Run(php, "-n", "-r", program)
		if err != nil || string(out) != "ok" {
			t.Fatalf("%v %s", err, out)
		}
	}
}
