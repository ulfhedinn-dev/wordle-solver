# CLAUDE.md

## Project Overview

A Wordle solver engine written in Go. Given feedback from Wordle guesses (green/yellow/gray), it narrows down possible words and suggests optimal next guesses. The default scorer is weighted entropy, biased towards a list of likely answers.

Designed to be used as a CLI tool or imported as a library. The solver maintains a word list, applies constraints from each guess, and ranks remaining candidates to minimize average guesses needed.

An OpenClaw cron on the Mac Mini runs it daily (`--simulate`) and publishes the result with [wordle-blog](https://github.com/ulfhedinn-dev/wordle-blog)'s `scripts/new-post.sh`. `cmd/wordle-blog-poster` is an alternative publisher that the cron doesn't use. Releases and rollback are in `docs/releasing.md`.

## Tech Stack

- **Language**: Go 1.25+ (see `go.mod`)
- **Linting**: golangci-lint with gofumpt
- **Testing**: go test (stdlib)
- **Build**: Makefile

## Commands

```bash
make build       # Build the binary to bin/
make test        # Run tests with race detection + coverage
make lint        # Run golangci-lint
make dev         # Run the solver interactively
```

## Directory Structure

```text
wordle-solver/
├── cmd/
│   ├── wordle-solver/
│   │   ├── main.go              # CLI entrypoint (interactive, --json, --simulate)
│   │   ├── words.txt            # Embedded list of valid 5-letter guesses
│   │   └── priority_words.txt   # Embedded list of likely answers
│   └── wordle-blog-poster/
│       ├── main.go              # Alternative publisher (not on the daily path)
│       └── main_test.go
├── internal/
│   ├── solver/                  # Core constraint engine
│   ├── scoring/                 # frequency, entropy, weighted-entropy scorers
│   ├── types/                   # Shared JSONL round output
│   └── wordlist/                # Word list loading + filtering
├── docs/releasing.md            # Releases, pinning on the Mac Mini, rollback
├── .github/workflows/ci.yml
├── .golangci.yml
├── .claude/skills/
│   └── add-feature.md
├── CLAUDE.md
├── Makefile
├── README.md
├── renovate.json
└── go.mod
```

## Coding Conventions

- **Naming**: idiomatic Go — `camelCase` for unexported, `PascalCase` for exported, short receiver names
- **Error handling**: return errors, don't panic. Wrap with `fmt.Errorf("context: %w", err)`
- **Imports**: stdlib first, then external, then internal — gofumpt handles grouping
- **Packages**: `internal/` for all non-public packages. Keep packages small and focused.
- **Comments**: exported functions and types must have doc comments

## Commit Messages

Use conventional commits:

- `feat: <description>` — new feature
- `fix: <description>` — bug fix
- `chore: <description>` — maintenance, deps, CI
- `test: <description>` — adding/fixing tests
- `refactor: <description>` — code change that neither fixes nor adds

Include scope when useful: `feat(solver): add hard-mode constraint checking`

PRs are squash-merged, so the PR title becomes the commit. On `main`, `feat:` cuts a minor release and `fix:` a patch (see `docs/releasing.md`).

## Don't

- Don't use `os.Exit()` outside of `main.go`
- Don't use `panic` for recoverable errors
- Don't use `interface{}` / `any` without a strong reason
- Don't add external dependencies without justification — stdlib is preferred
- Don't skip error checks (errcheck linter will catch this)
- Don't hardcode the word list — load from embedded file or flag
- Don't use global mutable state
- Don't hardcode or log secrets. `GITHUB_TOKEN` and `ANTHROPIC_API_KEY` come from the environment

## Skills

See `.claude/skills/` for workflow guides:

- `add-feature.md` — how to add new solver features
