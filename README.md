# JSONUI

An independent continuation of [gulyasm/jsonui](https://github.com/gulyasm/jsonui), archived in 2022. Original authorship, commit history and the Apache-2.0 licence are preserved. This is not an official upstream release.

`jsonui` is an interactive JSON explorer in your command line. Pipe JSON into it to navigate the tree, inspect values and view the path to each element.

The first maintenance update focuses on preserving JSON numbers, correct string escaping and restoring module-based builds.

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

After these maintenance changes are merged into master, install with `go install github.com/NumbBoi12/jsonui@master`.

## Binary releases

The [original archived releases](https://github.com/gulyasm/jsonui/releases) are historical builds. New builds of this continuation will be published separately after testing.

## Usage
Just use the standard output:
```
cat test_big.json | jsonui
```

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

#### `q/Ctrl+C`
Quit jsonui


## Acknowledgments
Special thanks for [asciimoo](https://github.com/asciimoo) and the [wuzz](https://github.com/asciimoo/wuzz) project for all the help and suggestions.  


## Contributing

Please open an issue with a reproducible JSON example (remove private data) or submit a focused pull request with tests. Current priorities are reliable navigation, JSON Lines, interactive search and cross-platform builds. See [upstream issues](https://github.com/gulyasm/jsonui/issues) for historical requests; please do not reopen or duplicate them upstream.

## Licence

[Apache License 2.0](LICENSE.txt).
