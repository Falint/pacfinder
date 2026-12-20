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
		b.WriteString("o: official | a: aur | b: both | i: install | q: quit | ?: hide help\n")
	} else {
		b.WriteString("?: show help\n")
	}

	return b.String()
}

func (m *Model) confirmView() string {
	var b strings.Builder

	b.WriteString("Confirm installation:\n\n")

	var selectedPkgs []string
	for name, sel := range m.selected {
		if sel {
			selectedPkgs = append(selectedPkgs, name)
		}
	}

	for _, name := range selectedPkgs {
		b.WriteString("  - " + name + "\n")
	}

	b.WriteString(fmt.Sprintf("\nTotal: %d packages\n\n", len(selectedPkgs)))
	b.WriteString("y: proceed | n: cancel\n")

	return b.String()
}
