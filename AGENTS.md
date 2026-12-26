# Relulujp Profile README Harness

This repository stores the GitHub profile `README.md`, generated SVG files in `assets/`, and the Go generator in `readme/`.

## Cloud Verification

Run `bash scripts/cloud-verify.sh` on Linux `x86_64` (`.agents/verify.toml`) before each commit or pull request.

The script executes these steps in order:
- Runs `CGO_ENABLED=0 go test ./...` inside `readme/`.
- Copies `readme/glyphs.json` and `readme/content.json` into a temporary directory.
- Runs `CGO_ENABLED=0 go run ./cmd/build -root <tmp>` to generate `README.md` and `assets/*.svg` inside the temporary directory.
- Runs `diff -u` on `README.md` and `diff -ru` on `assets/` to prove zero byte drift against committed outputs.
- Removes the temporary directory on exit and prints `[Relulujp] cloud-verify: PASS`.

## Rebuild Generated Files

Edit source inputs under `readme/` (`content.json`, `glyphs.json`, or `cmd/build/*.go`) instead of editing `README.md` or `assets/*.svg` directly.

From `readme/`, run this command to rebuild `README.md` and `assets/*.svg`:

```sh
CGO_ENABLED=0 go run ./cmd/build -root ..
```

Run `bash scripts/cloud-verify.sh` after the rebuild to confirm tests and byte parity.

## Environment and CI

- `.agents/environment.json` checks that `go` exists on `PATH` with zero side effects.
- `.github/workflows/build-readme.yml` runs a read-only `verify` job (`bash scripts/cloud-verify.sh`) on `pull_request` events targeting `main`.
- The `build` job runs only on non-PR events (`push` to `main` and `workflow_dispatch`), executes `CGO_ENABLED=0 go test ./...` and `go run ./cmd/build -root ..`, and commits changes under `assets/` and `README.md`.

## Git Hygiene

- Stage changed files by explicit path (`git add -- <paths>`).
- Verify `git status` shows no stray files before committing.
