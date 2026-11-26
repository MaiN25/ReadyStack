# ReadyStack

**Security status:** File packaging, restoration, and direct-transfer commands are disabled while their security design is reviewed. Do not use the prototype implementations for credentials or personal data. See [security review](docs/security-review.md).

ReadyStack helps you plan a Windows-to-Mac transition by comparing developer tools and producing a local migration checklist. It can also compare snapshots from Windows, macOS, and Linux. This early CLI does not yet copy files, change settings, or determine whether a project can build.

## Create a Windows migration plan

Build on Windows with Go 1.27.4 or newer, then choose a folder to search for Git repositories:

```powershell
go build -o readystack.exe ./cmd/readystack
.\readystack.exe plan "C:\path\to\your\projects" migration-plan.json
```

ReadyStack lists installed application entries from Windows uninstall registry locations and searches only the specified folder for Git repositories. Enter comma-separated numbers for the apps and repos you want, or `none`; then choose a keyboard preference. The plan saves selected app names and versions, repository names, and your keyboard preference. It does not include source paths, Git remotes, files, credentials, or conversation history. Existing output files are never overwritten. Review the plan before sharing: selected names can still be sensitive.

Copy the plan to the Mac by a method you trust. Build ReadyStack on the Mac and review it:

```sh
go build -o readystack ./cmd/readystack
./readystack review migration-plan.json
./readystack install-apps migration-plan.json
```

`install-apps` requires [Homebrew](https://brew.sh/) already installed on the Mac and currently recognizes Google Chrome, Microsoft Visual Studio Code (including its Windows user install), and Mozilla Firefox. It checks common application folders and Homebrew's installed casks, shows the supported apps and asks for confirmation, then installs through Homebrew. The Mac version may differ from the Windows version. Unrecognized apps are reported as unsupported. Homebrew and the app installers may require network access, permissions, or further user interaction.

**This is an early prototype, not a complete migration.** Repo transfer methods are undecided, duplicate repo names are not uniquely identified in the saved plan, and the plan does not automatically transfer files, credentials, or app settings or apply keyboard mappings. Application discovery can miss portable apps, Store apps, and other software; registry entries can also be stale. Repository discovery skips hidden directories, `node_modules`, `vendor`, and repositories nested inside another repository, and does not follow symbolic links. Choose a narrow search folder; unreadable locations can make results incomplete.

## Transfer an explicitly selected folder

The following prototype commands are currently disabled; they show the proposed interface, not a working release:

```powershell
.\readystack.exe pack-data "C:\path\to\selected-data" "C:\path\outside\selected-data\data.zip"
```

```sh
./readystack restore-data data.zip restored-data
```

This copies files into a generic folder; it does not find app data automatically or import it into an app. It skips symbolic links and common secret names such as `.env`, `.ssh`, `.aws`, private key files, and `.git`. **These exclusions cannot detect every credential or sensitive file.** Review the selected folder and archive before transferring, and use a trusted transfer method. Packages are not encrypted. Files are limited to 256 MiB each, 1 GiB total, and 10,000 files. The destination must not exist; a failed restore can leave a partial new folder for review or removal. The archive is separate from the migration plan and is not yet connected to app-specific adapters.

## Experimental direct transfer

The direct-transfer prototype is currently disabled. The proposed interface would transfer **one explicitly selected file** over TLS 1.3. On the receiving Mac, the proposed command is:

```sh
./readystack receive-file 0.0.0.0:8765 received-file
```

Choose and repeat a transfer password in the terminal. The receiver prints a 64-character fingerprint. Share that fingerprint and password with the sender **through separate trusted channels**; verify the full fingerprint before proceeding. On Windows, replace the address with the Mac's local IP:

```powershell
.\readystack.exe send-file 192.168.1.10:8765 RECEIVER_FINGERPRINT "C:\path\to\file"
```

The sender enters the password without terminal echo. It pins the receiver's ephemeral certificate before sending the password and file; the receiver accepts one connection and refuses to overwrite an existing destination. Both machines need network access to the chosen port, and a firewall may require permission. This proof of concept has no discovery, resume, multiple files, or graphical pairing. It accepts files up to 256 MiB and times out after ten minutes. The received file is **plaintext on disk**, so the encrypted connection does not protect it at rest. Do not use it for credentials or other sensitive data until the transfer design and implementation have had a security review and encrypted storage and credential handling are added. The old ZIP format above is also unencrypted.

## Getting started

Install Go 1.27.4 or newer, then from this directory run:

```sh
go build -o readystack ./cmd/readystack
./readystack scan > first.snapshot.json
# On another machine, run the same scan and copy its snapshot locally.
./readystack diff first.snapshot.json second.snapshot.json
# Supply Windows and Mac snapshots, in that order, for a readable checklist:
./readystack migrate windows.snapshot.json mac.snapshot.json > migration.md
```

On Windows, invoke `readystack.exe` instead. `scan` and `diff` output JSON; `migrate` outputs Markdown with tool findings, keyboard guidance, and a manual transfer checklist. Copy only the snapshot between machines; review it before sharing. `diff` returns exit code 0 even when differences exist; malformed input and usage errors return a nonzero code. It reports tool changes plus each snapshot's OS and architecture.

The scanner checks `git`, `go`, `node`, `npm`, `python`, `rustc`, `cargo`, `java`, `dotnet`, and `docker` on PATH. `installed` means a successful command produced a recognizable version; `not_found` means the executable was not found; `unknown` means the command failed, timed out, or its version could not be parsed. A tool absent from PATH may still be installed. Version strings are compared exactly, not for compatibility. Missing entries in older snapshots are distinct from `not_found`.

## Privacy

ReadyStack itself has no telemetry. `install-apps` invokes Homebrew, which downloads software and may contact its own services; those tools have their own privacy practices. `scan` executes the listed version commands, with a three-second timeout per command, and retains only a version token, status, OS, architecture, and UTC capture time. `plan` reads installed-app registry entries and displays repository paths under the folder you select, but does not save those paths in the plan. The executables on PATH are trusted and may themselves perform other actions; inspect outputs before sharing. Shell redirection controls snapshot file permissions; plan files are created with restrictive permissions where supported by the operating system.

## Development

Run `go test ./...` and `go vet ./...`. See [architecture](docs/architecture.md) and [roadmap](docs/roadmap.md). Contributions are welcome; please avoid committing real machine snapshots.

MIT licensed; see [LICENSE](LICENSE).
