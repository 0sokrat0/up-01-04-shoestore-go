// Package photo keeps product photos as files in a folder.
package photo

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

// Placeholder is the picture shown for a product without a photo.
const Placeholder = "picture.png"

// Folder keeps product photos as files in a directory.
type Folder struct {
	dir string
}

// NewFolder creates a photo storage in dir.
func NewFolder(dir string) *Folder { return &Folder{dir: dir} }

// Save writes the data under a new random name and returns the name.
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

// Remove deletes the photo file. The placeholder and missing files are left alone.
func (f *Folder) Remove(name string) error {
	if name == "" || name == Placeholder || filepath.Base(name) != name {
		return nil
	}
	if err := os.Remove(filepath.Join(f.dir, name)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove photo: %w", err)
	}
	return nil
}

// Path returns the file of the photo, or of the placeholder if the photo
// is not set or does not exist.
func (f *Folder) Path(name string) string {
	if name != "" && filepath.Base(name) == name {
		path := filepath.Join(f.dir, name)
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return filepath.Join(f.dir, Placeholder)
}
