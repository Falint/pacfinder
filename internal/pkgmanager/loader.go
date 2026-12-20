package pkgmanager

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"package-search/internal/cache"
)

var ErrYayNotFound = errors.New("yay tidak terinstall")

func CheckYayAvailable() bool {
	_, err := exec.LookPath("yay")
	return err == nil
}

func loadSource(source string) ([]Package, error) {
	cachedData, err := cache.LoadCache(source)
	if err == nil {
		var packages []Package
		if err := json.Unmarshal(cachedData, &packages); err == nil {
			return packages, nil
		}
	}

	var cmd *exec.Cmd
	if source == "official" {
		cmd = exec.Command("pacman", "-Ss", "")
	} else {
		if !CheckYayAvailable() {
			return nil, ErrYayNotFound
		}
		cmd = exec.Command("yay", "-Ss", "")
	}

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gagal menjalankan %s -Ss: %w", source, err)
	}

	pkgs := ParseSearchOutput(output, source)

	data, err := json.Marshal(pkgs)
	if err == nil {
		if err := cache.SaveCache(source, data); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: gagal save cache: %v\n", err)
		}
	}

	return pkgs, nil
}

func LoadPackages(displayMode string) ([]Package, error) {
	var packages []Package

	if displayMode == "official" || displayMode == "both" {
		pkgs, err := loadSource("official")
		if err != nil {
			return nil, err
		}
		packages = append(packages, pkgs...)
	}

	if displayMode == "aur" || displayMode == "both" {
		pkgs, err := loadSource("aur")
		if err != nil {
			return nil, err
		}
		packages = append(packages, pkgs...)
	}

	return packages, nil
}

func RefreshCache() error {
	cacheDir, err := cache.GetCacheDir()
	if err != nil {
		return err
	}

	return os.RemoveAll(cacheDir)
}
