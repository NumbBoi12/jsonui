## Unreleased — independent continuation

- Preserve original JSON number literals, including integers beyond floating-point precision.
- Return errors for invalid input and reject trailing JSON values.
- Read from the supplied reader and use JSON string escaping in previews.
- Render literal percent characters; handle scalar roots and invalid array indices more safely.
- Add Go modules, regression tests and cross-platform CI configuration.

## 1.0.1 2018.09.15
 - fixes `null` rendering
 - adds binary builds
 - adds CHANGELOG
