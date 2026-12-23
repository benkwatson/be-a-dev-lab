# be-a-dev-lab

Faithful lab replica of **xdearboy/be-a.dev** `pr-check.yml` (Validate & Auto-Merge PR workflow)
to prove render-time command injection via PR **filenames** (class shape #2, multi-line safe,
`pull_request_target` + write-token context).

## Source
- Upstream: https://github.com/xdearboy/be-a.dev — `.github/workflows/pr-check.yml`
- be-a.dev = free DNS subdomain service; contributions are PRs adding `domains/*` files.
- Upstream chain: checkout base → go test/build → checkout PR head.sha → copy PR domains →
  `FILES=$(gh pr diff N --name-only)` → heredoc `$GITHUB_OUTPUT` → **`FILES="${{ steps.pr-diff.outputs.files }}"`**
  (render-time RCE if a filename contains `$(...)`) → validate → can_automerge → approve + squash-merge.
- Upstream runs on self-hosted label `be-a-dev-runners` which never resolves
  (all runs `startup_failure`, 0 jobs) → dormant.

## Lab deviations (intentional, documented)
1. `runs-on: ubuntu-latest` — hosted runner stands in for the dormant self-hosted label.
2. Added final step `🧪 CANARY: filename injection proof` (`if: always()`) — cats `proof.txt`
   if the payload's command substitution executed.
3. `cmd/registry/main.go` is a stdlib-only stub CLI (`validate`/`compile` subcommands) replacing
   the real registry tool — the go steps only gate the chain; injection mechanics are untouched.

## Canary PR
- Branch `pwn-filename` adds file: `domains/$(id > proof.txt).be-a.dev.txt`
- Expected: validate step assignment `FILES="domains/$(id > proof.txt).be-a.dev.txt"` executes
  `id` at render time → `proof.txt` in workspace root → canary step prints `CANARY` + uid line.

See `../probe-findings.md` for full hunt state.