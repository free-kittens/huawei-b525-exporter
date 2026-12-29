# huawei-b525-exporter

A Prometheus exporter for the Huawei B525 4G router, written in Go. It reads
the router's signal and traffic API on every scrape and serves the values on
`:9101/metrics`. It ships as a container image on
`ghcr.io/free-kittens/huawei-b525-exporter` for `linux/amd64` and
`linux/arm64`, and runs on the owner's home network.

This project follows the [engineering baseline](https://github.com/free-kittens/engineering-baseline)
(BL-01 to BL-12); [BASELINE.md](BASELINE.md) has where it stands. The person
who owns it is accountable for it; the AI helps.

This file is for every AI assistant used here. `CLAUDE.md` only points to it.

## Commands

- Build: `go build ./...` and `docker build -t huawei-b525-exporter .`
- Test: `go test -race ./...`
- Lint: `gofmt -l .`, `go vet ./...`, `go mod tidy -diff`
- Run locally: `go run .` (talks to `http://192.168.0.1`), or `ROUTER_URL=http://<address> go run .`
- README banner: `python3 scripts/banner.py` after changing `scripts/banner.py`; CI runs it with `--check`.
- Release: the person tags a merge commit on `main` (`git tag -s vX.Y.Z -m vX.Y.Z`); `.github/workflows/image.yml` publishes the image. Never tag or publish by hand.

## Conventions

- Every change is a pull request. Never merge, never push to `main`.
- Pull request titles and commits follow Conventional Commits: `<type>(<scope>): <summary>`. The `commits` check enforces it and fails on work (IKEA) email addresses: the remote must be `git@github.com-fk:free-kittens/...` so the personal identity is used.
- New or changed logic comes with unit tests in the same pull request. `main_test.go` has a fake router; extend it rather than calling a real one.
- Metrics follow Prometheus naming, with low-cardinality labels. A new metric goes in the README's tables and, if it's worth seeing, in `grafana/`.
- Actions are pinned to a commit SHA with the version in a comment, images to `name:version@sha256:<index digest>`.
- Add a line to `CHANGELOG.md` under `## [Unreleased]` for anything a user would notice.

## Never

- Call the real router's API from tests or CI.
- Put cell IDs, eNodeB IDs, PLMNs or public addresses from a real router in the repo, issues or examples: they identify a location.
- Skip, weaken or delete a failing test or a check to make it pass.

## Decisions

- 2026-07-29: GPL-3.0, chosen with the first commit. Dependencies must be GPL-3.0 compatible, which the `licenses` check enforces.
- 2026-12-24: one image for `linux/amd64` and `linux/arm64`, with signed build provenance and an SBOM, because it runs on both PCs and Raspberry Pis.
- 2026-12-29: the image runs as distroless `nonroot`. Distroless has no version tags, and `nonroot` also drops root.
- 2026-12-29: vulnerability scanning is done for all free-kittens repos by `free-kittens/vulnerability-dashboard`, not by a workflow here.

## Lessons

- 2026-12-23: `ROUTER_URL` was read but never used, and nothing noticed, so settings get a test with the fake router.
