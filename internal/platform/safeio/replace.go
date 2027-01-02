package safeio

import (
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ErrChanged is returned when a file to replace no longer holds the bytes
// its replacement was computed from.
var ErrChanged = errors.New("the file changed meanwhile, left unchanged")

// errInPlace is returned by Replace when only writing into the file itself
// can keep what the file is: its owner, or a directory nothing can be
// created in.
var errInPlace = errors.New("cannot be replaced by a new file")

// Replacement is a new content for a file, computed from its old one.
type Replacement struct {
	// Name is the file's name within its directory.
	Name     string
	Old, New []byte
	Perm     os.FileMode
	// Temp names the temporary file the new content is written to first.
	Temp string
	// KeepOwner refuses (errInPlace) to replace a file by one of another
	// owner or group.
	KeepOwner bool
	// Sync flushes the new content to the disk before it takes the name.
	Sync bool
	// Open creates the temporary file (see CreateTemporary).
	Open func(parent *os.Root, name string, perm os.FileMode) (*os.File, error)
	// BeforeCommit, when set (tests only), runs before the last comparison.
	BeforeCommit func(parent *os.Root, name string)
}

// CreateTemporary creates the file name, which must not exist.
func CreateTemporary(parent *os.Root, name string, perm os.FileMode) (*os.File, error) {
	return parent.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
}

// Replace gives the file r.Name of parent its new content in one step: a
// reader, or an interruption, finds the old content or the new one. A file
// that is a link, or does not hold r.Old with the permissions r.Perm, is
// left alone. The comparison is made again just before the exchange, which
// leaves a concurrent write a very short window to be lost in.
func Replace(ctx context.Context, parent *os.Root, r Replacement) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	st, err := parent.Lstat(r.Name)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() || st.Mode().Perm() != r.Perm {
		return errors.New("target type or permissions changed")
	}
	if err := unchanged(parent, r.Name, r.Old); err != nil {
		return err
	}
	f, err := r.Open(parent, r.Temp, r.Perm)
	if err != nil {
		return errors.Join(errInPlace, err)
	}
	defer func() { _ = parent.Remove(r.Temp) }()
	_, err = f.Write(r.New)
	if err == nil {
		err = f.Chmod(r.Perm)
	}
	if err == nil && r.Sync {
		err = f.Sync()
	}
	created, statErr := f.Stat()
	if err := cmp.Or(err, statErr, f.Close()); err != nil {
		return err
	}
	if r.KeepOwner && !sameOwner(st, created) {
		return errInPlace
	}
	if r.BeforeCommit != nil {
		r.BeforeCommit(parent, r.Name)
	}
	if err := unchanged(parent, r.Name, r.Old); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := parent.Rename(r.Temp, r.Name); err != nil {
		return errors.Join(errInPlace, err)
	}
	return nil
}

// unchanged returns ErrChanged when the file name of parent does not hold
// exactly content, or the error that kept it from being read. The name may
// be any the system accepts, such as one that is not UTF-8.
func unchanged(parent *os.Root, name string, content []byte) error {
	f, err := parent.OpenFile(name, os.O_RDONLY|rootReadFlags, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	return compare(f, content)
}

// compare returns ErrChanged when f does not hold exactly content.
func compare(f io.Reader, content []byte) error {
	b, err := io.ReadAll(io.LimitReader(f, int64(len(content))+1))
	if err == nil && string(b) != string(content) {
		err = ErrChanged
	}
	return err
}

// ReplaceFile gives the file at path the content replacement, computed from
// the content old, unless it changed meanwhile (ErrChanged). It is replaced
// in one step (see Replace) where that keeps the file what it is; a file
// with several hard links, or that another user owns, or whose directory
// takes no new file, is compared and then written in place. A file the
// user may not write is refused either way.
func ReplaceFile(path string, old, replacement []byte, perm os.FileMode) error {
	parent, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer parent.Close()
	name := filepath.Base(path)
	links, err := writable(parent, name)
	if err == nil && links == 1 {
		err = Replace(context.Background(), parent, Replacement{
			Name: name, Old: old, New: replacement, Perm: perm, KeepOwner: true,
			Temp: ".custos-" + rand.Text() + ".tmp", Open: CreateTemporary, BeforeCommit: beforeReplace,
		})
	}
	if err == nil && links > 1 || errors.Is(err, errInPlace) {
		err = rewrite(parent, name, old, replacement)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// writable opens the file name of parent for writing, without changing it,
// and returns its number of hard links: a rename would replace a file its
// permissions protect.
func writable(parent *os.Root, name string) (links uint64, err error) {
	f, err := parent.OpenFile(name, os.O_WRONLY|rootReadFlags, 0)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return linkCount(f)
}

// rewrite writes replacement into the file name of parent, which must
// still hold old.
func rewrite(parent *os.Root, name string, old, replacement []byte) error {
	f, err := parent.OpenFile(name, os.O_RDWR|rootReadFlags, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	opened, _ := f.Stat()
	named, _ := parent.Lstat(name)
	if opened == nil || named == nil || !named.Mode().IsRegular() || !os.SameFile(opened, named) {
		return ErrChanged // a link, or another file took the name
	}
	if err := compare(f, old); err != nil {
		return err
	}
	_, err = f.WriteAt(replacement, 0)
	return cmp.Or(err, f.Truncate(int64(len(replacement))), f.Close())
}

// Test seams: the BeforeCommit of ReplaceFile, and a file another user owns.
var (
	beforeReplace func(parent *os.Root, name string)
	sameOwner     = ownersMatch
)
