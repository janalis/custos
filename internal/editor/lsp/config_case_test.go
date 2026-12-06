package lsp

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/semantic/index"
)

// The configuration's inputs, the event spelling their folder in another
// case (a filesystem ignoring it, as macOS's does).
func TestTouchesInAnotherCase(t *testing.T) {
	base := t.TempDir()
	writeTree(t, base, map[string]string{"Proj/custos.json": "{}", "Proj/rules/a.json": "{}"})
	inputs := []string{filepath.Join(base, "Proj", "custos.json"), filepath.Join(base, "Proj", "rules", "a.json"), filepath.Join(base, "Proj", "gone.json")}
	for _, c := range []struct {
		changed string
		typ     int
		want    bool
	}{
		{"proj/custos.json", 2, true},
		{"PROJ/Custos.JSON", 2, true},
		{"proj/RULES", 3, true},
		{"proj/rules", 1, true}, // moved into place, a.json there
		{"proj", 2, true},       // a folder replaced, merged into one change
		{"proj/custos.jso", 2, false},
	} {
		if got := touches(inputs, []fileChange{{URI: "file://" + filepath.Join(base, filepath.FromSlash(c.changed)), Type: c.typ}}); got != c.want {
			t.Errorf("%s %d: %v, want %v", c.changed, c.typ, got, c.want)
		}
	}
	if touches(inputs[2:], []fileChange{{URI: "file://" + filepath.Join(base, "proj"), Type: 1}}) {
		t.Error("a folder created without the input in it")
	}
	if !touches(inputs[2:], []fileChange{{URI: "file://" + filepath.Join(base, "proj"), Type: 2}}) {
		t.Error("a folder replaced, the input gone from it: no reload")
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

// A project path created in another case: the failed build is retried.
func TestCreatesProjectPathInAnotherCase(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "Proj")
	writeTree(t, root, map[string]string{"src/a.php": "<?php\n"})
	cfg := testConfig(root, "src")
	for _, created := range []string{"proj/SRC", "PROJ"} {
		if !createsProjectPath(cfg, []fileChange{{URI: "file://" + filepath.Join(base, filepath.FromSlash(created)), Type: 1}}) {
			t.Errorf("%s: no project path created", created)
		}
	}
	// Deleted and created, merged into one change.
	if !createsProjectPath(cfg, []fileChange{{URI: "file://" + filepath.Join(root, "src"), Type: 2}}) {
		t.Error("src replaced: no project path created")
	}
	if createsProjectPath(cfg, []fileChange{{URI: "file://" + filepath.Join(root, "src"), Type: 3}}) {
		t.Error("src deleted: a project path created")
	}
	if createsProjectPath(testConfig(root, "src/a.php"), []fileChange{{URI: "file://" + filepath.Join(root, "src", "a.php"), Type: 2}}) {
		t.Error("a project file saved: a project path created")
	}
}

// The vendor folder deleted as one event; a URI naming nothing.
func TestWorldChangedByAFolder(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "Proj")
	writeTree(t, root, map[string]string{"composer.json": "{}", "vendor/composer/installed.json": "{}"})
	s := &Server{}
	if !s.worldChanged(root, []fileChange{{URI: "file://" + filepath.Join(base, "proj", "Vendor"), Type: 3}}) {
		t.Error("vendor deleted: world kept")
	}
	if s.worldChanged(root, []fileChange{{URI: "file://", Type: 3}}) || touches([]string{"custos.json"}, []fileChange{{URI: "file://", Type: 3}}) {
		t.Error("a URI naming nothing changed the world or the configuration")
	}
}

// What a folder event rebuilds: deleted, the world; created or changed,
// once installed.json is in it (moved into place). The filesystem root
// names nothing.
func TestWorldChangedByFolderEvents(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "Proj")
	writeTree(t, root, map[string]string{"composer.json": "{}"})
	s := &Server{index: index.New(nil), worldKey: project.ComposerWorldKey(root)}
	vendor := "file://" + filepath.Join(root, "vendor")
	if s.worldChanged(root, []fileChange{{URI: vendor, Type: 1}}) {
		t.Error("vendor created empty: world rebuilt")
	}
	writeTree(t, root, map[string]string{"vendor/composer/installed.json": "{}"})
	if !s.worldChanged(root, []fileChange{{URI: vendor, Type: 1}}) {
		t.Error("vendor moved into place: world kept")
	}
	if !s.worldChanged(root, []fileChange{{URI: vendor, Type: 2}}) {
		t.Error("vendor replaced, reported changed: world kept")
	}
	if !s.worldChanged(root, []fileChange{{URI: vendor, Type: 3}}) {
		t.Error("vendor deleted: world kept")
	}
	writeTree(t, root, map[string]string{"src/a.php": "<?php\n"}) // every project path there
	slash := "file://" + string(filepath.Separator)
	if s.worldChanged(root, []fileChange{{URI: slash, Type: 3}}) || touches([]string{filepath.Join(root, "custos.json")}, []fileChange{{URI: slash, Type: 3}}) ||
		createsProjectPath(testConfig(root, "src"), []fileChange{{URI: slash, Type: 1}}) {
		t.Error("the filesystem root changed the world or the configuration")
	}
}

// composer.json alone (the vendor directory elsewhere): its folder
// deleted rebuilds the world, an unchanged key does not.
func TestWorldChangedByComposerAlone(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "Proj")
	writeTree(t, root, map[string]string{"composer.json": `{"config":{"vendor-dir":"../deps"},"autoload":{"psr-4":{"A\\":"src/"}}}`})
	s := &Server{index: index.New(nil), worldKey: project.ComposerWorldKey(root)}
	if s.worldChanged(root, []fileChange{{URI: "file://" + filepath.Join(root, "composer.json"), Type: 2}}) {
		t.Error("composer.json unchanged: world rebuilt")
	}
	writeTree(t, root, map[string]string{"composer.json": `{"config":{"vendor-dir":"../deps"},"autoload":{"psr-4":{"B\\":"src/"}}}`})
	if !s.worldChanged(root, []fileChange{{URI: "file://" + filepath.Join(base, "proj"), Type: 3}}) {
		t.Error("the root deleted, composer.json changed: world kept")
	}
}

// The configuration and world checks of a git checkout's batch: a thousand
// PHP files changed below the root, none an input.
func BenchmarkConfigInputsChecks(b *testing.B) {
	root := filepath.Join(b.TempDir(), "Proj")
	writeTree(b, root, map[string]string{"composer.json": "{}", "custos.json": "{}"})
	inputs := []string{filepath.Join(root, "custos.json"), filepath.Join(root, "rules", "a.json")}
	changes := make([]fileChange, 1000)
	for i := range changes {
		changes[i] = fileChange{URI: "file://" + filepath.Join(root, "src", "Module", fmt.Sprintf("C%d.php", i)), Type: 2}
	}
	s := &Server{index: index.New(nil), worldKey: project.ComposerWorldKey(root)}
	b.ReportAllocs()
	for b.Loop() {
		if touches(inputs, changes) || s.worldChanged(root, changes) {
			b.Fatal("a PHP file taken for an input")
		}
	}
}
