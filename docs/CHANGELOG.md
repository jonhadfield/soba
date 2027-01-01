### Unreleased

### 1.5.11 release 2027-01-01

- Bump githosts-utils to v2.3.9 (verify bundle packs by checksum so backup verification no longer exhausts memory on large repositories)

### 1.5.10 release 2026-12-30

- Bump githosts-utils to v2.3.7 (verify backups before replacement, keep Git credentials out of clone URLs, and honour encryption changes when refs are unchanged)
- Bump githosts-utils to v2.3.8 (paginate GitHub organisation discovery, back up all configured Azure DevOps organisations, report repository authentication failures, and collect every Bitbucket backup result)
- Document Codeberg backup rotation and LFS in the README, and point Kubernetes, Synology, and Makefile image targets at `ghcr.io/jonhadfield/soba`
- Install golangci-lint from the Makefile setup target instead of gometalinter
- Add a Codeberg mock-API backup test and clear Codeberg variables with the rest of the test environment
- Document that Azure DevOps can back up more than one organisation

### 1.5.9 release 2026-12-25

- Build with Go 1.27.5, clearing the remaining Go standard library vulnerabilities from the 1.26.7 toolchain
- Bump golangci-lint to v2.16.0 so lint can run against Go 1.27.5

### 1.5.8 release 2026-12-18

- Bump githosts-utils to v2.3.6, including the fix for [GHSA-fhw3-78h5-85rv](https://github.com/jonhadfield/soba/security/advisories/GHSA-fhw3-78h5-85rv) (encrypt LFS archives when a passphrase is set; harden clone URL and path handling)
- Document Codeberg as a backup provider (README and provider docs) and harden the release pipeline (wait for goreleaser assets before Docker builds; fail macOS signing when `AC_PASSWORD` is set instead of swallowing gon errors)
- Bump golang.org/x/crypto to v0.62.0 (clears GO-2026-5932 via the earlier v0.59.0 path that removed the unmaintained `openpgp` package)
- Bump dependencies (gocron, slack-go, tozd/errors, and GitHub Actions)

### 1.5.7 release 2026-11-14

- Log provider-level and per-repository backup errors before the summary, so listing failures (for example `context deadline exceeded`) are no longer hidden behind only `all backups failed` ([#259](https://github.com/jonhadfield/soba/issues/259))
- Document Bitbucket listing behaviour for large workspaces
- Bump dependencies (slack-go, gocron, and GitHub Actions)

### 1.5.6 release 2026-11-01

- Fix Bitbucket backups that timed out when listing large workspaces (~460 repositories) by bumping githosts-utils to v2.3.2 (`pagelen=100` and a per-request HTTP timeout) ([#259](https://github.com/jonhadfield/soba/issues/259))
- Bump golang.org/x/crypto to v0.57.0

### 1.5.5 release 2026-09-14

- Add Codeberg as a backup provider
- Bump githosts-utils to v2.1.8

### 1.5.4 release 2026-09-13

- Include the run outcome in webhook notifications
- Bump githosts-utils to v2.1.7

### 1.5.3 release 2026-09-05

- Bump githosts-utils to v2.1.6

### 1.5.2 release 2026-09-02

- Require golang.org/x/crypto v0.55.0

### 1.5.1 release 2026-09-02

- Make live GitLab integration tests opt-in (matching GitHub)
- Correct supported-platform claims and surface arm64 more clearly
- Backfill the changelog for 1.4.5 through 1.5.0
- Harden release tagging and multi-arch image scanning in CI

### 1.5.0 release 2026-08-20

- Publish the Docker image for arm64 as well as amd64, so a single tag serves both architectures and runs natively on Apple Silicon, AWS Graviton and Raspberry Pi
- Build releases with Go 1.26.7, clearing ten fixable vulnerabilities in the Go standard library
- Base the Docker image on the Alpine 3.22 branch rather than a frozen point release, clearing nineteen inherited CVEs
- Fail the release if the built image carries a critical vulnerability with a fix available, rather than reporting after publishing
- Bump slack-go to 0.29.0 and testify to 1.12.1
- Run the test suite in GitHub Actions alongside CircleCI

### 1.4.8 release 2026-07-28

- Harden the backup runner, environment file reads, and notification clients
- Retry on GitHub primary rate limits via githosts-utils v2.1.2
- Migrate to the githosts-utils /v2 module path
- Make the live GitHub integration tests opt-in so CI no longer depends on a rate-limited token
- Bump dependencies

### 1.4.7 release 2026-04-19

- Use the replacement Bitbucket API via githosts-utils
- Document the Bitbucket scopes required for workspaces
- Pin GitHub Actions to specific commit SHAs

### 1.4.6 release 2026-04-17

- Add support for Bitbucket workspaces
- Bump dependencies

### 1.4.5 release 2026-03-23

- Improve error logging from githosts-utils
- Bump dependencies

### 1.4.4 release 2026-03-15

- Fix gosec linting issues
- Bump dependencies
- Update GitHub Actions and Docker build actions
- Rewrite README for clarity and extract provider docs

### 1.4.3 release 2026-01-26

- Bump dependencies
- Fix linting issues

### 1.4.2 release 2025-12-14

- Add `SOBA_NOTIFY_ON_FAILURE_ONLY` environment variable to reduce notification noise when running on a schedule

### 1.3.9 release 2025-07-05

- Add Sourcehut provider support
- Increase default HTTP request timeout to 10 minutes
- Improve clone reliability and error handling
- Update documentation

### 1.3.8 release 2025-06-29

- Fix Docker image reference

### 1.3.7 release 2025-06-26

- Add Sourcehut provider support
- Add support for Git LFS
- Changes BitBucket auth to API Keys (OAuth2 will be supported also in next release)

### 1.3.6 release 2025-06-11

- Dependency updates and minor improvements

### 1.3.5 release 2025-06-07

- Environment variables can be loaded from files using the `_FILE` suffix

### 1.3.4 release 2025-05-26

- Introduce delay between GitHub API calls to avoid rate limiting

### 1.3.3 release 2025-05-11

- Minor fixes

### 1.3.2 release 2025-04-27

- Minor fixes

### 1.3.1 release 2025-01-27

- Support cron syntax for backup interval

### 1.2.20 release 2024-10-08

- Add Telegram notifications

### 1.2.19 release 2024-09-02

- Let user define the request timeout

### 1.2.18 release 2024-08-24

- Increase clone timeout to allow for larger repos and slower connections

### 1.2.17 release 2024-07-29

- Performance improvement

### 1.2.16 release 2024-06-09

- Add Slack notifications

### 1.2.15 release 2024-05-09

- Minor fixes and updates

### 1.2.14 release 2024-03-15

- Fix bug introduced in 1.2.13 where daemon exits on run error

### 1.2.13 release 2024-03-15

- Improved error handling to catch and report provider errors
- Return non-zero exit code for runs with failures
- Remove pause after run if not daemonized

### 1.2.12 release 2024-03-13

- Enable limiting GitHub repo backups to user owned

### 1.2.11 release 2024-03-10

- Add support for Azure DevOps respositories

### 1.2.10 release 2024-03-04

- Bugfix for notification error handling

### 1.2.9 release 2024-03-03

- Adds new feature to enable publishing to [ntfy](https://ntfy.sh/) topic on completion

### 1.2.8 release 2024-02-14

- Adds new feature to enable sending webhooks on completion

### 1.2.7 release 2024-01-16

- Improve feedback for invalid BitBucket authentication

### 1.2.6 release 2024-01-11

- Minor fixes and security updates

### 1.2.5 release 2024-01-01

- Dependency updates

### 1.2.4 release 2023-11-11

- Minor updates

### 1.2.3 release 2023-08-25

- Backup interval can now be specified in minutes

### 1.2.2 release 2023-08-19

- Minor output improvements

### 1.2.1 release 2023-08-19

- GitHub user repositories can now be skipped by setting GITHUB_SKIP_USER_REPOS=true

### 1.2.0 release 2023-07-02

- All GitHub Organizations can now be backed up by specifying * instead of individual names
- GitLab API calls will now be retried if they initially fail

### 1.1.12 released 2023-06-25

- Add support for Gitea

### 1.1.11 released 2023-03-26

- Fix goreleaser to build and distribute docker release

### 1.1.10 released 2023-03-26

- Notarize binaries produced for MacOS to remove unknown developer warning
- note: missing docker release

### 1.1.9 released 2023-03-11

- Improve refs comparison mode

### 1.1.8 released 2023-03-11

- Fixes edge case where refs with spaces returned an error and forced clone in when in refs mode

### 1.1.7 released 2023-03-10

- Fix for refs comparison for BitBucket
- Minor logging improvements

### 1.1.6 released 2023-03-05

- Fixes bug where only first 100 GitHub Organisation repositories are backed up
- Introduce retries for BitBucket API calls and cloning

### 1.1.5 released 2022-12-20

- Maintenance release

### 1.1.4 released 2022-11-12

- Adds new feature to prevent having to clone a repository before comparing with the latest local backup.
- Some minor tweaks and output improvements.

### 1.1.3 released 2022-10-12

Fixes issues that resulted in only a subset of GitLab Projects being backed up.  
All Projects across GitLab will now be returned, based on the user's minimum access level. The default level is 'Reporter' and can be overriden by setting environment variable:
`GITLAB_PROJECT_MIN_ACCESS_LEVEL` to the numeric value associated with the level shown [here](https://docs.gitlab.com/ee/api/members.html#valid-access-levels).  
Thanks to [@drummingdemon](https://github.com/drummingdemon) for all their help in testing this release.

### 1.1.2 released 2022-06-03

[Add feature](https://github.com/jonhadfield/soba/issues/9) to enable backup of project repos in GitLab groups

### 1.1.1 released 2022-03-13

[Add feature](https://github.com/jonhadfield/soba/issues/7) to enable backup of GitHub organisations' repositories

### 1.1.0 released 2021-10-27

Resolve exit on backup failure issue
