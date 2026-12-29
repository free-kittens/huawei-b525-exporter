# Engineering baseline

Where this repo stands against the
[engineering baseline](https://github.com/free-kittens/engineering-baseline).
Practice is the goal for every decision unless the owner sets another.
Assessed 2026-12-29; compare with this table at the next assessment.

| Decision | Goal | Now | Evidence | Next step |
| --- | --- | --- | --- | --- |
| BL-01 Source code and review | Practice | Lead | The `main` ruleset (public repo, so enforced) requires a pull request, squash merges and the `check`, `Format, vet and test` and `Build and test` checks; no bypass. | - |
| BL-02 Testing | Practice | Lead | `main_test.go` tests the exporter against a fake router, including a regression test for the `ROUTER_URL` bug. CI runs gofmt, vet, `go test -race` and starts the image on amd64 and arm64; those checks are required. | - |
| BL-03 Pinning | Practice | Practice | Actions pinned to SHAs, both `FROM` images to `version@sha256`, `go.sum` committed, jobs on `contents: read` with `persist-credentials: false`. | - |
| BL-04 Keeping up to date | Practice | Practice | Dependabot alerts and security updates on; `.github/dependabot.yml` covers gomod, docker and github-actions with Conventional Commit prefixes. | Unknown: Dependabot malware alerts (no API). Turn on under Settings, Advanced Security, if it's off. |
| BL-05 Scanning | Practice | Practice | `free-kittens/vulnerability-dashboard` scans every free-kittens repo daily with osv-scanner and alerts on fixable criticals. The `licenses` check reviews the licenses of dependencies each pull request adds. | - |
| BL-06 History and versions | Practice | Lead | The `commits` check, squash merges with the PR title, `vX.Y.Z` tags protected by the `release tags` ruleset, Keep a Changelog, images built from tags on `main` with an SBOM and signed provenance. | - |
| BL-07 Infrastructure and deployments as code | Practice | Unknown | The repo publishes an image; where and how it's deployed lives outside this repo. | Check the deployment (Compose file in the homelab) pins the image by digest. |
| BL-08 Secrets | Practice | Practice | The exporter needs no secrets. Secret scanning and push protection are on. `.dockerignore` keeps `.git` out of the image. | - |
| BL-09 Observability | Practice | Practice | The exporter reports `huawei_b525_exporter_scrape_error`. `grafana/huawei-b525.json` is a dashboard, and `prometheus/huawei-b525-alerts.yml` alerts when the exporter is down or missing, the router can't be read, or the signal is weak; CI tests the rules with promtool. | Check the alerts are loaded where the exporter runs. |
| BL-10 Backups and recovery | Practice | Not applicable | The exporter is stateless: the code, image and dashboard are all in Git or rebuilt from it. | - |
| BL-11 Incidents | Practice | Unknown | Nothing in the repo shows how incidents are handled. | Ask the owner. |
| BL-12 Instructions for the AI | Practice | Practice | `AGENTS.md` has the commands, conventions, decisions and lessons; `CLAUDE.md` points to it. The rules that matter are enforced by the ruleset and CI. | - |
