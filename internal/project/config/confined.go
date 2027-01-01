package config

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/platform/safeio"
)

// LoadConfined loads settings at exactly root, without ancestor discovery or
// following links outside the root. The caller owns the root handle; extra
// is as for Load.
func LoadConfined(root *os.Root, extra ...analysis.Rule) (*Config, error) {
	read := func(name string) ([]byte, error) { return safeio.ReadRootFile(root, name, MaxFileSize) }

	var settings File
	b, err := read(FileName)
	if err == nil {
		if err := json.Unmarshal(b, &settings); err != nil {
			return nil, DecodeError(FileName, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	// Validate Composer access even when the chosen PHP version is explicit.
	if _, err := read("composer.json"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return resolve("config", root.Name(), settings, read, extra)
}

// ResolveCaptured resolves settings from a captured input manifest (extra
// as for Load).
func ResolveCaptured(root string, sources map[string][]byte, extra ...analysis.Rule) (*Config, error) {
	var settings File
	if b := sources[FileName]; b != nil {
		if err := json.Unmarshal(b, &settings); err != nil {
			return nil, DecodeError(FileName, err)
		}
	}
	return resolve("config", root, settings, func(name string) ([]byte, error) {
		b, ok := sources[name]
		if !ok {
			return nil, os.ErrNotExist
		}
		return b, nil
	}, extra)
}
