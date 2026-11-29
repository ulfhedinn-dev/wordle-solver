# wordle-solver

A Wordle solver engine in Go. Suggests optimal guesses using pluggable scoring algorithms and constraint elimination.

It powers [wordle-blog](https://github.com/ulfhedinn-dev/wordle-blog): every morning an OpenClaw cron on the Mac Mini solves the puzzle with `wordle-solver --simulate`, then publishes it with wordle-blog's `scripts/new-post.sh`. See [docs/releasing.md](docs/releasing.md) for how releases are cut, how the cron pins one, and how to roll back.

## Quick Start

```bash
make build
./bin/wordle-solver
```

## Usage

### Interactive Mode (default)

```text
$ ./bin/wordle-solver
Loaded 14855 words (2309 priority).
Scorer: weighted-entropy
Priority weight (β): 0.10
Best opener: SALET

Round 1 (14855 candidates remaining)
Suggestion: SALET
Enter guess: CRANE
Enter feedback (G=green, Y=yellow, .=gray): .Y..Y
Remaining: 713 candidates

Round 2 (713 candidates remaining)
Suggestion: SERIR
...
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--hard-mode` | `false` | Enforce Wordle hard mode (must reuse revealed hints) |
| `--json` | `false` | Output each round as a JSON line (JSONL) |
| `--scorer` | `weighted-entropy` | Scoring algorithm: `frequency`, `entropy` or `weighted-entropy` |
| `--priority-weight` | `0.1` | Weight for non-priority words in `weighted-entropy` (0 = only likely answers, 1 = uniform) |
| `--opener` | `SALET` | Opening guess; pass `--opener=""` to compute one |
| `--simulate` | | Solve against a known answer without reading stdin; implies `--json` |

### Hard Mode (`--hard-mode`)

In hard mode, every subsequent guess must use all revealed hints:

- Green letters must stay in their position
- Yellow letters must appear somewhere in the guess

```bash
./bin/wordle-solver --hard-mode
```

### JSON Output (`--json`)

Outputs one JSON object per round (JSONL format), useful for piping to other tools or skill integration:

```bash
printf 'CRANE\n.GG..\nTRAIL\nGGGGG\n' | ./bin/wordle-solver --json
```

```json
{"round":1,"candidates":120,"suggestion":"SALET","guess":"CRANE","feedback":".GG..","remaining":120}
{"round":2,"candidates":1,"suggestion":"TRAGS","guess":"TRAIL","feedback":"GGGGG","remaining":1,"solved":true}
```

Each line contains:

| Field | Description |
|-------|-------------|
| `round` | Round number (1-6) |
| `candidates` | Candidates remaining after applying feedback (same as `remaining`) |
| `suggestion` | Solver's recommended guess |
| `guess` | The guess that was entered |
| `feedback` | Feedback string (G/Y/.) |
| `remaining` | Candidates remaining after applying feedback |
| `solved` | `true` on the final round if solved (omitted otherwise) |

### Simulation (`--simulate`)

Plays a full game against a known answer and prints each round as JSONL. This is how the daily cron solves without a human typing feedback:

```bash
./bin/wordle-solver --simulate TRAIL
```

### Scoring Algorithms (`--scorer`)

**`weighted-entropy`** (default) — Entropy scoring weighted towards `priority_words.txt`, the list of likely answers. Other valid words still count, scaled by `--priority-weight`.

**`frequency`** — Scores words by per-position letter frequency. Prefers words with diverse, commonly-occurring letters. Fast, good for most games.

**`entropy`** — Information-theoretic scoring. For each candidate, simulates all possible feedback patterns and picks the guess that maximizes Shannon entropy (expected information gain). Slower but generally optimal.

```bash
# Compute an opener instead of using SALET
./bin/wordle-solver --opener="" --scorer frequency
./bin/wordle-solver --opener="" --scorer entropy
```

### Combining Flags

```bash
# Hard mode with entropy scoring, JSON output
printf 'CRANE\n.GG..\nTRAIL\nGGGGG\n' | ./bin/wordle-solver --hard-mode --scorer entropy --json
```

## Blog poster (`wordle-blog-poster`)

An alternative publisher. **The daily cron doesn't use it**: posts come from wordle-blog's `scripts/new-post.sh`. It writes a Jekyll post, asking Claude for the body, and commits it to `ulfhedinn-dev/wordle-blog` via the GitHub contents API. Its post format (`word:` front matter, `-wordle-<n>.md` filenames) differs from `new-post.sh`'s.

```bash
./bin/wordle-solver --simulate TRAIL > rounds.jsonl
./bin/wordle-blog-poster \
  --word TRAIL --number 1234 --solved \
  --guesses-json "$(jq -s -c . rounds.jsonl)" \
  --dry-run
```

| Flag | Default | Description |
|------|---------|-------------|
| `--word` | | The answer (required) |
| `--number` | | Wordle puzzle number (required) |
| `--date` | today | Solve date, `YYYY-MM-DD` |
| `--solved` | `false` | Whether the solve succeeded |
| `--guesses-json` | | JSON array of rounds, as printed by `--json`/`--simulate` (required) |
| `--github-token` | `$GITHUB_TOKEN` | Token that can write to wordle-blog |
| `--anthropic-key` | `$ANTHROPIC_API_KEY` | Anthropic API key |
| `--dry-run` | `false` | Print the post instead of publishing it |

Pass secrets through the environment rather than the flags, so they stay out of shell history and process lists.

## Commands

```bash
make build   # Build binary to bin/
make test    # Run tests with race detection + coverage
make lint    # Run golangci-lint
make dev     # Run interactively
```

## Project Structure

```text
cmd/wordle-solver/       CLI entrypoint + embedded word lists (words.txt, priority_words.txt)
cmd/wordle-blog-poster/  Alternative publisher (not on the daily path)
internal/solver/         Core constraint engine (green/yellow/gray filtering)
internal/scoring/        Pluggable scoring algorithms (frequency, entropy, weighted-entropy)
internal/types/          Shared JSONL round output
internal/wordlist/       Word list loader
docs/releasing.md        Releases, pinning on the Mac Mini, rollback
```

## License

MIT
