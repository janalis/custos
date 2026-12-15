package index

import "testing"

func TestFiles(t *testing.T) {
	ix := New(nil)
	ix.Add(&FileSymbols{Path: "b.php"})
	ix.Add(&FileSymbols{Path: "a.php"})
	files := ix.Files()
	if len(files) != 2 || files[0].Path != "a.php" || files[1].Path != "b.php" {
		t.Fatalf("%+v", files)
	}
}
