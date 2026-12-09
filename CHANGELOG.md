## Unreleased

- Add Deep Inspect for JSON objects and arrays encoded as strings, with nested views, search and navigation history.
- Fix wide-character rendering and horizontal scrolling in the JSON preview.

## 1.1.0 (pre-release)

- Prevent horizontal preview scrolling beyond visible content, including after terminal resizing.
- Add version reporting with `-version`.
- Prepare cross-platform release archives with licence notices, examples and SHA-256 checksums.
- Enable standalone Escape handling for search and help.
- Add file input, JSON Lines mode and line-numbered parse errors.
- Add recursive case-insensitive search for keys and scalar values, with next/previous navigation.
- Track selection and paths using actual nodes instead of parsing rendered text.
- Add viewport-based tree rendering, horizontal preview scrolling and small-terminal handling.
- Add tests for navigation, search and JSON Lines.

- Preserve original JSON number literals, including integers beyond floating-point precision.
- Return errors for invalid input and reject trailing JSON values.
- Read from the supplied reader and use JSON string escaping in previews.
- Render literal percent characters; handle scalar roots and invalid array indices more safely.
- Add Go modules, regression tests and cross-platform CI configuration.

## 1.0.1 2018.09.15
 - fixes `null` rendering
 - adds binary builds
 - adds CHANGELOG
