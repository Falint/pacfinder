package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"package-search/internal/pkgmanager"
	"package-search/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	jsonOutput := flag.Bool("json", false, "Output JSON format")
	refreshCache := flag.Bool("refresh", false, "Refresh cache")
	installCmd := flag.String("install", "", "Install package(s) by name")
	flag.Parse()

	if *refreshCache {
		if err := pkgmanager.RefreshCache(); err != nil {
			fmt.Fprintf(os.Stderr, "Error refreshing cache: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Cache refreshed")
		return
	}

	if *installCmd != "" {
		names := strings.Split(*installCmd, ",")
		pkgs, err := pkgmanager.LoadPackages("both")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading packages: %v\n", err)
			os.Exit(1)
		}

		var toInstall []pkgmanager.Package
		for _, name := range names {
			name = strings.TrimSpace(name)
			for _, pkg := range pkgs {
				if pkg.Name == name {
					toInstall = append(toInstall, pkg)
					break
				}
			}
		}

		if len(toInstall) == 0 {
			fmt.Fprintf(os.Stderr, "No packages found\n")
			os.Exit(1)
		}

		if err := pkgmanager.InstallPackages(toInstall); err != nil {
			fmt.Fprintf(os.Stderr, "Install failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	query := strings.Join(flag.Args(), " ")
	if query != "" || *jsonOutput {
		pkgs, err := pkgmanager.LoadPackages("both")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if query != "" {
			pkgs = pkgmanager.SearchPackages(pkgs, query)
		}

		if *jsonOutput {
			data, err := json.MarshalIndent(pkgs, "", "  ")
			if err != nil {
				fmt.Fprintf(os.Stderr, "JSON error: %v\n", err)
				os.Exit(1)
			}
			fmt.Println(string(data))
		} else {
			for _, pkg := range pkgs {
				installed := ""
				if pkg.Installed {
					installed = " [installed]"
				}
				fmt.Printf("%s/%s %s%s\n", pkg.Repo, pkg.Name, pkg.Version, installed)
				if pkg.Description != "" {
					fmt.Printf("    %s\n", pkg.Description)
				}
			}
		}
		return
	}

	p := tea.NewProgram(tui.NewModel())
	finalModel, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if m, ok := finalModel.(*tui.Model); ok {
		toInstall := m.GetToInstall()
		if len(toInstall) > 0 {
			fmt.Printf("\nInstalling %d packages...\n", len(toInstall))
			if err := pkgmanager.InstallPackages(toInstall); err != nil {
				fmt.Fprintf(os.Stderr, "Install failed: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("Installation complete!")
		}
	} else {
		fmt.Fprintf(os.Stderr, "Type assertion failed: %T\n", finalModel)
	}
}
