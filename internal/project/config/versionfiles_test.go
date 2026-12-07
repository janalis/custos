package config

import (
	"os"
	"slices"
	"testing"
)

// VersionFiles lists every file a configuration reads besides custos.json,
// its rule files and the other tools' format settings: the editor follows
// their edits by this list.
func TestVersionFilesListsTheFilesRead(t *testing.T) {
	var names []string
	read := func(name string) ([]byte, error) {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
		return nil, os.ErrNotExist
	}
	if _, err := resolve(t.TempDir(), File{}, read); err != nil {
		t.Fatal(err)
	}
	formats := slices.Concat([]string{"pint.json"}, csFixerFiles, magoFiles)
	names = slices.DeleteFunc(names, func(name string) bool { return slices.Contains(formats, name) })
	slices.Sort(names)
	want := slices.Sorted(slices.Values(VersionFiles))
	if !slices.Equal(names, want) {
		t.Fatalf("read %q, VersionFiles %q", names, want)
	}
}
