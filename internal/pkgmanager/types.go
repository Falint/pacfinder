package pkgmanager

type Package struct {
	Repo        string
	Name        string
	Version     string
	Description string
	Source      string // "official" or "aur"
	Installed   bool
}
