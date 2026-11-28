<div align="center">

<img src="desahogo_docs/assets/icon-256.png" width="128" alt="Icona di Desahogo"/>

# Desahogo

**Lascia respirare il tuo Mac.**

Guarda *tutto* ciò che c’è sul tuo disco, ordinato per categoria, e libera spazio in sicurezza con un clic.
Open source, nativa, solo per macOS.

[English](README.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · **Italiano** · [Nederlands](README.nl.md) · [日本語](README.ja.md) · [简体中文](README.zh-Hans.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [Türkçe](README.tr.md)

*Questa traduzione potrebbe non essere aggiornata rispetto al README in inglese.*

[![Download DMG](https://img.shields.io/badge/Download-Desahogo.dmg-9B72CB?style=for-the-badge&logo=apple&logoColor=white)](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)
[![Homebrew](https://img.shields.io/badge/brew-install-4285F4?style=for-the-badge&logo=homebrew&logoColor=white)](#homebrew)

[![CI](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml/badge.svg)](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml)
![macOS 11+](https://img.shields.io/badge/macOS-11%2B-131314)
![Apple Silicon & Intel](https://img.shields.io/badge/Apple%20Silicon%20%26%20Intel-universal-131314)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/License-MIT-D96570)](LICENSE)

<img src="desahogo_docs/screenshots/done.png" alt="Pannello di Desahogo con l’uso del disco per categoria" width="900"/>

</div>

## Perché

Gli SSD piccoli si riempiono in fretta, e la maggior parte dello spazio va a cose che non vedi mai: immagini Docker, build di Xcode,
simulatori, `node_modules`, cache delle app, log… Desahogo esamina **ogni file del tuo disco di avvio**
(milioni di file in circa 30 secondi), li raggruppa per categoria e mostra esattamente cosa sta occupando il tuo spazio.

## Funzionalità

- **Scansione dell’intero disco per categoria**: Applicazioni, Sistema, Dati delle app, Cache, Log, Sviluppo, Download,
  Foto, Video, Audio, Documenti, Archivi e installer, Backup dei dispositivi, Cestino e Altro.
- **Ciò che conta, raggruppato**: ogni `.app`, cartella di cache, `node_modules`, build di progetto Xcode o backup di iPhone
  appare come un unico elemento con la sua dimensione reale e il numero di file.
- **File più grandi** dell’intero disco.
- **Pulizia rapida**: un pulsante che tocca solo i dati che le app ricreano da sole (cache delle app, log, DerivedData di Xcode,
  cache del simulatore, cache di npm e Gradle). Vedi la dimensione di ciascuno prima di confermare.
  [Cosa pulisce esattamente](#cosa-fa-la-pulizia-rapida).
- **Non elimina mai a tua insaputa**: tutto finisce nel **Cestino**, così puoi ripristinarlo. Svuotare il
  Cestino è un’azione separata ed esplicita.
- **Protezione**: la tua cartella Inizio, Documenti, Scrivania, Libreria, portachiavi e file di sistema non possono mai essere spostati nel Cestino dall’app.
- **Veloce e leggera**: scanner Go concorrente, sicuro con i link simbolici, conta gli hard link una sola volta e usa la dimensione reale
  (allocata) su disco. L’app pesa circa 7 MB.
- **Privata**: nessun accesso alla rete, nessuna telemetria, nessun account.
- **Altri strumenti**: consigli (inclusi progetti dimenticati e strumenti di sviluppo), mappa dello spazio, cronologia,
  duplicati, disinstallazione, pulizia automatica, spostamento su un disco esterno e avvisi nella barra dei menu. [Vedi sotto](#strumenti).
- **Riga di comando**: il comando `desahogo` analizza, pulisce e consiglia dal Terminale.
  [Vedi sotto](#riga-di-comando).
- **Continua a funzionare in background**: chiudendo la finestra, Desahogo resta attivo nella barra dei menu, senza
  icona nel Dock, così gli avvisi e la pulizia automatica continuano a funzionare. Esci con **Esci da Desahogo** o ⌘Q, e attiva
  **Apri al login** per avviarlo nascosto nella barra dei menu.
- **Parla la tua lingua**: English, Español, Português (Brasil), Français, Deutsch, Italiano, Nederlands,
  日本語, 简体中文, 한국어, Русский e Türkçe, scelta automaticamente in base a macOS e modificabile in qualsiasi momento.
  [Aggiungi la tua](CONTRIBUTING.md#add-a-language).
- **Pensata per ogni schermo**: modalità a tutto schermo nativa (pulsante verde o ⌃⌘F), doppio clic sulla barra superiore per ingrandire e un
  layout che cresce con la finestra.

<div align="center">
<img src="desahogo_docs/screenshots/clean.png" alt="Finestra della pulizia rapida" width="440"/>
<img src="desahogo_docs/screenshots/scanning.png" alt="Scansione in corso" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/done-es.png" alt="Desahogo in spagnolo" width="880"/>
</div>

## Strumenti

Oltre alla panoramica, Desahogo ha una barra laterale con altre sei sezioni (⌘1–⌘7):

| Strumento | Cosa fa |
| --- | --- |
| **Consigli** | Ti dice *cosa fare* e lo fa con un clic usando il comando ufficiale di ogni strumento: `docker system prune`, `brew cleanup`, `xcrun simctl delete unavailable`, vecchi file di supporto dei dispositivi e archivi di Xcode, Download che non apri da 90 giorni e file grandi non toccati da 6 mesi. Elenca anche le **istantanee locali di Time Machine** e lo spazio eliminabile che macOS nasconde nel Finder. Vedi [cosa rileva per gli sviluppatori](#consigli-per-gli-sviluppatori). |
| **Mappa spazio** | Una treemap interattiva dell’intero disco. Fai clic su una cartella per aprirla, torna indietro con il percorso di navigazione, mostra o sposta nel Cestino qualsiasi cartella. |
| **Cronologia** | Ogni scansione salva un piccolo riepilogo e lo spazio libero viene misurato nel tempo. Visualizza un grafico del tuo spazio libero (7 giorni, 30 giorni, 90 giorni o tutto) e *cosa è cresciuto* tra due scansioni, per cartella e per categoria: “Docker +3,2 GB questa settimana”. |
| **Duplicati** | Trova i file identici per dimensione e poi per hash. Mantiene sempre almeno una copia, segnala i cloni APFS (che liberano meno spazio) e ti lascia scegliere quali copie spostare nel Cestino. |
| **Disinstallazione** | Rimuove un’app insieme ai suoi residui in `~/Library` (Application Support, Caches, Preferences, Containers…), individuati esattamente per bundle id o per nome. |
| **Barra dei menu e avvisi** | Spazio libero sempre visibile nella barra dei menu, azioni rapide e una notifica quando scendi sotto la tua soglia (10 GB per impostazione predefinita). |
| **Pulizia automatica** | Nelle Impostazioni, scegli quali fonti sicure pulire ogni giorno, settimana o mese: cache delle app, log, DerivedData di Xcode, cache del simulatore, di npm e di Gradle, cache dei pacchetti, cache di Slack/Discord/Spotify, file di supporto dei dispositivi e dipendenze dei progetti dimenticati. Tutto finisce nel **Cestino**, non esegue mai azioni definitive e una notifica ti dice quanto ha liberato (“Desahogo ha liberato 3,2 GB”). |
| **Sposta su un’unità esterna** | Per i file grandi che vuoi conservare (video, ISO, backup di iPhone): scegli un disco collegato dalla Panoramica o dalla Mappa spazio. Ogni file viene copiato, riletto e verificato con SHA-256; l’originale va nel Cestino solo dopo che la sua copia è stata verificata. |
| **Impostazioni** | Soglia di avviso, opzioni della barra dei menu, restare attivo quando la finestra è chiusa, apertura al login, lingua e pulizia automatica. |

**Prima di tutto la sicurezza:** le rimozioni di file finiscono sempre nel Cestino. Le azioni che eliminano definitivamente (Docker, Homebrew,
simulatori, istantanee, modelli di Ollama) sono contrassegnate come *Definitiva*, mostrano il comando esatto che verrà eseguito e richiedono una
conferma esplicita. I comandi provengono da un elenco fisso di comandi consentiti; l’interfaccia invia solo un ID.

<div align="center">
<img src="desahogo_docs/screenshots/recommendations.png" alt="Consigli" width="440"/>
<img src="desahogo_docs/screenshots/map.png" alt="Mappa spazio" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/duplicates.png" alt="Duplicati" width="440"/>
<img src="desahogo_docs/screenshots/uninstaller.png" alt="Disinstallazione" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/history.png" alt="Cronologia" width="440"/>
<img src="desahogo_docs/screenshots/move.png" alt="Sposta su un’unità esterna" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/settings.png" alt="Impostazioni con la pulizia automatica" width="440"/>
</div>

### Consigli per gli sviluppatori

I consigli cercano anche lo spazio lasciato dagli strumenti di sviluppo:

| Consiglio | Cosa trova | Come pulisce |
| --- | --- | --- |
| **Progetti dimenticati** | `node_modules`, `.venv`, `target` (Rust), `bin`/`obj` (.NET), `build`, `Pods` e `.gradle` in progetti che non tocchi da più di 90 giorni | Cestino; `npm install`, `dotnet build` e simili li ricreano |
| **Runtime dei simulatori iOS** | Versioni del simulatore scaricate da Xcode (5–8 GB ciascuna); la più recente di ogni piattaforma parte deselezionata | `xcrun simctl runtime delete` (definitiva) |
| **Android** | Emulatori (deselezionati per impostazione predefinita: contengono le tue app e i tuoi dati) e immagini di sistema dell’SDK | Cestino |
| **Modelli di IA** | Modelli di Ollama e LM Studio | `ollama rm` (definitiva) o Cestino per LM Studio |
| **Cache dei pacchetti** | Download di pip, Cargo, NuGet e CocoaPods | Cestino |
| **conda** | Cache dei pacchetti | `conda clean --all` (definitiva) |
| **Cache delle app** | Cache di Slack, Discord e Spotify, ignorate mentre l’app è aperta | Cestino |

Espandi qualsiasi scheda per vedere ogni elemento e scegliere quali pulire.

## Cosa fa la pulizia rapida

La pulizia rapida sposta nel Cestino il **contenuto** di queste cartelle. Le cartelle restano, e le app e gli
strumenti ricreano ciò che serve loro alla successiva esecuzione:

| Posizione | Cosa contiene | Cosa succede dopo |
| --- | --- | --- |
| `~/Library/Caches` | File temporanei delle app (browser, Spotify, Homebrew…) | Le app li ricreano; il primo avvio potrebbe essere un po’ più lento |
| `~/Library/Logs` | Vecchi log di diagnostica e di arresto anomalo | Niente: sono solo cronologia |
| `~/Library/Developer/Xcode/DerivedData` | Prodotti di build di Xcode | Xcode ricompila il progetto la prossima volta |
| `~/Library/Developer/CoreSimulator/Caches` | Cache del Simulatore iOS | Ricreate all’apertura del simulatore |
| `~/.npm/_cacache` | Pacchetti npm scaricati | npm li scarica di nuovo quando servono |
| `~/.gradle/caches` | Dipendenze e cache di build di Gradle | Gradle li scarica o li ricompila |

Prima di confermare vedi quanto occupa ciascuna e puoi disattivare quelle che vuoi. Non tocca mai i tuoi
documenti, foto, progetti, `node_modules` né le app installate.

Gli elementi in uso o protetti da macOS vengono ignorati, e l’app ti mostra quali. **Importante:** lo
spazio viene liberato davvero quando svuoti il Cestino. Desahogo ti propone di farlo alla fine, con una
conferma separata.

## Riga di comando

Il comando `desahogo` riutilizza lo stesso nucleo Go dell’app:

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

Ogni comando è una simulazione a meno che tu non passi `--yes`, e `--yes` sposta elementi solo nel **Cestino**.
I consigli che eseguono un comando o eliminano definitivamente non vengono mai eseguiti dal Terminale: il loro
comando esatto viene stampato così puoi eseguirlo dall’app, dove può essere confermato. Aggiungi `--json` per un
output leggibile dalle macchine. Non chiede mai conferme e non usa mai la rete. Codici di uscita: `0` ok, `1` errore,
`2` errore di utilizzo.

## Installazione

### Download

1. Scarica **[Desahogo.dmg](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)**.
2. Aprilo e trascina **Desahogo** in **Applicazioni**.
3. La prima volta, macOS dirà che non può verificare lo sviluppatore (vedi [perché](#perché-lavviso-di-gatekeeper)).
   Apri **Impostazioni di Sistema → Privacy e sicurezza**, scorri verso il basso e fai clic su **Apri comunque**.
   Oppure esegui una volta nel Terminale:

   ```bash
   xattr -dr com.apple.quarantine /Applications/Desahogo.app
   ```

### Homebrew

```bash
brew install --cask p0nd4/tap/desahogo
```

Il cask rimuove l’attributo di quarantena al posto tuo, così l’app si apre senza avviso. Per aggiornare:

```bash
brew update && brew upgrade --cask desahogo
```

### Concedi l’accesso completo al disco (consigliato)

macOS nasconde Mail, Messaggi, Safari e altre cartelle protette a tutte le app finché non lo consenti.
Per analizzare assolutamente tutto: **Impostazioni di Sistema → Privacy e sicurezza → Accesso completo al disco → attiva Desahogo**,
poi riapri l’app. Desahogo mostra un banner con una scorciatoia quando manca l’autorizzazione.

### Consenti le notifiche (per gli avvisi)

Gli avvisi di spazio insufficiente e il riepilogo della pulizia automatica sono notifiche di macOS. Poiché Desahogo non è
notarizzato, macOS potrebbe bloccarle senza avvisare. Apri **Impostazioni → Avvisi di spazio insufficiente → Apri impostazioni notifiche**
(o **Impostazioni di Sistema → Notifiche → Desahogo**) e attiva **Consenti notifiche**, poi usa **Invia avviso
di prova** per verificarlo. Se macOS continua a rifiutarle, Desahogo te lo dice invece di fingere che l’avviso sia stato inviato.

### Perché l’avviso di Gatekeeper?

Desahogo è gratuito e open source ed è distribuito senza un account Apple Developer a pagamento, quindi è
**firmato ad hoc ma non notarizzato**. Il codice che esegui è il codice di questo repository, compilato da
[GitHub Actions](.github/workflows/release.yml) a ogni release. Puoi sempre [compilarlo da solo](#compilare-dal-codice-sorgente).

## Compilare dal codice sorgente

Requisiti: macOS 11+, Go 1.26+, Node 22+, Xcode Command Line Tools e la CLI di Wails.

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
git clone https://github.com/P0ND4/desahogo.git
cd desahogo/desahogo_app

wails dev                                  # run with hot reload
wails build -platform darwin/universal     # build/bin/Desahogo.app
```

Creare un DMG (richiede `brew install create-dmg`):

```bash
scripts/make-dmg.sh v0.1.0                 # dist/Desahogo.dmg
```

Compilare lo strumento da riga di comando (solo Go e Xcode Command Line Tools, senza Node né Wails):

```bash
cd desahogo_app && go build -o desahogo ./cmd/desahogo   # ./desahogo help
scripts/make-cli.sh v0.1.0                 # dist/desahogo-cli-0.1.0-macos-universal.tar.gz (from the repo root)
```

Visualizzare l’interfaccia nel browser con dati dimostrativi (senza Wails):

```bash
cd desahogo_app/frontend && npm install && npm run dev
# open http://localhost:5173/?demo=done   (scenes: idle, scanning, done, clean, cleaned)
# add &section=recommendations|spaceMap|history|duplicates|uninstaller|settings to open a tool
```

## Test

```bash
cd desahogo_app/frontend && npm test && npm run build   # frontend unit tests + typecheck
cd .. && go test -race ./...                             # Go tests (needs frontend/dist)
```

## Architettura

Architettura pulita / esagonale: le regole di business non fanno I/O e sono interamente coperte da test unitari.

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

## Pubblicare una release

Invia un tag e GitHub Actions compila il DMG universale e l’archivio dello strumento da riga di comando e pubblica la release:

```bash
git tag v0.1.0 && git push origin v0.1.0
```

Per aggiornare automaticamente il cask di Homebrew e la formula `desahogo-cli`, crea il repository `<owner>/homebrew-tap` (con almeno un
README su `main`), aggiungi una chiave di deploy SSH con accesso in scrittura e salva la chiave privata come secret
`HOMEBREW_TAP_DEPLOY_KEY` di questo repository.

## Registro delle modifiche

Consulta [CHANGELOG.md](CHANGELOG.md) per sapere cosa è cambiato in ogni versione, oppure la
[pagina delle release](https://github.com/P0ND4/desahogo/releases).

## Contribuire

I contributi sono benvenuti! Leggi la **[guida per i contributori](CONTRIBUTING.md)** (in inglese) per configurazione, architettura,
test e il processo di pull request. `main` è protetto: ogni modifica passa da una pull request che
supera la CI ed è approvata dal maintainer.

Mantieni intatte le regole di sicurezza: Desahogo non elimina mai nulla definitivamente senza un’azione esplicita
dell’utente, e la pulizia rapida riguarda solo dati che si ricreano da soli. Hai trovato un problema di sicurezza? Segnalalo
[in privato](https://github.com/P0ND4/desahogo/security/advisories/new).

## Licenza

[MIT](LICENSE). La tavolozza dei colori è ispirata al gradiente di Gemini di Google. Desahogo non è affiliato
a Google né ad Apple.
