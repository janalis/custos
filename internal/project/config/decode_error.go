package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
)

// DecodeError describes err, from decoding the JSON of name, for users: a
// value of the wrong type names its key and the JSON type expected rather
// than Go's types.
func DecodeError(name string, err error) error {
	var te *json.UnmarshalTypeError
	if errors.As(err, &te) {
		field := te.Field
		if field == "" {
			field = "value"
		}
		return fmt.Errorf("%s: %s: want %s, got %s", name, field, jsonKind(te.Type), te.Value)
	}
	return fmt.Errorf("%s: %w", name, err)
}

// jsonKind names the JSON values that decode into t.
func jsonKind(t reflect.Type) string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.String:
		return "a string"
	case reflect.Bool:
		return "true or false"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return "a number"
	case reflect.Slice, reflect.Array:
		return "a list"
	default: // maps and structs
		return "an object"
	}
}
