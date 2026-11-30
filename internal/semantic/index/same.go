package index

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"reflect"
	"slices"

	"github.com/janalis/custos/internal/php/syntax"
)

var spanType = reflect.TypeFor[syntax.Span]()

// SameDeclarations reports whether a and b, two extractions of one file,
// declare the same symbols with the same facts, wherever they sit: they
// differ at most in source positions, which give no other file a type, and
// in the digest of their bytes. It compares their fingerprints, so the
// language server's updates and the command line's flow cache agree on
// what a change of declarations is.
func SameDeclarations(a, b *FileSymbols) bool {
	if a == nil || b == nil {
		return a == b
	}
	return Fingerprint(a) == Fingerprint(b)
}

// Fingerprint hashes fs as SameDeclarations compares it: two extractions
// SameDeclarations calls the same have the same fingerprint, and any other
// difference changes it but for a SHA-256 collision. Unlike Digest, it is
// stable across processes, so a cache kept between runs can compare
// declarations it no longer holds.
func Fingerprint(fs *FileSymbols) [sha256.Size]byte {
	var buf []byte
	if fs != nil {
		x := *fs
		x.Digest = 0
		// Loaders describe the bodies of ordinary named functions and
		// methods, which edits change often, and only the Composer world
		// reads them, built when the project is indexed (an editor buffer
		// never rebuilds it): a body edit testing another prefix changes
		// nothing the print guards.
		x.Loaders = nil
		buf = appendValue(buf, reflect.ValueOf(&x), nil)
	}
	return sha256.Sum256(buf)
}

// FingerprintWithout is Fingerprint leaving out the struct fields named in
// skip, wherever they occur: for a consumer that reads none of them, such
// as the facts extraction derives from function bodies.
func FingerprintWithout(fs *FileSymbols, skip map[string]bool) [sha256.Size]byte {
	var buf []byte
	if fs != nil {
		x := *fs
		x.Digest = 0
		x.Loaders = nil
		buf = appendValue(buf, reflect.ValueOf(&x), skip)
	}
	return sha256.Sum256(buf)
}

// appendValue appends the encoding of a to buf, as sameValue compares it:
// every syntax.Span the same, nil distinct from empty, maps in key order.
func appendValue(buf []byte, a reflect.Value, skip map[string]bool) []byte {
	if a.Type() == spanType {
		return buf
	}
	switch a.Kind() {
	case reflect.Pointer:
		if a.IsNil() {
			return append(buf, 0)
		}
		return appendValue(append(buf, 1), a.Elem(), skip)
	case reflect.Struct:
		for i := range a.NumField() {
			if !skip[a.Type().Field(i).Name] {
				buf = appendValue(buf, a.Field(i), skip)
			}
		}
		return buf
	case reflect.Slice, reflect.Array:
		if a.Kind() == reflect.Slice && a.IsNil() {
			return append(buf, 0)
		}
		buf = binary.AppendUvarint(buf, uint64(a.Len())+1)
		for i := range a.Len() {
			buf = appendValue(buf, a.Index(i), skip)
		}
		return buf
	case reflect.Map:
		if a.IsNil() {
			return append(buf, 0)
		}
		buf = binary.AppendUvarint(buf, uint64(a.Len())+1)
		type entry struct {
			key   []byte
			value reflect.Value
		}
		entries := make([]entry, 0, a.Len())
		for it := a.MapRange(); it.Next(); {
			entries = append(entries, entry{appendValue(nil, it.Key(), skip), it.Value()})
		}
		slices.SortFunc(entries, func(x, y entry) int { return bytes.Compare(x.key, y.key) })
		for _, e := range entries {
			buf = appendValue(append(buf, e.key...), e.value, skip)
		}
		return buf
	case reflect.String:
		buf = binary.AppendUvarint(buf, uint64(a.Len()))
		return append(buf, a.String()...)
	case reflect.Bool:
		if a.Bool() {
			return append(buf, 1)
		}
		return append(buf, 0)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return binary.AppendVarint(buf, a.Int())
	}
	return binary.AppendUvarint(buf, a.Uint()) // the other kinds symbols hold
}
