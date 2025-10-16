# Sutra RSS Reader

A beautiful, terminal-based RSS feed reader built with Go and [Bubble Tea](https://github.com/charmbracelet/bubbletea).

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/license-MIT-blue.svg)

## ✨ Features

- 📰 **Multiple Feed Support** - Aggregate multiple RSS feeds in one place
- 🎨 **Beautiful TUI** - Clean, modern terminal user interface powered by Bubble Tea
- ⚡ **Fast & Lightweight** - Written in Go for maximum performance
- 🔍 **Built-in Search** - Filter through articles with ease
- 🌐 **Direct Link Opening** - Open articles in your default browser with a single key press
- 🔄 **Live Refresh** - Update feeds on-demand without restarting

## 📸 Screenshot

![Screenshot](assets/image.png)

```
Sutra RSS Reader

5 items * press r to refresh

┌─────────────────────────────────────────┐
│ Latest Articles                         │
│                                         │
│ > Article Title 1                       │
│   Article Title 2                       │
│   Article Title 3                       │
└─────────────────────────────────────────┘

↑/↓ to move • ENTER open • r refresh • q quit
```

## 🚀 Installation

### Prerequisites

- Go 1.21 or higher

### Install from source

```bash
git clone https://github.com/priyanshoon/sutra.git
cd sutra
go mod tidy
go build
```

## 🎯 Usage

### Running the application

```bash
./sutra
```

Or directly with Go:

```bash
go run .
```

### Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `↑/↓` or `j/k` | Navigate through articles |
| `Enter` | Open selected article in browser |
| `r` | Refresh feeds |
| `/` | Search/filter articles |
| `Esc` | Clear search |
| `q` or `Ctrl+C` | Quit application |

## ⚙️ Configuration

Edit the `config.go` file to add your RSS feeds:

```go
var feedURLs = []string{
    "https://priyanshoon.me/rss.xml",
    "https://example.com/feed.xml",
    "https://another-blog.com/rss",
}
```

## 📦 Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Style definitions
- [gofeed](https://github.com/mmcdole/gofeed) - RSS/Atom parser
- [browser](https://github.com/pkg/browser) - Cross-platform browser launcher

## 🏗️ Project Structure

```
sutra/
├── main.go         # Application entry point
├── model.go        # Data models and state
├── view.go         # UI rendering
├── update.go       # Event handling and state updates
├── command.go      # Async operations (feed fetching)
├── style.go        # UI styles and theme
├── config.go       # Configuration (feed URLs)
└── README.md       # This file
```

## 🛠️ Development

### Building

```bash
go build -o sutra
```

<!--### Running tests

```bash
go test ./...
```-->

### Adding new features

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 🐛 Known Issues

- HTML content in descriptions is only partially stripped
- Very long article descriptions may be truncated
- Some RSS feeds with unusual formats may not parse correctly

## 🗺️ TODO

- [ ] Add support for saving favorite articles
- [ ] Implement article caching for offline reading
- [ ] Add configuration file (YAML/TOML) support
- [ ] Support for OPML import/export
- [ ] Read/unread article tracking
- [ ] Custom themes and color schemes
- [ ] Article full-text fetching

## 👤 Author

**Priyanshu Prasad Gupta**

- Website: [https://priyanshoon.me](https://priyanshoon.me)
- GitHub: [@priyanshoon](https://github.com/priyanshoon)

## 🌟 Show your support

Give a ⭐️ if this project helped you!

---

Made with ❤️ and Go
