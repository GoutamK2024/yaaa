# yaaa (Yet another AI agent)

> **Status: work in progress / experimental.** Interfaces, prompts, commands, and behavior may change without notice. This repository is not production-ready.

`yaaa` is a Go terminal AI assistant built around a small agent harness and an LLM provider abstraction. The current provider implementation targets [Sarvam](https://www.sarvam.ai/).

## Agents

- **`coding`** — an experimental terminal coding assistant with tools for listing files, reading files, writing files, and running tests. It can modify files and execute commands, so review its actions and keep important work under version control.
- **`shopping`** — an incomplete scaffold on `main`. It currently has no shopping tools or ordering workflow enabled, so do not rely on it for real purchases. Experimental work lives on WIP branches.

## Requirements

- Go 1.26 or newer
- A Sarvam API key

## Setup

Run commands from the repository root.

```bash
cp coding/.env.example coding/.env
```

Edit `coding/.env` and set your key:

```dotenv
SARVAM_API_KEY=your_sarvam_api_key_here
```

For the shopping scaffold:

```bash
cp shopping/.env.example shopping/.env
```

`shopping/.env.example` also lists `SWIGGY_ACCESS_TOKEN` for WIP shopping work. Never commit `.env` files or real credentials; they are ignored by Git.

## Run

```bash
make run AGENT=coding
```

Or run directly:

```bash
go run ./coding
```

## Build, lint, and test

```bash
make lint
make test
make build
make coverage
make license-check
```

Ordinary unit tests use fake model providers and do not call external APIs. Some WIP branches include live integration tests that are gated by environment variables; when enabled, they call a real LLM provider and consume API credits. See [TESTING.md](TESTING.md) and the documentation on those branches.

## Repository layout

- `coding/` — coding agent entry point, system prompt, and tests
- `shopping/` — experimental shopping agent scaffold
- `harness/` — terminal UI, chat, LLM client interfaces, and tools
- `llm/sarvam/` — Sarvam HTTP client and model reasoning options
- `.github/workflows/` — CI checks

## Limitations and safety

- This project is actively changing and may have incomplete features, unstable context handling, and provider-specific behavior.
- Agent actions may read or write files and run commands. Review changes before accepting them.
- Prompts and messages are sent to the configured LLM provider; review that provider's terms and privacy policy before using sensitive information.
- API usage may incur charges. You are responsible for your provider account and credentials.
- Do not use the shopping scaffold for real orders until its tools and safeguards are completed and tested.

## License

MIT — see [LICENSE](LICENSE). Third-party dependency notices are in [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).
