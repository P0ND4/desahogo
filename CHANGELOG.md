# Changelog

All notable changes to Desahogo are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres
to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.5.2] - 2026-11-28

### Fixed

- The uninstaller can remove apps installed with a .pkg installer (for example Microsoft Office), which
  belong to the system: Finder moves them to the Trash after asking for your administrator password.

## [0.5.1] - 2026-11-28

### Fixed

- Recommendations no longer reload the whole section after an action: the card updates at once and the
  rest refreshes in the background, keeping your selections. "Refresh" also keeps the list visible.

## [0.5.0] - 2026-11-28

Keeps working in the background and speaks 12 languages.

### Added

- **Open at login** in Settings (off by default): Desahogo starts hidden in the menu bar when you log in,
  through a per-user LaunchAgent (`~/Library/LaunchAgents/io.github.p0nd4.desahogo.plist`) that is updated
  if the app moves and removed when you turn the option off.
- **Ten more languages**: Português (Brasil), Français, Deutsch, Italiano, Nederlands, 日本語, 简体中文,
  한국어, Русский and Türkçe, in the app, the Window menu, the menu bar item and notifications, with the
  decimal separator of each language. The system language is detected by region and script: any Portuguese
  uses Brazilian Portuguese, and Simplified Chinese is not offered to Traditional Chinese systems.

### Changed

- **Closing the window keeps Desahogo running in the menu bar**, now on by default, also for existing
  installs. While the window is closed there is no Dock icon and alerts, the monitor and the automatic
  cleanup keep working; open it again from the menu bar item, the Dock or Finder. Quit Desahogo from the
  menu bar item or with ⌘Q. Turning the option off in Settings is remembered.

## [0.4.0] - 2026-11-28

Forgotten projects, more developer detectors, growth history, automatic cleanup, move to an external drive and a command-line tool.

### Added

- **Forgotten projects** in Recommendations: `node_modules`, `.venv`, `target` (Rust), `bin`/`obj` (.NET),
  `build`, `Pods` and `.gradle` inside projects you have not touched in more than 90 days, moved to the
  Trash and rebuilt with `npm install`, `dotnet build` and friends.
- **New developer detectors** in Recommendations: iOS simulator runtimes (`xcrun simctl runtime delete`),
  Android emulators and SDK system images, Ollama (`ollama rm`) and LM Studio models, pip, Cargo, NuGet and
  CocoaPods caches, conda (`conda clean --all`) and Slack, Discord and Spotify caches (skipped while the app
  is open). Expand a card to see each item and choose which ones to clean.
- **History** section: every scan saves a snapshot and free space is sampled over time. See a chart of your
  free space (7, 30, 90 days or all) and what grew between two scans, by folder and by category.
- **Automatic cleanup** in Settings: pick which safe sources to clean daily, weekly or monthly. Everything
  goes to the Trash, it never runs permanent actions, it shows the recent runs and a notification tells you
  how much it freed.
- **Move to an external drive** from the Overview and the Space map: every file is copied, read back and
  verified with SHA-256, and the original goes to the Trash only after its copy is verified. A drive without
  enough free space, or a FAT32 drive when a file is over 4 GB, is blocked, and formats that lose macOS
  metadata show a warning.
- **Command line**: `desahogo`, installed with `brew install p0nd4/tap/desahogo-cli`. Commands: `scan`,
  `free`, `clean` (`--dry-run` by default, `--yes` to move to the Trash), `recommend` and
  `recommend apply <id>`, `dupes`, `version` and `help`. `scan`, `free`, `clean`, `recommend` and `dupes`
  accept `--json`. It never prompts and exits with `0` ok, `1` error or `2` usage error.

### Changed

- The sidebar has a new History section, so the shortcuts now go from ⌘1 to ⌘7.
- Recommendation cards list their items, with notes and per-item selection where it applies.
- Releases also publish a universal `desahogo-cli` tarball and update the `desahogo-cli` Homebrew formula.

### Fixed

- The test alert and low-space alerts never appeared: they were sent through Script Editor, which macOS
  blocks silently. Desahogo now sends its own notifications, says when macOS blocks them, and Settings can
  open System Settings → Notifications.
- Forgotten projects are also found inside .NET solutions, Gradle and Maven multi-module builds, npm, yarn
  and pnpm workspaces and Cargo workspaces; a project inside one counts as forgotten only when both are
  untouched for 90 days.
- Forgotten projects no longer offer `dist`, which can be committed source, and offer `.next` and `.nuxt`
  only for projects that use Next.js or Nuxt.
- Moving to an external drive keeps Finder tags, comments, resource forks, other extended attributes, ACLs
  and flags, and verifies them on APFS and Mac OS Extended drives; other formats show a warning.
- Moving a folder to an external drive keeps the original when it changed after it was copied; the
  verified copy stays on the drive.
- LM Studio models start unselected, like Ollama models, and `desahogo recommend apply lmstudio_models`
  asks you to choose them in the app.
- `desahogo clean --yes` and `desahogo recommend apply … --yes` exit with `1` when some items could not be
  moved, and refuse to run while the app is cleaning.

### Security

- The automatic cleanup can only use an allowlist of Trash-type sources; permanent and command actions are
  rejected even if they appear in the saved settings.
- The command line never runs permanent actions: it only moves items to the Trash, and only with `--yes`.
- Per-item commands (simulator runtimes, Ollama models) validate every identifier before it reaches the
  allowlisted command runner.

## [0.3.0] - 2026-11-28

Six new tools: recommendations, Time Machine snapshots, space map, duplicates, uninstaller and menu bar alerts.

### Added

- Sidebar navigation with six tools (⌘1–⌘6).
- **Recommendations**: one-click cleanups with each tool's official command (Docker, Homebrew, unavailable
  simulators) and Trash-based cleanups (Xcode device support and old archives, old downloads, large old
  files). Permanent actions show the exact command and need explicit confirmation.
- **Time Machine**: local snapshots and purgeable space, with an option to delete snapshots.
- **Space map**: interactive treemap of the whole disk, folder by folder.
- **Duplicates**: finds identical files by size and hash, keeps at least one copy and flags APFS clones.
- **Uninstaller**: removes apps together with their leftovers in `~/Library`.
- **Menu bar and alerts**: free space in the menu bar, quick actions and a low-space notification.
- **Settings**: alert threshold, menu bar options, keep running when the window is closed, language.
- Spanish README (`README.es.md`) and a section in both READMEs explaining exactly what quick clean does.
### Security

- The Trash guard compares protected folders case- and Unicode-insensitively, as APFS does, so
  `~/library` can no longer slip past the check for `~/Library`.
- macOS system tools run from fixed absolute paths, and only the exact snapshot-deletion script can
  ask for administrator rights.

## [0.2.1] - 2026-11-28

Redesigned scan and quick clean screens.

### Changed

- Redesigned scan screen: real progress percentage against the used disk space, categories that grow live
  while scanning, elapsed time, speed and the folder being scanned.
- Redesigned quick clean: each location is a card with an icon, a switch, its size and item count, the space
  that can be freed is shown up front, and a safety note reminds that everything goes to the Trash.
- After a quick clean, the items macOS kept (in use or protected) are listed by path instead of only counted.

## [0.2.0] - 2026-11-28

Spanish, native full screen and a redesigned results screen.

### Added

- Spanish translation. The app follows the macOS language and has a language selector in the top bar.
  A new language is one translation file plus a one-line registration.
- Native full screen: the green window button and Window → Toggle Full Screen (⌃⌘F) now work.
- Double-click the top bar to zoom the window, as in other Mac apps.
- Window menu with Minimize, Zoom and Full Screen, translated to the app language.
- Contributing guide (`CONTRIBUTING.md`) and a pull request template with the safety checklist.
- This changelog. Release notes on GitHub are now taken from it.
- Private vulnerability reporting through GitHub Security Advisories.

### Changed

- Redesigned results screen: storage bar to scale with other volumes and free space, potentially
  reclaimable space with quick actions, category icons with share of the scan, ranked items with their
  share of the list, and a layout that uses the extra space of large windows.
- Numbers and sizes are formatted for the selected language (for example `20,4 GB` in Spanish).
- CI fails when Go code is not formatted with `gofmt`.
- `main` is protected: changes land through pull requests that pass CI and are approved by the maintainer.

## [0.1.0] - 2026-11-28

First public release.

### Added

- Full-disk scan of the startup disk with a concurrent, symlink-safe walker that counts hardlinks once
  and uses real on-disk (allocated) sizes.
- 15 categories: Applications, System, App data, Caches, Logs, Developer, Trash, Downloads, Device
  backups, Photos, Videos, Audio, Documents, Archives & installers and Other.
- Smart grouping: each `.app`, cache folder, `node_modules`, Xcode build, simulator set or iPhone backup
  shows up as one item with its size and file count.
- Largest files view across the whole disk.
- Quick clean: moves app caches, logs, Xcode DerivedData, simulator caches, npm cache and Gradle cache to
  the Trash after showing a preview of the space each one frees.
- Move any item to the Trash or reveal it in Finder from the results.
- Empty Trash action with an explicit confirmation.
- Safety guard that never lets the app trash the home folder, its standard folders, `~/Library`,
  Keychains or system files.
- Full Disk Access detection with a shortcut to System Settings.
- Dark interface with a Gemini-inspired palette, storage ring and live scan progress.
- Universal DMG (Apple Silicon and Intel), ad-hoc signed, and Homebrew cask:
  `brew install --cask p0nd4/tap/desahogo`.

[Unreleased]: https://github.com/P0ND4/desahogo/compare/v0.5.2...HEAD
[0.5.2]: https://github.com/P0ND4/desahogo/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/P0ND4/desahogo/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/P0ND4/desahogo/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/P0ND4/desahogo/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/P0ND4/desahogo/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/P0ND4/desahogo/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/P0ND4/desahogo/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/P0ND4/desahogo/releases/tag/v0.1.0
