// Package config reads the settings of the application.
package config

import (
	"os"
	"path/filepath"
)

const (
	defaultDSN = "postgres://shoe:shoe_dev@127.0.0.1:5440/shoestore?sslmode=disable"
	imagesName = "images"
)

type Config struct {
	DSN       string
	ImagesDir string
}

func New() Config {
	return Config{
		DSN:       getenv("SHOESTORE_DSN", defaultDSN),
		ImagesDir: getenv("SHOESTORE_IMAGES", findImagesDir()),
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func findImagesDir() string {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Join(filepath.Dir(exe), imagesName)
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}
	return imagesName
}
