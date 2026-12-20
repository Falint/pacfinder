package pkgmanager

import (
	"fmt"
	"os"
	"os/exec"
)

func InstallPackages(packages []Package) error {
	var officialNames []string
	var aurNames []string

	for _, pkg := range packages {
		if pkg.Source == "official" {
			officialNames = append(officialNames, pkg.Name)
		} else if pkg.Source == "aur" {
			aurNames = append(aurNames, pkg.Name)
		}
	}

	if len(officialNames) > 0 {
		args := append([]string{"-S"}, officialNames...)
		cmd := exec.Command("sudo", append([]string{"pacman"}, args...)...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("gagal install official packages: %w", err)
		}
	}

	if len(aurNames) > 0 {
		args := append([]string{"-S"}, aurNames...)
		cmd := exec.Command("yay", args...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("gagal install AUR packages: %w", err)
		}
	}

	return nil
}

func RemovePackages(packages []Package) error {
	var officialNames []string
	var aurNames []string

	for _, pkg := range packages {
		if pkg.Source == "official" {
			officialNames = append(officialNames, pkg.Name)
		} else if pkg.Source == "aur" {
			aurNames = append(aurNames, pkg.Name)
		}
	}

	if len(officialNames) > 0 {
		args := append([]string{"-R"}, officialNames...)
		cmd := exec.Command("sudo", append([]string{"pacman"}, args...)...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("gagal remove official packages: %w", err)
		}
	}

	if len(aurNames) > 0 {
		args := append([]string{"-R"}, aurNames...)
		cmd := exec.Command("yay", args...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("gagal remove AUR packages: %w", err)
		}
	}

	return nil
}

func UpdatePackages(packages []Package) error {
	var officialNames []string
	var aurNames []string

	for _, pkg := range packages {
		if pkg.Source == "official" {
			officialNames = append(officialNames, pkg.Name)
		} else if pkg.Source == "aur" {
			aurNames = append(aurNames, pkg.Name)
		}
	}

	if len(officialNames) > 0 {
		args := append([]string{"-S"}, officialNames...)
		cmd := exec.Command("sudo", append([]string{"pacman"}, args...)...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("gagal update official packages: %w", err)
		}
	}

	if len(aurNames) > 0 {
		args := append([]string{"-S"}, aurNames...)
		cmd := exec.Command("yay", args...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("gagal update AUR packages: %w", err)
		}
	}

	return nil
}
