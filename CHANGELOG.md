# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Images are published to `ghcr.io/free-kittens/huawei-b525-exporter`, tagged
with the version and `latest`. From 1.1.0 they are for `linux/amd64` and
`linux/arm64`; earlier versions are `linux/arm64` only.

## [Unreleased]

### Added

- An example Grafana dashboard, `grafana/huawei-b525.json`: signal now and
  over time, transmit power and MCS, throughput, data per day and the cells
  the router used.
- Prometheus alert rules, `prometheus/huawei-b525-alerts.yml`, for an
  exporter that can't be scraped, a router that can't be read and a weak
  signal, with promtool tests that CI runs.
- Each published image carries an SPDX SBOM listing what is inside it.
  See it with `docker buildx imagetools inspect ghcr.io/free-kittens/huawei-b525-exporter:<version> --format "{{ json .SBOM }}"`.

### Changed

- The image runs as the distroless `nonroot` user instead of root. The
  exporter only listens on port 9101 and reads nothing from disk, so nothing
  else changes.
- An image is only published from a tag on `main`.

## [1.1.0] - 2026-12-24

### Added

- Images for `linux/amd64` as well as `linux/arm64`. Pull requests build and
  test the image on both.
- Each published image has a signed build provenance attestation. Check it
  with `gh attestation verify`, as the README shows.

## [1.0.2] - 2026-12-23

### Fixed

- `ROUTER_URL` was ignored and every request went to `http://192.168.0.1`.
  Both API paths are now requested from `ROUTER_URL`, so a router on another
  address works. A test with a fake router checks it.

### Changed

- The README now covers the metrics, the settings, running the image and the
  known limits.

## [1.0.1] - 2026-12-23

No changes to the metrics.

### Changed

- Built with Go 1.27 (`golang:1.27-alpine`), up from 1.24. `go.mod` now needs
  Go 1.26.
- `prometheus/client_golang` 1.25.0, up from 1.21.1.
- CI runs gofmt, go vet, `go test -race` and `go mod tidy` on every pull
  request, and builds the image. Actions are pinned to commit SHAs and
  Dependabot keeps Go modules, the base image and actions up to date.

### Added

- A security policy (`SECURITY.md`).

### Removed

- The compiled binary is no longer in the repository.

## [1.0.0] - 2026-12-23

The first published image. The exporter itself is the one written in July
2026: it reads the signal and traffic statistics from the router's API and
serves them on `/metrics` (port 9101).

[Unreleased]: https://github.com/free-kittens/huawei-b525-exporter/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/free-kittens/huawei-b525-exporter/compare/v1.0.2...v1.1.0
[1.0.2]: https://github.com/free-kittens/huawei-b525-exporter/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/free-kittens/huawei-b525-exporter/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/free-kittens/huawei-b525-exporter/releases/tag/v1.0.0
