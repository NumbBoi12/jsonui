# JSONUI

Browse JSON in your terminal. Open a file or pipe in JSON, then move through the tree, search keys and values, and see the path to the selected item.

This fork continues [gulyasm/jsonui](https://github.com/gulyasm/jsonui), which was archived in 2022.

## Download

Download an archive for your platform from [Releases](https://github.com/NumbBoi12/jsonui/releases), extract it and run the executable. You don't need Go to use a prebuilt binary. Compare the archive checksum with `SHA256SUMS` to verify the download.

Prefer a package manager? See [installation instructions](INSTALL.md) for Go, Homebrew and Scoop. The currently packaged v1.2.0 is a pre-release.

![JSONUI Deep Inspect demonstration](img/deep-inspect.gif)

[Build status](https://github.com/NumbBoi12/jsonui/actions/workflows/ci.yml)

## Build from source

Use Go 1.23 or later.

```sh
git clone https://github.com/NumbBoi12/jsonui.git
cd jsonui
go mod download
go test ./...
go build .
```

Install the development version with `go install github.com/NumbBoi12/jsonui@master`.

See [RELEASING.md](RELEASING.md) for build and packaging details.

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

### Deep Inspect

Select a string that contains a JSON object or array and press Enter. For example, select `response` in `{"status":500,"response":"{\"error\":\"Invalid user\",\"code\":1042}"}` to browse and search the response as its own tree.

Press Enter again on an embedded JSON string to go deeper. Press Escape to return one level and restore your selection, expanded branches, scroll position and search. The path shows where each decoded document came from: `$["response"] → $["code"]` means `code` is inside the decoded `response` string.

Deep Inspect works with JSON files, standard input and JSON Lines. It leaves the source unchanged and accepts up to 256 KiB per string, 64 tree levels per decoded document and eight decoded views at a time.

Try the included [`deep-inspect.json`](deep-inspect.json) sample:

```sh
jsonui deep-inspect.json
```

On Windows, run `.\jsonui.exe deep-inspect.json`. Search for `response`, press Enter to decode the selected string, search for `details`, and press Enter again. Press Escape twice to restore the previous views.

### Keys

| Keys | Action |
| --- | --- |
| `j` / Down, `k` / Up | Move one row |
| `J` / Page Down, `K` / Page Up | Move 15 rows |
| Home / End | Jump to the first or last row |
| `e` | Expand or collapse the selected node |
| `E` / `C` | Expand all / collapse all |
| Enter | Inspect a JSON object or array encoded as a string |
| `/`, `n`, `N` | Search, next match, previous match |
| Left / Right | Scroll the preview |
| `h` / `?` | Toggle help |
| Esc | Close search or help, or go back one decoded view |
| `q` / Ctrl+C | Quit |

## Acknowledgments

Thanks to [asciimoo](https://github.com/asciimoo) and the [wuzz](https://github.com/asciimoo/wuzz) project for their help and suggestions.

## Contributing

For bugs, open an issue here with a small JSON example and your terminal and OS. See [CONTRIBUTING.md](CONTRIBUTING.md) for how to run the checks.

## Licence

[Apache License 2.0](LICENSE.txt).
