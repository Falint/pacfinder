package cache

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func GetCacheDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	cacheDir := filepath.Join(home, ".cache", "package-search")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return "", err
	}
	return cacheDir, nil
}

func getCachePath(source string) (string, error) {
	cacheDir, err := GetCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cacheDir, source+".json"), nil
}

func isCacheValid(cachePath string) bool {
	info, err := os.Stat(cachePath)
	if err != nil {
		return false
	}

	syncDir := "/var/lib/pacman/sync"
	entries, err := os.ReadDir(syncDir)
	if err != nil {
		return false
	}

	cacheTime := info.ModTime()
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".db" {
			dbPath := filepath.Join(syncDir, entry.Name())
			dbInfo, err := os.Stat(dbPath)
			if err != nil {
				continue
			}
			if dbInfo.ModTime().After(cacheTime) {
				return false
			}
		}
	}

	if time.Since(cacheTime) > 24*time.Hour {
		return false
	}

	return true
}

func LoadCache(source string) ([]byte, error) {
	cachePath, err := getCachePath(source)
	if err != nil {
		return nil, err
	}

	if !isCacheValid(cachePath) {
		return nil, fmt.Errorf("cache invalid or expired")
	}

	return os.ReadFile(cachePath)
}

func SaveCache(source string, data []byte) error {
	cachePath, err := getCachePath(source)
	if err != nil {
		return err
	}

	return os.WriteFile(cachePath, data, 0644)
}
