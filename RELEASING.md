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
