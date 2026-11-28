<div align="center">

<img src="desahogo_docs/assets/icon-256.png" width="128" alt="Desahogo icon"/>

# Desahogo

**Give your Mac room to breathe.**

See *everything* on your disk, sorted by category, and free up space safely with one click.
Open source, native, macOS only.

**English** · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Nederlands](README.nl.md) · [日本語](README.ja.md) · [简体中文](README.zh-Hans.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [Türkçe](README.tr.md)

[![Download DMG](https://img.shields.io/badge/Download-Desahogo.dmg-9B72CB?style=for-the-badge&logo=apple&logoColor=white)](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)
[![Homebrew](https://img.shields.io/badge/brew-install-4285F4?style=for-the-badge&logo=homebrew&logoColor=white)](#homebrew)

[![CI](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml/badge.svg)](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml)
![macOS 11+](https://img.shields.io/badge/macOS-11%2B-131314)
![Apple Silicon & Intel](https://img.shields.io/badge/Apple%20Silicon%20%26%20Intel-universal-131314)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/License-MIT-D96570)](LICENSE)

<img src="desahogo_docs/screenshots/done.png" alt="Desahogo dashboard showing disk usage by category" width="900"/>

</div>

## Why

Small SSDs fill up fast, and most of the space goes to things you never see: Docker images, Xcode builds,
simulators, `node_modules`, app caches, logs… Desahogo walks **every file on your startup disk**
(millions of files in about 30 seconds), groups it into categories and shows exactly what is eating your space.

## Features

- **Full-disk scan by category**: Applications, System, App data, Caches, Logs, Developer, Downloads,
  Photos, Videos, Audio, Documents, Archives & installers, Device backups, Trash and Other.
- **What matters, grouped**: each `.app`, cache folder, `node_modules`, Xcode project build or iPhone backup
  shows up as one item with its real size and file count.
- **Largest files** across the whole disk.
- **Quick clean**: one button that only touches data apps rebuild on their own (app caches, logs, Xcode
  DerivedData, simulator caches, npm and Gradle caches). You see the size of each before confirming.
  [What it cleans exactly](#what-quick-clean-does).
- **Never deletes behind your back**: everything goes to the **Trash**, so you can restore it. Emptying the
  Trash is a separate, explicit action.
- **Safety guard**: your home folder, Documents, Desktop, Library, Keychains and system files can never be trashed from the app.
- **Fast and light**: concurrent Go scanner, symlink-safe, counts hardlinks once and uses real on-disk
  (allocated) sizes. The app is about 7 MB.
- **Private**: no network access, no telemetry, no account.
- **More tools**: recommendations (including forgotten projects and developer tools), space map, history,
  duplicates, uninstaller, automatic cleanup, move to an external drive and menu bar alerts. [See below](#tools).
- **Command line**: the `desahogo` command scans, cleans and recommends from the terminal.
  [See below](#command-line).
- **Keeps working in the background**: closing the window keeps Desahogo running in the menu bar, with no
  Dock icon, so alerts and automatic cleanup keep working. Quit with **Quit Desahogo** or ⌘Q, and turn on
  **Open at login** to start it hidden in the menu bar.
- **Speaks your language**: English, Español, Português (Brasil), Français, Deutsch, Italiano, Nederlands,
  日本語, 简体中文, 한국어, Русский and Türkçe, picked automatically from macOS and switchable at any time.
  [Add yours](CONTRIBUTING.md#add-a-language).
- **Made for any screen**: native full screen (green button or ⌃⌘F), double-click the top bar to zoom, and a
  layout that grows with the window.

<div align="center">
<img src="desahogo_docs/screenshots/clean.png" alt="Quick clean dialog" width="440"/>
<img src="desahogo_docs/screenshots/scanning.png" alt="Scan in progress" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/done-es.png" alt="Desahogo en español" width="880"/>
</div>

## Tools

Beyond the overview, Desahogo has a sidebar with six more sections (⌘1–⌘7):

| Tool | What it does |
| --- | --- |
| **Recommendations** | Tells you *what to do* and does it with one click using each tool's official command: `docker system prune`, `brew cleanup`, `xcrun simctl delete unavailable`, old Xcode device support and archives, Downloads you haven't opened in 90 days and large files untouched for 6 months. Also lists local **Time Machine snapshots** and the purgeable space macOS hides from Finder. See [what it detects for developers](#recommendations-for-developers). |
| **Space map** | An interactive treemap of the whole disk. Click a folder to open it, follow the breadcrumbs back, reveal or trash any folder. |
| **History** | Every scan saves a small summary, and free space is sampled over time. See a chart of your free space (7 days, 30 days, 90 days or all) and *what grew* between two scans, by folder and by category: "Docker +3.2 GB this week". |
| **Duplicates** | Finds identical files by size, then by hash. Always keeps at least one copy, flags APFS clones (which free less space) and lets you choose which copies go to the Trash. |
| **Uninstaller** | Removes an app together with its leftovers in `~/Library` (Application Support, Caches, Preferences, Containers…), matched exactly by bundle id or name. |
| **Menu bar & alerts** | Free space always visible in the menu bar, quick actions, and a notification when you drop below your threshold (10 GB by default). |
| **Automatic cleanup** | In Settings, pick which safe sources to clean daily, weekly or monthly: app caches, logs, Xcode DerivedData, simulator, npm and Gradle caches, package caches, Slack/Discord/Spotify caches, device support files and forgotten project dependencies. Everything goes to the **Trash**, it never runs permanent actions, and a notification tells you how much it freed ("Desahogo freed 3.2 GB"). |
| **Move to external drive** | For large files you want to keep (videos, ISOs, iPhone backups): pick a connected drive from the Overview or the Space map. Every file is copied, read back and checked with SHA-256; the original goes to the Trash only after its copy is verified. |
| **Settings** | Alert threshold, menu bar options, keep running when the window is closed, open at login, language and automatic cleanup. |

**Safety first:** file removals always go to the Trash. Actions that delete permanently (Docker, Homebrew,
simulators, snapshots, Ollama models) are labeled *Permanent*, show the exact command that will run and need an explicit
confirmation. Commands come from a fixed allowlist; the interface only sends an ID.

<div align="center">
<img src="desahogo_docs/screenshots/recommendations.png" alt="Recommendations" width="440"/>
<img src="desahogo_docs/screenshots/map.png" alt="Space map" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/duplicates.png" alt="Duplicates" width="440"/>
<img src="desahogo_docs/screenshots/uninstaller.png" alt="Uninstaller" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/history.png" alt="History" width="440"/>
<img src="desahogo_docs/screenshots/move.png" alt="Move to an external drive" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/settings.png" alt="Settings with automatic cleanup" width="440"/>
</div>

### Recommendations for developers

Recommendations also look for the space developer tools leave behind:

| Recommendation | What it finds | How it cleans |
| --- | --- | --- |
| **Forgotten projects** | `node_modules`, `.venv`, `target` (Rust), `bin`/`obj` (.NET), `build`, `Pods` and `.gradle` inside projects you have not touched in more than 90 days | Trash; `npm install`, `dotnet build` and friends rebuild them |
| **iOS simulator runtimes** | Simulator versions Xcode downloaded (5–8 GB each); the newest of each platform starts unselected | `xcrun simctl runtime delete` (permanent) |
| **Android** | Emulators (unselected by default: they hold your apps and data) and SDK system images | Trash |
| **AI models** | Ollama and LM Studio models | `ollama rm` (permanent) or Trash for LM Studio |
| **Package caches** | pip, Cargo, NuGet and CocoaPods downloads | Trash |
| **conda** | Package cache | `conda clean --all` (permanent) |
| **App caches** | Slack, Discord and Spotify caches, skipped while the app is open | Trash |

Expand any card to see each item and pick which ones to clean.

## What quick clean does

Quick clean moves the **contents** of these folders to the Trash. The folders themselves stay, and apps and
tools recreate whatever they need the next time they run:

| Location | What it holds | What happens next |
| --- | --- | --- |
| `~/Library/Caches` | Temporary files of apps (browsers, Spotify, Homebrew…) | Apps rebuild them; the first launch may be a bit slower |
| `~/Library/Logs` | Old diagnostic and crash logs | Nothing: they are history |
| `~/Library/Developer/Xcode/DerivedData` | Xcode build products | Xcode rebuilds the project next time |
| `~/Library/Developer/CoreSimulator/Caches` | iOS Simulator caches | Rebuilt when the simulator opens |
| `~/.npm/_cacache` | Downloaded npm packages | npm downloads them again when needed |
| `~/.gradle/caches` | Gradle dependencies and build caches | Gradle downloads or builds them again |

Before confirming you see how much each one takes and can switch off any of them. It never touches your
documents, photos, projects, `node_modules` or installed apps.

Items that are in use or protected by macOS are skipped, and the app shows which ones. **Important:** the
space is actually freed when you empty the Trash. Desahogo offers to do it at the end, with a separate
confirmation.

## Command line

The `desahogo` command reuses the same Go core as the app:

```bash
brew install p0nd4/tap/desahogo-cli
```

```bash
desahogo scan --top 10           # space by category and the 10 largest files
desahogo free                    # free space of the startup disk
desahogo clean --dry-run         # what quick clean would move (the default)
desahogo clean --yes             # move it to the Trash
desahogo recommend               # list recommendations and what each would free
desahogo recommend apply old_downloads --yes   # apply a Trash recommendation
desahogo dupes --min-size 50MB   # duplicate files in your home folder (read-only)
desahogo help clean              # options and examples of a command
```

Every command is a dry run unless you pass `--yes`, and `--yes` only ever moves items to the **Trash**.
Recommendations that run a command or delete permanently are never run from the terminal: their exact
command is printed so you can run it from the app, where it can be confirmed. Add `--json` for
machine-readable output. It never prompts and never uses the network. Exit codes: `0` ok, `1` error,
`2` usage error.

## Install

### Download

1. Download **[Desahogo.dmg](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)**.
2. Open it and drag **Desahogo** to **Applications**.
3. The first time, macOS will say it cannot verify the developer (see [why](#why-the-gatekeeper-warning)).
   Open **System Settings → Privacy & Security**, scroll down and click **Open Anyway**.
   Or run once in Terminal:

   ```bash
   xattr -dr com.apple.quarantine /Applications/Desahogo.app
   ```

### Homebrew

```bash
brew install --cask p0nd4/tap/desahogo
```

The cask removes the quarantine flag for you, so it opens without the warning. To update:

```bash
brew update && brew upgrade --cask desahogo
```

### Grant Full Disk Access (recommended)

macOS hides Mail, Messages, Safari and other protected folders from every app until you allow it.
To scan absolutely everything: **System Settings → Privacy & Security → Full Disk Access → enable Desahogo**,
then reopen the app. Desahogo shows a banner with a shortcut when the permission is missing.

### Allow notifications (for alerts)

Low-space alerts and the automatic cleanup summary are macOS notifications. Because Desahogo is not
notarized, macOS may block them silently. Open **Settings → Low-space alerts → Open notification settings**
(or **System Settings → Notifications → Desahogo**) and turn on **Allow notifications**, then use **Send test
alert** to check. If macOS still refuses, Desahogo tells you instead of pretending the alert was sent.

### Why the Gatekeeper warning?

Desahogo is free and open source and is distributed without a paid Apple Developer account, so it is
**ad-hoc signed but not notarized**. The code you run is the code in this repository, built by
[GitHub Actions](.github/workflows/release.yml) on every release. You can always [build it yourself](#build-from-source).

## Build from source

Requirements: macOS 11+, Go 1.26+, Node 22+, Xcode Command Line Tools and the Wails CLI.

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
git clone https://github.com/P0ND4/desahogo.git
cd desahogo/desahogo_app

wails dev                                  # run with hot reload
wails build -platform darwin/universal     # build/bin/Desahogo.app
```

Package a DMG (needs `brew install create-dmg`):

```bash
scripts/make-dmg.sh v0.1.0                 # dist/Desahogo.dmg
```

Build the command-line tool (Go and the Xcode Command Line Tools only, no Node or Wails):

```bash
cd desahogo_app && go build -o desahogo ./cmd/desahogo   # ./desahogo help
scripts/make-cli.sh v0.1.0                 # dist/desahogo-cli-0.1.0-macos-universal.tar.gz (from the repo root)
```

Preview the UI in a browser with demo data (no Wails needed):

```bash
cd desahogo_app/frontend && npm install && npm run dev
# open http://localhost:5173/?demo=done   (scenes: idle, scanning, done, clean, cleaned)
# add &section=recommendations|spaceMap|history|duplicates|uninstaller|settings to open a tool
```

## Tests

```bash
cd desahogo_app/frontend && npm test && npm run build   # frontend unit tests + typecheck
cd .. && go test -race ./...                             # Go tests (needs frontend/dist)
```

## Architecture

Clean / hexagonal architecture: the business rules have no I/O and are fully unit tested.

```
desahogo/
├── desahogo_app/                 Wails desktop app
│   ├── main.go                   composition root of the app
│   ├── cmd/desahogo/             composition root of the command-line tool
│   ├── internal/                 one Go package per feature, tests next to the code
│   │   ├── domain/               pure rules: category, cleanup, recommendation, history, autoclean, duplicates, apps, settings, volume
│   │   ├── application/          use cases: scan (with space map and history), clean, recommendations, duplicates, uninstaller, autoclean, move, monitor
│   │   │   └── ports/            interfaces the use cases depend on (Walker, TrashBin, DiskStats, …)
│   │   ├── infrastructure/
│   │   │   ├── fswalk/           concurrent file walker and size meter
│   │   │   ├── filehash/         head/tail and full hashing for duplicates
│   │   │   ├── filecopy/         streaming copy with SHA-256 verification for the move
│   │   │   ├── execrun/          allowlisted command runner (no shell)
│   │   │   ├── appinfo/          app bundle metadata (Info.plist, last used)
│   │   │   ├── settingsfile/     private JSON settings store
│   │   │   ├── historyfile/      private snapshot and free space history store
│   │   │   ├── autocleanlog/     private automatic cleanup run log
│   │   │   ├── loginitem/        LaunchAgent that opens Desahogo at login
│   │   │   ├── oplock/           lock that keeps the app and the CLI from cleaning at the same time
│   │   │   └── macos/            trash, system, volumes, syscmd, window, statusitem (menu bar), notify
│   │   └── interfaces/
│   │       ├── desktop/          Wails bindings, events and menus
│   │       └── cli/              desahogo commands, flags and output
│   └── frontend/                 React + TypeScript + Tailwind (atomic design, i18n)
│       ├── src/app/              app container, providers and keyboard shortcuts
│       ├── src/features/         one folder per section: components, containers, hooks, lib
│       ├── src/shared/           atoms → templates, hooks and lib used by several features
│       ├── src/i18n/             language catalogs and provider
│       └── tests/                unit tests, mirroring src/
├── desahogo_docs/                icon and screenshots
├── packaging/homebrew/           cask and CLI formula templates
├── scripts/                      make-dmg.sh, make-cli.sh, update-cask.sh, changelog-section.sh
└── .github/workflows/            CI and release
```

## Releasing

Push a tag and GitHub Actions builds the universal DMG and the command-line tarball and publishes the release:

```bash
git tag v0.1.0 && git push origin v0.1.0
```

To update the Homebrew cask and the `desahogo-cli` formula automatically, create the repository `<owner>/homebrew-tap` (with at least a
README on `main`), add an SSH deploy key with write access to it, and store the private key as the
`HOMEBREW_TAP_DEPLOY_KEY` secret of this repository.

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for what changed in each version, or the
[releases page](https://github.com/P0ND4/desahogo/releases).

## Contributing

Contributions are welcome! Read the **[contributing guide](CONTRIBUTING.md)** for setup, architecture,
testing and the pull request process. `main` is protected: every change goes through a pull request that
passes CI and is approved by the maintainer.

Please keep the safety rules intact: Desahogo never permanently deletes anything without an explicit user
action, and quick clean only targets data that rebuilds itself. Found a security issue? Report it
[privately](https://github.com/P0ND4/desahogo/security/advisories/new).

## License

[MIT](LICENSE). The color palette is inspired by Google's Gemini gradient. Desahogo is not affiliated
with Google or Apple.
