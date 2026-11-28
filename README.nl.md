<div align="center">

<img src="desahogo_docs/assets/icon-256.png" width="128" alt="Desahogo-symbool"/>

# Desahogo

**Geef je Mac ruimte om te ademen.**

Zie *alles* op je schijf, gesorteerd op categorie, en maak veilig ruimte vrij met één klik.
Open source, native, alleen voor macOS.

[English](README.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · **Nederlands** · [日本語](README.ja.md) · [简体中文](README.zh-Hans.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [Türkçe](README.tr.md)

*Deze vertaling kan achterlopen op de Engelse README.*

[![Download DMG](https://img.shields.io/badge/Download-Desahogo.dmg-9B72CB?style=for-the-badge&logo=apple&logoColor=white)](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)
[![Homebrew](https://img.shields.io/badge/brew-install-4285F4?style=for-the-badge&logo=homebrew&logoColor=white)](#homebrew)

[![CI](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml/badge.svg)](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml)
![macOS 11+](https://img.shields.io/badge/macOS-11%2B-131314)
![Apple Silicon & Intel](https://img.shields.io/badge/Apple%20Silicon%20%26%20Intel-universal-131314)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/License-MIT-D96570)](LICENSE)

<img src="desahogo_docs/screenshots/done.png" alt="Dashboard van Desahogo met het schijfgebruik per categorie" width="900"/>

</div>

## Waarom

Kleine SSD's raken snel vol, en de meeste ruimte gaat naar dingen die je nooit ziet: Docker-images, Xcode-builds,
simulators, `node_modules`, app-caches, logbestanden… Desahogo doorloopt **elk bestand op je opstartschijf**
(miljoenen bestanden in ongeveer 30 seconden), groepeert ze in categorieën en laat precies zien wat je ruimte opslokt.

## Functies

- **Scan van de hele schijf per categorie**: Programma's, Systeem, App-gegevens, Caches, Logbestanden, Ontwikkelaar, Downloads,
  Foto's, Video's, Audio, Documenten, Archieven en installers, Apparaatreservekopieën, Prullenmand en Overige.
- **Wat ertoe doet, gegroepeerd**: elke `.app`, cachemap, `node_modules`, Xcode-projectbuild of iPhone-backup
  verschijnt als één onderdeel met de werkelijke grootte en het aantal bestanden.
- **Grootste bestanden** op de hele schijf.
- **Snel opschonen**: één knop die alleen gegevens aanraakt die apps zelf opnieuw aanmaken (app-caches, logbestanden, Xcode-DerivedData,
  simulatorcaches, npm- en Gradle-caches). Je ziet de grootte van elk onderdeel voordat je bevestigt.
  [Wat er precies wordt opgeschoond](#wat-snel-opschonen-doet).
- **Verwijdert nooit achter je rug om**: alles gaat naar de **Prullenmand**, zodat je het kunt terugzetten. De
  Prullenmand legen is een aparte, expliciete handeling.
- **Beveiliging**: je thuismap, Documenten, Bureaublad, Bibliotheek, sleutelhangers en systeembestanden kunnen nooit vanuit de app naar de Prullenmand worden verplaatst.
- **Snel en licht**: gelijktijdige Go-scanner, veilig met symbolische koppelingen, telt harde koppelingen één keer en gebruikt de werkelijke
  (toegewezen) grootte op schijf. De app is ongeveer 7 MB.
- **Privé**: geen netwerktoegang, geen telemetrie, geen account.
- **Meer hulpmiddelen**: aanbevelingen (inclusief vergeten projecten en ontwikkeltools), ruimtekaart, geschiedenis,
  duplicaten, verwijderprogramma, automatisch opschonen, verplaatsen naar een externe schijf en meldingen in de menubalk. [Zie hieronder](#hulpmiddelen).
- **Opdrachtregel**: het commando `desahogo` scant, schoont op en geeft aanbevelingen vanuit Terminal.
  [Zie hieronder](#opdrachtregel).
- **Blijft op de achtergrond werken**: als je het venster sluit, blijft Desahogo actief in de menubalk, zonder
  symbool in het Dock, zodat meldingen en automatisch opschonen blijven werken. Stop met **Stop Desahogo** of ⌘Q, en schakel
  **Open bij inloggen** in om het verborgen in de menubalk te starten.
- **Spreekt jouw taal**: English, Español, Português (Brasil), Français, Deutsch, Italiano, Nederlands,
  日本語, 简体中文, 한국어, Русский en Türkçe, automatisch gekozen op basis van macOS en op elk moment te wijzigen.
  [Voeg de jouwe toe](CONTRIBUTING.md#add-a-language).
- **Gemaakt voor elk scherm**: native schermvullende weergave (groene knop of ⌃⌘F), dubbelklik op de bovenbalk om te zoomen en een
  indeling die meegroeit met het venster.

<div align="center">
<img src="desahogo_docs/screenshots/clean.png" alt="Venster voor snel opschonen" width="440"/>
<img src="desahogo_docs/screenshots/scanning.png" alt="Scan bezig" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/done-es.png" alt="Desahogo in het Spaans" width="880"/>
</div>

## Hulpmiddelen

Naast het overzicht heeft Desahogo een navigatiekolom met zes extra secties (⌘1–⌘7):

| Hulpmiddel | Wat het doet |
| --- | --- |
| **Aanbevelingen** | Vertelt je *wat je moet doen* en doet het met één klik via het officiële commando van elke tool: `docker system prune`, `brew cleanup`, `xcrun simctl delete unavailable`, oude Xcode-apparaatondersteuning en -archieven, Downloads die je in 90 dagen niet hebt geopend en grote bestanden die al 6 maanden niet zijn aangeraakt. Toont ook **lokale Time Machine-snapshots** en de vrij te maken ruimte die macOS in de Finder verbergt. Zie [wat het voor ontwikkelaars detecteert](#aanbevelingen-voor-ontwikkelaars). |
| **Ruimtekaart** | Een interactieve treemap van de hele schijf. Klik op een map om hem te openen, ga terug via het kruimelpad, toon een map of verplaats hem naar de Prullenmand. |
| **Geschiedenis** | Elke scan bewaart een kleine samenvatting en de vrije ruimte wordt in de loop van de tijd gemeten. Bekijk een grafiek van je vrije ruimte (7 dagen, 30 dagen, 90 dagen of alles) en *wat er is gegroeid* tussen twee scans, per map en per categorie: "Docker +3,2 GB deze week". |
| **Duplicaten** | Vindt identieke bestanden op grootte en daarna op hash. Houdt altijd minstens één kopie, markeert APFS-klonen (die minder ruimte vrijmaken) en laat je kiezen welke kopieën naar de Prullenmand gaan. |
| **Verwijderen** | Verwijdert een app samen met de restanten in `~/Library` (Application Support, Caches, Preferences, Containers…), exact gekoppeld via bundle-ID of naam. |
| **Menubalk en meldingen** | Vrije ruimte altijd zichtbaar in de menubalk, snelle acties en een melding wanneer je onder je drempel zakt (standaard 10 GB). |
| **Automatisch opschonen** | Kies in Instellingen welke veilige bronnen dagelijks, wekelijks of maandelijks worden opgeschoond: app-caches, logbestanden, Xcode-DerivedData, simulator-, npm- en Gradle-caches, pakketcaches, Slack-/Discord-/Spotify-caches, apparaatondersteuningsbestanden en afhankelijkheden van vergeten projecten. Alles gaat naar de **Prullenmand**, er worden nooit permanente acties uitgevoerd en een melding vertelt je hoeveel er is vrijgemaakt ("Desahogo heeft 3,2 GB vrijgemaakt"). |
| **Verplaats naar een externe schijf** | Voor grote bestanden die je wilt bewaren (video's, ISO's, iPhone-backups): kies een aangesloten schijf vanuit het Overzicht of de Ruimtekaart. Elk bestand wordt gekopieerd, teruggelezen en gecontroleerd met SHA-256; het origineel gaat pas naar de Prullenmand nadat de kopie is geverifieerd. |
| **Instellingen** | Meldingsdrempel, menubalkopties, actief blijven als het venster gesloten is, openen bij inloggen, taal en automatisch opschonen. |

**Veiligheid voorop:** verwijderde bestanden gaan altijd naar de Prullenmand. Acties die permanent verwijderen (Docker, Homebrew,
simulators, snapshots, Ollama-modellen) zijn gemarkeerd als *Permanent*, tonen het exacte commando dat wordt uitgevoerd en vereisen een expliciete
bevestiging. Commando's komen uit een vaste lijst van toegestane commando's; de interface verstuurt alleen een ID.

<div align="center">
<img src="desahogo_docs/screenshots/recommendations.png" alt="Aanbevelingen" width="440"/>
<img src="desahogo_docs/screenshots/map.png" alt="Ruimtekaart" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/duplicates.png" alt="Duplicaten" width="440"/>
<img src="desahogo_docs/screenshots/uninstaller.png" alt="Verwijderen" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/history.png" alt="Geschiedenis" width="440"/>
<img src="desahogo_docs/screenshots/move.png" alt="Verplaats naar een externe schijf" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/settings.png" alt="Instellingen met automatisch opschonen" width="440"/>
</div>

### Aanbevelingen voor ontwikkelaars

De aanbevelingen zoeken ook naar de ruimte die ontwikkeltools achterlaten:

| Aanbeveling | Wat het vindt | Hoe het opschoont |
| --- | --- | --- |
| **Vergeten projecten** | `node_modules`, `.venv`, `target` (Rust), `bin`/`obj` (.NET), `build`, `Pods` en `.gradle` in projecten die je al meer dan 90 dagen niet hebt aangeraakt | Prullenmand; `npm install`, `dotnet build` en dergelijke maken ze opnieuw aan |
| **iOS-simulatorruntimes** | Simulatorversies die Xcode heeft gedownload (elk 5–8 GB); de nieuwste per platform is standaard niet geselecteerd | `xcrun simctl runtime delete` (permanent) |
| **Android** | Emulators (standaard niet geselecteerd: ze bevatten je apps en gegevens) en SDK-systeemimages | Prullenmand |
| **AI-modellen** | Ollama- en LM Studio-modellen | `ollama rm` (permanent) of Prullenmand voor LM Studio |
| **Pakketcaches** | Downloads van pip, Cargo, NuGet en CocoaPods | Prullenmand |
| **conda** | Pakketcache | `conda clean --all` (permanent) |
| **App-caches** | Caches van Slack, Discord en Spotify, overgeslagen zolang de app open is | Prullenmand |

Klap een kaart uit om elk onderdeel te zien en te kiezen welke je wilt opschonen.

## Wat snel opschonen doet

Snel opschonen verplaatst de **inhoud** van deze mappen naar de Prullenmand. De mappen zelf blijven bestaan, en apps en
tools maken bij de volgende keer opnieuw aan wat ze nodig hebben:

| Locatie | Wat het bevat | Wat er daarna gebeurt |
| --- | --- | --- |
| `~/Library/Caches` | Tijdelijke bestanden van apps (browsers, Spotify, Homebrew…) | Apps maken ze opnieuw aan; de eerste keer openen kan iets trager zijn |
| `~/Library/Logs` | Oude diagnose- en crashlogbestanden | Niets: het is geschiedenis |
| `~/Library/Developer/Xcode/DerivedData` | Buildproducten van Xcode | Xcode bouwt het project de volgende keer opnieuw |
| `~/Library/Developer/CoreSimulator/Caches` | Caches van de iOS-simulator | Opnieuw aangemaakt wanneer de simulator opent |
| `~/.npm/_cacache` | Gedownloade npm-pakketten | npm downloadt ze opnieuw wanneer nodig |
| `~/.gradle/caches` | Gradle-afhankelijkheden en buildcaches | Gradle downloadt of bouwt ze opnieuw |

Voordat je bevestigt, zie je hoeveel elk onderdeel inneemt en kun je ze afzonderlijk uitschakelen. Het raakt nooit je
documenten, foto's, projecten, `node_modules` of geïnstalleerde apps aan.

Onderdelen die in gebruik zijn of door macOS worden beschermd, worden overgeslagen, en de app laat zien welke. **Belangrijk:** de
ruimte komt pas echt vrij wanneer je de Prullenmand leegmaakt. Desahogo biedt aan dit aan het eind te doen, met een aparte
bevestiging.

## Opdrachtregel

Het commando `desahogo` gebruikt dezelfde Go-kern als de app:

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

Elk commando is een proefrun tenzij je `--yes` meegeeft, en `--yes` verplaatst onderdelen alleen naar de **Prullenmand**.
Aanbevelingen die een commando uitvoeren of permanent verwijderen, worden nooit vanuit Terminal uitgevoerd: het exacte
commando wordt getoond zodat je het vanuit de app kunt uitvoeren, waar het kan worden bevestigd. Voeg `--json` toe voor
machineleesbare uitvoer. Het vraagt nooit iets en gebruikt nooit het netwerk. Afsluitcodes: `0` ok, `1` fout,
`2` gebruiksfout.

## Installatie

### Downloaden

1. Download **[Desahogo.dmg](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)**.
2. Open het bestand en sleep **Desahogo** naar **Apps**.
3. De eerste keer meldt macOS dat de ontwikkelaar niet kan worden geverifieerd (zie [waarom](#waarom-de-gatekeeper-waarschuwing)).
   Open **Systeeminstellingen → Privacy en beveiliging**, scrol omlaag en klik op **Open toch**.
   Of voer één keer uit in Terminal:

   ```bash
   xattr -dr com.apple.quarantine /Applications/Desahogo.app
   ```

### Homebrew

```bash
brew install --cask p0nd4/tap/desahogo
```

De cask verwijdert het quarantainekenmerk voor je, zodat de app zonder waarschuwing opent. Bijwerken:

```bash
brew update && brew upgrade --cask desahogo
```

### Geef volledige schijftoegang (aanbevolen)

macOS verbergt Mail, Berichten, Safari en andere beschermde mappen voor alle apps totdat je toestemming geeft.
Om echt alles te scannen: **Systeeminstellingen → Privacy en beveiliging → Volledige schijftoegang → schakel Desahogo in**,
en open de app daarna opnieuw. Desahogo toont een banner met een snelkoppeling wanneer de toestemming ontbreekt.

### Sta berichtgeving toe (voor meldingen)

Meldingen bij weinig ruimte en de samenvatting van automatisch opschonen zijn macOS-berichten. Omdat Desahogo niet
genotariseerd is, kan macOS ze stilletjes blokkeren. Open **Instellingen → Meldingen bij weinig ruimte → Open instellingen voor berichtgeving**
(of **Systeeminstellingen → Berichtgeving → Desahogo**) en schakel **Sta berichtgeving toe** in, en gebruik daarna **Stuur
testmelding** om het te controleren. Als macOS ze nog steeds weigert, laat Desahogo je dat weten in plaats van te doen alsof de melding is verstuurd.

### Waarom de Gatekeeper-waarschuwing?

Desahogo is gratis en open source en wordt verspreid zonder betaald Apple Developer-account, dus het is
**ad-hoc ondertekend maar niet genotariseerd**. De code die je uitvoert, is de code in deze repository, bij elke release gebouwd door
[GitHub Actions](.github/workflows/release.yml). Je kunt het altijd [zelf bouwen](#bouwen-vanaf-de-broncode).

## Bouwen vanaf de broncode

Vereisten: macOS 11+, Go 1.26+, Node 22+, Xcode Command Line Tools en de Wails-CLI.

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
git clone https://github.com/P0ND4/desahogo.git
cd desahogo/desahogo_app

wails dev                                  # run with hot reload
wails build -platform darwin/universal     # build/bin/Desahogo.app
```

Een DMG maken (vereist `brew install create-dmg`):

```bash
scripts/make-dmg.sh v0.1.0                 # dist/Desahogo.dmg
```

De opdrachtregeltool bouwen (alleen Go en de Xcode Command Line Tools, geen Node of Wails):

```bash
cd desahogo_app && go build -o desahogo ./cmd/desahogo   # ./desahogo help
scripts/make-cli.sh v0.1.0                 # dist/desahogo-cli-0.1.0-macos-universal.tar.gz (from the repo root)
```

De interface in een browser bekijken met demogegevens (geen Wails nodig):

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

## Architectuur

Clean / hexagonale architectuur: de bedrijfsregels doen geen I/O en zijn volledig gedekt door unittests.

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

## Een release publiceren

Push een tag en GitHub Actions bouwt de universele DMG en het tarball-archief van de opdrachtregeltool en publiceert de release:

```bash
git tag v0.1.0 && git push origin v0.1.0
```

Om de Homebrew-cask en de formule `desahogo-cli` automatisch bij te werken, maak je de repository `<owner>/homebrew-tap` aan (met minstens een
README op `main`), voeg je er een SSH-deploysleutel met schrijftoegang aan toe en sla je de privésleutel op als het secret
`HOMEBREW_TAP_DEPLOY_KEY` van deze repository.

## Wijzigingslogboek

Zie [CHANGELOG.md](CHANGELOG.md) voor wat er in elke versie is veranderd, of de
[releasepagina](https://github.com/P0ND4/desahogo/releases).

## Bijdragen

Bijdragen zijn welkom! Lees de **[richtlijnen voor bijdragen](CONTRIBUTING.md)** (in het Engels) voor installatie, architectuur,
tests en het pull-requestproces. `main` is beschermd: elke wijziging gaat via een pull request dat
de CI doorstaat en door de maintainer wordt goedgekeurd.

Laat de veiligheidsregels intact: Desahogo verwijdert nooit iets permanent zonder een expliciete handeling van de
gebruiker, en snel opschonen richt zich alleen op gegevens die zichzelf opnieuw aanmaken. Een beveiligingsprobleem gevonden? Meld het
[vertrouwelijk](https://github.com/P0ND4/desahogo/security/advisories/new).

## Licentie

[MIT](LICENSE). Het kleurenpalet is geïnspireerd op het Gemini-kleurverloop van Google. Desahogo is niet verbonden
aan Google of Apple.
