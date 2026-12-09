# JSONUI

Browse JSON in your terminal. Open a file or pipe in JSON, then move through the tree, search keys and values, and see the path to the selected item.

This fork continues [gulyasm/jsonui](https://github.com/gulyasm/jsonui), which was archived in 2022.

![Original JSONUI demonstration (historical interface)](img/jsonui.gif)

[Build status](https://github.com/NumbBoi12/jsonui/actions/workflows/ci.yml)

## Build and install

Use Go 1.23 or later.

```sh
git clone https://github.com/NumbBoi12/jsonui.git
cd jsonui
go mod download
go test ./...
go build .
```

Install the development version with `go install github.com/NumbBoi12/jsonui@master`.

## Binary releases

Download an archive for your platform from [Releases](https://github.com/NumbBoi12/jsonui/releases), extract it and run the executable. Compare its archive checksum with `SHA256SUMS` to verify the download. See [RELEASING.md](RELEASING.md) for build and packaging details.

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

| Keys | Action |
| --- | --- |
| `j` / Down, `k` / Up | Move one row |
| `J` / Page Down, `K` / Page Up | Move 15 rows |
| Home / End | Jump to the first or last row |
| `e` | Expand or collapse the selected node |
| `E` / `C` | Expand all / collapse all |
| `/`, `n`, `N` | Search, next match, previous match |
| Left / Right | Scroll the preview |
| `h` / `?` | Toggle help |
| Esc | Close search or help |
| `q` / Ctrl+C | Quit |

## Acknowledgments

Thanks to [asciimoo](https://github.com/asciimoo) and the [wuzz](https://github.com/asciimoo/wuzz) project for their help and suggestions.

## Contributing

For bugs, open an issue here with a small JSON example and your terminal and OS. See [CONTRIBUTING.md](CONTRIBUTING.md) for how to run the checks.

## Licence

[Apache License 2.0](LICENSE.txt).
