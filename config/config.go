package config

import (
	"os"
	"path/filepath"
)

const (
	defaultDSN     = "postgres://shoe:shoe_dev@127.0.0.1:5440/shoestore?sslmode=disable"
	imagesName     = "images"
	migrationsName = "migrations"
)

type Config struct {
	DSN           string
	ImagesDir     string
	MigrationsDir string
}

func New() Config {
	return Config{
		DSN:           getenv("SHOESTORE_DSN", defaultDSN),
		ImagesDir:     getenv("SHOESTORE_IMAGES", findDir(imagesName)),
		MigrationsDir: getenv("SHOESTORE_MIGRATIONS", findDir(migrationsName)),
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func findDir(name string) string {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Join(filepath.Dir(exe), name)
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}
	return name
}
