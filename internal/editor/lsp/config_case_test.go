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
	for _, c := range []struct {
		changed string
		typ     int
		want    bool
	}{
		{"proj/custos.json", 2, true},
		{"PROJ/Custos.JSON", 2, true},
		{"proj/RULES", 3, true},
		{"proj", 1, true},
		{"proj", 2, false}, // a folder's own change
	} {
		if got := touches(inputs, []fileChange{{URI: "file://" + filepath.Join(base, filepath.FromSlash(c.changed)), Type: c.typ}}); got != c.want {
			t.Errorf("%s %d: %v, want %v", c.changed, c.typ, got, c.want)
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

// What a folder event rebuilds: deleted, the world; changed or created,
// nothing (the file's own creation is reported). The filesystem root names
// nothing.
func TestWorldChangedByFolderEvents(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "Proj")
	writeTree(t, root, map[string]string{"composer.json": "{}", "vendor/composer/installed.json": "{}"})
	s := &Server{}
	vendor := "file://" + filepath.Join(root, "vendor")
	if s.worldChanged(root, []fileChange{{URI: vendor, Type: 1}}) || s.worldChanged(root, []fileChange{{URI: vendor, Type: 2}}) {
		t.Error("vendor created or changed: world rebuilt")
	}
	if !s.worldChanged(root, []fileChange{{URI: vendor, Type: 3}}) {
		t.Error("vendor deleted: world kept")
	}
	if !s.worldChanged(root, []fileChange{{URI: "file://" + filepath.Join(root, "vendor", "composer", "installed.json"), Type: 1}}) {
		t.Error("installed.json created: world kept")
	}
	writeTree(t, root, map[string]string{"src/a.php": "<?php\n"}) // every project path there
	slash := "file://" + string(filepath.Separator)
	if s.worldChanged(root, []fileChange{{URI: slash, Type: 3}}) || touches([]string{filepath.Join(root, "custos.json")}, []fileChange{{URI: slash, Type: 3}}) ||
		createsProjectPath(testConfig(root, "src"), []fileChange{{URI: slash, Type: 1}}) {
		t.Error("the filesystem root changed the world or the configuration")
	}
}

// The project folder deleted, with its composer.json: the world is
// rebuilt; composer.json created in it again too.
func TestWorldChangedByTheRootDeleted(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "Proj")
	s := &Server{worldKey: "kept"}
	if !s.worldChanged(root, []fileChange{{URI: "file://" + filepath.Join(base, "proj"), Type: 3}, {URI: "file://" + root, Type: 3}}) {
		t.Error("the root deleted: world kept")
	}
	writeTree(t, root, map[string]string{"composer.json": `{"autoload":{"psr-4":{"A\\":"src/"}}}`})
	if !s.worldChanged(root, []fileChange{{URI: "file://" + filepath.Join(root, "composer.json"), Type: 1}}) {
		t.Error("composer.json created: world kept")
	}
}
