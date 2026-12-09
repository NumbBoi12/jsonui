<div align="center">
  <img src="img/logo.svg" alt="JSONUI logo" width="96" height="96">

  <h1>JSONUI</h1>

  <p><strong>Go deeper into your JSON.</strong></p>
  <p>Explore API responses, structured logs and JSON encoded inside strings — without leaving your terminal.</p>

  <a href="https://github.com/NumbBoi12/jsonui/releases"><img alt="GitHub release" src="https://img.shields.io/github/v/release/NumbBoi12/jsonui?style=flat-square&color=14866d"></a>
  <a href="https://github.com/NumbBoi12/jsonui/actions/workflows/ci.yml"><img alt="Go CI" src="https://github.com/NumbBoi12/jsonui/actions/workflows/ci.yml/badge.svg"></a>
  <a href="LICENSE.txt"><img alt="Apache 2.0 licence" src="https://img.shields.io/badge/licence-Apache%202.0-526673?style=flat-square"></a>
  <a href="https://github.com/NumbBoi12/jsonui/stargazers"><img alt="GitHub stars" src="https://img.shields.io/github/stars/NumbBoi12/jsonui?style=flat-square"></a>

  <p><strong><a href="https://github.com/NumbBoi12/jsonui/releases">Download</a></strong> · <a href="#quick-start">Quick start</a> · <a href="#deep-inspect">Deep Inspect</a> · <a href="#contributing">Contribute</a></p>
</div>

## Download

**[Download JSONUI for your platform →](https://github.com/NumbBoi12/jsonui/releases)**

Prebuilt archives target Windows (x64), macOS (Intel and Apple Silicon), and Linux (x64 and ARM64). Extract the archive and run the executable — no Go installation required. Verify the archive against the release's `SHA256SUMS` file.

<p align="center">
  <img src="img/deep-inspect.gif" alt="JSONUI demonstration: navigating and inspecting nested JSON strings in the terminal">
</p>

## Why JSONUI?

When a response contains deeply nested objects or a JSON document escaped inside a string, reading raw output can be cumbersome. JSONUI lets you navigate that data interactively.

- **Deep Inspect:** open JSON objects and arrays encoded inside strings with Enter, even when they contain further encoded documents.
- **Search everything:** find keys and scalar values case-insensitively, including inside collapsed branches.
- **Explore your data:** expand and collapse nodes, preview values and see the exact path to your selection.
- **Files and pipelines:** open JSON directly or pipe in the output of another command.
- **JSON Lines:** inspect records from structured logs and other newline-delimited JSON files.
- **Keyboard-first:** use arrow keys or familiar Vim-style navigation on Windows, macOS and Linux.

## Quick start

After extracting a release, put the executable on your PATH, or run it from its directory using `./jsonui` on macOS/Linux or `.\jsonui.exe` on Windows.

```sh
# Explore a JSON file
jsonui response.json

# Inspect an API response
curl -fsS https://api.github.com/repos/NumbBoi12/jsonui | jsonui

# Browse newline-delimited JSON
jsonui -jsonl application.jsonl
```

On Windows PowerShell, for a binary in the current directory:

```powershell
.\jsonui.exe response.json
.\jsonui.exe -jsonl application.jsonl
```

### Deep Inspect

Consider an API response with an escaped JSON payload:

```json
{
  "status": 500,
  "response": "{\"error\":\"Invalid user\",\"code\":1042}"
}
```

Instead of manually unescaping the response, select `response` and press **Enter**. JSONUI opens it as an interactive tree. Inspect the error and its code, search the decoded document, or open another embedded JSON string.

Press **Esc** to return to the previous view, restoring the selection, expanded branches, scroll position and search. The path keeps track of each decoded document: `$["response"] → $["code"]`.

Try the included [deep-inspect.json](deep-inspect.json) example from a checkout of this repository:

```sh
jsonui deep-inspect.json
```

On Windows, use `.\jsonui.exe deep-inspect.json` if the executable is in the current directory. Search for `response`, press Enter to inspect the string, search for `details`, then press Enter again. Press Esc twice to return to the original document.

Deep Inspect leaves your source unchanged and works with files, standard input and JSON Lines. Limits: 256 KiB per string, 64 tree levels per decoded document and eight decoded views at a time.

### Search and navigation

Press `/`, type a search term and press Enter. Use `n` and `N` to move between matches. Paths use bracket notation, for example `$["items"][0]["name"]`.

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
| Esc | Close search or help, or return one decoded view |
| `q` / Ctrl+C | Quit |

### JSON Lines

```sh
jsonui -jsonl test.jsonl
cat test.jsonl | jsonui -jsonl
```

Each line is read as a separate JSON value, with the records displayed as a top-level array. Blank or malformed lines are rejected with a line number. Input is loaded into memory; JSONUI is not currently a streaming log viewer.

## Install with Go or build from source

Requires Go 1.23 or later. Install the development version:

```sh
go install github.com/NumbBoi12/jsonui@master
```

Or clone the repository and build locally:

```sh
git clone https://github.com/NumbBoi12/jsonui.git
cd jsonui
go mod download
go test ./...
go build .
```

Check the installed version with `jsonui -version` (or `.\jsonui.exe -version` on Windows). See [RELEASING.md](RELEASING.md) for release packaging details.

## Project history

JSONUI continues [gulyasm/jsonui](https://github.com/gulyasm/jsonui), archived in 2022. This continuation focuses on cross-platform maintenance, search, JSON Lines and inspecting embedded JSON.

Thanks to the original authors and contributors, and to [asciimoo](https://github.com/asciimoo) and the [wuzz](https://github.com/asciimoo/wuzz) project for their help and suggestions.

## Contributing

Feedback and contributions are welcome. If JSONUI helps you explore a difficult payload, consider starring the repository so other developers can discover it.

- [Report a bug or suggest a feature](https://github.com/NumbBoi12/jsonui/issues). Include a small, sanitised JSON sample, your operating system and terminal where relevant.
- [Read the contribution guide](CONTRIBUTING.md) for local development and testing instructions.

## Licence

[Apache License 2.0](LICENSE.txt).
