// Package photo prepares product photos and keeps them in a folder.
package photo

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png" // Registers the PNG decoder.
	"os"
	"path/filepath"

	"golang.org/x/image/draw"
)

// Placeholder is the picture shown for a product without a photo.
const Placeholder = "picture.png"

const (
	maxWidth    = 300
	maxHeight   = 200
	jpegQuality = 85
)

// Prepare decodes a JPEG or PNG image, shrinks it to fit 300x200 keeping
// the proportions, and returns it encoded as JPEG.
func Prepare(source []byte) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(source))
	if err != nil {
		return nil, fmt.Errorf("decode photo: %w", err)
	}

	bounds := img.Bounds()
	scale := min(1.0, float64(maxWidth)/float64(bounds.Dx()), float64(maxHeight)/float64(bounds.Dy()))
	width := max(1, int(float64(bounds.Dx())*scale))
	height := max(1, int(float64(bounds.Dy())*scale))

	resized := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(resized, resized.Bounds(), img, bounds, draw.Over, nil)

	var out bytes.Buffer
	if err := jpeg.Encode(&out, resized, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, fmt.Errorf("encode photo: %w", err)
	}
	return out.Bytes(), nil
}

// Folder is a directory with product photos.
type Folder struct {
	Dir string
}

// Save writes the JPEG data under a new random name and returns the name.
func (f Folder) Save(data []byte) (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", fmt.Errorf("generate photo name: %w", err)
	}
	name := hex.EncodeToString(id[:]) + ".jpg"
	if err := os.WriteFile(filepath.Join(f.Dir, name), data, 0o644); err != nil {
		return "", fmt.Errorf("save photo: %w", err)
	}
	return name, nil
}

// Remove deletes the photo file. The placeholder and missing files are left alone.
func (f Folder) Remove(name string) error {
	if name == "" || name == Placeholder || filepath.Base(name) != name {
		return nil
	}
	if err := os.Remove(filepath.Join(f.Dir, name)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove photo: %w", err)
	}
	return nil
}

// Path returns the file of the photo, or of the placeholder if the photo
// is not set or does not exist.
func (f Folder) Path(name string) string {
	if name != "" && filepath.Base(name) == name {
		path := filepath.Join(f.Dir, name)
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return filepath.Join(f.Dir, Placeholder)
}
