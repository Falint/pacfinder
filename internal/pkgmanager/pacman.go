package pkgmanager

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

func LoadPacmanPackages() ([]Package, error) {
	cmd := exec.Command("pacman", "-Sl")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("Gagal Menjalankan pacman -Sl: %w", err)
	}
	var packages []Package

	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}

		installed := len(fields) >= 4 && strings.HasPrefix(fields[3], "[installed]")

		packages = append(packages, Package{
			Repo:      fields[0],
			Name:      fields[1],
			Version:   fields[2],
			Installed: installed,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca output pacman: %w", err)
	}

	return packages, nil
}

func SearchPackages(packages []Package, query string) []Package {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return packages
	}
	var results []Package
	for _, pkg := range packages {
		if strings.Contains(strings.ToLower(pkg.Name), query) {
			results = append(results, pkg)
		}
	}
	return results
}
