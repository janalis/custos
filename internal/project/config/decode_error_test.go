package config

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestDecodeError(t *testing.T) {
	for src, want := range map[string]string{
		`{"php": 8.1}`:                         "f: php: want a string, got number",
		`{"rules": {"X": {"enabled": "yes"}}}`: "f: rules.X.enabled: want true or false, got string",
		`{"paths": "src"}`:                     "f: paths: want a list, got string",
		`{"rules": []}`:                        "f: rules: want an object, got array",
		`[]`:                                   "f: value: want an object, got array",
		`{`:                                    "f: unexpected end of JSON input",
	} {
		var f File
		err := DecodeError("f", json.Unmarshal([]byte(src), &f))
		if err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%s: %v, want %s", src, err, want)
		}
	}
}

func TestJSONKindNumber(t *testing.T) {
	if got := jsonKind(reflect.TypeFor[*float64]()); got != "a number" {
		t.Errorf("jsonKind = %q", got)
	}
}
