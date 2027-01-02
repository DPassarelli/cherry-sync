# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Pressing `n` in the picker unchecks every row, so you can start from an empty selection and check only what you want. `a` still toggles between all and none.

### Changed

- Pressing `d` while a diff is open closes it, the same as Esc, so `d` toggles the diff open and shut.
- When there are too many changes to pick from, the warning now says how many were found and groups them by action. (#160)

## [1.4.0] - 2026-11-17

### Added

- Pressing `d` in the picker shows the highlighted file's diff, from the destination copy to the source, so you can see what syncing would change. The diff is shown with color-coded lines: red for the destination (which would be lost), green for the source (which will be added). Long lines wrap behind `↪` and tabs are shown as `→`. A new hint line says diffs are only available for text files of 200 KiB or less, and a file that can't be diffed (one side missing, too big, or binary) generates a notification. Any fetch that fails repeats what rsync said. (#119)
- A build from source now names the commit it was built from in its version line, e.g. `cherry-sync (dev build: e608fd7)`, so two dev builds can be told apart.

### Changed

- The picker now shows the newer copy's name and "last updated" phrase in bold in the highlighted row's comparison, so you can see at a glance which copy is the live one. Nothing is bold when the timestamps match or can't be read.
- A gitignored folder that would be either created or deleted appears once under "Withheld by .gitignore:", instead of as a row for the folder AND a row for its contents. A folder with mixed actions reads `logs/  6 create · 5 delete`. (#139)

### Fixed

- Withheld counts, and the 10-change summary threshold, now include only files rather than the subfolders inside them. (#139)
- On macOS, a gitignored folder that exists only on the destination is no longer offered for deletion.

## [1.3.0] - 2026-10-06

### Added

- A gitignored file that differs between the two sides is now named under a "Withheld by .gitignore:" heading above the change list, alongside the action csync declined to take and laid out like the rows in the picker. Previously it vanished into a count, so a file you expected to transfer just never appeared. Only changed paths are listed (an ignored file already identical on both sides was never going to move, and listing the rest would only repeat your .gitignore), and changes inside an ignored directory that exists locally are still not surfaced. A top-level folder with more than 10 withheld changes is summarized as one row with a count of each action, so a large ignored folder on the far side of a pull can't bury the changes on offer. (#59)

### Changed

- The one-line "(excluding …)" disclosure is replaced by named sections above the change list. "Automatically excluding:" names csync's own .csync.toml and the .git directory rather than describing them in prose, and the gitignored-path count is gone — the full set of withheld paths is still recorded in the run log. (#59)

### Fixed

- A file that isn't gitignored is no longer hidden just because every local file in its folder is (for example, all matching `logs/*.log`). Previously csync excluded the whole folder, so a file present only on the other side never appeared. (#118)
- A local path written with a `~` home shortcut now resolves to your home directory instead of reaching `rsync` as a literal directory name. Previously `~/project` as a source failed to find anything, and as a destination it quietly wrote into a directory named `~`. A `~user` shortcut names another account's home, which csync does not resolve, so it is rejected up front. (#71)
- The release workflow's linux/arm64 smoketest no longer fails due to an intermittent Azure CLI deadlock. (#113)

## [1.2.0] - 2026-09-05

### Added

- The change list now explains the file you have selected: how much larger or smaller the incoming copy is, and how long ago each copy was last written. A file that differs in content alone, with a matching size and timestamp, is called out as such. (#72)

### Fixed

- A comparison that fails now repeats what `rsync` said about it, instead of reporting the bare exit code. The run log keeps the explanation as well. (#110)

## [1.1.0] - 2026-09-01

### Added

- Whenever the directory comparison takes longer than a second or two, then csync will display a spinner with elapsed time. This prevents it from appearing frozen. (#62)
- Comparisons are now time-bound: if one has not finished within 59 seconds, then csync stops waiting and exits non-zero. There is no flag to raise the limit — csync is for quick, interactive syncs, and a tree that slow to compare is better handled by rsync directly. (#53)
- If the remote stops sending any data for about half a minute, then csync will abort and exit non-zero (the exact delay depends on which rsync is installed). This is dependent on lack of data, so a large but healthy transfer will still run for as long as it needs to. (#53)
- When a comparison turns up more than 200 changes, csync no longer displays the entire file list, but instead offers to sync the whole set or nothing. Working with large file sets is outside what csync is designed for. (#61)

### Fixed

- A cancelled run now stops the `rsync` it started, rather than leaving it to finish in the background. (#62)
- Pulling from a git repository into a directory that isn't one no longer offers the remote's entire `.git` for transfer. `.git` is now excluded on whichever side is being read, not just when the local side happens to be a repository, and csync reports it as excluded wherever it was found. (#103)

## [1.0.0] - 2026-08-23

### Added

- csync now maintains a log for each run: binary version, the original command as invoked, the source and destination, the changes it classified and which of these were selected, the files it ignored, and the external commands it ran. Everything is captured on separate lines, each of which also include a timestamp, the exit code, and duration. The log is written in real-time, so cancelled or failed runs can be viewed as well. (#82)
- csync only keeps the 25 most recent logs. Removed logs are noted in the current one. (#82)

### Fixed

- A `.csync.toml` that the project also gitignores is no longer disclosed twice. (#82)

## [0.10.0] - 2026-08-19

### Added

- The macOS binaries are now code-signed with an Apple Developer ID certificate and notarized by Apple, so a downloaded csync runs without being blocked by Gatekeeper. Clearing the quarantine flag by hand is no longer necessary, and the README no longer asks for it. (#93)

## [0.9.0] - 2026-07-15

### Added

- `csync --help` (and `-h`) prints a usage summary and exits. Like `--version` and `--license`, it takes precedence over any operands. (#91)
- `csync --license` prints csync's full MIT license text and exits. The text is embedded in the binary, so it travels with a bare executable rather than depending on a file bundled beside it. `csync --version` now closes with a line pointing at it. (#84)
- csync now records every run to a log file. Logs are written to either `$XDG_STATE_HOME/cherry-sync/` or `~/.local/state/cherry-sync/` (when `XDG_STATE_HOME` is unset), and csync names the file it wrote as it exits. Runs that do no work (`--version`, `--license`, a usage error) write nothing. (#82)

### Changed

- An invalid invocation now explains what was wrong and points to `csync --help`, instead of printing a bare `usage: csync SOURCE DESTINATION`. A mistyped verb (`csync pll`) is called out as an unknown command that suggests `push`/`pull`; a lone or missing path says a source and destination are both required; every message ends with a pointer to `--help`. (#91)
- Releases now publish each platform's `csync` as a bare executable (e.g. `cherry-sync_1.0.0_darwin_arm64`) instead of a `tar.gz`. There is nothing left to unpack — the binary carries its own license — so installing is a download, a `chmod +x`, and a move onto your `PATH`. Downloads must be made executable before they will run. (#84)

## [0.8.0] - 2026-07-08

### Added

- csync now detects and applies file deletions. A file present on the destination but missing from the source is shown in red and is selected by default. The post-sync summary reports deletions on their own (i.e., `Sync complete! (3 files total, 2 of which were removed)`). Unlike `rsync`, deletes are always included by csync. _Files whose names contain a leading space or an rsync filter metacharacter (`*`, `?`, `[`) are currently excluded and will not appear in the selection list nor be deleted._ (#52)

## [0.7.0] - 2026-07-05

### Added

- The interactive picker's prompt now states how many files are available to select (`Choose which files to sync (N available):`), so a rendered list waiting for input reads as complete rather than frozen. (#64)
- Every release now verifies the published `linux/arm64` binary by running it on real arm64 hardware before the release goes live, matching the pre-publish checks already run for the other platforms. (#58)

### Fixed

- csync now excludes nested `.git` metadata at any depth, the same way it excludes the top-level `.git/`. (#56)

## [0.6.0] - 2026-07-04

### Added

- csync now reports its own version. `csync --version` prints the version, a one-line description, and the project URL, then exits; it takes precedence over any operands. The version line reads `cherry-sync v1.2.3`, or `cherry-sync (dev build)` for a build made without a stamped version (for example `go build ./cmd/csync`). When csync runs in a terminal, the same version line also appears at the top of the interactive header. (#54)

### Fixed

- A saved remote written with a `~` home shortcut (`remote = "user@host:~/working"`) now syncs instead of listing changes and then failing the transfer with `rsync exit 12`. csync now resolves the shortcut to the equivalent relative path (which rsync interprets against the remote login home), and notes the change inline beside the operand in the header. A `~user` shortcut, which no relative path can reach, is rejected up front with a clear error instead of failing mid-transfer. A trailing slash on a remote is also collapsed so the displayed path stays clean. (#50)

## [0.5.0] - 2026-07-03

### Fixed

- The interactive picker now stays usable when the change list is taller than the terminal. Previously a long list overflowed the screen: the cursor's row, its highlight, and the prompt all scrolled out of view, and the picker looked frozen — arrow keys appeared to do nothing because the cursor was moving off-screen. (#60)

## [0.4.0] - 2026-06-26

### Added

- When csync runs in a terminal, it now shows an interactive picker for choosing which changes to sync. When input or output is redirected (a pipe, a file, or a script), csync falls back to the existing typed prompt, so non-interactive and scripted use is unchanged.
- After a sync, csync now prints a one-line `Sync complete! (N files)` summary, replacing the terse `Synced: N` line.
- When csync runs in a terminal, it now leads with a `cherry-sync` banner above the `Source:` and `Destination:` lines, and those values are emphasized and column-aligned to frame the picker. Redirected output drops the banner and the emphasis, keeping the plain, aligned header it already printed.

### Changed

- The disclosure of what was held out of a comparison now reads as a parenthetical aside — `(excluding .csync.toml, the .git directory, and 5 gitignored paths)` — instead of an `Excluded:` label line.

## [0.3.0] - 2026-06-26

### Added

- The selection prompt now accepts multi-select responses instead of only a single number:
    - a hyphen range like `1-3` picks an inclusive span of changes
    - a comma list like `1,3` picks exactly the changes named
    - these can be combined in one response (`1-2,4`)
    - a change named by more than one member (`1-3,2`) is reduced correctly
    - whitespace between members and around a range's bounds is ignored, so `1 - 2, 4` works the same as `1-2,4`
    - members are bounded to the listed changes; a reversed, out-of-range, or otherwise malformed response is rejected like any other unrecognized entry
- `csync push` and `csync pull` sync against a remote saved in a project-local `.csync.toml` (a `remote = "user@host:/path"` line), so a frequently-used remote no longer has to be retyped.
- csync now holds its own `.csync.toml` out of every comparison — like `.git/`, it is never offered for transfer — and names it on the `Excluded:` line so the omission is visible.

## [0.2.1] - 2026-06-06

### Fixed

- Files that are byte-identical but carry a different modification time are no longer reported as phantom changes.
- Files whose names contain non-ASCII characters (accents, emoji, CJK, or the narrow no-break space in a macOS screenshot name) now transfer correctly instead of failing.

## [0.2.0] - 2026-06-03

### Added

- When the local side is a git repository, files it ignores (per `.gitignore`, `.git/info/exclude`, and global excludes) are left out of the comparison, so the diff shows only files worth moving. The local repository's ignore rules apply in both directions; no git is required on the remote. The `.git` directory itself is always excluded for a repository. csync discloses what it held back (`Excluded: the .git directory and N gitignored path(s)`) so nothing is withheld silently.

The approach taken (that is, driving rsync's `--exclude-from` with the output of `git ls-files`) was inspired by [BenteVE/rsync-gitignore](https://github.com/BenteVE/rsync-gitignore).

## [0.1.0] - 2026-06-02

### Added

- Interactive "compare, then sync" workflow that wraps `rsync` over SSH: review what differs between a local and a remote directory before any files move.
- Source and destination given as positional arguments (`csync SOURCE DESTINATION`). Push and pull are both supported, with direction inferred from argument order, the way `rsync` reads `src dest`.
- Dry-run comparison (`rsync --dry-run --itemize-changes`) that renders each difference as a numbered create/update action in a stable, file-tree order.
- Interactive selection at the prompt: Enter or `a` to sync every change, `n` to sync nothing, or a single number to sync just that change.
- Selective transfer of the chosen files via `rsync --files-from` (NUL-delimited).
- Compatibility with both GNU rsync and macOS's openrsync; the `--itemize-changes` output is parsed without assuming implementation-specific field widths.
- Hardened rsync invocation: commands run with no shell, and a `--` separator precedes the path operands so a path beginning with `-` cannot be parsed as an rsync option.

[Unreleased]: https://github.com/dpassarelli/cherry-sync/compare/v1.4.0...HEAD
[1.4.0]: https://github.com/dpassarelli/cherry-sync/compare/v1.3.0...v1.4.0
[1.3.0]: https://github.com/dpassarelli/cherry-sync/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/dpassarelli/cherry-sync/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/dpassarelli/cherry-sync/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/dpassarelli/cherry-sync/compare/v0.10.0...v1.0.0
[0.10.0]: https://github.com/dpassarelli/cherry-sync/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/dpassarelli/cherry-sync/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/dpassarelli/cherry-sync/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/dpassarelli/cherry-sync/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/dpassarelli/cherry-sync/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/dpassarelli/cherry-sync/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/dpassarelli/cherry-sync/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/dpassarelli/cherry-sync/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/dpassarelli/cherry-sync/compare/v0.2.0...0.2.1
[0.2.0]: https://github.com/dpassarelli/cherry-sync/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/dpassarelli/cherry-sync/releases/tag/v0.1.0
