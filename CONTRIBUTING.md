# Contributing

Thanks for helping. Bug reports, questions, docs fixes and code are all
welcome, and you don't need to know Go to help: a dump of what your router's
API returns (with the private parts removed) is often the most useful thing
there is, since the exporter has only been tried on one B525.

## Where to start

- **Found a bug?** [Open an
  issue](https://github.com/free-kittens/huawei-b525-exporter/issues/new).
  Include the image version, your router model and firmware version if you
  know them, the settings you use (with public addresses removed) and the
  exporter's log.
- **Missing something?** [Open an
  issue](https://github.com/free-kittens/huawei-b525-exporter/issues/new) and
  describe what you'd like to see. For a larger change, ask before writing the
  code, so we can agree on the approach first.
- **Found a security problem?** Don't open an issue. See
  [SECURITY.md](SECURITY.md).
- **A problem with the router or your mobile operator?** That's for Huawei or
  your operator, not this repo.

## Setting up

The [Development section of the README](README.md#development) shows how to
run the exporter locally. Before opening a pull request, run the same checks
as CI:

```bash
gofmt -l .
go vet ./...
go test -race ./...
go mod tidy -diff
docker build -t huawei-b525-exporter .
```

## Making a change

1. Fork the repo (or branch, if you have write access) and create a branch.
2. Make the change. New behaviour needs a test in `main_test.go`. The tests
   use a fake router (`httptest`), so they need no router, and that's how a
   test for a new API call should work too.
3. If users will notice the change, add it to `CHANGELOG.md` under
   "Unreleased" (add the heading if it isn't there), and update the README if
   a metric or setting changes. Renaming or removing a metric breaks people's
   dashboards and alerts, so say so in the changelog.
4. Run the checks above.
5. Open a pull request. CI runs the same checks with the Go version in
   `go.mod` and builds the image. Pull requests are squash-merged, so the
   title becomes the commit on `main`. Titles and commit messages follow
   [Conventional Commits](https://www.conventionalcommits.org):
   `fix: retry when the API answers 503`, `docs: explain the settings`. A
   `feat` leads to a minor release, a `fix` to a patch release.

GitHub Actions are pinned to a full commit hash, with the version as a
comment: `uses: actions/checkout@<40-character hash> # v7.0.1`. Keep new ones
pinned the same way. Dependabot proposes updates.

## Privacy rules

The exporter runs in people's homes, so a pull request that breaks one of
these won't be merged:

- **No real data in tests, examples or issues.** Cell IDs, band and signal
  values together point to a rough location, so make them up. Use the
  documentation address ranges (`192.0.2.0/24`, `2001:db8::/32`) instead of
  your own public address.
- **Only talk to the router.** The exporter makes no other requests: no
  telemetry, analytics or update checks, and no dependency that adds them.
- **Don't log what the router returns** beyond what's needed to say what
  failed.

## Versions and releases

Releases use [Semantic Versioning](https://semver.org) and are tagged
`vMAJOR.MINOR.PATCH` on `main`. A renamed or removed metric or setting is a
breaking change and bumps the major version. The tag's workflow publishes the
image to `ghcr.io/free-kittens/huawei-b525-exporter`, and each tag gets a
GitHub release whose notes are its changelog entry.

## License

By contributing you agree that your contribution is licensed under the
[GPL-3.0](LICENSE), like the rest of the project.
