# 📖 Scribe-CLI
**An Offline-First, AI-Powered Serialized Fiction Aggregator.**

Scribe-CLI is a terminal-based tool built in Go that bypasses the "middleman" of webnovel aggregator sites. It scrapes raw Chinese source text, translates it locally using LLMs (Ollama), and provides a distraction-free TUI reading experience.

## 🚀 Features
- **Local Translation:** Zero-cost translation using `Qwen 2.5` via Ollama.
- **Firewall Bypass:** Custom header spoofing to navigate around anti-bot protections.
- **Persistent Storage:** SQLite backend to track reading progress and cached translations.
- **Optimized TUI:** Clean, scrollable terminal interface powered by `Bubbletea` and `Lipgloss`.

## 🛠️ Tech Stack
- **Language:** Go 1.25+
- **Database:** SQLite (CGO-free)
- **Scraper:** Colly
- **AI Engine:** Ollama (Local API)
- **UI:** Charmbracelet (Bubbletea, Viewport)

## 📦 Installation
1. **Prerequisites:**
   - Install [Ollama](https://ollama.com/) and pull the model: `ollama pull qwen2.5:7b-instruct-q4_K_M`
   - Install Go on Ubuntu: `sudo apt install golang`

2. **Clone & Build:**
   ```bash
   git clone [https://github.com/Divyesh172/scribe-cli.git](https://github.com/Divyesh172/scribe-cli.git)
   cd scribe-cli
   go mod tidy
   go build -o scribe
