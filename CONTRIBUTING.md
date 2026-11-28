# Contributing to Desahogo

Thanks for helping people get their disk space back. This guide covers everything you need, from your
first build to a merged pull request.

- [Ground rules](#ground-rules)
- [Ways to contribute](#ways-to-contribute)
- [Development setup](#development-setup)
- [Project structure](#project-structure)
- [Architecture rules](#architecture-rules)
- [Common changes](#common-changes)
- [Command-line conventions](#command-line-conventions)
- [Testing](#testing)
- [Code style](#code-style)
- [Commit messages](#commit-messages)
- [Changelog](#changelog)
- [Pull request process](#pull-request-process)
- [Reporting bugs and requesting features](#reporting-bugs-and-requesting-features)
- [Security](#security)
- [Releases](#releases)
- [License](#license)

## Ground rules

Desahogo touches people's files. Trust is the whole product, so these rules are not negotiable:

1. **Never delete without an explicit user action.** Every removal goes through the macOS Trash
   (`TrashBin.Trash`). Permanent deletion only happens when the user empties the Trash on purpose.
2. **Quick clean only touches data that rebuilds itself.** A new quick clean target must be something an
   app or tool regenerates on demand (caches, build products, logs). User content never qualifies.
3. **The safety guard stays strict.** `domain.IsSafeToTrash` protects the home folder, its standard
   folders, `~/Library`, Keychains and system files. Any change to it needs tests for both the newly
   allowed paths and the paths that must stay protected.
4. **Show before acting.** The user always sees what will be moved and how much space it frees before
   confirming.
5. **Private by design.** No network calls, no telemetry, no analytics, no accounts.
6. **Commands come from an allowlist.** External commands (Docker, Homebrew, `xcrun`, `tmutil`,
   `osascript`) are built in Go from a fixed list, run without a shell through `execrun`, and the UI only
   sends an ID. Anything that deletes permanently is marked permanent, shows the exact command and needs
   explicit confirmation.

Pull requests that weaken any of these rules will not be merged.

## Ways to contribute

- Report a bug or a misclassified folder (see [Reporting bugs](#reporting-bugs-and-requesting-features)).
- Improve category rules for apps and tools you use.
- Propose a new safe quick clean target, with evidence that it rebuilds itself.
- Improve the UI, accessibility or performance.
- Improve the docs, including translations of the README.

For anything bigger than a small fix, **open an issue first** so we can agree on the approach before you
spend time on it.

## Development setup

### Requirements

| Tool | Version |
| --- | --- |
| macOS | 11 Big Sur or later (Apple Silicon or Intel) |
| Xcode Command Line Tools | `xcode-select --install` |
| Go | 1.26+ |
| Node.js | 22+ |
| Wails CLI | v2.17.1 |
| create-dmg (only to package a DMG) | `brew install create-dmg` |

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
wails doctor   # checks your environment
```

### Get the code

```bash
# Fork the repository on GitHub first, then:
git clone https://github.com/<your-user>/desahogo.git
cd desahogo
git remote add upstream https://github.com/P0ND4/desahogo.git
```

### Run the app

```bash
cd desahogo_app
wails dev
```

`wails dev` opens the app with hot reload for the frontend and rebuilds Go on change.

> **Full Disk Access in development:** during `wails dev` macOS attributes file access to your terminal,
> not to Desahogo. To scan protected folders, give Full Disk Access to your terminal app
> (System Settings → Privacy & Security → Full Disk Access).

### Work on the UI without Wails

The frontend runs in any browser with fictitious demo data:

```bash
cd desahogo_app/frontend
npm install
npm run dev
```

Open `http://localhost:5173/?demo=done`. Available scenes: `idle`, `scanning`, `done`, `clean`, `cleaned`.
Add `&section=recommendations|spaceMap|history|duplicates|uninstaller|settings` to open a section. Extra
demo parameters:

| Parameter | Section | Effect |
| --- | --- | --- |
| `&expand=<id>` | Recommendations | Expands a card, for example `forgotten_projects` or `simulator_runtimes` |
| `&confirm=<id>` | Recommendations | Opens the confirmation of a card |
| `&dup=scanning\|empty\|confirm` | Duplicates | Progress, no results, or the Trash confirmation |
| `&apps=loading\|empty\|detail\|confirm` | Uninstaller | Loading, empty, an app's leftovers, or the confirmation |
| `&path=<folder>` | Space map | Opens that folder first |
| `&history=empty` | History | Keeps a single scan, so there is nothing to compare yet |
| `&move=choose\|moving\|done\|none` | Overview | Opens the move to an external drive dialog for the largest movable file (`none`: no drive connected) |

The Settings section always shows the automatic cleanup card with demo runs (`src/lib/demoAutoClean.ts`).
The demo data lives in `src/lib/demo.ts`. Never put real paths or personal data there.

### Build and package

```bash
cd desahogo_app
wails build -platform darwin/universal   # build/bin/Desahogo.app
cd ..
scripts/make-dmg.sh v0.0.0-local          # dist/Desahogo.dmg
```

### Run the command-line tool

The CLI only needs Go and the Xcode Command Line Tools (no Node, Wails or frontend build):

```bash
cd desahogo_app
go run ./cmd/desahogo help                # or: go build -o desahogo ./cmd/desahogo
cd ..
scripts/make-cli.sh v0.0.0-local          # dist/desahogo-cli-0.0.0-local-macos-universal.tar.gz
```

## Project structure

```
desahogo/
├── desahogo_app/                     Wails desktop app (Go module)
│   ├── main.go                       composition root of the app: wires adapters into use cases
│   ├── cmd/desahogo/                 composition root of the command-line tool
│   ├── internal/
│   │   ├── domain/                   pure business rules, no I/O
│   │   │   ├── category.go           category catalog (name, color, reclaimable)
│   │   │   ├── classifier.go         path → category + aggregation group
│   │   │   ├── breakdown.go          totals and top items per category
│   │   │   ├── cleanup.go            quick clean targets and IsSafeToTrash guard
│   │   │   ├── recommendation.go     recommendation catalog, kinds and allowlisted commands
│   │   │   ├── recommendation_dev.go forgotten projects and developer tool rules
│   │   │   ├── history.go            scan snapshots, growth comparison, free space samples
│   │   │   ├── autoclean.go          schedule and the allowlist of automatic cleanup sources
│   │   │   └── volume.go             external drive eligibility and file system warnings
│   │   ├── application/              use cases and ports (interfaces)
│   │   │   ├── ports.go              Walker, SizeMeter, TrashBin, DiskStats, Permissions, …
│   │   │   ├── scan.go, clean.go     ScanService, QuickCleanService
│   │   │   ├── recommendations*.go   RecommendationsService and its detectors
│   │   │   ├── history.go            HistoryService
│   │   │   ├── autoclean.go          AutoCleanService
│   │   │   └── move.go               MoveService (verified move to an external drive)
│   │   ├── infrastructure/
│   │   │   ├── fswalk/               concurrent walker and size meter
│   │   │   ├── filehash/             hashing for duplicates
│   │   │   ├── filecopy/             streaming copy with SHA-256 verification
│   │   │   ├── execrun/              allowlisted command runner (no shell)
│   │   │   ├── appinfo/              app bundle metadata
│   │   │   ├── settingsfile/         private JSON settings store
│   │   │   ├── historyfile/          private snapshot and sample store
│   │   │   ├── autocleanlog/         private automatic cleanup run log
│   │   │   └── macos/                Trash (NSFileManager via cgo), statfs, volumes, Full Disk Access
│   │   └── interfaces/
│   │       ├── desktop/              Wails-bound App: methods and events for the UI
│   │       └── cli/                  desahogo commands: parsing, output and exit codes
│   ├── frontend/                     React + TypeScript + Tailwind v4
│   │   ├── src/components/           atoms → molecules → organisms → templates
│   │   ├── src/containers/           wire hooks to presentational components
│   │   ├── src/hooks/                state and backend calls
│   │   ├── src/lib/                  backend adapter, types, formatting, demo data
│   │   └── wailsjs/                  generated bindings (do not edit by hand)
│   └── build/                        app icon and macOS bundle config
├── desahogo_docs/                    icon and README screenshots
├── packaging/homebrew/               cask and desahogo-cli formula templates
├── scripts/                          make-dmg.sh, make-cli.sh, update-cask.sh, changelog-section.sh
└── .github/                          CI, release, CODEOWNERS, PR template
```

## Architecture rules

Desahogo follows a clean (hexagonal) architecture. Dependencies point inward only:

```
interfaces/desktop ─┐
interfaces/cli ─────┤
infrastructure ─────┼──▶ application ──▶ domain
main.go ────────────┤
cmd/desahogo ───────┘
```

- `domain` imports nothing from the project and does no I/O. Every rule here is unit tested.
- `application` depends on `domain` and on the ports in `ports.go`, never on `infrastructure` or Wails.
- `infrastructure` implements the ports. macOS-specific code goes in `infrastructure/macos` behind a
  `//go:build darwin` tag.
- `interfaces/desktop` and `interfaces/cli` only translate between the UI or the terminal and use cases.
  They hold no business logic: the app and the CLI share the same use cases.
- On the frontend, **presentational components** (`components/`) receive data and callbacks through props
  and never call the backend. **Containers and hooks** own state and backend calls. All backend access
  goes through `src/lib/backend.ts`. Components may read the language with `useI18n()`.

If you add a method to the Wails-bound `App`, regenerate the bindings:

```bash
cd desahogo_app && wails generate module
```

## Common changes

### Fix or add a category rule

1. Add a failing case to the table in `internal/domain/classifier_test.go` with the path, the expected
   category and the expected group.
2. Run `go test ./internal/domain/` and watch it fail.
3. Add the rule in `internal/domain/classifier.go`. **Order matters:** the first matching rule wins
   (early rules, then bundle markers, then prefix rules, then extensions).
4. Run the tests again until they pass.

Pick the group so that the user sees something meaningful: an `.app`, a cache folder or a project's
`node_modules` folder, not millions of single files.

### Add a quick clean target

1. Show in the issue or PR that the data is regenerated automatically and that removing it is safe while
   apps are closed. Link to the tool's documentation if possible.
2. Add the target to `QuickCleanTargets` in `internal/domain/cleanup.go` and update
   `TestQuickCleanTargetsOnlyCoverRegenerableLocations`.
3. Quick clean moves the **children** of the target to the Trash and keeps the folder itself. Make sure
   that is correct for your location.

### Add a developer detector

1. Add the `RecommendationID` and its kind (`trash` or `command`) to `internal/domain/recommendation.go`.
   Command recommendations must build their command from the fixed list there (or in
   `recommendation_dev.go` for per-item commands, validating every argument), and are always permanent.
2. Write a failing test in `internal/application/recommendations_devtools_test.go` (or
   `recommendations_projects_test.go`) with the fakes from `recommendations_fakes_test.go`: no real home
   folder, no real commands.
3. Implement the detector in `internal/application/recommendations_devtools.go` and register it in
   `detectors()` in `recommendations.go`. Items the user may want to keep (emulators, models, the newest
   simulator runtime) start deselected.
4. Add the title, description and notes to every i18n catalog, and a demo card to `frontend/src/lib/demo.ts`.

### Add an automatic cleanup source

The automatic cleanup runs without the user watching, so it has the strictest rule: **only Trash-type
sources from the allowlist in `internal/domain/autoclean.go`, never anything permanent.** A source must be
a quick clean target or a `trash` recommendation whose contents rebuild themselves or that the user
explicitly selected. Command recommendations (Docker, Homebrew, simulators, snapshots, Ollama, conda) and
user content (old downloads, large old files, Xcode archives, emulators, models) never qualify, and
`AutoCleanSourceByID` rejects any recommendation that is not of kind `trash`. Update
`internal/domain/autoclean_test.go` with every change to the list.

### Add a new category

Add it to `internal/domain/category.go` with a name, a description, a color that fits the palette and the
`Reclaimable` flag. Then update `TestEveryCategoryHasMetadata` and the demo data in
`frontend/src/lib/demo.ts`.

### Add a language

1. Copy `desahogo_app/frontend/src/i18n/messages/en.ts` to `<code>.ts`, where `<code>` is a BCP 47 tag
   (for example `pl.ts`, or `zh-Hant.ts` when the script matters), type it as `Messages` and translate every
   value. Keep the `{placeholders}` untouched and use Apple's macOS terms for Trash, System Settings, Finder
   and Full Disk Access.
2. Register it in `SUPPORTED_LANGUAGES` in `src/i18n/i18n.ts` with its native name (`Polski`), add the code
   to `LanguageCode`, and extend `matchSystemTag` there if the system tags need a region or script rule.
3. Add the native labels in Go, each with a test that checks every language has every text:
   - `menuTranslations` in `internal/interfaces/desktop/menu.go` (Window menu);
   - `monitorTranslations` in `internal/application/monitor_texts.go` (menu bar item, low-space and
     automatic cleanup notifications);
   - `decimalComma` in `internal/domain/format.go` if the language writes `18,4 GB`.
4. Run `npm test` and `go test ./...`: the catalog tests fail if any key is missing, extra, empty or has
   different placeholders.

TypeScript also refuses to compile a catalog with missing keys, so you cannot ship a half-translated language.

### UI changes

- Never hard-code user-facing text: add it to `src/i18n/messages/en.ts` and every other catalog, then use
  `t('key')` from `useI18n()`. Format numbers with the `locale` from the same hook.
- Use the theme tokens in `src/styles/index.css` (`bg`, `surface`, `surface-2`, `text`, `muted`, `blue`,
  `purple`, `pink`) and the `gradient-*` helpers instead of new hard-coded colors.
- Put new pieces at the right atomic level, and keep them presentational.
- Attach before/after screenshots to the PR (demo mode is perfect for this).
- If you change the README screenshots, capture them from demo mode, never from your own disk.

## Command-line conventions

The `desahogo` CLI (`internal/interfaces/cli`) follows these rules, and new commands must too:

- **Dry run by default.** A command that changes anything only lists what it would do unless `--yes` is
  passed, and `--yes` only ever moves items to the Trash. Permanent actions are never run from the CLI:
  print their exact command and point to the app.
- **Never prompts** and never uses the network, so it is safe in scripts.
- **Exit codes:** `0` ok, `1` error, `2` usage error (unknown command or flag, bad value).
- **Output:** human-readable text on stdout, progress and errors on stderr, `--json` for machine-readable
  output.
- **Help:** every command has `desahogo help <command>` with its options and examples. Update it, and the
  READMEs, when you add or change a command or option.

## Testing

We work test-first: write the failing test, make it pass, then refactor.

```bash
# Frontend: unit tests, typecheck and production build
cd desahogo_app/frontend
npm test
npm run build

# Go: format, vet, tests with the race detector (needs frontend/dist from the step above)
cd ..
gofmt -l .
go vet ./...
go test -race ./...
```

Guidelines:

- Domain and application code must be covered by unit tests through their public API.
- Use the fakes pattern from `internal/application/*_test.go` for ports. Tests must never touch your real
  Trash, home folder or system files. Use `t.TempDir()` for real file system tests.
- Tests must be deterministic: no sleeps, no dependency on the machine's disk contents.

CI runs all of the above on macOS for every pull request, and a PR cannot be merged until CI passes.

## Code style

- **Go:** `gofmt` formatting (CI fails otherwise), `go vet` clean, small packages, errors wrapped with
  context (`fmt.Errorf("...: %w", err)`), sentinel errors for conditions callers check (`ErrUnsafePath`).
- **TypeScript:** strict mode with no `any` in new code, function components with typed props, and no
  direct calls to the Wails bindings outside `src/lib/backend.ts`.
- **Language:** code, comments, UI text, commit messages and docs are written in English.
- Keep changes focused. Unrelated refactors belong in their own PR.

## Commit messages

We use [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<optional scope>): <summary in imperative mood>
```

| Type | Use it for |
| --- | --- |
| `feat` | new user-facing behavior |
| `fix` | bug fixes |
| `docs` | documentation only |
| `test` | tests only |
| `refactor` | code changes that do not change behavior |
| `perf` | performance improvements |
| `build` / `ci` | build scripts, packaging, workflows |
| `chore` | maintenance |

Examples: `feat(classifier): group Unity caches as developer data`,
`fix(clean): keep the Logs folder when trashing its contents`.

Do not add AI attribution or co-author lines generated by tools.

## Changelog

User-facing changes are recorded in [CHANGELOG.md](CHANGELOG.md), following
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

- If your PR changes behavior users can notice, add a line under `## [Unreleased]` in the right group:
  `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed` or `Security`.
- Write it for users, not for developers: "Quick clean now includes the Yarn cache", not "add target to
  cleanup.go".
- Pure refactors, tests and CI tweaks usually do not need an entry.

## Pull request process

`main` is protected. Nobody can push to it directly, and every change lands through a reviewed pull
request.

1. **Sync** your fork: `git fetch upstream && git rebase upstream/main`.
2. **Branch** from `main` with a descriptive name: `fix/node-modules-grouping`, `feat/unity-cache-target`.
3. **Commit** in small, reviewable steps with tests and docs next to the code they cover.
4. **Run** the full [test suite](#testing) locally.
5. **Open the PR** against `P0ND4/desahogo:main` and fill in the template.
6. **CI** must pass. For first-time contributors, the maintainer approves the workflow run first.
7. **Review:** the maintainer (`@P0ND4`, via `CODEOWNERS`) must approve. All review conversations must be
   resolved before merging.
8. **Updates after approval** dismiss the approval, and the maintainer reviews again. Your branch must be
   up to date with `main` before merging.
9. The maintainer merges. The branch is deleted automatically.

A good PR is small, explains the *why*, includes tests, and shows screenshots for UI changes.

## Reporting bugs and requesting features

Before opening an issue, search existing issues. When reporting a bug, include:

- Desahogo version (Finder → Get Info on the app, or `brew info --cask desahogo`) and how you installed it
  (DMG, Homebrew or source)
- macOS version and chip (Apple Silicon or Intel)
- Whether Desahogo has Full Disk Access
- Steps to reproduce, what you expected and what happened
- For misclassified items: the path pattern and the category you expected. Redact personal names in
  paths.

## Security

**Do not open public issues for security problems.** This includes ways to make Desahogo trash or delete
something outside the rules above.

Report them privately through
[GitHub Security Advisories](https://github.com/P0ND4/desahogo/security/advisories/new). You will get an
answer as soon as possible, and credit in the release notes if you want it.

## Releases

Releases are cut by the maintainer, following [Semantic Versioning](https://semver.org/):

1. In `CHANGELOG.md`, rename `## [Unreleased]` to `## [0.2.0] - YYYY-MM-DD`, add a new empty
   `## [Unreleased]` above it, and update the comparison links at the bottom.
2. Commit (`docs(changelog): release 0.2.0`), then tag and push:

   ```bash
   git tag v0.2.0 && git push origin main v0.2.0
   ```

The release workflow tests the code, builds the universal DMG, publishes the GitHub release with the
notes of that version from `CHANGELOG.md` (`scripts/changelog-section.sh`), and updates the cask in
[P0ND4/homebrew-tap](https://github.com/P0ND4/homebrew-tap) automatically.

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](LICENSE).
