<div align="center">

<img src="desahogo_docs/assets/icon-256.png" width="128" alt="Desahogo のアイコン"/>

# Desahogo

**Mac にゆとりを。**

ディスク上の*すべて*をカテゴリ別に表示し、ワンクリックで安全に空き容量を増やします。
オープンソース、ネイティブ、macOS 専用。

[English](README.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Nederlands](README.nl.md) · **日本語** · [简体中文](README.zh-Hans.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [Türkçe](README.tr.md)

*この翻訳は英語版の README より古い場合があります。*

[![Download DMG](https://img.shields.io/badge/Download-Desahogo.dmg-9B72CB?style=for-the-badge&logo=apple&logoColor=white)](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)
[![Homebrew](https://img.shields.io/badge/brew-install-4285F4?style=for-the-badge&logo=homebrew&logoColor=white)](#homebrew)

[![CI](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml/badge.svg)](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml)
![macOS 11+](https://img.shields.io/badge/macOS-11%2B-131314)
![Apple Silicon & Intel](https://img.shields.io/badge/Apple%20Silicon%20%26%20Intel-universal-131314)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/License-MIT-D96570)](LICENSE)

<img src="desahogo_docs/screenshots/done.png" alt="カテゴリ別のディスク使用量を表示する Desahogo のダッシュボード" width="900"/>

</div>

## 開発の理由

容量の小さい SSD はすぐにいっぱいになり、その大部分は普段目にしないものに使われています。Docker イメージ、Xcode のビルド、
シミュレータ、`node_modules`、アプリのキャッシュ、ログ…。Desahogo は**起動ディスク上のすべてのファイル**を調べ
(数百万ファイルを約 30 秒で)、カテゴリごとにまとめて、何が容量を使っているのかを正確に表示します。

## 機能

- **ディスク全体をカテゴリ別にスキャン**: アプリケーション、システム、アプリのデータ、キャッシュ、ログ、デベロッパ、ダウンロード、
  写真、ビデオ、オーディオ、書類、アーカイブとインストーラ、デバイスのバックアップ、ゴミ箱、その他。
- **重要なものをまとめて表示**: 各 `.app`、キャッシュフォルダ、`node_modules`、Xcode プロジェクトのビルド、iPhone のバックアップは
  それぞれ 1 つの項目として、実際のサイズとファイル数とともに表示されます。
- ディスク全体の**大きいファイル**。
- **クイッククリーン**: App が自動的に再作成するデータ(アプリのキャッシュ、ログ、Xcode の DerivedData、
  シミュレータのキャッシュ、npm と Gradle のキャッシュ)だけを扱うボタンです。確定する前にそれぞれのサイズを確認できます。
  [具体的に何を削除するか](#クイッククリーンの内容)。
- **勝手に削除しない**: すべて**ゴミ箱**に移動するので、元に戻せます。ゴミ箱を空にするのは
  別の明示的な操作です。
- **安全ガード**: ホームフォルダ、書類、デスクトップ、ライブラリ、キーチェーン、システムファイルは、App からゴミ箱に移動されることはありません。
- **高速で軽量**: 並行処理の Go スキャナで、シンボリックリンクに対して安全、ハードリンクは 1 回だけ数え、ディスク上の実際の
  (割り当て済み)サイズを使います。App のサイズは約 7 MB です。
- **プライバシー**: ネットワークアクセスなし、テレメトリなし、アカウント不要。
- **その他のツール**: おすすめ(放置されたプロジェクトや開発ツールを含む)、容量マップ、履歴、
  重複ファイル、アンインストーラ、自動クリーンアップ、外部ドライブへの移動、メニューバーの通知。[下記を参照](#ツール)。
- **コマンドライン**: `desahogo` コマンドでターミナルからスキャン、クリーンアップ、おすすめの確認ができます。
  [下記を参照](#コマンドライン)。
- **バックグラウンドで動作し続ける**: ウインドウを閉じても Desahogo はメニューバーで動作し続け、
  Dock にアイコンは表示されないため、通知と自動クリーンアップはそのまま機能します。終了するには **Desahogoを終了** または ⌘Q を使います。
  **ログイン時に開く** をオンにすると、メニューバーに隠れた状態で起動します。
- **あなたの言語で**: English、Español、Português (Brasil)、Français、Deutsch、Italiano、Nederlands、
  日本語、简体中文、한국어、Русский、Türkçe に対応し、macOS の設定から自動で選ばれ、いつでも切り替えられます。
  [あなたの言語を追加](CONTRIBUTING.md#add-a-language)。
- **どんな画面にも**: ネイティブのフルスクリーン(緑のボタンまたは ⌃⌘F)、上部のバーをダブルクリックして拡大、
  ウインドウに合わせて広がるレイアウト。

<div align="center">
<img src="desahogo_docs/screenshots/clean.png" alt="クイッククリーンのダイアログ" width="440"/>
<img src="desahogo_docs/screenshots/scanning.png" alt="スキャン中" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/done-es.png" alt="スペイン語の Desahogo" width="880"/>
</div>

## ツール

概要画面のほかに、Desahogo のサイドバーにはさらに 6 つのセクションがあります(⌘1–⌘7):

| ツール | 内容 |
| --- | --- |
| **おすすめ** | *何をすべきか*を示し、各ツールの公式コマンドを使ってワンクリックで実行します: `docker system prune`、`brew cleanup`、`xcrun simctl delete unavailable`、古い Xcode のデバイスサポートとアーカイブ、90 日間開いていないダウンロード、6 か月間触れていない大きなファイル。**ローカルのTime Machineスナップショット**や、macOS が Finder に表示しないパージ可能な領域も一覧表示します。[開発者向けに検出するもの](#開発者向けのおすすめ)を参照してください。 |
| **容量マップ** | ディスク全体のインタラクティブなツリーマップ。フォルダをクリックして開き、パンくずリストで戻り、任意のフォルダを表示またはゴミ箱に移動できます。 |
| **履歴** | スキャンごとに小さな概要を保存し、空き容量を継続的に記録します。空き容量のグラフ(7 日間、30 日間、90 日間、すべて)と、2 回のスキャン間で*何が増えたか*をフォルダ別・カテゴリ別に表示します: 「Docker 今週 +3.2 GB」。 |
| **重複ファイル** | サイズ、次にハッシュで同一のファイルを見つけます。常に少なくとも 1 つのコピーを残し、APFS クローン(解放される容量が少ない)を示し、どのコピーをゴミ箱に移動するかを選べます。 |
| **アンインストーラ** | App を `~/Library` 内の残りファイル(Application Support、Caches、Preferences、Containers…)とともに削除します。バンドル ID または名前で厳密に照合します。 |
| **メニューバーと通知** | 空き容量を常にメニューバーに表示し、クイックアクションを提供し、しきい値(デフォルトは 10 GB)を下回ると通知します。 |
| **自動クリーンアップ** | 設定で、毎日・毎週・毎月クリーンアップする安全な対象を選びます: アプリのキャッシュ、ログ、Xcode の DerivedData、シミュレータ・npm・Gradle のキャッシュ、パッケージのキャッシュ、Slack/Discord/Spotify のキャッシュ、デバイスサポートファイル、放置されたプロジェクトの依存関係。すべて**ゴミ箱**に移動し、完全に削除する操作は決して実行せず、解放した容量を通知でお知らせします(「Desahogoが3.2 GBを解放しました」)。 |
| **外部ドライブに移動** | 残しておきたい大きなファイル(ビデオ、ISO、iPhone のバックアップ)向け: 概要画面または容量マップから接続中のドライブを選びます。各ファイルはコピーされ、読み戻されて SHA-256 で検証されます。元のファイルは、コピーが検証された後にのみゴミ箱に移動します。 |
| **設定** | 通知のしきい値、メニューバーのオプション、ウインドウを閉じても動作し続ける、ログイン時に開く、言語、自動クリーンアップ。 |

**安全第一:** ファイルの削除は常にゴミ箱を経由します。完全に削除する操作(Docker、Homebrew、
シミュレータ、スナップショット、Ollama モデル)には*完全に削除*のラベルが付き、実行される正確なコマンドが表示され、明示的な
確認が必要です。コマンドは固定の許可リストから選ばれ、インターフェイスは ID だけを送信します。

<div align="center">
<img src="desahogo_docs/screenshots/recommendations.png" alt="おすすめ" width="440"/>
<img src="desahogo_docs/screenshots/map.png" alt="容量マップ" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/duplicates.png" alt="重複ファイル" width="440"/>
<img src="desahogo_docs/screenshots/uninstaller.png" alt="アンインストーラ" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/history.png" alt="履歴" width="440"/>
<img src="desahogo_docs/screenshots/move.png" alt="外部ドライブに移動" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/settings.png" alt="自動クリーンアップを含む設定" width="440"/>
</div>

### 開発者向けのおすすめ

おすすめでは、開発ツールが残した領域も探します:

| おすすめ | 検出するもの | クリーンアップ方法 |
| --- | --- | --- |
| **放置されたプロジェクト** | 90 日以上触れていないプロジェクト内の `node_modules`、`.venv`、`target`(Rust)、`bin`/`obj`(.NET)、`build`、`Pods`、`.gradle` | ゴミ箱。`npm install`、`dotnet build` などで再作成できます |
| **iOSシミュレータのランタイム** | Xcode がダウンロードしたシミュレータのバージョン(各 5–8 GB)。各プラットフォームの最新版は最初は選択されていません | `xcrun simctl runtime delete`(完全に削除) |
| **Android** | エミュレータ(App とデータが含まれるため、デフォルトでは選択されていません)と SDK のシステムイメージ | ゴミ箱 |
| **AI モデル** | Ollama と LM Studio のモデル | `ollama rm`(完全に削除)、LM Studio はゴミ箱 |
| **パッケージのキャッシュ** | pip、Cargo、NuGet、CocoaPods のダウンロード | ゴミ箱 |
| **conda** | パッケージのキャッシュ | `conda clean --all`(完全に削除) |
| **アプリのキャッシュ** | Slack、Discord、Spotify のキャッシュ。App が開いている間はスキップされます | ゴミ箱 |

各カードを展開すると、項目ごとに確認して、クリーンアップするものを選べます。

## クイッククリーンの内容

クイッククリーンは、以下のフォルダの**中身**をゴミ箱に移動します。フォルダ自体は残り、App や
ツールは次回の実行時に必要なものを再作成します:

| 場所 | 内容 | その後どうなるか |
| --- | --- | --- |
| `~/Library/Caches` | App の一時ファイル(ブラウザ、Spotify、Homebrew…) | App が再作成します。最初の起動は少し遅くなることがあります |
| `~/Library/Logs` | 古い診断ログとクラッシュログ | 何も起きません。履歴にすぎません |
| `~/Library/Developer/Xcode/DerivedData` | Xcode のビルド成果物 | 次回 Xcode がプロジェクトを再ビルドします |
| `~/Library/Developer/CoreSimulator/Caches` | iOS シミュレータのキャッシュ | シミュレータを開くと再作成されます |
| `~/.npm/_cacache` | ダウンロード済みの npm パッケージ | 必要に応じて npm が再ダウンロードします |
| `~/.gradle/caches` | Gradle の依存関係とビルドキャッシュ | Gradle が再ダウンロードまたは再ビルドします |

確定する前に、それぞれのサイズを確認し、任意の項目をオフにできます。書類、写真、プロジェクト、
`node_modules`、インストール済みの App には決して触れません。

使用中の項目や macOS が保護している項目はスキップされ、App にどれがスキップされたかが表示されます。**重要:**
容量が実際に解放されるのはゴミ箱を空にしたときです。Desahogo は最後に、別の確認を経てゴミ箱を空にすることを提案します。

## コマンドライン

`desahogo` コマンドは App と同じ Go のコアを使います:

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

`--yes` を指定しない限り、すべてのコマンドはドライランです。また `--yes` は項目を**ゴミ箱**に移動するだけです。
コマンドを実行したり完全に削除したりするおすすめは、ターミナルからは決して実行されません。正確な
コマンドが表示されるので、確認ができる App から実行してください。`--json` を付けると機械可読な
出力になります。確認を求めることはなく、ネットワークも使いません。終了コード: `0` 正常、`1` エラー、
`2` 使い方の誤り。

## インストール

### ダウンロード

1. **[Desahogo.dmg](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)** をダウンロードします。
2. 開いて **Desahogo** を **アプリケーション** にドラッグします。
3. 初回は、macOS が開発元を検証できないと表示します([理由](#gatekeeper-の警告が出る理由)を参照)。
   **システム設定 → プライバシーとセキュリティ** を開き、下にスクロールして **このまま開く** をクリックします。
   または、ターミナルで一度だけ次を実行します:

   ```bash
   xattr -dr com.apple.quarantine /Applications/Desahogo.app
   ```

### Homebrew

```bash
brew install --cask p0nd4/tap/desahogo
```

cask が検疫属性を自動的に取り除くので、警告なしで開きます。アップデートするには:

```bash
brew update && brew upgrade --cask desahogo
```

### フルディスクアクセスを許可する(推奨)

macOS は、許可するまでメール、メッセージ、Safari などの保護されたフォルダをすべての App から隠しています。
すべてを漏れなくスキャンするには: **システム設定 → プライバシーとセキュリティ → フルディスクアクセス → Desahogo をオン** にして、
App を開き直します。権限がない場合、Desahogo はショートカット付きのバナーを表示します。

### 通知を許可する(アラート用)

空き容量不足のアラートと自動クリーンアップの概要は macOS の通知です。Desahogo は公証されていないため、
macOS が通知を何も言わずにブロックすることがあります。**設定 → 空き容量不足の通知 → 通知設定を開く**
(または **システム設定 → 通知 → Desahogo**)を開いて **通知を許可** をオンにし、**テスト通知を送信** で確認してください。
それでも macOS が拒否する場合、Desahogo はアラートを送信したふりをせず、そのことを伝えます。

### Gatekeeper の警告が出る理由

Desahogo は無料のオープンソースで、有料の Apple Developer アカウントなしで配布されているため、
**アドホック署名されていますが公証されていません**。実行するコードはこのリポジトリのコードで、リリースごとに
[GitHub Actions](.github/workflows/release.yml) によってビルドされます。いつでも[自分でビルド](#ソースからビルド)できます。

## ソースからビルド

必要なもの: macOS 11 以降、Go 1.26 以降、Node 22 以降、Xcode Command Line Tools、Wails CLI。

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
git clone https://github.com/P0ND4/desahogo.git
cd desahogo/desahogo_app

wails dev                                  # run with hot reload
wails build -platform darwin/universal     # build/bin/Desahogo.app
```

DMG を作成する(`brew install create-dmg` が必要):

```bash
scripts/make-dmg.sh v0.1.0                 # dist/Desahogo.dmg
```

コマンドラインツールをビルドする(Go と Xcode Command Line Tools のみ。Node や Wails は不要):

```bash
cd desahogo_app && go build -o desahogo ./cmd/desahogo   # ./desahogo help
scripts/make-cli.sh v0.1.0                 # dist/desahogo-cli-0.1.0-macos-universal.tar.gz (from the repo root)
```

デモデータを使ってブラウザで UI をプレビューする(Wails 不要):

```bash
cd desahogo_app/frontend && npm install && npm run dev
# open http://localhost:5173/?demo=done   (scenes: idle, scanning, done, clean, cleaned)
# add &section=recommendations|spaceMap|history|duplicates|uninstaller|settings to open a tool
```

## テスト

```bash
cd desahogo_app/frontend && npm test && npm run build   # frontend unit tests + typecheck
cd .. && go test -race ./...                             # Go tests (needs frontend/dist)
```

## アーキテクチャ

クリーン / ヘキサゴナルアーキテクチャ: ビジネスルールは I/O を持たず、ユニットテストで完全にカバーされています。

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

## リリース

タグをプッシュすると、GitHub Actions がユニバーサル DMG とコマンドラインツールの tarball をビルドし、リリースを公開します:

```bash
git tag v0.1.0 && git push origin v0.1.0
```

Homebrew の cask と `desahogo-cli` フォーミュラを自動的に更新するには、リポジトリ `<owner>/homebrew-tap` を作成し(`main` に少なくとも
README が必要)、書き込み権限のある SSH デプロイキーを追加して、その秘密鍵をこのリポジトリの
`HOMEBREW_TAP_DEPLOY_KEY` シークレットとして保存します。

## 変更履歴

各バージョンの変更点は [CHANGELOG.md](CHANGELOG.md) または
[リリースページ](https://github.com/P0ND4/desahogo/releases)をご覧ください。

## コントリビュート

コントリビューションを歓迎します!セットアップ、アーキテクチャ、テスト、プルリクエストの手順については **[コントリビューションガイド](CONTRIBUTING.md)**(英語)をお読みください。
`main` は保護されています。すべての変更は、CI に合格しメンテナが承認したプルリクエストを経由します。

安全ルールはそのまま守ってください: Desahogo はユーザーの明示的な操作なしに何かを完全に削除することはなく、
クイッククリーンは自動的に再作成されるデータだけを対象にします。セキュリティ上の問題を見つけた場合は、
[非公開で](https://github.com/P0ND4/desahogo/security/advisories/new)報告してください。

## ライセンス

[MIT](LICENSE)。カラーパレットは Google の Gemini グラデーションから着想を得ています。Desahogo は Google および Apple と
提携していません。
