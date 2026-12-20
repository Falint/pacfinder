package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"package-search/internal/pkgmanager"
)

func main() {
	start := time.Now()
	fmt.Println("Memuat database package pacman...")

	pkgs, err := pkgmanager.LoadPacmanPackages()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Selesai memuat %d package dalam %v\n", len(pkgs), time.Since(start))
	fmt.Println("Ketik nama package buat nyari (kosongkan = semua, :q = keluar).")

	// Tampilkan cuplikan awal semua package saat pertama kali jalan.
	printPackages(pkgs, 20)

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\nsearch> ")
		if !scanner.Scan() {
			break
		}

		query := strings.TrimSpace(scanner.Text())
		if query == ":q" || query == "exit" {
			break
		}

		results := pkgmanager.SearchPackages(pkgs, query)
		fmt.Printf("Ditemukan %d hasil untuk %q:\n", len(results), query)
		printPackages(results, 20)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}

func printPackages(pkgs []pkgmanager.Package, maxItems int) {
	limit := min(len(pkgs), maxItems)
	for i := range limit {
		p := pkgs[i]
		status := ""
		if p.Installed {
			status = " [installed]"
		}
		fmt.Printf("- %-14s %-30s %s%s\n", p.Repo, p.Name, p.Version, status)
	}
	if len(pkgs) > limit {
		fmt.Printf("... dan %d package lainnya\n", len(pkgs)-limit)
	}
}
