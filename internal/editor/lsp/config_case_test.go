package lsp

import (
	"path/filepath"
	"testing"
)

// The configuration's inputs, the event spelling their folder in another
// case (a filesystem ignoring it, as macOS's does).
func TestTouchesInAnotherCase(t *testing.T) {
	base := filepath.Join(string(filepath.Separator), "w")
	inputs := []string{filepath.Join(base, "Proj", "custos.json"), filepath.Join(base, "Proj", "rules", "a.json")}
	for _, changed := range []string{"proj/custos.json", "PROJ/Custos.JSON", "proj/RULES", "proj"} {
		if !touches(inputs, []fileChange{{URI: "file://" + filepath.Join(base, filepath.FromSlash(changed)), Type: 2}}) {
			t.Errorf("%s: not an input", changed)
		}
	}
	if touches(inputs, []fileChange{{URI: "file://" + filepath.Join(base, "proj", "custos.jso"), Type: 2}}) {
		t.Error("custos.jso taken for an input")
	}
}

// composer.json and installed.json, spelled in another case.
func TestWorldChangedInAnotherCase(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "Proj")
	writeTree(t, root, map[string]string{"composer.json": `{"autoload":{"psr-4":{"A\\":"src/"}}}`, "vendor/composer/installed.json": "{}"})
	s := &Server{}
	if !s.worldChanged(root, []fileChange{{URI: "file://" + filepath.Join(base, "proj", "vendor", "Composer", "installed.json"), Type: 2}}) {
		t.Error("installed.json in another case: world kept")
	}
	if !s.worldChanged(root, []fileChange{{URI: "file://" + filepath.Join(base, "PROJ", "Composer.json"), Type: 2}}) {
		t.Error("composer.json in another case: world kept")
	}
}
