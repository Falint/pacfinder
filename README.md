# Pacfinder

TUI package manager untuk Arch Linux. Search, install, remove, dan update packages dari official repos dan AUR.

## Features

- 🔍 Search packages dari official repos dan AUR
- 📦 Install packages (official + AUR via yay)
- 🗑️ Remove installed packages
- ⬆️ Update installed packages
- 💾 Smart caching system
- ⌨️ Keyboard-driven TUI
- 🇮🇩 Indonesian error messages

## Requirements

- Arch Linux atau Arch-based distro
- Go 1.27+ (untuk compile)
- `yay` (opsional, untuk AUR packages)

## Installation

### From Source

```bash
git clone https://github.com/yourusername/pacfinder.git
cd pacfinder
go build -o pacfinder cmd/main.go
sudo install -Dm755 pacfinder /usr/local/bin/pacfinder
```

### From AUR (coming soon)

```bash
yay -S pacfinder
```

## Usage

### TUI Mode (Interactive)

Jalankan tanpa arguments:

```bash
pacfinder
```

#### Keybindings

**Navigation:**
- `j/k` atau `↓/↑`: navigasi list
- `?`: toggle help

**Selection:**
- `space` atau `v`: toggle select package
- `V`: select all filtered packages

**Actions:**
- `i` atau `enter`: install selected packages
- `r`: remove selected packages (hanya yang installed)
- `u`: update selected packages (hanya yang installed)

**Filtering:**
- `o`: tampilkan official repos saja
- `a`: tampilkan AUR saja
- `b`: tampilkan both (official + AUR)
- `/`: search mode (ketik query, tekan enter/esc untuk keluar)

**Other:**
- `q` atau `ctrl+c`: quit

#### Confirm Screen

Setelah pilih action (install/remove/update), muncul konfirmasi:
- `y`: proceed
- `n` atau `esc`: cancel

### CLI Mode

#### Search packages

```bash
# Search semua repos
pacfinder vim

# JSON output
pacfinder --json vim
```

#### Install packages

```bash
pacfinder --install neovim,ripgrep
```

#### Refresh cache

```bash
pacfinder --refresh
```

## How It Works

### Caching

Pacfinder cache hasil `pacman -Ss` dan `yay -Ss` di `~/.cache/pacfinder/`:
- `official.json`: official repos
- `aur.json`: AUR packages

Cache valid selama:
- `/var/lib/pacman/sync/*.db` belum update
- Belum lewat 24 jam

Gunakan `--refresh` untuk clear cache manual.

### Package Detection

- Installed packages: detect dari output `pacman -Ss` (flag `[installed]`)
- Official repos: `pacman -Ss`
- AUR packages: `yay -Ss` (require yay installed)

### Commands Used

**Install:**
- Official: `sudo pacman -S <packages>`
- AUR: `yay -S <packages>`

**Remove:**
- Official: `sudo pacman -R <packages>`
- AUR: `yay -R <packages>`

**Update:**
- Sama seperti install (`pacman -S` = upgrade if newer version exists)

## Project Structure

```
pacfinder/
├── cmd/
│   └── main.go              # Entry point
├── internal/
│   ├── cache/
│   │   └── cache.go         # Cache management
│   ├── pkgmanager/
│   │   ├── installer.go     # Install/remove/update logic
│   │   ├── loader.go        # Load packages with cache
│   │   ├── parser.go        # Parse pacman output
│   │   ├── types.go         # Package struct
│   │   └── pacman.go        # Legacy pacman wrapper
│   └── tui/
│       ├── model.go         # Bubble Tea model
│       ├── update.go        # Event handlers
│       └── view.go          # Rendering
├── go.mod
├── go.sum
└── README.md
```

## Examples

### Install vim dan neovim

1. Run `pacfinder`
2. Ketik `/` untuk search
3. Ketik `vim`
4. Tekan `enter`
5. `space` untuk select vim dan neovim
6. `i` untuk install
7. `y` untuk confirm

### Remove package yang tidak diperlukan

1. Run `pacfinder`
2. Pilih package yang installed (ada tag `[installed]`)
3. `space` untuk select
4. `r` untuk remove
5. `y` untuk confirm

### Update specific packages

1. Run `pacfinder`
2. Pilih installed packages yang mau update
3. `space` untuk select
4. `u` untuk update
5. `y` untuk confirm

## Configuration

Tidak ada config file. Semua behavior controlled via keybindings dan CLI flags.

Cache location: `~/.cache/pacfinder/`

## Troubleshooting

**"yay tidak terinstall"**
- Install yay: `sudo pacman -S yay` atau dari AUR
- Atau gunakan mode `o` (official only) untuk skip AUR

**Cache outdated**
- Run `pacfinder --refresh` untuk clear cache
- Cache auto-refresh setelah install/remove/update

**Permission denied saat install/remove**
- Commands require sudo
- Pastikan user ada di sudoers

## Contributing

1. Fork repo
2. Create feature branch (`git checkout -b feat/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feat/amazing-feature`)
5. Open Pull Request

## License

MIT License - see LICENSE file for details

## Author

Made with ❤️ for Arch Linux users

## Acknowledgments

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- Arch Linux & AUR community
