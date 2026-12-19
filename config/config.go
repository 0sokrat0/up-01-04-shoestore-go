// Package config reads the settings of the application.
package config

import (
	"os"
	"path/filepath"
)

const (
	// defaultDSN is the local SQL Server container used for the practical work.
	defaultDSN = "sqlserver://sa:UpLab2026%21x@127.0.0.1:1433?database=ShoeStore&TrustServerCertificate=true"
	imagesName = "images"
)

// Config holds the settings of the application.
type Config struct {
	// DSN is the connection string of the database.
	DSN string
	// ImagesDir is the folder with product photos, the logo and the placeholder.
	ImagesDir string
}

// New reads the settings from the environment: SHOESTORE_DSN and
// SHOESTORE_IMAGES override the defaults.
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

// findImagesDir prefers the folder next to the program and falls back to
// the one in the working directory.
func findImagesDir() string {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Join(filepath.Dir(exe), imagesName)
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}
	return imagesName
}
