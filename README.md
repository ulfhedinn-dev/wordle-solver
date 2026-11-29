# wordle-solver

A Wordle solver engine in Go. Suggests optimal guesses using pluggable scoring algorithms and constraint elimination.

It powers [wordle-blog](https://github.com/ulfhedinn-dev/wordle-blog): an OpenClaw cron on the Mac Mini runs `wordle-solver` and `wordle-blog-poster` every morning. See [docs/releasing.md](docs/releasing.md) for how releases are cut, how the cron pins one, and how to roll back.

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
Remaining: 521 candidates

Round 2 (521 candidates remaining)
Suggestion: SUPER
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
echo -e "CRANE\n..YG.\nTRAIL\nGGGGG" | ./bin/wordle-solver --json
```

```json
{"round":1,"candidates":14855,"suggestion":"CRANE","guess":"CRANE","feedback":"..YG.","remaining":168}
{"round":2,"candidates":168,"suggestion":"TRAIL","guess":"TRAIL","feedback":"GGGGG","remaining":168,"solved":true}
```

Each line contains:

| Field | Description |
|-------|-------------|
| `round` | Round number (1-6) |
| `candidates` | Candidates remaining at start of round |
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
echo -e "CRANE\n..YG.\nTRAIL\nGGGGG" | ./bin/wordle-solver --hard-mode --scorer entropy --json
```

## Blog poster (`wordle-blog-poster`)

Publishes a solve to wordle-blog as a Jekyll post. It asks Claude to write the post body, then commits the file to `ulfhedinn-dev/wordle-blog` via the GitHub contents API.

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

Pass secrets through the environment rather than the flags, so they stay out of shell history and process lists. wordle-blog's `scripts/new-post.sh` is the manual equivalent.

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
cmd/wordle-blog-poster/  Publishes a solve to wordle-blog
internal/solver/         Core constraint engine (green/yellow/gray filtering)
internal/scoring/        Pluggable scoring algorithms (frequency, entropy, weighted-entropy)
internal/types/          Shared JSONL round output
internal/wordlist/       Word list loader
docs/releasing.md        Releases, pinning on the Mac Mini, rollback
```

## License

MIT
