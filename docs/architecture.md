# Architecture

The CLI delegates to a small inventory package. Explicit probes run version commands with deadlines; output is bounded and parsed into a version token. A snapshot records schema version 1, UTC capture time, Go OS and architecture identifiers, and sorted tool records. It deliberately excludes executable paths and raw output. Commands execute from PATH, so a malicious executable there is outside the scanner's trust boundary.

Each record has a stable lowercase ID, a status (`installed`, `not_found`, or `unknown`), and a version only when recognized. `unknown` is not proof of absence. JSON readers reject unsupported schema versions and duplicate IDs. Comparison matches IDs and reports changed, added, and removed records; platform metadata is shown separately. Comparison does not interpret semantic version compatibility.

There is no persistent database or network service. Adding probes requires reviewing their command behavior, parsing, privacy, and platform differences. Future schema changes need explicit migration or version rejection.
