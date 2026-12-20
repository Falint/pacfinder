package tui

import (
	"strings"

	"package-search/internal/pkgmanager"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if m.list.FilterState() == list.Unfiltered {
			m.list.SetSize(msg.Width, msg.Height-6)
		}
		return m, nil

	case packagesLoadedMsg:
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.packages = msg.packages
		m.applyFilter()
		m.updateList()
		return m, nil

	case installCompleteMsg:
		m.currentState = stateBrowsing
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.selected = make(map[string]bool)
		}
		return m, loadPackagesCmd(m.displayMode)

	case tea.KeyMsg:
		if m.currentState == stateInstalling {
			return m, nil
		}

		if m.currentState == stateConfirming {
			return m.handleConfirmKeys(msg)
		}

		if m.searchMode {
			return m.handleSearchKeys(msg)
		}

		return m.handleBrowseKeys(msg)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *Model) handleBrowseKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "?":
		m.showHelp = !m.showHelp
		return m, nil

	case "/":
		m.searchMode = true
		m.searchQuery = ""
		return m, nil

	case "o":
		m.displayMode = "official"
		m.applyFilter()
		m.updateList()
		return m, nil

	case "a":
		if !m.yayAvailable {
			m.err = pkgmanager.ErrYayNotFound
			return m, nil
		}
		m.displayMode = "aur"
		m.applyFilter()
		m.updateList()
		return m, nil

	case "b":
		m.displayMode = "both"
		m.applyFilter()
		m.updateList()
		return m, nil

	case " ", "v":
		if len(m.filtered) > 0 {
			idx := m.list.Index()
			if idx < len(m.filtered) {
				name := m.filtered[idx].Name
				m.selected[name] = !m.selected[name]
				m.updateList()
			}
		}
		return m, nil

	case "V":
		for _, pkg := range m.filtered {
			m.selected[pkg.Name] = true
		}
		m.updateList()
		return m, nil

	case "i", "enter":
		if len(m.selected) > 0 {
			m.currentAction = actionInstall
			m.currentState = stateConfirming
		}
		return m, nil

	case "r":
		if len(m.selected) > 0 {
			m.currentAction = actionRemove
			m.currentState = stateConfirming
		}
		return m, nil

	case "u":
		if len(m.selected) > 0 {
			m.currentAction = actionUpdate
			m.currentState = stateConfirming
		}
		return m, nil

	case "j":
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd

	case "k":
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *Model) handleSearchKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.searchMode = false
		m.searchQuery = ""
		m.applyFilter()
		m.updateList()
		return m, nil

	case "enter":
		m.searchMode = false
		return m, nil

	case "backspace":
		if len(m.searchQuery) > 0 {
			m.searchQuery = m.searchQuery[:len(m.searchQuery)-1]
			m.applyFilter()
			m.updateList()
		}
		return m, nil

	default:
		if len(msg.String()) == 1 {
			m.searchQuery += msg.String()
			m.applyFilter()
			m.updateList()
		}
		return m, nil
	}
}

func (m *Model) handleConfirmKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		var targetPkgs []pkgmanager.Package
		for _, pkg := range m.packages {
			if m.selected[pkg.Name] {
				if m.currentAction == actionInstall && !pkg.Installed {
					targetPkgs = append(targetPkgs, pkg)
				} else if m.currentAction == actionRemove && pkg.Installed {
					targetPkgs = append(targetPkgs, pkg)
				} else if m.currentAction == actionUpdate && pkg.Installed {
					targetPkgs = append(targetPkgs, pkg)
				}
			}
		}
		m.toInstall = targetPkgs
		return m, tea.Quit

	case "n", "N", "esc", "q":
		m.currentState = stateBrowsing
		return m, nil
	}
	return m, nil
}

func (m *Model) applyFilter() {
	m.filtered = nil
	query := strings.ToLower(m.searchQuery)

	for _, pkg := range m.packages {
		if m.displayMode == "official" && pkg.Source != "official" {
			continue
		}
		if m.displayMode == "aur" && pkg.Source != "aur" {
			continue
		}

		if query == "" {
			m.filtered = append(m.filtered, pkg)
			continue
		}

		nameMatch := strings.Contains(strings.ToLower(pkg.Name), query)
		descMatch := strings.Contains(strings.ToLower(pkg.Description), query)
		if nameMatch || descMatch {
			m.filtered = append(m.filtered, pkg)
		}
	}
}

func (m *Model) updateList() {
	items := make([]list.Item, len(m.filtered))
	for i, pkg := range m.filtered {
		items[i] = packageItem{
			pkg:      pkg,
			selected: m.selected[pkg.Name],
		}
	}
	m.list.SetItems(items)
}

type packageItem struct {
	pkg      pkgmanager.Package
	selected bool
}

func (p packageItem) FilterValue() string {
	return p.pkg.Name
}

func (p packageItem) Title() string {
	checkbox := "[ ]"
	if p.selected {
		checkbox = "[✓]"
	}
	installed := ""
	if p.pkg.Installed {
		installed = " [installed]"
	}
	return checkbox + " " + p.pkg.Name + " " + p.pkg.Version + installed
}

func (p packageItem) Description() string {
	return p.pkg.Description
}
