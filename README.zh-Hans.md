<div align="center">

<img src="desahogo_docs/assets/icon-256.png" width="128" alt="Desahogo 图标"/>

# Desahogo

**让你的 Mac 喘口气。**

按类别查看磁盘上的*所有内容*，一键安全释放空间。
开源、原生、仅限 macOS。

[English](README.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Nederlands](README.nl.md) · [日本語](README.ja.md) · **简体中文** · [한국어](README.ko.md) · [Русский](README.ru.md) · [Türkçe](README.tr.md)

*此翻译可能落后于英文版 README。*

[![Download DMG](https://img.shields.io/badge/Download-Desahogo.dmg-9B72CB?style=for-the-badge&logo=apple&logoColor=white)](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)
[![Homebrew](https://img.shields.io/badge/brew-install-4285F4?style=for-the-badge&logo=homebrew&logoColor=white)](#homebrew)

[![CI](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml/badge.svg)](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml)
![macOS 11+](https://img.shields.io/badge/macOS-11%2B-131314)
![Apple Silicon & Intel](https://img.shields.io/badge/Apple%20Silicon%20%26%20Intel-universal-131314)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/License-MIT-D96570)](LICENSE)

<img src="desahogo_docs/screenshots/done.png" alt="按类别显示磁盘用量的 Desahogo 面板" width="900"/>

</div>

## 为什么

小容量 SSD 很快就会被填满，而大部分空间都被你从未见过的东西占用：Docker 镜像、Xcode 构建产物、
模拟器、`node_modules`、应用缓存、日志… Desahogo 会遍历**启动磁盘上的每一个文件**
（约 30 秒处理数百万个文件），将它们归入各个类别，并准确显示是什么占用了你的空间。

## 功能

- **按类别扫描整个磁盘**：应用程序、系统、应用数据、缓存、日志、开发者、下载、
  照片、视频、音频、文稿、归档和安装器、设备备份、废纸篓和其他。
- **重要内容分组显示**：每个 `.app`、缓存文件夹、`node_modules`、Xcode 项目构建或 iPhone 备份
  都显示为一个条目，并附有真实大小和文件数。
- 整个磁盘上的**最大的文件**。
- **快速清理**：一个按钮，只处理 App 会自行重建的数据（应用缓存、日志、Xcode DerivedData、
  模拟器缓存、npm 和 Gradle 缓存）。确认前可以看到每一项的大小。
  [具体清理哪些内容](#快速清理做了什么)。
- **绝不背着你删除**：所有内容都会移到**废纸篓**，因此可以恢复。清倒
  废纸篓是一个单独的、明确的操作。
- **安全保护**：你的个人文件夹、文稿、桌面、资源库、钥匙串和系统文件永远无法从 App 中移到废纸篓。
- **快速轻巧**：并发的 Go 扫描器，对符号链接安全，硬链接只计算一次，并使用磁盘上的真实
  （已分配）大小。App 大约 7 MB。
- **注重隐私**：不访问网络，无遥测，无需账户。
- **更多工具**：建议（包括被遗忘的项目和开发者工具）、空间地图、历史记录、
  重复文件、卸载器、自动清理、移到外置驱动器以及菜单栏提醒。[见下文](#工具)。
- **命令行**：`desahogo` 命令可在终端中扫描、清理和提供建议。
  [见下文](#命令行)。
- **在后台持续运行**：关闭窗口后，Desahogo 会继续在菜单栏中运行，
  不显示程序坞图标，因此提醒和自动清理会继续工作。使用 **退出 Desahogo** 或 ⌘Q 退出；打开
  **登录时打开**，即可在菜单栏中隐藏启动。
- **说你的语言**：English、Español、Português (Brasil)、Français、Deutsch、Italiano、Nederlands、
  日本語、简体中文、한국어、Русский 和 Türkçe，根据 macOS 自动选择，并可随时切换。
  [添加你的语言](CONTRIBUTING.md#add-a-language)。
- **适配任何屏幕**：原生全屏（绿色按钮或 ⌃⌘F），双击顶部栏缩放窗口，布局随窗口扩展。

<div align="center">
<img src="desahogo_docs/screenshots/clean.png" alt="快速清理对话框" width="440"/>
<img src="desahogo_docs/screenshots/scanning.png" alt="正在扫描" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/done-es.png" alt="西班牙语版 Desahogo" width="880"/>
</div>

## 工具

除了概览之外，Desahogo 的边栏还有六个部分（⌘1–⌘7）：

| 工具 | 作用 |
| --- | --- |
| **清理建议** | 告诉你*该做什么*，并通过各工具的官方命令一键完成：`docker system prune`、`brew cleanup`、`xcrun simctl delete unavailable`、旧的 Xcode 设备支持文件和归档、90 天内未打开的下载项以及 6 个月未动过的大文件。还会列出**本地时间机器快照**以及 macOS 在访达中隐藏的可清除空间。参见[它为开发者检测哪些内容](#面向开发者的清理建议)。 |
| **空间地图** | 整个磁盘的交互式树状图。点按文件夹打开，沿路径导航返回，显示任意文件夹或将其移到废纸篓。 |
| **历史记录** | 每次扫描都会保存一个小摘要，并持续记录可用空间。查看可用空间图表（7 天、30 天、90 天或全部），以及两次扫描之间*增长了什么*，按文件夹和类别显示：“Docker 本周 +3.2 GB”。 |
| **重复文件** | 先按大小、再按哈希查找相同的文件。始终至少保留一个副本，标记 APFS 克隆（释放的空间较少），并让你选择哪些副本移到废纸篓。 |
| **卸载器** | 删除 App 及其在 `~/Library` 中的残留（Application Support、Caches、Preferences、Containers…），按 bundle ID 或名称精确匹配。 |
| **菜单栏与提醒** | 可用空间始终显示在菜单栏中，提供快捷操作，并在空间低于阈值（默认 10 GB）时发送通知。 |
| **自动清理** | 在设置中选择每天、每周或每月清理哪些安全来源：应用缓存、日志、Xcode DerivedData、模拟器、npm 和 Gradle 缓存、软件包缓存、Slack/Discord/Spotify 缓存、设备支持文件以及被遗忘项目的依赖项。所有内容都会移到**废纸篓**，从不执行永久性操作，并通过通知告诉你释放了多少空间（“Desahogo 已释放 3.2 GB”）。 |
| **移到外置驱动器** | 适用于你想保留的大文件（视频、ISO、iPhone 备份）：在概览或空间地图中选择已连接的磁盘。每个文件都会被复制、读回并用 SHA-256 校验；只有在副本校验通过后，原件才会移到废纸篓。 |
| **设置** | 提醒阈值、菜单栏选项、关闭窗口后继续运行、登录时打开、语言和自动清理。 |

**安全第一**：删除文件始终会移到废纸篓。永久删除的操作（Docker、Homebrew、
模拟器、快照、Ollama 模型）会标记为*永久*，显示将要运行的确切命令，并需要明确
确认。命令来自固定的允许列表；界面只发送一个 ID。

<div align="center">
<img src="desahogo_docs/screenshots/recommendations.png" alt="清理建议" width="440"/>
<img src="desahogo_docs/screenshots/map.png" alt="空间地图" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/duplicates.png" alt="重复文件" width="440"/>
<img src="desahogo_docs/screenshots/uninstaller.png" alt="卸载器" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/history.png" alt="历史记录" width="440"/>
<img src="desahogo_docs/screenshots/move.png" alt="移到外置驱动器" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/settings.png" alt="包含自动清理的设置" width="440"/>
</div>

### 面向开发者的清理建议

建议还会查找开发者工具遗留下来的空间：

| 建议 | 找到的内容 | 清理方式 |
| --- | --- | --- |
| **被遗忘的项目** | 超过 90 天未动过的项目中的 `node_modules`、`.venv`、`target`（Rust）、`bin`/`obj`（.NET）、`build`、`Pods` 和 `.gradle` | 废纸篓；`npm install`、`dotnet build` 等命令会重新生成它们 |
| **iOS 模拟器运行时** | Xcode 下载的模拟器版本（每个 5–8 GB）；每个平台的最新版本默认不选中 | `xcrun simctl runtime delete`（永久） |
| **Android** | 模拟器（默认不选中：其中包含你的 App 和数据）和 SDK 系统映像 | 废纸篓 |
| **AI 模型** | Ollama 和 LM Studio 模型 | `ollama rm`（永久），LM Studio 则移到废纸篓 |
| **软件包缓存** | pip、Cargo、NuGet 和 CocoaPods 的下载内容 | 废纸篓 |
| **conda** | 软件包缓存 | `conda clean --all`（永久） |
| **应用缓存** | Slack、Discord 和 Spotify 的缓存，App 打开时会跳过 | 废纸篓 |

展开任意卡片即可查看每个条目并选择要清理的内容。

## 快速清理做了什么

快速清理会将以下文件夹的**内容**移到废纸篓。文件夹本身会保留，App 和
工具会在下次运行时重新创建所需内容：

| 位置 | 内容 | 之后会怎样 |
| --- | --- | --- |
| `~/Library/Caches` | App 的临时文件（浏览器、Spotify、Homebrew…） | App 会重建它们；首次启动可能稍慢 |
| `~/Library/Logs` | 旧的诊断和崩溃日志 | 无影响：它们只是历史记录 |
| `~/Library/Developer/Xcode/DerivedData` | Xcode 构建产物 | Xcode 下次会重新构建项目 |
| `~/Library/Developer/CoreSimulator/Caches` | iOS 模拟器缓存 | 打开模拟器时重建 |
| `~/.npm/_cacache` | 已下载的 npm 软件包 | npm 需要时会重新下载 |
| `~/.gradle/caches` | Gradle 依赖项和构建缓存 | Gradle 会重新下载或构建 |

确认前，你可以看到每一项占用多少空间，并可关闭任意一项。它绝不会触及你的
文稿、照片、项目、`node_modules` 或已安装的 App。

正在使用或受 macOS 保护的条目会被跳过，App 会显示是哪些。**重要**：只有在清倒废纸篓后，
空间才会真正释放。Desahogo 会在最后提议执行此操作，并需要单独确认。

## 命令行

`desahogo` 命令与 App 使用相同的 Go 核心：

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

除非传入 `--yes`，否则每个命令都只是演练，而 `--yes` 也只会把条目移到**废纸篓**。
会运行命令或永久删除的建议绝不会从终端执行：会打印出其确切
命令，以便你在可以确认的 App 中运行。添加 `--json` 可获得机器可读的
输出。它从不提示，也从不使用网络。退出码：`0` 成功，`1` 错误，
`2` 用法错误。

## 安装

### 下载

1. 下载 **[Desahogo.dmg](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)**。
2. 打开它，将 **Desahogo** 拖到 **应用程序**。
3. 首次打开时，macOS 会提示无法验证开发者（参见[原因](#为什么会出现-gatekeeper-警告)）。
   打开 **系统设置 → 隐私与安全性**，向下滚动并点按 **仍要打开**。
   或者在终端中运行一次：

   ```bash
   xattr -dr com.apple.quarantine /Applications/Desahogo.app
   ```

### Homebrew

```bash
brew install --cask p0nd4/tap/desahogo
```

cask 会为你移除隔离属性，因此打开时不会出现警告。更新方法：

```bash
brew update && brew upgrade --cask desahogo
```

### 授予完全磁盘访问权限（推荐）

在你允许之前，macOS 会对所有 App 隐藏邮件、信息、Safari 和其他受保护的文件夹。
要扫描所有内容：**系统设置 → 隐私与安全性 → 完全磁盘访问权限 → 打开 Desahogo**，
然后重新打开 App。缺少权限时，Desahogo 会显示一个带快捷方式的横幅。

### 允许通知（用于提醒）

空间不足提醒和自动清理摘要都是 macOS 通知。由于 Desahogo 未经公证，
macOS 可能会静默阻止它们。打开 **设置 → 空间不足提醒 → 打开通知设置**
（或 **系统设置 → 通知 → Desahogo**），打开 **允许通知**，然后使用 **发送测试提醒** 进行检查。
如果 macOS 仍然拒绝，Desahogo 会告诉你，而不会假装提醒已发送。

### 为什么会出现 Gatekeeper 警告

Desahogo 免费开源，且没有使用付费的 Apple Developer 账户分发，因此它是
**临时签名（ad-hoc）但未经公证**的。你运行的代码就是本仓库中的代码，每次发布时由
[GitHub Actions](.github/workflows/release.yml) 构建。你随时可以[自行构建](#从源代码构建)。

## 从源代码构建

要求：macOS 11+、Go 1.26+、Node 22+、Xcode Command Line Tools 和 Wails CLI。

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
git clone https://github.com/P0ND4/desahogo.git
cd desahogo/desahogo_app

wails dev                                  # run with hot reload
wails build -platform darwin/universal     # build/bin/Desahogo.app
```

打包 DMG（需要 `brew install create-dmg`）：

```bash
scripts/make-dmg.sh v0.1.0                 # dist/Desahogo.dmg
```

构建命令行工具（只需要 Go 和 Xcode Command Line Tools，无需 Node 或 Wails）：

```bash
cd desahogo_app && go build -o desahogo ./cmd/desahogo   # ./desahogo help
scripts/make-cli.sh v0.1.0                 # dist/desahogo-cli-0.1.0-macos-universal.tar.gz (from the repo root)
```

使用演示数据在浏览器中预览界面（无需 Wails）：

```bash
cd desahogo_app/frontend && npm install && npm run dev
# open http://localhost:5173/?demo=done   (scenes: idle, scanning, done, clean, cleaned)
# add &section=recommendations|spaceMap|history|duplicates|uninstaller|settings to open a tool
```

## 测试

```bash
cd desahogo_app/frontend && npm test && npm run build   # frontend unit tests + typecheck
cd .. && go test -race ./...                             # Go tests (needs frontend/dist)
```

## 架构

整洁 / 六边形架构：业务规则不涉及 I/O，并完全由单元测试覆盖。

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

## 发布

推送一个标签后，GitHub Actions 会构建通用 DMG 和命令行工具的 tarball，并发布版本：

```bash
git tag v0.1.0 && git push origin v0.1.0
```

要自动更新 Homebrew cask 和 `desahogo-cli` formula，请创建仓库 `<owner>/homebrew-tap`（`main` 上至少要有一个
README），为其添加具有写入权限的 SSH 部署密钥，并将私钥保存为本仓库的
`HOMEBREW_TAP_DEPLOY_KEY` secret。

## 更新日志

查看 [CHANGELOG.md](CHANGELOG.md) 了解每个版本的变化，或访问
[发布页面](https://github.com/P0ND4/desahogo/releases)。

## 参与贡献

欢迎贡献！请阅读 **[贡献指南](CONTRIBUTING.md)**（英文），了解环境配置、架构、
测试和拉取请求流程。`main` 分支受保护：每项更改都要通过一个 CI 通过且经维护者批准的拉取请求。

请保持安全规则不变：未经用户明确操作，Desahogo 绝不会永久删除任何内容，
快速清理只针对会自行重建的数据。发现了安全问题？请
[私下报告](https://github.com/P0ND4/desahogo/security/advisories/new)。

## 许可证

[MIT](LICENSE)。配色方案的灵感来自 Google 的 Gemini 渐变。Desahogo 与 Google 和 Apple
无关联。
