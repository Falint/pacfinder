package pkgmanager

import (
	"bufio"
	"bytes"
	"strings"
)

func ParseSearchOutput(output []byte, source string) []Package {
	var packages []Package
	var current *Package

	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			if current != nil {
				current.Description = strings.TrimSpace(line)
			}
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		repoName := fields[0]
		parts := strings.SplitN(repoName, "/", 2)
		if len(parts) != 2 {
			continue
		}

		pkg := Package{
			Repo:   parts[0],
			Name:   parts[1],
			Source: source,
		}

		if len(fields) >= 2 {
			pkg.Version = fields[1]
		}

		for i := 2; i < len(fields); i++ {
			if strings.HasPrefix(fields[i], "[installed") {
				pkg.Installed = true
				break
			}
		}

		packages = append(packages, pkg)
		current = &packages[len(packages)-1]
	}

	return packages
}
