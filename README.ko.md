<div align="center">

<img src="desahogo_docs/assets/icon-256.png" width="128" alt="Desahogo 아이콘"/>

# Desahogo

**Mac에 숨 쉴 공간을 주세요.**

디스크에 있는 *모든 것*을 카테고리별로 보고, 클릭 한 번으로 안전하게 공간을 확보하세요.
오픈 소스, 네이티브, macOS 전용입니다.

[English](README.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Nederlands](README.nl.md) · [日本語](README.ja.md) · [简体中文](README.zh-Hans.md) · **한국어** · [Русский](README.ru.md) · [Türkçe](README.tr.md)

*이 번역은 영어 README보다 최신이 아닐 수 있습니다.*

[![Download DMG](https://img.shields.io/badge/Download-Desahogo.dmg-9B72CB?style=for-the-badge&logo=apple&logoColor=white)](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)
[![Homebrew](https://img.shields.io/badge/brew-install-4285F4?style=for-the-badge&logo=homebrew&logoColor=white)](#homebrew)

[![CI](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml/badge.svg)](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml)
![macOS 11+](https://img.shields.io/badge/macOS-11%2B-131314)
![Apple Silicon & Intel](https://img.shields.io/badge/Apple%20Silicon%20%26%20Intel-universal-131314)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/License-MIT-D96570)](LICENSE)

<img src="desahogo_docs/screenshots/done.png" alt="카테고리별 디스크 사용량을 보여 주는 Desahogo 대시보드" width="900"/>

</div>

## 왜 만들었나요

작은 SSD는 금방 가득 차고, 공간의 대부분은 평소에 보이지 않는 것들이 차지합니다: Docker 이미지, Xcode 빌드,
시뮬레이터, `node_modules`, 앱 캐시, 로그… Desahogo는 **시동 디스크의 모든 파일**을 살펴보고
(약 30초 만에 수백만 개의 파일), 카테고리별로 묶어 무엇이 공간을 차지하는지 정확히 보여 줍니다.

## 기능

- **카테고리별 전체 디스크 스캔**: 응용 프로그램, 시스템, 앱 데이터, 캐시, 로그, 개발자, 다운로드,
  사진, 비디오, 오디오, 문서, 아카이브 및 설치 프로그램, 기기 백업, 휴지통, 기타.
- **중요한 것을 묶어서**: 각 `.app`, 캐시 폴더, `node_modules`, Xcode 프로젝트 빌드, iPhone 백업은
  실제 크기와 파일 수와 함께 하나의 항목으로 표시됩니다.
- 전체 디스크에서 **가장 큰 파일**.
- **빠른 정리**: 앱이 스스로 다시 만드는 데이터(앱 캐시, 로그, Xcode DerivedData,
  시뮬레이터 캐시, npm 및 Gradle 캐시)만 다루는 버튼 하나. 확인하기 전에 각 항목의 크기를 볼 수 있습니다.
  [정확히 무엇을 정리하는지](#빠른-정리가-하는-일).
- **몰래 삭제하지 않음**: 모든 항목은 **휴지통**으로 이동하므로 복원할 수 있습니다. 휴지통 비우기는
  별도의 명시적인 작업입니다.
- **안전 장치**: 홈 폴더, 문서, 데스크탑, 라이브러리, 키체인, 시스템 파일은 앱에서 절대 휴지통으로 이동할 수 없습니다.
- **빠르고 가벼움**: 동시 처리 Go 스캐너, 심볼릭 링크에 안전, 하드 링크는 한 번만 계산하며 디스크의 실제
  (할당된) 크기를 사용합니다. 앱 크기는 약 7MB입니다.
- **개인 정보 보호**: 네트워크 접근 없음, 원격 측정 없음, 계정 없음.
- **더 많은 도구**: 추천(방치된 프로젝트와 개발자 도구 포함), 공간 맵, 기록,
  중복 파일, 앱 제거, 자동 정리, 외장 드라이브로 이동, 메뉴 막대 알림. [아래 참조](#도구).
- **명령줄**: `desahogo` 명령으로 터미널에서 스캔, 정리, 추천을 할 수 있습니다.
  [아래 참조](#명령줄).
- **백그라운드에서 계속 작동**: 윈도우를 닫아도 Desahogo는 메뉴 막대에서 계속 실행되며
  Dock 아이콘이 표시되지 않으므로 알림과 자동 정리가 계속 작동합니다. **Desahogo 종료** 또는 ⌘Q로 종료하고,
  **로그인 시 열기**를 켜면 메뉴 막대에 숨겨진 상태로 시작됩니다.
- **사용자의 언어로**: English, Español, Português (Brasil), Français, Deutsch, Italiano, Nederlands,
  日本語, 简体中文, 한국어, Русский, Türkçe를 지원하며, macOS 설정에 따라 자동으로 선택되고 언제든지 바꿀 수 있습니다.
  [언어 추가하기](CONTRIBUTING.md#add-a-language).
- **모든 화면에 맞게**: 네이티브 전체 화면(초록색 버튼 또는 ⌃⌘F), 상단 막대를 이중 클릭하여 확대,
  윈도우에 맞춰 커지는 레이아웃.

<div align="center">
<img src="desahogo_docs/screenshots/clean.png" alt="빠른 정리 대화상자" width="440"/>
<img src="desahogo_docs/screenshots/scanning.png" alt="스캔 진행 중" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/done-es.png" alt="스페인어로 표시된 Desahogo" width="880"/>
</div>

## 도구

개요 외에도 Desahogo의 사이드바에는 여섯 개의 섹션이 더 있습니다(⌘1–⌘7):

| 도구 | 하는 일 |
| --- | --- |
| **추천** | *무엇을 해야 하는지* 알려 주고 각 도구의 공식 명령으로 클릭 한 번에 실행합니다: `docker system prune`, `brew cleanup`, `xcrun simctl delete unavailable`, 오래된 Xcode 기기 지원 파일과 아카이브, 90일 동안 열지 않은 다운로드 항목, 6개월 동안 건드리지 않은 큰 파일. **로컬 Time Machine 스냅샷**과 macOS가 Finder에서 숨기는 제거 가능한 공간도 보여 줍니다. [개발자를 위해 감지하는 항목](#개발자를-위한-추천)을 참조하세요. |
| **공간 맵** | 전체 디스크의 대화형 트리맵입니다. 폴더를 클릭해 열고, 경로 표시로 돌아가고, 아무 폴더나 보거나 휴지통으로 이동할 수 있습니다. |
| **기록** | 스캔할 때마다 작은 요약을 저장하고, 사용 가능한 공간을 시간에 따라 기록합니다. 사용 가능한 공간 차트(7일, 30일, 90일 또는 전체)와 두 스캔 사이에 *무엇이 늘었는지*를 폴더별, 카테고리별로 보여 줍니다: "Docker 이번 주 +3.2GB". |
| **중복 파일** | 크기로, 그다음 해시로 동일한 파일을 찾습니다. 항상 최소한 하나의 사본은 남기고, APFS 복제본(확보되는 공간이 더 적음)을 표시하며, 어떤 사본을 휴지통으로 보낼지 선택할 수 있습니다. |
| **앱 제거** | 앱과 함께 `~/Library`에 남은 파일(Application Support, Caches, Preferences, Containers…)을 번들 ID나 이름으로 정확히 찾아 제거합니다. |
| **메뉴 막대 및 알림** | 사용 가능한 공간을 항상 메뉴 막대에 표시하고, 빠른 작업을 제공하며, 임계값(기본값 10GB) 아래로 내려가면 알림을 보냅니다. |
| **자동 정리** | 설정에서 매일, 매주 또는 매월 정리할 안전한 항목을 선택합니다: 앱 캐시, 로그, Xcode DerivedData, 시뮬레이터·npm·Gradle 캐시, 패키지 캐시, Slack/Discord/Spotify 캐시, 기기 지원 파일, 방치된 프로젝트 종속성. 모든 항목은 **휴지통**으로 이동하고, 영구적인 작업은 절대 실행하지 않으며, 알림으로 확보한 공간을 알려 줍니다("Desahogo가 3.2GB를 확보했습니다"). |
| **외장 드라이브로 이동** | 보관하고 싶은 큰 파일(비디오, ISO, iPhone 백업)을 위한 기능: 개요나 공간 맵에서 연결된 드라이브를 선택하세요. 각 파일은 복사되고, 다시 읽혀 SHA-256으로 검증됩니다. 원본은 사본이 검증된 후에만 휴지통으로 이동합니다. |
| **설정** | 알림 임계값, 메뉴 막대 옵션, 윈도우를 닫아도 계속 실행, 로그인 시 열기, 언어, 자동 정리. |

**안전이 우선입니다:** 파일 제거는 항상 휴지통을 거칩니다. 영구적으로 삭제하는 작업(Docker, Homebrew,
시뮬레이터, 스냅샷, Ollama 모델)은 *영구* 레이블이 붙고, 실행될 정확한 명령을 보여 주며, 명시적인
확인이 필요합니다. 명령은 고정된 허용 목록에서만 나오며, 인터페이스는 ID만 보냅니다.

<div align="center">
<img src="desahogo_docs/screenshots/recommendations.png" alt="추천" width="440"/>
<img src="desahogo_docs/screenshots/map.png" alt="공간 맵" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/duplicates.png" alt="중복 파일" width="440"/>
<img src="desahogo_docs/screenshots/uninstaller.png" alt="앱 제거" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/history.png" alt="기록" width="440"/>
<img src="desahogo_docs/screenshots/move.png" alt="외장 드라이브로 이동" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/settings.png" alt="자동 정리가 포함된 설정" width="440"/>
</div>

### 개발자를 위한 추천

추천은 개발자 도구가 남긴 공간도 찾아 줍니다:

| 추천 | 찾는 항목 | 정리 방법 |
| --- | --- | --- |
| **방치된 프로젝트** | 90일 넘게 건드리지 않은 프로젝트 안의 `node_modules`, `.venv`, `target`(Rust), `bin`/`obj`(.NET), `build`, `Pods`, `.gradle` | 휴지통. `npm install`, `dotnet build` 등으로 다시 만들 수 있습니다 |
| **iOS 시뮬레이터 런타임** | Xcode가 다운로드한 시뮬레이터 버전(각 5–8GB). 각 플랫폼의 최신 버전은 처음에 선택되지 않습니다 | `xcrun simctl runtime delete`(영구) |
| **Android** | 에뮬레이터(앱과 데이터가 들어 있으므로 기본적으로 선택되지 않음)와 SDK 시스템 이미지 | 휴지통 |
| **AI 모델** | Ollama 및 LM Studio 모델 | `ollama rm`(영구), LM Studio는 휴지통 |
| **패키지 캐시** | pip, Cargo, NuGet, CocoaPods 다운로드 | 휴지통 |
| **conda** | 패키지 캐시 | `conda clean --all`(영구) |
| **앱 캐시** | Slack, Discord, Spotify 캐시. 앱이 열려 있는 동안에는 건너뜁니다 | 휴지통 |

카드를 펼치면 각 항목을 보고 정리할 항목을 고를 수 있습니다.

## 빠른 정리가 하는 일

빠른 정리는 다음 폴더의 **내용**을 휴지통으로 이동합니다. 폴더 자체는 그대로 남고, 앱과
도구는 다음에 실행될 때 필요한 것을 다시 만듭니다:

| 위치 | 내용 | 그다음에 일어나는 일 |
| --- | --- | --- |
| `~/Library/Caches` | 앱의 임시 파일(브라우저, Spotify, Homebrew…) | 앱이 다시 만듭니다. 첫 실행이 조금 느릴 수 있습니다 |
| `~/Library/Logs` | 오래된 진단 및 충돌 로그 | 아무 일도 없습니다. 기록일 뿐입니다 |
| `~/Library/Developer/Xcode/DerivedData` | Xcode 빌드 결과물 | 다음번에 Xcode가 프로젝트를 다시 빌드합니다 |
| `~/Library/Developer/CoreSimulator/Caches` | iOS 시뮬레이터 캐시 | 시뮬레이터를 열면 다시 만들어집니다 |
| `~/.npm/_cacache` | 다운로드한 npm 패키지 | 필요할 때 npm이 다시 다운로드합니다 |
| `~/.gradle/caches` | Gradle 종속성 및 빌드 캐시 | Gradle이 다시 다운로드하거나 빌드합니다 |

확인하기 전에 각 항목이 차지하는 공간을 보고 원하는 항목을 끌 수 있습니다. 문서, 사진, 프로젝트,
`node_modules`, 설치된 앱은 절대 건드리지 않습니다.

사용 중이거나 macOS가 보호하는 항목은 건너뛰며, 앱에서 어떤 항목인지 보여 줍니다. **중요:** 공간은
휴지통을 비워야 실제로 확보됩니다. Desahogo는 마지막에 별도의 확인을 거쳐 휴지통을 비울 것을 제안합니다.

## 명령줄

`desahogo` 명령은 앱과 같은 Go 코어를 사용합니다:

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

`--yes`를 전달하지 않으면 모든 명령은 시험 실행이며, `--yes`도 항목을 **휴지통**으로 이동할 뿐입니다.
명령을 실행하거나 영구적으로 삭제하는 추천은 터미널에서 절대 실행되지 않습니다. 정확한
명령이 출력되므로, 확인할 수 있는 앱에서 실행하세요. 기계가 읽을 수 있는 출력을 원하면 `--json`을 추가하세요.
확인을 묻지 않으며 네트워크를 사용하지 않습니다. 종료 코드: `0` 정상, `1` 오류,
`2` 사용법 오류.

## 설치

### 다운로드

1. **[Desahogo.dmg](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)** 파일을 다운로드합니다.
2. 파일을 열고 **Desahogo**를 **응용 프로그램**으로 드래그합니다.
3. 처음 열 때 macOS가 개발자를 확인할 수 없다고 표시합니다([이유](#gatekeeper-경고가-표시되는-이유) 참조).
   **시스템 설정 → 개인정보 보호 및 보안**을 열고 아래로 스크롤한 다음 **그래도 열기**를 클릭하세요.
   또는 터미널에서 한 번 실행하세요:

   ```bash
   xattr -dr com.apple.quarantine /Applications/Desahogo.app
   ```

### Homebrew

```bash
brew install --cask p0nd4/tap/desahogo
```

cask가 격리 속성을 대신 제거하므로 경고 없이 열립니다. 업데이트하려면:

```bash
brew update && brew upgrade --cask desahogo
```

### 전체 디스크 접근 권한 부여하기(권장)

macOS는 허용하기 전까지 Mail, 메시지, Safari 및 기타 보호된 폴더를 모든 앱에서 숨깁니다.
모든 것을 빠짐없이 스캔하려면: **시스템 설정 → 개인정보 보호 및 보안 → 전체 디스크 접근 권한 → Desahogo 켜기**를 한 다음
앱을 다시 여세요. 권한이 없으면 Desahogo가 바로 가기가 있는 배너를 표시합니다.

### 알림 허용하기(알림 기능용)

저장 공간 부족 알림과 자동 정리 요약은 macOS 알림입니다. Desahogo는 공증되지 않았기 때문에
macOS가 알림을 조용히 차단할 수 있습니다. **설정 → 저장 공간 부족 알림 → 알림 설정 열기**
(또는 **시스템 설정 → 알림 → Desahogo**)를 열고 **알림 허용**을 켠 다음, **테스트 알림 보내기**로 확인하세요.
그래도 macOS가 거부하면 Desahogo는 알림을 보낸 척하지 않고 그 사실을 알려 줍니다.

### Gatekeeper 경고가 표시되는 이유

Desahogo는 무료 오픈 소스이며 유료 Apple Developer 계정 없이 배포되므로
**애드혹 서명은 되어 있지만 공증되지는 않았습니다**. 실행하는 코드는 이 저장소의 코드이며, 릴리스마다
[GitHub Actions](.github/workflows/release.yml)가 빌드합니다. 언제든지 [직접 빌드](#소스에서-빌드하기)할 수 있습니다.

## 소스에서 빌드하기

요구 사항: macOS 11 이상, Go 1.26 이상, Node 22 이상, Xcode Command Line Tools, Wails CLI.

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
git clone https://github.com/P0ND4/desahogo.git
cd desahogo/desahogo_app

wails dev                                  # run with hot reload
wails build -platform darwin/universal     # build/bin/Desahogo.app
```

DMG 패키지 만들기(`brew install create-dmg` 필요):

```bash
scripts/make-dmg.sh v0.1.0                 # dist/Desahogo.dmg
```

명령줄 도구 빌드하기(Go와 Xcode Command Line Tools만 필요, Node나 Wails는 필요 없음):

```bash
cd desahogo_app && go build -o desahogo ./cmd/desahogo   # ./desahogo help
scripts/make-cli.sh v0.1.0                 # dist/desahogo-cli-0.1.0-macos-universal.tar.gz (from the repo root)
```

데모 데이터로 브라우저에서 UI 미리 보기(Wails 필요 없음):

```bash
cd desahogo_app/frontend && npm install && npm run dev
# open http://localhost:5173/?demo=done   (scenes: idle, scanning, done, clean, cleaned)
# add &section=recommendations|spaceMap|history|duplicates|uninstaller|settings to open a tool
```

## 테스트

```bash
cd desahogo_app/frontend && npm test && npm run build   # frontend unit tests + typecheck
cd .. && go test -race ./...                             # Go tests (needs frontend/dist)
```

## 아키텍처

클린 / 헥사고날 아키텍처: 비즈니스 규칙은 I/O가 없으며 단위 테스트로 완전히 검증됩니다.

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

## 릴리스

태그를 푸시하면 GitHub Actions가 유니버설 DMG와 명령줄 도구 tarball을 빌드하고 릴리스를 게시합니다:

```bash
git tag v0.1.0 && git push origin v0.1.0
```

Homebrew cask와 `desahogo-cli` formula를 자동으로 업데이트하려면 저장소 `<owner>/homebrew-tap`을 만들고(`main`에 최소한
README가 있어야 함), 쓰기 권한이 있는 SSH 배포 키를 추가한 다음, 개인 키를 이 저장소의
`HOMEBREW_TAP_DEPLOY_KEY` 시크릿으로 저장하세요.

## 변경 로그

각 버전의 변경 사항은 [CHANGELOG.md](CHANGELOG.md) 또는
[릴리스 페이지](https://github.com/P0ND4/desahogo/releases)에서 확인하세요.

## 기여하기

기여를 환영합니다! 설정, 아키텍처, 테스트, 풀 리퀘스트 절차는 **[기여 가이드](CONTRIBUTING.md)**(영어)를 읽어 보세요.
`main`은 보호되어 있습니다: 모든 변경 사항은 CI를 통과하고 메인테이너가 승인한 풀 리퀘스트를 거칩니다.

안전 규칙은 그대로 지켜 주세요: Desahogo는 사용자의 명시적인 작업 없이 어떤 것도 영구적으로 삭제하지 않으며,
빠른 정리는 스스로 다시 만들어지는 데이터만 대상으로 합니다. 보안 문제를 발견하셨나요?
[비공개로](https://github.com/P0ND4/desahogo/security/advisories/new) 신고해 주세요.

## 라이선스

[MIT](LICENSE). 색상 팔레트는 Google의 Gemini 그라데이션에서 영감을 받았습니다. Desahogo는 Google 또는 Apple과
제휴 관계가 없습니다.
