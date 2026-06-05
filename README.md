# ✈️ R2GO Agent

> Know the rules before you land — AI-powered legal and cultural guidance for travelers, explained in plain language.

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![LLM: Groq](https://img.shields.io/badge/LLM-Groq%20%2F%20Gemini-orange)](https://console.groq.com)

R2GO Agent is a CLI tool that helps tourists understand the laws, customs, and cultural norms of any country they 
plan to visit. It queries an LLM via REST API and returns a clean, human-readable guide — no legal jargon, 
no article numbers, just practical advice.

---

## Features

- 🌍 Look up any country by name
- 🍺 Alcohol, tobacco & drug restrictions
- 👗 Dress codes and clothing rules
- 📸 Photography restrictions
- 🛃 Customs and prohibited items
- 🤝 Behavioral norms and common fines
- ⚠️ Highlights the most important things tourists get wrong

---

## Project Structure

```
r2go-agent/
├── main.go              # Entry point — wires config → agent → ui
├── go.mod
├── config/
│   └── config.go        # Environment variables and API constants
├── api/
│   └── groq.go          # Pure HTTP client for the Groq REST API
├── agent/
│   └── agent.go         # Core logic: prompt building and orchestration
└── ui/
    └── terminal.go      # CLI interface: input handling and output rendering
```

### Layer responsibilities

| Package  | Responsibility                                                  |
|----------|-----------------------------------------------------------------|
| `config` | Loads env vars, exposes constants (model, URL, max tokens)      |
| `api`    | Raw HTTP calls to the LLM API, JSON serialization               |
| `agent`  | Builds the prompt, calls `api`, returns structured result       |
| `ui`     | Reads user input, renders formatted output to the terminal      |
| `main`   | Bootstraps all layers, handles fatal startup errors             |

The `agent` layer has no knowledge of HTTP; the `api` layer has no knowledge of travel or prompts. 
This makes it straightforward to add a REST handler or gRPC endpoint later without touching business logic.

---

## Getting Started

### Prerequisites

- [Go 1.22+](https://golang.org/dl/)
- A free API key from [Groq](https://console.groq.com) 

[//]: # (*&#40;recommended&#41;* or [Google AI Studio]&#40;https://aistudio.google.com&#41;)

### 1. Clone the repository

```bash
git clone https://github.com/lorenzoalessi/r2go-agent.git
cd r2go-agent
```

### 2. Configure your API key

Create a `.env` file in the project root:

```bash
cp .env.example .env
```

```ini
# .env
GROQ_API_KEY=gsk_...   # Groq key (starts with gsk_)
```

> **Never commit `.env` to version control.** It is already listed in `.gitignore`.

### 3. Build

```bash
go build
```

### 4. Run

**Interactive mode** — prompts you to type a country:
```bash
go run main.go
```

---

## Example Output

```
╔═══════════════════════════════════════════════════════╗
║       ✈️  Ready2Go Agent  —  powered by Groq          ║
║ Everything you need to know for your next trip        ║
╚═══════════════════════════════════════════════════════╝

🌍 Enter the country name: Japan

🔍 Fetching information for: Japan
──────────────────────────────────────────────────────
⏳ Processing request, please wait...

📋 Legal and regulatory guide for: Japan
──────────────────────────────────────────────────────

🍺 Alcohol
The legal drinking age is 20. Alcohol is widely available
and publicly accepted, but drinking while walking in
busy areas is frowned upon in many cities...

⚠️ Drugs
Japan has some of the strictest drug laws in the world.
Even some common over-the-counter medications from other
countries (e.g. certain cold medicines) may be illegal...
```

[//]: # (---)

[//]: # ()
[//]: # (## LLM Provider)

[//]: # ()
[//]: # (The project uses any **OpenAI-compatible REST API**. To switch providers, change two constants in `config/config.go`:)

[//]: # ()
[//]: # (```go)

[//]: # (// Groq &#40;default — free, fast, no credit card&#41;)

[//]: # (APIURL = "https://api.groq.com/openai/v1/chat/completions")

[//]: # (Model  = "llama-3.3-70b-versatile")

[//]: # ()
[//]: # (// Google Gemini)

[//]: # (APIURL = "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions")

[//]: # (Model  = "gemini-2.0-flash")

[//]: # (```)

[//]: # (No other code changes needed.)

---

## Roadmap

- [ ] Web API mode (`/info?country=Japan`)
- [ ] Multi-language output (parametric prompt)
- [ ] Response caching to reduce API calls
- [ ] Parallel multi-country comparison
- [ ] Mobile-friendly JSON output mode

---

## Contributing

Contributions are welcome! Please open an issue before submitting a pull request for significant changes.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/my-feature`)
3. Commit your changes (`git commit -m 'Add my feature'`)
4. Push to the branch (`git push origin feature/my-feature`)
5. Open a Pull Request

---

## License

MIT — see [LICENSE](LICENSE) for details.