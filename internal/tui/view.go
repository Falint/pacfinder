package tui

import (
	"fmt"
	"strings"
)

func (m *Model) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v\n\nTekan q untuk keluar.", m.err)
	}

	switch m.currentState {
	case stateConfirming:
		return m.confirmView()
	case stateInstalling:
		return "Installing packages...\n\nMohon tunggu."
	default:
		return m.browseView()
	}
}

func (m *Model) browseView() string {
	var b strings.Builder

	statusLine := fmt.Sprintf(
		"Mode: %s | Total: %d | Filtered: %d | Selected: %d",
		m.displayMode,
		len(m.packages),
		len(m.filtered),
		len(m.selected),
	)
	b.WriteString(statusLine + "\n\n")

	if m.searchMode {
		b.WriteString(fmt.Sprintf("Search: %s_\n\n", m.searchQuery))
	}

	b.WriteString(m.list.View())
	b.WriteString("\n\n")

	if m.searchMode {
		b.WriteString("ESC: exit search | Enter: apply\n")
	} else if m.showHelp {
		b.WriteString("j/k: nav | space/v: select | V: select all | /: search\n")
		b.WriteString("o: official | a: aur | b: both | i: install | r: remove | u: update | q: quit | ?: hide help\n")
	} else {
		b.WriteString("?: show help\n")
	}

	return b.String()
}

func (m *Model) confirmView() string {
	var b strings.Builder

	var actionStr string
	switch m.currentAction {
	case actionInstall:
		actionStr = "installation"
	case actionRemove:
		actionStr = "removal"
	case actionUpdate:
		actionStr = "update"
	}

	b.WriteString(fmt.Sprintf("Confirm %s:\n\n", actionStr))

	var targetPkgs []string
	for _, pkg := range m.packages {
		if m.selected[pkg.Name] {
			if m.currentAction == actionInstall && !pkg.Installed {
				targetPkgs = append(targetPkgs, pkg.Name)
			} else if m.currentAction == actionRemove && pkg.Installed {
				targetPkgs = append(targetPkgs, pkg.Name)
			} else if m.currentAction == actionUpdate && pkg.Installed {
				targetPkgs = append(targetPkgs, pkg.Name)
			}
		}
	}

	for _, name := range targetPkgs {
		b.WriteString("  - " + name + "\n")
	}

	b.WriteString(fmt.Sprintf("\nTotal: %d packages\n\n", len(targetPkgs)))
	b.WriteString("y: proceed | n: cancel\n")

	return b.String()
}
