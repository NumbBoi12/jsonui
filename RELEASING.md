# Releasing JSONUI

The packaging workflow builds archives and checksums. Tagging and publishing happen separately.

## Build candidates

The [Release packages workflow](https://github.com/NumbBoi12/jsonui/actions/workflows/release-packages.yml) builds candidate archives for Linux amd64/arm64, macOS amd64/arm64 and Windows amd64. It runs on pull requests and pushes to master, or can be run manually with an explicit version.

For v1.2.0, use the automatic master build or run the workflow manually with `version: v1.2.0`. Download the artifact named `jsonui-release-candidates` from a successful workflow run for the exact master commit you intend to release. Confirm that its archives are named `jsonui-v1.2.0-*` and that the extracted executable reports `jsonui v1.2.0`. Do not reuse packages from an earlier commit or version. Extract the outer artifact ZIP. It contains five archives and `SHA256SUMS`. The archive names encode the version, OS and architecture.

Alternatively, build locally with Go 1.23+ and Python 3.11+ (a currently supported Go version is recommended):

```sh
python3 scripts/package.py --version v1.2.0 --output dist
```

Use an empty output directory. The build script cross-compiles and includes source licence notices, docs and example files. The CI workflow verifies the source and dependencies, and the packaging script checks the Linux amd64 executable on a matching native host. Cross-compilation alone does not prove runtime compatibility on other platforms.

## Verify before publishing

- Verify that Go CI and the Release packages workflow passed for the exact source commit.
- Verify archive checksums (for example, `sha256sum -c SHA256SUMS` on Linux, or `Get-FileHash -Algorithm SHA256 <archive>` in PowerShell and compare the hash).
- Extract the archive appropriate for your system and run `jsonui -version` (or `.\\jsonui.exe -version`).
- Run the included `test.json` and `test.jsonl` examples. Check search, navigation, scrolling, Escape and quit. Test additional target platforms when possible; disclose untested platforms.
- Run the included `deep-inspect.json` demonstration described below on native Windows and, when possible, macOS and Linux.
- Update release notes and make sure they accurately describe what has been verified.

### Deep Inspect smoke test

Open `deep-inspect.json` in a native terminal (`.\jsonui.exe deep-inspect.json` in PowerShell). Use a wide terminal so breadcrumbs and match counts are visible.

1. Press `/`, enter `response`, and press Enter. The `response` string should be selected with match 1/2. Press Enter again to decode it.
2. Search for `details` with `/` and Enter. The first decoded view should select `details`. Press Enter again to decode the array.
3. Search for `9007199254740993`. Verify the full integer appears without rounding, and the breadcrumb shows the decoded boundaries.
4. Press Escape once. Confirm the first decoded view restores the `details` selection and search match. Press Escape again. Confirm the source view restores `response` and match 1/2; `n` should select `response_meta` (match 2/2).
5. Press `q` to quit. Check that the source file has not changed. Record the actual terminal session for the demonstration, rather than using a mock-up.

In a separate smoke test, check that Escape closes search/help before leaving a decoded view, that expansion and horizontal scrolling restore correctly, and that malformed or oversized embedded strings do not open another view.

## Publish

From the repository's Releases page, create a draft release with a new tag pointing to the verified master commit. Attach the five archives and `SHA256SUMS` individually, not the outer workflow artifact ZIP. Review the tag, notes and assets before publishing. Mark it as a prerelease if platform verification is incomplete.

This process intentionally requires a maintainer to publish the release. The workflow has read-only repository permissions; it does not create releases or tags.

Do not reuse an existing version tag for different code or claim upstream downloads as downloads of this continuation.
