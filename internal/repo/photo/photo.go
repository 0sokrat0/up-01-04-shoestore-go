// Package photo keeps product photos as files in a folder.
package photo

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

const Placeholder = "picture.png"

type Folder struct {
	dir string
}

func NewFolder(dir string) *Folder { return &Folder{dir: dir} }

func (f *Folder) Save(data []byte) (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", fmt.Errorf("generate photo name: %w", err)
	}
	name := hex.EncodeToString(id[:]) + ".jpg"
	if err := os.WriteFile(filepath.Join(f.dir, name), data, 0o644); err != nil {
		return "", fmt.Errorf("save photo: %w", err)
	}
	return name, nil
}

func (f *Folder) Remove(name string) error {
	if name == "" || name == Placeholder || filepath.Base(name) != name {
		return nil
	}
	if err := os.Remove(filepath.Join(f.dir, name)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove photo: %w", err)
	}
	return nil
}

func (f *Folder) Path(name string) string {
	if name != "" && filepath.Base(name) == name {
		path := filepath.Join(f.dir, name)
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return filepath.Join(f.dir, Placeholder)
}
