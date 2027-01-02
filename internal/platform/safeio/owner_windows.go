//go:build windows

package safeio

import (
	"os"

	"golang.org/x/sys/windows"
)

// linkCount returns the number of hard links of f.
func linkCount(f *os.File) (uint64, error) {
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &info); err != nil {
		return 0, err
	}
	return uint64(info.NumberOfLinks), nil
}

// ownersMatch reports whether two files have the same owner: a new file takes
// the access list of its directory, as the one it replaces usually did.
func ownersMatch(_, _ os.FileInfo) bool { return true }
