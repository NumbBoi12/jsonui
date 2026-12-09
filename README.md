# JSONUI

An independent continuation of [gulyasm/jsonui](https://github.com/gulyasm/jsonui), archived in 2022. Original authorship, commit history and the Apache-2.0 licence are preserved. This is not an official upstream release.

`jsonui` is an interactive JSON explorer in your command line. Pipe JSON into it to navigate the tree, inspect values and view the path to each element.

This continuation restores modern Go builds, preserves JSON number literals, and adds direct file input, JSON Lines, interactive search and improved navigation. JSON data is processed locally; no account or network service is required.

![Original JSONUI demonstration (historical interface)](img/jsonui.gif)

[Build status](https://github.com/NumbBoi12/jsonui/actions/workflows/ci.yml)

## Build and install

Use Go 1.23 or later (a currently supported Go version is recommended).

```sh
git clone https://github.com/NumbBoi12/jsonui.git
cd jsonui
go mod download
go test ./...
go build .
```

Install the development version with `go install github.com/NumbBoi12/jsonui@master`.

## Binary releases

When available, download an archive for your operating system and CPU from the [releases page for this continuation](https://github.com/NumbBoi12/jsonui/releases). Extract it, then run the included executable from your terminal. No Go installation is needed to run a prebuilt binary.

Release archives include sample input, licence notices and documentation. Verify the archive against the SHA-256 checksum in `SHA256SUMS` before using it. The release process is described in [RELEASING.md](RELEASING.md).

The [original upstream releases](https://github.com/gulyasm/jsonui/releases) are historical builds, not releases of this continuation.

## Usage
Open a file directly or pipe JSON to standard input:

```sh
jsonui test.json
cat test_big.json | jsonui
jsonui -jsonl test.jsonl
cat test.jsonl | jsonui -jsonl
jsonui -version
```

Windows PowerShell (after building or extracting a release archive):

```powershell
.\jsonui.exe test.json
.\jsonui.exe -jsonl test.jsonl
.\jsonui.exe -version
```

JSON Lines mode reads each line as a separate JSON value and displays the records as a top-level array. Blank or malformed lines are rejected with a line number. Input is loaded into memory; it is not a streaming log viewer.

Press `/`, enter a search term and press Enter. Search matches keys and scalar values case-insensitively, including collapsed branches. Use `n` and `N` for the next and previous match. Paths are shown in bracket notation (for example, `$["items"][0]["name"]`).

### Keys

#### `j`, `DownArrow`
Move down a line

#### `k`, `UpArrow`
Move up a line

#### `J/PageDown`
Move down 15 lines

#### `K/PageUp`
Move up 15 lines

#### `h/?`
Toggle Help view

#### `e`
Toggle node (expand or collapse)

#### `E`
Expand all nodes

#### `C`
Collapse all nodes

#### `/`, `n`, `N`
Search, next match, previous match

#### Left / Right
Scroll the preview horizontally

#### Home / End
Jump to the first or last row

#### `q/Ctrl+C`
Quit jsonui


## Acknowledgments
Special thanks for [asciimoo](https://github.com/asciimoo) and the [wuzz](https://github.com/asciimoo/wuzz) project for all the help and suggestions.  


## Contributing

Please open an issue with a reproducible JSON example (remove private data) or submit a focused pull request with tests. See [CONTRIBUTING.md](CONTRIBUTING.md) for development and testing guidance. Current priorities are terminal usability, performance on large documents and cross-platform distribution. See [upstream issues](https://github.com/gulyasm/jsonui/issues) for historical requests; please do not reopen or duplicate them upstream.

## Licence

[Apache License 2.0](LICENSE.txt).
