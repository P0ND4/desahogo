<div align="center">

<img src="desahogo_docs/assets/icon-256.png" width="128" alt="Desahogo-Symbol"/>

# Desahogo

**Geben Sie Ihrem Mac Luft zum Atmen.**

Sehen Sie *alles* auf Ihrem Volume, sortiert nach Kategorien, und geben Sie mit einem Klick sicher Speicherplatz frei.
Open Source, nativ, nur für macOS.

[English](README.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [Français](README.fr.md) · **Deutsch** · [Italiano](README.it.md) · [Nederlands](README.nl.md) · [日本語](README.ja.md) · [简体中文](README.zh-Hans.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [Türkçe](README.tr.md)

*Diese Übersetzung kann hinter der englischen README zurückliegen.*

[![Download DMG](https://img.shields.io/badge/Download-Desahogo.dmg-9B72CB?style=for-the-badge&logo=apple&logoColor=white)](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)
[![Homebrew](https://img.shields.io/badge/brew-install-4285F4?style=for-the-badge&logo=homebrew&logoColor=white)](#homebrew)

[![CI](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml/badge.svg)](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml)
![macOS 11+](https://img.shields.io/badge/macOS-11%2B-131314)
![Apple Silicon & Intel](https://img.shields.io/badge/Apple%20Silicon%20%26%20Intel-universal-131314)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/License-MIT-D96570)](LICENSE)

<img src="desahogo_docs/screenshots/done.png" alt="Desahogo-Übersicht mit der Speichernutzung nach Kategorien" width="900"/>

</div>

## Warum

Kleine SSDs sind schnell voll, und der meiste Platz geht an Dinge, die Sie nie sehen: Docker-Images, Xcode-Builds,
Simulatoren, `node_modules`, App-Caches, Protokolle … Desahogo durchläuft **jede Datei auf Ihrem Startvolume**
(Millionen von Dateien in etwa 30 Sekunden), ordnet sie Kategorien zu und zeigt genau, was Ihren Speicherplatz belegt.

## Funktionen

- **Scan des gesamten Volumes nach Kategorien**: Programme, System, App-Daten, Caches, Protokolle, Entwickler, Downloads,
  Fotos, Videos, Audio, Dokumente, Archive & Installer, Geräte-Backups, Papierkorb und Andere.
- **Das Wichtige, gruppiert**: Jede `.app`, jeder Cache-Ordner, jedes `node_modules`, jeder Xcode-Projekt-Build und jedes iPhone-Backup
  erscheint als ein einziges Objekt mit seiner tatsächlichen Größe und Dateianzahl.
- **Größte Dateien** auf dem gesamten Volume.
- **Schnell bereinigen**: eine Taste, die nur Daten anfasst, die Apps selbst neu erzeugen (App-Caches, Protokolle, Xcode-DerivedData,
  Simulator-Caches, npm- und Gradle-Caches). Sie sehen die Größe jedes Eintrags, bevor Sie bestätigen.
  [Was genau bereinigt wird](#was-schnell-bereinigen-macht).
- **Löscht nie heimlich**: Alles landet im **Papierkorb**, sodass Sie es wiederherstellen können. Das Entleeren des
  Papierkorbs ist eine separate, ausdrückliche Aktion.
- **Schutzmechanismus**: Ihr Benutzerordner, Dokumente, Schreibtisch, Library, Schlüsselbunde und Systemdateien können aus der App nie in den Papierkorb gelegt werden.
- **Schnell und schlank**: nebenläufiger Go-Scanner, sicher bei symbolischen Links, zählt Hardlinks nur einmal und verwendet die tatsächliche (belegte)
  Größe auf dem Volume. Die App ist etwa 7 MB groß.
- **Privat**: kein Netzwerkzugriff, keine Telemetrie, kein Konto.
- **Weitere Werkzeuge**: Empfehlungen (einschließlich vergessener Projekte und Entwicklerwerkzeuge), Speicherkarte, Verlauf,
  Duplikate, Deinstallieren, automatische Bereinigung, Verschieben auf ein externes Laufwerk und Warnungen in der Menüleiste. [Siehe unten](#werkzeuge).
- **Befehlszeile**: Der Befehl `desahogo` scannt, bereinigt und empfiehlt direkt im Terminal.
  [Siehe unten](#befehlszeile).
- **Läuft im Hintergrund weiter**: Wenn Sie das Fenster schließen, bleibt Desahogo in der Menüleiste aktiv, ohne
  Symbol im Dock, sodass Warnungen und die automatische Bereinigung weiterlaufen. Beenden Sie es mit **Desahogo beenden** oder ⌘Q, und aktivieren Sie
  **Beim Anmelden öffnen**, damit es ausgeblendet in der Menüleiste startet.
- **Spricht Ihre Sprache**: English, Español, Português (Brasil), Français, Deutsch, Italiano, Nederlands,
  日本語, 简体中文, 한국어, Русский und Türkçe, automatisch anhand von macOS gewählt und jederzeit umschaltbar.
  [Fügen Sie Ihre hinzu](CONTRIBUTING.md#add-a-language).
- **Für jeden Bildschirm**: native Vollbilddarstellung (grüne Taste oder ⌃⌘F), Doppelklick auf die obere Leiste zum Zoomen und ein
  Layout, das mit dem Fenster mitwächst.

<div align="center">
<img src="desahogo_docs/screenshots/clean.png" alt="Dialog „Schnell bereinigen“" width="440"/>
<img src="desahogo_docs/screenshots/scanning.png" alt="Scan läuft" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/done-es.png" alt="Desahogo auf Spanisch" width="880"/>
</div>

## Werkzeuge

Neben der Übersicht hat Desahogo eine Seitenleiste mit sechs weiteren Bereichen (⌘1–⌘7):

| Werkzeug | Was es macht |
| --- | --- |
| **Empfehlungen** | Sagt Ihnen, *was zu tun ist*, und erledigt es mit einem Klick über den offiziellen Befehl des jeweiligen Werkzeugs: `docker system prune`, `brew cleanup`, `xcrun simctl delete unavailable`, alte Xcode-Gerätesupportdateien und -Archive, Downloads, die Sie seit 90 Tagen nicht geöffnet haben, und große Dateien, die seit 6 Monaten unberührt sind. Zeigt außerdem **lokale Time Machine-Snapshots** und den löschbaren Speicher, den macOS im Finder verbirgt. Siehe [was es für Entwickler erkennt](#empfehlungen-für-entwickler). |
| **Speicherkarte** | Eine interaktive Treemap des gesamten Volumes. Klicken Sie auf einen Ordner, um ihn zu öffnen, gehen Sie über die Pfadleiste zurück, zeigen Sie jeden Ordner an oder legen Sie ihn in den Papierkorb. |
| **Verlauf** | Jeder Scan speichert eine kleine Zusammenfassung, und der freie Speicherplatz wird im Zeitverlauf erfasst. Sehen Sie sich ein Diagramm Ihres freien Speichers an (7 Tage, 30 Tage, 90 Tage oder alles) und *was gewachsen ist* zwischen zwei Scans, nach Ordner und nach Kategorie: „Docker +3,2 GB diese Woche“. |
| **Duplikate** | Findet identische Dateien zuerst nach Größe, dann per Hash. Behält immer mindestens eine Kopie, kennzeichnet APFS-Klone (die weniger Platz freigeben) und lässt Sie wählen, welche Kopien in den Papierkorb kommen. |
| **Deinstallieren** | Entfernt eine App samt ihrer Reste in `~/Library` (Application Support, Caches, Preferences, Containers …), exakt anhand der Bundle-ID oder des Namens zugeordnet. |
| **Menüleiste und Warnungen** | Der freie Speicherplatz ist immer in der Menüleiste sichtbar, dazu Schnellaktionen und eine Mitteilung, wenn Sie Ihren Schwellenwert unterschreiten (standardmäßig 10 GB). |
| **Automatische Bereinigung** | Wählen Sie in den Einstellungen, welche sicheren Quellen täglich, wöchentlich oder monatlich bereinigt werden: App-Caches, Protokolle, Xcode-DerivedData, Simulator-, npm- und Gradle-Caches, Paket-Caches, Slack-/Discord-/Spotify-Caches, Gerätesupportdateien und Abhängigkeiten vergessener Projekte. Alles landet im **Papierkorb**, es werden nie endgültige Aktionen ausgeführt, und eine Mitteilung sagt Ihnen, wie viel freigegeben wurde („Desahogo hat 3,2 GB freigegeben“). |
| **Auf ein externes Laufwerk bewegen** | Für große Dateien, die Sie behalten möchten (Videos, ISOs, iPhone-Backups): Wählen Sie in der Übersicht oder der Speicherkarte ein angeschlossenes Laufwerk. Jede Datei wird kopiert, zurückgelesen und mit SHA-256 geprüft; das Original kommt erst in den Papierkorb, wenn seine Kopie verifiziert ist. |
| **Einstellungen** | Schwellenwert für Warnungen, Menüleistenoptionen, Weiterlaufen bei geschlossenem Fenster, Öffnen beim Anmelden, Sprache und automatische Bereinigung. |

**Sicherheit zuerst:** Dateien werden immer in den Papierkorb gelegt. Aktionen, die endgültig löschen (Docker, Homebrew,
Simulatoren, Snapshots, Ollama-Modelle), sind als *Endgültig* gekennzeichnet, zeigen den genauen Befehl, der ausgeführt wird, und erfordern eine ausdrückliche
Bestätigung. Befehle stammen aus einer festen Zulassungsliste; die Oberfläche sendet nur eine ID.

<div align="center">
<img src="desahogo_docs/screenshots/recommendations.png" alt="Empfehlungen" width="440"/>
<img src="desahogo_docs/screenshots/map.png" alt="Speicherkarte" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/duplicates.png" alt="Duplikate" width="440"/>
<img src="desahogo_docs/screenshots/uninstaller.png" alt="Deinstallieren" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/history.png" alt="Verlauf" width="440"/>
<img src="desahogo_docs/screenshots/move.png" alt="Auf ein externes Laufwerk bewegen" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/settings.png" alt="Einstellungen mit automatischer Bereinigung" width="440"/>
</div>

### Empfehlungen für Entwickler

Die Empfehlungen suchen auch nach dem Speicherplatz, den Entwicklerwerkzeuge hinterlassen:

| Empfehlung | Was sie findet | Wie sie bereinigt |
| --- | --- | --- |
| **Vergessene Projekte** | `node_modules`, `.venv`, `target` (Rust), `bin`/`obj` (.NET), `build`, `Pods` und `.gradle` in Projekten, die Sie seit mehr als 90 Tagen nicht angefasst haben | Papierkorb; `npm install`, `dotnet build` und ähnliche erzeugen sie neu |
| **iOS-Simulator-Laufzeiten** | Simulatorversionen, die Xcode heruntergeladen hat (je 5–8 GB); die neueste jeder Plattform ist anfangs nicht ausgewählt | `xcrun simctl runtime delete` (endgültig) |
| **Android** | Emulatoren (standardmäßig nicht ausgewählt: sie enthalten Ihre Apps und Daten) und SDK-Systemimages | Papierkorb |
| **KI-Modelle** | Ollama- und LM Studio-Modelle | `ollama rm` (endgültig) oder Papierkorb für LM Studio |
| **Paket-Caches** | Downloads von pip, Cargo, NuGet und CocoaPods | Papierkorb |
| **conda** | Paket-Cache | `conda clean --all` (endgültig) |
| **App-Caches** | Caches von Slack, Discord und Spotify, übersprungen, solange die App geöffnet ist | Papierkorb |

Klappen Sie eine beliebige Karte auf, um jedes Objekt zu sehen und auszuwählen, welche bereinigt werden.

## Was „Schnell bereinigen“ macht

„Schnell bereinigen“ legt den **Inhalt** dieser Ordner in den Papierkorb. Die Ordner selbst bleiben erhalten, und Apps und
Werkzeuge erstellen beim nächsten Start neu, was sie brauchen:

| Ort | Inhalt | Was danach passiert |
| --- | --- | --- |
| `~/Library/Caches` | Temporäre Dateien von Apps (Browser, Spotify, Homebrew …) | Apps erzeugen sie neu; der erste Start kann etwas langsamer sein |
| `~/Library/Logs` | Alte Diagnose- und Absturzprotokolle | Nichts: Sie sind nur Verlauf |
| `~/Library/Developer/Xcode/DerivedData` | Build-Produkte von Xcode | Xcode baut das Projekt beim nächsten Mal neu |
| `~/Library/Developer/CoreSimulator/Caches` | Caches des iOS-Simulators | Werden beim Öffnen des Simulators neu erstellt |
| `~/.npm/_cacache` | Heruntergeladene npm-Pakete | npm lädt sie bei Bedarf erneut |
| `~/.gradle/caches` | Gradle-Abhängigkeiten und Build-Caches | Gradle lädt oder baut sie erneut |

Vor dem Bestätigen sehen Sie, wie viel jeder Ordner belegt, und können einzelne abwählen. Ihre
Dokumente, Fotos, Projekte, `node_modules` und installierten Apps werden nie angefasst.

Objekte, die gerade verwendet werden oder von macOS geschützt sind, werden übersprungen, und die App zeigt an, welche. **Wichtig:** Der
Speicherplatz wird erst wirklich frei, wenn Sie den Papierkorb entleeren. Desahogo bietet dies am Ende an, mit einer separaten
Bestätigung.

## Befehlszeile

Der Befehl `desahogo` nutzt denselben Go-Kern wie die App:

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

Jeder Befehl ist ein Probelauf, solange Sie nicht `--yes` angeben, und `--yes` legt Objekte immer nur in den **Papierkorb**.
Empfehlungen, die einen Befehl ausführen oder endgültig löschen, werden nie aus dem Terminal ausgeführt: Ihr genauer
Befehl wird ausgegeben, damit Sie ihn in der App ausführen können, wo er bestätigt werden kann. Fügen Sie `--json` für eine
maschinenlesbare Ausgabe hinzu. Es gibt nie Rückfragen und es wird nie das Netzwerk verwendet. Exit-Codes: `0` OK, `1` Fehler,
`2` Bedienungsfehler.

## Installation

### Download

1. Laden Sie **[Desahogo.dmg](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)** herunter.
2. Öffnen Sie die Datei und ziehen Sie **Desahogo** in den Ordner **Programme**.
3. Beim ersten Mal meldet macOS, dass der Entwickler nicht überprüft werden kann (siehe [warum](#warum-die-gatekeeper-warnung)).
   Öffnen Sie **Systemeinstellungen → Datenschutz & Sicherheit**, scrollen Sie nach unten und klicken Sie auf **Dennoch öffnen**.
   Oder führen Sie einmal im Terminal aus:

   ```bash
   xattr -dr com.apple.quarantine /Applications/Desahogo.app
   ```

### Homebrew

```bash
brew install --cask p0nd4/tap/desahogo
```

Der Cask entfernt das Quarantäne-Attribut für Sie, sodass die App ohne Warnung startet. Zum Aktualisieren:

```bash
brew update && brew upgrade --cask desahogo
```

### Festplattenvollzugriff erteilen (empfohlen)

macOS verbirgt Mail, Nachrichten, Safari und andere geschützte Ordner vor allen Apps, bis Sie es erlauben.
Um wirklich alles zu scannen: **Systemeinstellungen → Datenschutz & Sicherheit → Festplattenvollzugriff → Desahogo aktivieren**,
dann die App erneut öffnen. Desahogo zeigt ein Banner mit einer Verknüpfung, wenn die Berechtigung fehlt.

### Mitteilungen erlauben (für Warnungen)

Warnungen bei wenig Speicher und die Zusammenfassung der automatischen Bereinigung sind macOS-Mitteilungen. Da Desahogo nicht
notarisiert ist, kann macOS sie stillschweigend blockieren. Öffnen Sie **Einstellungen → Warnungen bei wenig Speicher → Mitteilungseinstellungen öffnen**
(oder **Systemeinstellungen → Mitteilungen → Desahogo**) und aktivieren Sie **Mitteilungen erlauben**, dann prüfen Sie es mit **Testwarnung
senden**. Wenn macOS weiterhin ablehnt, sagt Desahogo Ihnen das, statt so zu tun, als wäre die Warnung gesendet worden.

### Warum die Gatekeeper-Warnung?

Desahogo ist kostenlos und Open Source und wird ohne kostenpflichtigen Apple Developer-Account verteilt; es ist daher
**ad hoc signiert, aber nicht notarisiert**. Der Code, den Sie ausführen, ist der Code in diesem Repository, bei jedem Release von
[GitHub Actions](.github/workflows/release.yml) gebaut. Sie können es jederzeit [selbst bauen](#aus-dem-quellcode-bauen).

## Aus dem Quellcode bauen

Voraussetzungen: macOS 11+, Go 1.26+, Node 22+, Xcode Command Line Tools und die Wails-CLI.

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
git clone https://github.com/P0ND4/desahogo.git
cd desahogo/desahogo_app

wails dev                                  # run with hot reload
wails build -platform darwin/universal     # build/bin/Desahogo.app
```

Ein DMG erstellen (benötigt `brew install create-dmg`):

```bash
scripts/make-dmg.sh v0.1.0                 # dist/Desahogo.dmg
```

Das Befehlszeilenwerkzeug bauen (nur Go und die Xcode Command Line Tools, kein Node oder Wails):

```bash
cd desahogo_app && go build -o desahogo ./cmd/desahogo   # ./desahogo help
scripts/make-cli.sh v0.1.0                 # dist/desahogo-cli-0.1.0-macos-universal.tar.gz (from the repo root)
```

Die Oberfläche mit Demodaten im Browser ansehen (ohne Wails):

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

## Architektur

Clean / hexagonale Architektur: Die Geschäftsregeln haben keine Ein-/Ausgabe und sind vollständig durch Unit-Tests abgedeckt.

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

## Veröffentlichen

Pushen Sie ein Tag, und GitHub Actions baut das universelle DMG und das Tarball des Befehlszeilenwerkzeugs und veröffentlicht das Release:

```bash
git tag v0.1.0 && git push origin v0.1.0
```

Um den Homebrew-Cask und die Formel `desahogo-cli` automatisch zu aktualisieren, erstellen Sie das Repository `<owner>/homebrew-tap` (mit mindestens einer
README auf `main`), fügen Sie einen SSH-Deploy-Key mit Schreibzugriff hinzu und speichern Sie den privaten Schlüssel als
Secret `HOMEBREW_TAP_DEPLOY_KEY` dieses Repositorys.

## Änderungsprotokoll

Siehe [CHANGELOG.md](CHANGELOG.md) für die Änderungen in jeder Version oder die
[Release-Seite](https://github.com/P0ND4/desahogo/releases).

## Mitwirken

Beiträge sind willkommen! Lesen Sie den **[Leitfaden für Beiträge](CONTRIBUTING.md)** (auf Englisch) zu Einrichtung, Architektur,
Tests und dem Pull-Request-Ablauf. `main` ist geschützt: Jede Änderung läuft über einen Pull Request, der
die CI besteht und vom Maintainer freigegeben wird.

Bitte lassen Sie die Sicherheitsregeln unangetastet: Desahogo löscht nie etwas endgültig ohne eine ausdrückliche Aktion des Benutzers,
und „Schnell bereinigen“ zielt nur auf Daten ab, die sich selbst neu erzeugen. Eine Sicherheitslücke gefunden? Melden Sie sie
[vertraulich](https://github.com/P0ND4/desahogo/security/advisories/new).

## Lizenz

[MIT](LICENSE). Die Farbpalette ist vom Gemini-Farbverlauf von Google inspiriert. Desahogo steht in keiner Verbindung
zu Google oder Apple.
