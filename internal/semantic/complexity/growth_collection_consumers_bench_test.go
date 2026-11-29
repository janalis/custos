package complexity

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func BenchmarkGrowingCollectionReductions(b *testing.B) {
	file := syntax.ParseBest("reductions.php", []byte(`<?php function f(array $items) {
$numbers=[]; $strings=[];
foreach($items as $item) {
if(is_int($item)) {$numbers[]=$item; array_sum($numbers);}
if(is_string($item)) {$strings[]=$item; implode(',', $strings); array_unique($strings);}
}
}`), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		BuildScanSnapshot([]*syntax.File{file}, nil, phpversion.PHP84)
	}
}
