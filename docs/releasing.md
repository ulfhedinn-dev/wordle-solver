# Releasing and rolling back

Nothing deploys from this repo. Every morning the OpenClaw cron on the Mac Mini
solves the day's puzzle with `wordle-solver --simulate`, then publishes it with
[wordle-blog](https://github.com/ulfhedinn-dev/wordle-blog)'s
`scripts/new-post.sh`. This repo's job is to produce versioned binaries for that
cron to run.

## How a release happens

1. A PR merges to `main` with a [Conventional Commits](https://www.conventionalcommits.org/) title
   (the squash-merge commit uses the PR title).
2. CI runs on `main`. If it passes, the **Release** workflow:
   - works out the next version from commits since the last tag:
     `feat:` → minor, `fix:` → patch, `feat!:` or a `BREAKING CHANGE:` footer → major;
   - tags the commit (`vX.Y.Z`);
   - runs GoReleaser, which attaches `darwin`/`linux` × `arm64`/`amd64` archives
     and `checksums.txt` to a GitHub Release.
3. Commits that don't bump a version (`chore:`, `docs:`, `test:`, Renovate's
   `chore(deps):`) don't cut a release on their own. They ship with the next
   `feat`/`fix`. To release them sooner, run **Actions → Release → Run workflow**
   on `main` and pick a bump. Manual runs are refused on other branches, and
   they run the tests before tagging.

`wordle-solver --version` prints the version a binary was built from
(`dev` for local builds).

## Running a pinned release on the Mac Mini

The cron should run a specific release rather than whatever is checked out:

```bash
set -euo pipefail
VERSION=0.2.0   # the release to run
curl -fsSLO "https://github.com/ulfhedinn-dev/wordle-solver/releases/download/v${VERSION}/wordle-solver_${VERSION}_darwin_arm64.tar.gz"
curl -fsSLO "https://github.com/ulfhedinn-dev/wordle-solver/releases/download/v${VERSION}/checksums.txt"
shasum -a 256 --ignore-missing -c checksums.txt
tar -xzf "wordle-solver_${VERSION}_darwin_arm64.tar.gz" wordle-solver
./wordle-solver --version
```

Install the binary somewhere stable (for example `~/.local/bin`) and point the
cron at that path. The archive also contains `wordle-blog-poster`, an
alternative publisher that the daily cron doesn't use.

## Rolling back

Pin the previous tag: rerun the steps above with the last good `VERSION`. The
release list is at <https://github.com/ulfhedinn-dev/wordle-solver/releases>.
Then fix forward on `main` with a `fix:` PR, which cuts a new patch release.

Never delete or move a published tag. The cron, or anyone else pinned to it,
would lose the binaries they rely on.

## Monitoring

There is no separate alert here. A failed solve shows up as a missing post, and
wordle-blog's daily freshness canary emails the owner about it. If that alert
fires, check the cron logs on the Mac Mini first.
