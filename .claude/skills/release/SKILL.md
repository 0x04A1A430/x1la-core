---
name: release
description: Cut an x1la-core release stamped <base>-DDMM.x1la with the x1la flavor, from gates to a published GitHub Release.
disable-model-invocation: true
---

# Release

This fork keeps the base version from Jolymmiles/Xray-core (`Version_x/y/z`) and appends
a `-DDMM.x1la` release stamp. That string is the panel version, the git tag (`v` prefix),
and the GitHub release name. Run every step in order and stop at the first failed
completion criterion.

## Automated release

Run the `Release` workflow (`.github/workflows/release-auto.yml`, `workflow_dispatch`)
from `main`; it is the normal path. It computes the current UTC `DDMM`, runs
`.github/scripts/stamp_release.py` to update `core/core.go`, `core/version_test.go`,
`README.md`, `docs/fork/X1LA.md`, and this skill, commits the stamp to `main`, dispatches
`Tests and Checkings` on that commit, creates and pushes the annotated tag only after the
tests pass, creates the GitHub Release (the previous release body with its version string
updated, unless the `notes` input overrides it), dispatches `.github/workflows/release.yml`
with `tag=<TAG>`, and verifies all 8 assets. It refuses a stamp whose tag or release
already exists. The manual steps below remain the fallback.

## Version identity

- `date -u +'%d%m'` prints the stamp, e.g. 22 Dec 2026 gives `2212`. The hyphen before
  the stamp keeps it valid semver.
- `Version_x`, `Version_y`, `Version_z` in `core/core.go` come from the base
  Jolymmiles/Xray-core; `versionHHMM` holds `DDMM`; `customFlavor = "x1la"`.
  `core.Version()` returns
  `fmt.Sprintf("%v.%v.%v-%04d.%s", Version_x, Version_y, Version_z, versionHHMM, customFlavor)`.
- Tag `v26.11.10-2212.x1la`; release title `x1la-core v26.11.10-2212.x1la`. Panel output,
  tag, and title match. Keep `docs/fork/X1LA.md` and `README.md` version examples in step.
- REALITY sends only the three numeric bytes `Version_x/y/z`; the stamp and flavor are
  display-only.
- One canonical release per stamp. Release text is English. Publish on `origin`
  (`0x04A1A430/x1la-core`), never upstream, and pass `-R 0x04A1A430/x1la-core` to every
  `gh` call so the default XTLS repo is not used.

## Steps

1. **Preflight.** Completion: all four pass.
   - `gh auth status` shows account `0x04A1A430`, and
     `gh api repos/0x04A1A430/x1la-core --jq .permissions.push` prints `true`.
   - `git config user.email` and `git log -1 --format=%ae` end in
     `@users.noreply.github.com`; the personal address never reaches a release commit.
   - Actions is operational:
     `curl -fsS https://www.githubstatus.com/api/v2/components.json | jq -r '.components[] | select(.name=="Actions") | .status'`
     prints `operational`. Publishes during an outage leave `releases/latest` stale;
     wait or use the outage exception below.
   - `git status --short` shows no unrelated changes you would carry into the release.

2. **Merge candidate.** Fetch `origin` with tags. Merge the reviewed branch and the
   latest `origin/main` into canonical `main`. An upstream sync lands as its own
   reviewed PR before the release, never inside it. If upstream already tagged the same
   base version, take the newer base before stamping. Completion:
   `git rev-parse refs/heads/main` is the candidate. Write `refs/heads/main`: `main`
   alone is ambiguous with the `./main` directory.

3. **Gates on the candidate, before stamping.** Run the applicable tiers from
   `AGENTS.md` "Required test tiers" plus the checks of `Tests and Checkings`
   (`.github/workflows/test.yml`): format, protobuf, vet and tests. The full local
   entrypoint is `testing/release/structural_presence.sh standard`; for x1la-only
   changes, at least `go test ./core ./testing/release ./...` and the x1la package
   tests must be green. Completion: every applicable gate is green. Only a test that
   contacts an external service may instead have its failure recorded exactly
   (`AGENTS.md` "Repository-wide"); a failed process-matrix cell, race, vet or checkptr
   run blocks the stamp until a clean rerun passes.

4. **Stamp.** Keep `Version_x/y/z` from the base and set `versionHHMM` in
   `core/core.go` to the current UTC `DDMM` (`date -u +'%d%m'`); update
   `core/version_test.go`, `docs/fork/X1LA.md`, `README.md`, and this skill to the same
   string. Commit `chore(release): stamp version as <VERSION>`.
   Completion: `git diff --stat <candidate>..HEAD` lists only those files;
   `go test ./core -run '^TestVersionFollowsYearMonthDayHHMM$' -count=1 -timeout 120s`
   is green; `go run ./main version` prints the stamp.

5. **Validate on `main` before any tag.** `git push origin refs/heads/main`.
   `Tests and Checkings` starts on the push. Optional heavyweight confirmation:
   `gh workflow run pre-release-validation.yml -R 0x04A1A430/x1la-core --ref main` and
   watch it with `gh run watch <id> -R 0x04A1A430/x1la-core --exit-status`.
   Completion: `Tests and Checkings` is `success` for the release commit and any
   validation run you started is green. A red run means no tag: read the failed job with
   `gh api repos/0x04A1A430/x1la-core/actions/jobs/<job id>/logs`, fix, and restart at
   step 3 with a fresh stamp. A commit that lands on `main` after a validation run starts
   invalidates that run: validate the new head.

6. **Tag.** Create the annotated tag `v<Version_x>.<Version_y>.<Version_z>-DDMM.x1la` on the validated commit and
   push it. Completion: `origin/main`, the tag's commit, and `HEAD` are the same SHA
   (`git rev-parse refs/heads/main 'refs/tags/<TAG>^{commit}'`,
   `git ls-remote origin refs/heads/main 'refs/tags/<TAG>^{}'`).

7. **Publish release.** Write the notes (format below) to a file outside the
   repository, then:
   `gh release create <TAG> -R 0x04A1A430/x1la-core --verify-tag --title "x1la-core <TAG>" --notes-file <file>`.
   Publishing starts `.github/workflows/release.yml`, which builds and uploads the
   assets; never upload binaries by hand (outage exception below). Watch its run
   (`gh run list -R 0x04A1A430/x1la-core -w release.yml -c <sha> --json databaseId,event,status,conclusion`,
   then `gh run watch ... --exit-status`). Completion: every matrix job is green and
   `gh release view <TAG> -R 0x04A1A430/x1la-core --json assets --jq '[.assets[].name]'`
   lists for both `linux-amd64` and `linux-arm64`:
   `xray-x1la-linux-amd64.zip`, `xray-x1la-linux-amd64.zip.sha256`,
   `xray-x1la-linux-amd64`, `xray-x1la-linux-amd64.sha256` (and the arm64 equivalents).
   A red job leaves the release without all assets; report its cause to the maintainer
   before any rerun.

8. **Verify latest.** Download the amd64 pair into a fresh directory
   (`gh release download <TAG> -R 0x04A1A430/x1la-core -p 'xray-x1la-linux-amd64*' -D <dir>`),
   run `sha256sum -c xray-x1la-linux-amd64.zip.sha256`, extract the ZIP and run
   `xray version` (it prints the stamp with `.x1la`). Ensure the release is not a
   draft or prerelease:
   `gh api repos/0x04A1A430/x1la-core/releases/latest --jq .tag_name` prints `<TAG>`.
   Report the artifact hash.

## Tags

- A published release's tag is never moved without the maintainer's explicit
  authorization. To replace a release, delete it and its tag
  (`gh release delete <TAG> -R 0x04A1A430/x1la-core --cleanup-tag --yes`), then cut a
  new stamp from the current UTC time; the old `HHMM` is not reused.
- A pushed tag with no GitHub Release may be deleted
  (`git push origin :refs/tags/<TAG>`, `git tag -d <TAG>`). Delete it at once; an orphan
  tag must not sit unnoticed.

## Outage exception

Applies only while a GitHub Actions outage is confirmed (githubstatus.com) and the
maintainer approves that release. From a clean checkout of the tag, reproduce the
`Build Xray` and `Create ZIP archive and checksums` steps of
`.github/workflows/release.yml`, upload every `xray-x1la-linux-*` file the workflow
would attach with `gh release upload <TAG> -R 0x04A1A430/x1la-core`, and add a
"Release assets" paragraph to the notes saying they were built by hand and why.

## Release notes

Substantive, never links or an autogenerated commit list. Five sections, in order:

1. `## Highlights` — the user-visible outcome and the most important changes.
2. `## Fork fixes` — correctness, security, performance, and regression fixes this fork
   maintains, with root cause and impact where useful.
3. `## Upstream changes` — the upstream version merged and its relevant user-visible
   changes.
4. `## Compatibility notes` — intentional fork behavior (`docs/FORK.md`) and x1la patch
   behavior, configuration or protocol implications, upgrade concerns, and the
   "Release assets" paragraph when the outage exception applied.
5. `## Validation` — the gates that passed, with the `Tests and Checkings` run URL and
   the release workflow run URL.

Keep the notes concise but specific: name affected protocols and subsystems, say what
was fixed, and state intentional differences from upstream. A performance or reliability
claim without measurement stays out.
