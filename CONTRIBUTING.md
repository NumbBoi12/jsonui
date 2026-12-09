# Contributing

## Development

Install a currently supported Go version (minimum 1.23), fork or clone this repository, then run:

```sh
go mod download
go test ./...
go vet ./...
go build .
```

Run `go fmt ./...` before submitting changes. For changes to navigation or rendering, manually test the terminal UI using `test.json` and `test.jsonl`. Describe the operating system and terminal tested.

## Issues and pull requests

- Check existing issues and pull requests before starting.
- Include a small, reproducible example and expected/actual behaviour.
- Remove credentials, personal data and private JSON from all examples.
- Keep changes focused, with regression tests for bug fixes.
- Review your changes and run the checks before submitting.
- If using code from another project, provide attribution and check licence compatibility.

Maintainers review changes before merging. See [RELEASING.md](RELEASING.md) for release packaging.
