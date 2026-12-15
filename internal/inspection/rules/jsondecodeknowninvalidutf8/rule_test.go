package jsondecodeknowninvalidutf8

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
		{"<?php\njson_decode(\"\\\"\\xFF\\\"\", true, 512, JSON_THROW_ON_ERROR);\n", 1},
		{"<?php\njson_decode('{}', true, 512, JSON_THROW_ON_ERROR);\n", 0},
		{"<?php other();", 0},
		{"<?php json_decode(\"\\xFF\",true,512,$flags);", 0},
		{"<?php json_decode(\"\\xFF\",true,512,JSON_INVALID_UTF8_SUBSTITUTE);", 0},
		{"<?php json_decode(\"\\xFF\");", 1},
		{"<?php function unreachable(){return;\njson_decode(\"\\\"\\xFF\\\"\", true, 512, JSON_THROW_ON_ERROR);\n}", 0},
		{"<?php \njson_decode(\"\\\"\\xFF\\\"\", true, 512, JSON_THROW_ON_ERROR);\n function broken(", 0},
	} {
		e := ruletest.Engine(t, New(), 0)
		got := e.Analyze(syntax.Parse("test.php", []byte(tc.src), syntax.Options{}))
		if len(got) != tc.want {
			t.Errorf("%s: got %d findings, want %d: %+v", tc.src, len(got), tc.want, got)
		}
	}
}
