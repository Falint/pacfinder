package tui

import (
	"package-search/internal/pkgmanager"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

type state int

const (
	stateBrowsing state = iota
	stateConfirming
	stateInstalling
)

type actionType int

const (
	actionInstall actionType = iota
	actionRemove
	actionUpdate
)

type Model struct {
	list         list.Model
	packages     []pkgmanager.Package
	filtered     []pkgmanager.Package
	selected     map[string]bool
	displayMode  string
	searchQuery  string
	searchMode   bool
	showHelp     bool
	yayAvailable bool
	currentState state
	currentAction actionType
	err          error
	width        int
	height       int
	toInstall    []pkgmanager.Package
}

type packagesLoadedMsg struct {
	packages []pkgmanager.Package
	err      error
}

type installCompleteMsg struct {
	err error
}

func NewModel() *Model {
	delegate := list.NewDefaultDelegate()
	l := list.New([]list.Item{}, delegate, 0, 0)
	l.Title = "Package Search"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.DisableQuitKeybindings()

	return &Model{
		list:         l,
		selected:     make(map[string]bool),
		displayMode:  "both",
		yayAvailable: pkgmanager.CheckYayAvailable(),
		currentState: stateBrowsing,
	}
}

func (m Model) Init() tea.Cmd {
	return loadPackagesCmd("both")
}

func loadPackagesCmd(mode string) tea.Cmd {
	return func() tea.Msg {
		pkgs, err := pkgmanager.LoadPackages(mode)
		return packagesLoadedMsg{packages: pkgs, err: err}
	}
}

func (m Model) GetToInstall() []pkgmanager.Package {
	return m.toInstall
}

func (m Model) GetAction() actionType {
	return m.currentAction
}
