# Releasing JSONUI

The [Release packages workflow](https://github.com/NumbBoi12/jsonui/actions/workflows/release-packages.yml) builds archives for Windows x64, macOS Intel and Apple Silicon, and Linux x64 and ARM64.

Run it on the commit you want to release with the correct version. Download and extract the `jsonui-release-candidates` artifact.

To build locally with Go 1.23+ and Python 3.11+:

```sh
python3 scripts/package.py --version v1.2.0 --output dist
```

Use an empty output directory.

## Publish

Check that CI passed, the archive checksums match `SHA256SUMS`, and the executable reports the intended version. Try the included JSON examples in the packaged executable.

Create a GitHub release with a new tag pointing to the build commit. Upload the five platform archives and `SHA256SUMS` separately, not the outer artifact ZIP. Mark it as a pre-release if platform testing is incomplete.

Do not reuse an existing version tag for different code.

## Update package managers

After publishing a new version (including all five archives and `SHA256SUMS`):

1. Update `Formula/jsonui.rb` with the version, four macOS/Linux archive URLs and matching SHA-256 values from the published release.
2. Update `bucket/jsonui.json` with the version, Windows x64 archive URL, SHA-256 and archive's top-level extraction directory.
3. Cross-check each digest against the published checksum file. Never guess or reuse old checksums.
4. Update the pinned Go command and pre-release/stable wording in `INSTALL.md` and the README. Remove or adjust pre-release notes in both packages only when appropriate.
5. Open a PR and require the [installation smoke tests](.github/workflows/install.yml) to pass before merging. Verify the public tap and bucket install after merging.

These packages are maintained in this repository. They are not automatically submitted to Homebrew core or Scoop Main.
