package jsonencodenonfinitenumber

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestContracts(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want int
	}{
		{"<?php\njson_encode(['amount' => INF], JSON_THROW_ON_ERROR);\n", 1},
		{"<?php\njson_encode(['amount' => 12], JSON_THROW_ON_ERROR);\n", 0},
		{"<?php other();", 0},
		{"<?php json_encode(-INF);", 1},
		{"<?php json_encode(NAN,JSON_PARTIAL_OUTPUT_ON_ERROR);", 0},
		{"<?php json_encode(INF,$flags);", 0},
		{"<?php json_encode([1,['x'=>-INF]]);", 1},
		{"<?php json_encode([[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[INF]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]]);", 0},
		{"<?php function unreachable(){return;\njson_encode(['amount' => INF], JSON_THROW_ON_ERROR);\n}", 0},
		{"<?php \njson_encode(['amount' => INF], JSON_THROW_ON_ERROR);\n function broken(", 0},
	} {
		e := ruletest.Engine(t, New(), 0)
		got := e.Analyze(syntax.Parse("test.php", []byte(tc.src), syntax.Options{}))
		if len(got) != tc.want {
			t.Errorf("%s: got %d findings, want %d: %+v", tc.src, len(got), tc.want, got)
		}
	}
}

func BenchmarkContracts(b *testing.B) {
	e := ruletest.Engine(b, New(), 0)
	src := []byte(`<?php json_encode(['data'=>[1,2,3,['value'=>INF]]]);`)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(syntax.Parse("bench.php", src, syntax.Options{}))
	}
}
