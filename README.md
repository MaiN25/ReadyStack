# ReadyStack

ReadyStack inventories common developer tools on your current machine and compares local snapshots. This first slice is a CLI for Windows, macOS, and Linux; it does not yet determine whether a project can build.

## Getting started

Install Go 1.22 or newer, then from this directory run:

```sh
go build -o readystack ./cmd/readystack
./readystack scan > first.snapshot.json
# On another machine, run the same scan and copy its snapshot locally.
./readystack diff first.snapshot.json second.snapshot.json
```

On Windows, invoke `readystack.exe` instead. Both commands output JSON. `diff` returns exit code 0 even when differences exist; malformed input and usage errors return a nonzero code. It reports tool changes plus each snapshot's OS and architecture.

The scanner checks `git`, `go`, `node`, `npm`, `python`, `rustc`, `cargo`, `java`, `dotnet`, and `docker` on PATH. `installed` means a successful command produced a recognizable version; `not_found` means the executable was not found; `unknown` means the command failed, timed out, or its version could not be parsed. A tool absent from PATH may still be installed. Version strings are compared exactly, not for compatibility. Missing entries in older snapshots are distinct from `not_found`.

## Privacy

The CLI makes no network requests or telemetry. It executes only the listed version commands, with a three-second timeout per command, and retains only a version token, status, OS, architecture, and UTC capture time. It does not intentionally collect paths, environment variables, hostnames, project files, or raw command output. The executables on PATH are trusted and may themselves perform other actions; inspect snapshots before sharing because tool versions and platform details can still be sensitive. Shell redirection controls snapshot file permissions.

## Development

Run `go test ./...` and `go vet ./...`. See [architecture](docs/architecture.md) and [roadmap](docs/roadmap.md). Contributions are welcome; please avoid committing real machine snapshots.

MIT licensed; see [LICENSE](LICENSE).
