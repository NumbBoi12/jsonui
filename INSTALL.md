# Install JSONUI

The packages below currently target [v1.2.0](https://github.com/NumbBoi12/jsonui/releases/tag/v1.2.0), a GitHub **pre-release**, not a stable release. Go, Homebrew and Scoop are alternative installation methods; use whichever you already have installed.

## Go (Windows, macOS, Linux)

Requires Go 1.23 or later. Install the tagged version in one command:

```sh
go install github.com/NumbBoi12/jsonui@v1.2.0
```

Ensure Go's binary directory is on your PATH: `go env GOBIN` if set, otherwise the `bin` directory under `go env GOPATH` (normally `~/go/bin` or `%USERPROFILE%\go\bin`).

```sh
jsonui -version
jsonui -help
```

Go uses the semantic version tag even though GitHub labels this release a pre-release. Use the explicit version above rather than assuming `@latest` selects only stable GitHub releases.

## Homebrew (macOS and Linux)

Requires [Homebrew](https://brew.sh/). The project hosts its own tap in this repository. The first command uses an explicit repository URL because the repository is not named `homebrew-jsonui`.

```sh
brew tap numbboi12/jsonui https://github.com/NumbBoi12/jsonui.git
brew install numbboi12/jsonui/jsonui
```

If Homebrew requests trust, review [the formula](Formula/jsonui.rb), then use `brew trust --formula numbboi12/jsonui/jsonui` on versions that support formula trust and retry installation. Do not disable Homebrew's trust or checksum checks.

After setup:

```sh
brew upgrade numbboi12/jsonui/jsonui
brew uninstall numbboi12/jsonui/jsonui
```

The formula selects the macOS or Linux archive for Intel/AMD64 or ARM64, verifies its SHA-256 digest and installs the binary and third-party licence notices.

## Scoop (Windows x64)

Requires [Scoop](https://scoop.sh/). Add the project's bucket once and install:

```powershell
scoop bucket add jsonui https://github.com/NumbBoi12/jsonui.git
scoop install jsonui/jsonui
```

For subsequent releases:

```powershell
scoop update
scoop update jsonui
scoop uninstall jsonui
```

The [manifest](bucket/jsonui.json) pins the Windows x64 archive and its SHA-256 digest. Scoop creates the executable shim; it does not require Go.

## Manual download

[GitHub Releases](https://github.com/NumbBoi12/jsonui/releases) provides the five platform archives and `SHA256SUMS`. Download the matching archive, verify the checksum, extract it and run the executable. Do not use a download if its checksum fails.

## Verification

The [installation workflow](.github/workflows/install.yml) installs the published Go module on Linux, macOS and Windows, checks Homebrew on Intel and Apple Silicon macOS and Linux x64, and checks Scoop on Windows x64. It verifies the installed version and help output. Review the [workflow results](https://github.com/NumbBoi12/jsonui/actions/workflows/install.yml) before treating these methods as tested.

These are project-maintained packages, not listings in Homebrew core or Scoop Main.
