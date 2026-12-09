# JSONUI

An independent continuation of [gulyasm/jsonui](https://github.com/gulyasm/jsonui), archived in 2022. Original authorship, commit history and the Apache-2.0 licence are preserved. This is not an official upstream release.

`jsonui` is an interactive JSON explorer in your command line. Pipe JSON into it to navigate the tree, inspect values and view the path to each element.

This continuation restores modern Go builds and preserves JSON number literals. The next update adds direct file input, JSON Lines and interactive search.

![](img/jsonui.gif)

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

The [original archived releases](https://github.com/gulyasm/jsonui/releases) are historical builds. New builds of this continuation will be published separately after testing.

## Usage
Open a file directly or pipe JSON to standard input:

```sh
jsonui test.json
cat test_big.json | jsonui
jsonui -jsonl events.jsonl
cat events.jsonl | jsonui -jsonl
```

Windows PowerShell (after building):

```powershell
.\jsonui.exe test.json
.\jsonui.exe -jsonl events.jsonl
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

Please open an issue with a reproducible JSON example (remove private data) or submit a focused pull request with tests. Current priorities are testing the terminal UI, performance on large documents, and cross-platform releases. See [upstream issues](https://github.com/gulyasm/jsonui/issues) for historical requests; please do not reopen or duplicate them upstream.

## Licence

[Apache License 2.0](LICENSE.txt).
