# Releasing JSONUI

This repository is an independent continuation of the archived upstream project, not the official upstream. The proposed first continuation release is **v1.1.0**. Creating candidate packages does not create a tag or publish a release.

## Build candidates

The [Release packages workflow](https://github.com/NumbBoi12/jsonui/actions/workflows/release-packages.yml) builds candidate archives for Linux amd64/arm64, macOS amd64/arm64 and Windows amd64. It runs on pull requests and pushes to master, or can be run manually with an explicit version.

Download the artifact named `jsonui-release-candidates` from a successful workflow run for the exact master commit you intend to release. Extract the outer artifact ZIP. It contains five archives and `SHA256SUMS`. The archive names encode the version, OS and architecture.

Alternatively, build locally with Go 1.23+ and Python 3.11+ (a currently supported Go version is recommended):

```sh
python3 scripts/package.py --version v1.1.0 --output dist
```

Use an empty output directory. The build script cross-compiles and includes source licence notices, docs and example files. The CI workflow verifies the source and dependencies, and the packaging script checks the Linux amd64 executable on a matching native host. Cross-compilation alone does not prove runtime compatibility on other platforms.

## Verify before publishing

- Verify that Go CI and the Release packages workflow passed for the exact source commit.
- Verify archive checksums (for example, `sha256sum -c SHA256SUMS` on Linux, or `Get-FileHash -Algorithm SHA256 <archive>` in PowerShell and compare the hash).
- Extract the archive appropriate for your system and run `jsonui -version` (or `.\\jsonui.exe -version`).
- Run the included `test.json` and `test.jsonl` examples. Check search, navigation, scrolling, Escape and quit. Test additional target platforms when possible; disclose untested platforms.
- Update release notes and make sure they accurately describe what has been verified.

## Publish

From the repository's Releases page, create a draft release using a new tag pointing to the exact verified master commit. For the first release, use `v1.1.0`. Attach the five archives and `SHA256SUMS` individually, not the outer workflow artifact ZIP. Review the tag, notes and assets before publishing. Mark it as a prerelease if platform verification is incomplete.

This process intentionally requires a maintainer to publish the release. The workflow has read-only repository permissions; it does not create releases or tags.

Do not reuse an existing version tag for different code or claim upstream downloads as downloads of this continuation.
