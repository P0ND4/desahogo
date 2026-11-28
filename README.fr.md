<div align="center">

<img src="desahogo_docs/assets/icon-256.png" width="128" alt="Icône de Desahogo"/>

# Desahogo

**Donnez de l’air à votre Mac.**

Voyez *tout* ce que contient votre disque, classé par catégorie, et libérez de l’espace en toute sécurité d’un seul clic.
Open source, natif, uniquement pour macOS.

[English](README.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · **Français** · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Nederlands](README.nl.md) · [日本語](README.ja.md) · [简体中文](README.zh-Hans.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [Türkçe](README.tr.md)

*Cette traduction peut être en retard sur le README en anglais.*

[![Download DMG](https://img.shields.io/badge/Download-Desahogo.dmg-9B72CB?style=for-the-badge&logo=apple&logoColor=white)](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)
[![Homebrew](https://img.shields.io/badge/brew-install-4285F4?style=for-the-badge&logo=homebrew&logoColor=white)](#homebrew)

[![CI](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml/badge.svg)](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml)
![macOS 11+](https://img.shields.io/badge/macOS-11%2B-131314)
![Apple Silicon & Intel](https://img.shields.io/badge/Apple%20Silicon%20%26%20Intel-universal-131314)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/License-MIT-D96570)](LICENSE)

<img src="desahogo_docs/screenshots/done.png" alt="Tableau de bord de Desahogo montrant l’utilisation du disque par catégorie" width="900"/>

</div>

## Pourquoi

Les petits SSD se remplissent vite, et l’essentiel de l’espace part dans des choses que vous ne voyez jamais : images Docker, compilations Xcode,
simulateurs, `node_modules`, caches d’apps, journaux… Desahogo parcourt **chaque fichier de votre disque de démarrage**
(des millions de fichiers en une trentaine de secondes), les regroupe par catégorie et montre exactement ce qui occupe votre espace.

## Fonctionnalités

- **Analyse de tout le disque par catégorie** : Applications, Système, Données des apps, Caches, Journaux, Développeur, Téléchargements,
  Photos, Vidéos, Audio, Documents, Archives et installeurs, Sauvegardes d’appareils, Corbeille et Autres.
- **L’essentiel, regroupé** : chaque `.app`, dossier de cache, `node_modules`, compilation de projet Xcode ou sauvegarde d’iPhone
  apparaît comme un seul élément avec sa taille réelle et son nombre de fichiers.
- **Plus gros fichiers** de tout le disque.
- **Nettoyage rapide** : un bouton qui ne touche qu’aux données que les apps reconstruisent d’elles-mêmes (caches d’apps, journaux, DerivedData
  de Xcode, caches du simulateur, caches npm et Gradle). Vous voyez la taille de chacune avant de confirmer.
  [Ce qu’il nettoie exactement](#ce-que-fait-le-nettoyage-rapide).
- **Ne supprime jamais dans votre dos** : tout part à la **Corbeille**, vous pouvez donc tout restaurer. Vider la
  Corbeille est une action distincte et explicite.
- **Garde-fou** : votre dossier personnel, Documents, Bureau, Bibliothèque, trousseaux et fichiers système ne peuvent jamais être placés dans la Corbeille depuis l’app.
- **Rapide et léger** : analyseur Go concurrent, sûr face aux liens symboliques, compte les liens physiques une seule fois et utilise la taille réelle
  (allouée) sur le disque. L’app pèse environ 7 Mo.
- **Respect de la vie privée** : aucun accès au réseau, aucune télémétrie, aucun compte.
- **Plus d’outils** : recommandations (y compris les projets oubliés et les outils de développement), carte de l’espace, historique,
  doublons, désinstallateur, nettoyage automatique, déplacement vers un disque externe et alertes dans la barre des menus. [Voir plus bas](#outils).
- **Ligne de commande** : la commande `desahogo` analyse, nettoie et recommande depuis le Terminal.
  [Voir plus bas](#ligne-de-commande).
- **Continue de fonctionner en arrière-plan** : fermer la fenêtre laisse Desahogo actif dans la barre des menus, sans
  icône dans le Dock, pour que les alertes et le nettoyage automatique continuent de fonctionner. Quittez avec **Quitter Desahogo** ou ⌘Q, et activez
  **Ouvrir à l’ouverture de session** pour le lancer masqué dans la barre des menus.
- **Parle votre langue** : English, Español, Português (Brasil), Français, Deutsch, Italiano, Nederlands,
  日本語, 简体中文, 한국어, Русский et Türkçe, choisie automatiquement selon macOS et modifiable à tout moment.
  [Ajoutez la vôtre](CONTRIBUTING.md#add-a-language).
- **Pensé pour tous les écrans** : plein écran natif (bouton vert ou ⌃⌘F), double-clic sur la barre supérieure pour agrandir, et une
  mise en page qui s’adapte à la fenêtre.

<div align="center">
<img src="desahogo_docs/screenshots/clean.png" alt="Fenêtre du nettoyage rapide" width="440"/>
<img src="desahogo_docs/screenshots/scanning.png" alt="Analyse en cours" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/done-es.png" alt="Desahogo en espagnol" width="880"/>
</div>

## Outils

Au-delà de la vue d’ensemble, Desahogo dispose d’une barre latérale avec six sections supplémentaires (⌘1–⌘7) :

| Outil | Ce qu’il fait |
| --- | --- |
| **Recommandations** | Vous dit *quoi faire* et le fait d’un clic avec la commande officielle de chaque outil : `docker system prune`, `brew cleanup`, `xcrun simctl delete unavailable`, anciens fichiers de prise en charge d’appareils et archives Xcode, Téléchargements que vous n’avez pas ouverts depuis 90 jours et gros fichiers inutilisés depuis 6 mois. Affiche aussi les **instantanés locaux de Time Machine** et l’espace purgeable que macOS masque dans le Finder. Voir [ce qu’il détecte pour les développeurs](#recommandations-pour-les-développeurs). |
| **Carte de l’espace** | Une carte proportionnelle (treemap) interactive de tout le disque. Cliquez sur un dossier pour l’ouvrir, revenez avec le fil d’Ariane, affichez ou placez n’importe quel dossier dans la Corbeille. |
| **Historique** | Chaque analyse enregistre un petit résumé, et l’espace libre est mesuré au fil du temps. Visualisez un graphique de votre espace libre (7 jours, 30 jours, 90 jours ou tout) et *ce qui a grossi* entre deux analyses, par dossier et par catégorie : « Docker +3,2 Go cette semaine ». |
| **Doublons** | Trouve les fichiers identiques par taille, puis par empreinte (hash). Garde toujours au moins une copie, signale les clones APFS (qui libèrent moins d’espace) et vous laisse choisir quelles copies partent à la Corbeille. |
| **Désinstallation** | Supprime une app avec ses restes dans `~/Library` (Application Support, Caches, Preferences, Containers…), identifiés exactement par bundle id ou par nom. |
| **Barre des menus et alertes** | L’espace libre toujours visible dans la barre des menus, des actions rapides et une notification quand vous passez sous votre seuil (10 Go par défaut). |
| **Nettoyage automatique** | Dans les Réglages, choisissez quelles sources sûres nettoyer chaque jour, chaque semaine ou chaque mois : caches d’apps, journaux, DerivedData de Xcode, caches du simulateur, npm et Gradle, caches de paquets, caches de Slack/Discord/Spotify, fichiers de prise en charge d’appareils et dépendances de projets oubliés. Tout part à la **Corbeille**, aucune action définitive n’est jamais exécutée, et une notification vous indique combien d’espace a été libéré (« Desahogo a libéré 3,2 Go »). |
| **Déplacer vers un disque externe** | Pour les gros fichiers que vous voulez garder (vidéos, ISO, sauvegardes d’iPhone) : choisissez un disque connecté depuis la Vue d’ensemble ou la Carte de l’espace. Chaque fichier est copié, relu et vérifié avec SHA-256 ; l’original ne part à la Corbeille qu’une fois sa copie vérifiée. |
| **Réglages** | Seuil d’alerte, options de la barre des menus, rester actif quand la fenêtre est fermée, ouverture à l’ouverture de session, langue et nettoyage automatique. |

**La sécurité avant tout :** les suppressions de fichiers passent toujours par la Corbeille. Les actions qui suppriment définitivement (Docker, Homebrew,
simulateurs, instantanés, modèles Ollama) portent la mention *Définitif*, affichent la commande exacte qui sera exécutée et demandent une
confirmation explicite. Les commandes proviennent d’une liste fixe ; l’interface n’envoie qu’un identifiant.

<div align="center">
<img src="desahogo_docs/screenshots/recommendations.png" alt="Recommandations" width="440"/>
<img src="desahogo_docs/screenshots/map.png" alt="Carte de l’espace" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/duplicates.png" alt="Doublons" width="440"/>
<img src="desahogo_docs/screenshots/uninstaller.png" alt="Désinstallation" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/history.png" alt="Historique" width="440"/>
<img src="desahogo_docs/screenshots/move.png" alt="Déplacer vers un disque externe" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/settings.png" alt="Réglages avec le nettoyage automatique" width="440"/>
</div>

### Recommandations pour les développeurs

Les recommandations recherchent aussi l’espace laissé par les outils de développement :

| Recommandation | Ce qu’elle trouve | Comment elle nettoie |
| --- | --- | --- |
| **Projets oubliés** | `node_modules`, `.venv`, `target` (Rust), `bin`/`obj` (.NET), `build`, `Pods` et `.gradle` dans des projets que vous n’avez pas touchés depuis plus de 90 jours | Corbeille ; `npm install`, `dotnet build` et consorts les reconstruisent |
| **Runtimes du simulateur iOS** | Versions du simulateur téléchargées par Xcode (5–8 Go chacune) ; la plus récente de chaque plateforme est désélectionnée par défaut | `xcrun simctl runtime delete` (définitif) |
| **Android** | Émulateurs (désélectionnés par défaut : ils contiennent vos apps et vos données) et images système du SDK | Corbeille |
| **Modèles d’IA** | Modèles Ollama et LM Studio | `ollama rm` (définitif) ou Corbeille pour LM Studio |
| **Caches de paquets** | Téléchargements de pip, Cargo, NuGet et CocoaPods | Corbeille |
| **conda** | Cache de paquets | `conda clean --all` (définitif) |
| **Caches des apps** | Caches de Slack, Discord et Spotify, ignorés tant que l’app est ouverte | Corbeille |

Développez n’importe quelle carte pour voir chaque élément et choisir lesquels nettoyer.

## Ce que fait le nettoyage rapide

Le nettoyage rapide place le **contenu** de ces dossiers dans la Corbeille. Les dossiers eux-mêmes restent, et les apps et
outils recréent ce dont ils ont besoin à leur prochaine exécution :

| Emplacement | Contenu | Ce qui se passe ensuite |
| --- | --- | --- |
| `~/Library/Caches` | Fichiers temporaires des apps (navigateurs, Spotify, Homebrew…) | Les apps les reconstruisent ; le premier lancement peut être un peu plus lent |
| `~/Library/Logs` | Anciens journaux de diagnostic et de plantage | Rien : c’est de l’historique |
| `~/Library/Developer/Xcode/DerivedData` | Produits de compilation de Xcode | Xcode recompile le projet la prochaine fois |
| `~/Library/Developer/CoreSimulator/Caches` | Caches du simulateur iOS | Reconstruits à l’ouverture du simulateur |
| `~/.npm/_cacache` | Paquets npm téléchargés | npm les télécharge à nouveau si nécessaire |
| `~/.gradle/caches` | Dépendances et caches de compilation de Gradle | Gradle les télécharge ou les recompile |

Avant de confirmer, vous voyez combien chacun occupe et pouvez désactiver ceux que vous voulez. Il ne touche jamais à vos
documents, photos, projets, `node_modules` ni à vos apps installées.

Les éléments en cours d’utilisation ou protégés par macOS sont ignorés, et l’app indique lesquels. **Important :**
l’espace n’est réellement libéré que lorsque vous videz la Corbeille. Desahogo propose de le faire à la fin, avec une
confirmation distincte.

## Ligne de commande

La commande `desahogo` réutilise le même cœur Go que l’app :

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

Chaque commande est une simulation tant que vous ne passez pas `--yes`, et `--yes` ne fait jamais que placer des éléments dans la **Corbeille**.
Les recommandations qui exécutent une commande ou suppriment définitivement ne sont jamais exécutées depuis le Terminal : leur
commande exacte est affichée pour que vous l’exécutiez depuis l’app, où elle peut être confirmée. Ajoutez `--json` pour une
sortie lisible par machine. Elle ne pose jamais de question et n’utilise jamais le réseau. Codes de sortie : `0` OK, `1` erreur,
`2` erreur d’utilisation.

## Installation

### Téléchargement

1. Téléchargez **[Desahogo.dmg](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)**.
2. Ouvrez-le et faites glisser **Desahogo** dans **Applications**.
3. La première fois, macOS indiquera qu’il ne peut pas vérifier le développeur (voir [pourquoi](#pourquoi-cet-avertissement-de-gatekeeper-)).
   Ouvrez **Réglages Système → Confidentialité et sécurité**, faites défiler vers le bas et cliquez sur **Ouvrir quand même**.
   Ou exécutez une fois dans Terminal :

   ```bash
   xattr -dr com.apple.quarantine /Applications/Desahogo.app
   ```

### Homebrew

```bash
brew install --cask p0nd4/tap/desahogo
```

Le cask retire l’attribut de quarantaine pour vous, l’app s’ouvre donc sans avertissement. Pour mettre à jour :

```bash
brew update && brew upgrade --cask desahogo
```

### Accordez l’accès complet au disque (recommandé)

macOS masque Mail, Messages, Safari et d’autres dossiers protégés à toutes les apps tant que vous ne l’autorisez pas.
Pour tout analyser sans exception : **Réglages Système → Confidentialité et sécurité → Accès complet au disque → activez Desahogo**,
puis rouvrez l’app. Desahogo affiche une bannière avec un raccourci lorsque l’autorisation manque.

### Autorisez les notifications (pour les alertes)

Les alertes d’espace faible et le résumé du nettoyage automatique sont des notifications macOS. Comme Desahogo n’est pas
notarié, macOS peut les bloquer sans prévenir. Ouvrez **Réglages → Alertes d’espace faible → Ouvrir les réglages des notifications**
(ou **Réglages Système → Notifications → Desahogo**), activez **Autoriser les notifications**, puis utilisez **Envoyer une alerte
de test** pour vérifier. Si macOS refuse encore, Desahogo vous le dit au lieu de faire comme si l’alerte avait été envoyée.

### Pourquoi cet avertissement de Gatekeeper ?

Desahogo est gratuit et open source et il est distribué sans compte Apple Developer payant ; il est donc
**signé ad hoc mais pas notarié**. Le code que vous exécutez est celui de ce dépôt, compilé par
[GitHub Actions](.github/workflows/release.yml) à chaque version. Vous pouvez toujours [le compiler vous-même](#compiler-depuis-les-sources).

## Compiler depuis les sources

Prérequis : macOS 11+, Go 1.26+, Node 22+, Xcode Command Line Tools et la CLI Wails.

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
git clone https://github.com/P0ND4/desahogo.git
cd desahogo/desahogo_app

wails dev                                  # run with hot reload
wails build -platform darwin/universal     # build/bin/Desahogo.app
```

Créer un DMG (nécessite `brew install create-dmg`) :

```bash
scripts/make-dmg.sh v0.1.0                 # dist/Desahogo.dmg
```

Compiler l’outil en ligne de commande (Go et les Xcode Command Line Tools uniquement, sans Node ni Wails) :

```bash
cd desahogo_app && go build -o desahogo ./cmd/desahogo   # ./desahogo help
scripts/make-cli.sh v0.1.0                 # dist/desahogo-cli-0.1.0-macos-universal.tar.gz (from the repo root)
```

Prévisualiser l’interface dans un navigateur avec des données de démonstration (sans Wails) :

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

Architecture propre / hexagonale : les règles métier n’effectuent aucune entrée/sortie et sont entièrement couvertes par des tests unitaires.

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

## Publier une version

Poussez un tag et GitHub Actions compile le DMG universel et l’archive de l’outil en ligne de commande, puis publie la version :

```bash
git tag v0.1.0 && git push origin v0.1.0
```

Pour mettre à jour automatiquement le cask Homebrew et la formule `desahogo-cli`, créez le dépôt `<owner>/homebrew-tap` (avec au moins un
README sur `main`), ajoutez-y une clé de déploiement SSH avec accès en écriture et enregistrez la clé privée comme secret
`HOMEBREW_TAP_DEPLOY_KEY` de ce dépôt.

## Journal des modifications

Consultez [CHANGELOG.md](CHANGELOG.md) pour savoir ce qui a changé dans chaque version, ou la
[page des versions](https://github.com/P0ND4/desahogo/releases).

## Contribuer

Les contributions sont les bienvenues ! Lisez le **[guide de contribution](CONTRIBUTING.md)** (en anglais) pour la configuration, l’architecture,
les tests et le processus de pull request. `main` est protégée : chaque modification passe par une pull request qui
réussit la CI et est approuvée par le mainteneur.

Merci de préserver les règles de sécurité : Desahogo ne supprime jamais rien définitivement sans une action explicite de
l’utilisateur, et le nettoyage rapide ne cible que des données qui se reconstruisent d’elles-mêmes. Vous avez trouvé un problème de sécurité ? Signalez-le
[en privé](https://github.com/P0ND4/desahogo/security/advisories/new).

## Licence

[MIT](LICENSE). La palette de couleurs s’inspire du dégradé Gemini de Google. Desahogo n’est pas affilié
à Google ni à Apple.
