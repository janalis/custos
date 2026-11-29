package project

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func BenchmarkBuildScanCosts(b *testing.B) {
	sources := map[string][]byte{
		"helper.php": []byte(`<?php function cursorScan($text,$offset,&$next){$next=$offset;$tail=substr($text,$offset);preg_match('/x/',$tail,$match);$next+=strlen($match[0]);}`),
		"caller.php": []byte(`<?php function consume($text){$offset=0;while($offset<strlen($text)){cursorScan($text,$offset,$next);$offset=$next;}}`),
	}
	b.ReportAllocs()
	for b.Loop() {
		BuildScanCosts(nil, nil, sources, syntax.Options{}, nil, phpversion.PHP84)
	}
}
