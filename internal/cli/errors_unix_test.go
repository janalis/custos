//go:build !windows

package cli

// What the system says of a file that is missing, and of one that may not be
// opened.
const (
	missingText = "no such file"
	deniedText  = "permission denied"
)
