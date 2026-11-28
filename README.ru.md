<div align="center">

<img src="desahogo_docs/assets/icon-256.png" width="128" alt="Значок Desahogo"/>

# Desahogo

**Дайте своему Mac вздохнуть свободно.**

Смотрите *всё*, что есть на диске, по категориям и безопасно освобождайте место одним нажатием.
Открытый исходный код, нативное приложение, только для macOS.

[English](README.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Nederlands](README.nl.md) · [日本語](README.ja.md) · [简体中文](README.zh-Hans.md) · [한국어](README.ko.md) · **Русский** · [Türkçe](README.tr.md)

*Этот перевод может отставать от README на английском языке.*

[![Download DMG](https://img.shields.io/badge/Download-Desahogo.dmg-9B72CB?style=for-the-badge&logo=apple&logoColor=white)](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)
[![Homebrew](https://img.shields.io/badge/brew-install-4285F4?style=for-the-badge&logo=homebrew&logoColor=white)](#homebrew)

[![CI](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml/badge.svg)](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml)
![macOS 11+](https://img.shields.io/badge/macOS-11%2B-131314)
![Apple Silicon & Intel](https://img.shields.io/badge/Apple%20Silicon%20%26%20Intel-universal-131314)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/License-MIT-D96570)](LICENSE)

<img src="desahogo_docs/screenshots/done.png" alt="Панель Desahogo с использованием диска по категориям" width="900"/>

</div>

## Зачем

Небольшие SSD быстро заполняются, и большая часть места уходит на то, чего вы никогда не видите: образы Docker, сборки Xcode,
симуляторы, `node_modules`, кэши приложений, журналы… Desahogo обходит **каждый файл на загрузочном диске**
(миллионы файлов примерно за 30 секунд), распределяет их по категориям и точно показывает, что занимает место.

## Возможности

- **Сканирование всего диска по категориям**: Программы, Система, Данные приложений, Кэши, Журналы, Разработка, Загрузки,
  Фото, Видео, Аудио, Документы, Архивы и установщики, Резервные копии устройств, Корзина и Другое.
- **Главное — в группах**: каждое `.app`, папка кэша, `node_modules`, сборка проекта Xcode или резервная копия iPhone
  отображается как один элемент с реальным размером и количеством файлов.
- **Самые большие файлы** на всём диске.
- **Быстрая очистка**: одна кнопка, которая затрагивает только данные, которые приложения создают заново сами (кэши приложений, журналы, DerivedData
  Xcode, кэши симулятора, кэши npm и Gradle). Перед подтверждением вы видите размер каждого пункта.
  [Что именно очищается](#что-делает-быстрая-очистка).
- **Никогда не удаляет за вашей спиной**: всё попадает в **Корзину**, поэтому всё можно восстановить. Очистка
  Корзины — отдельное явное действие.
- **Защита**: вашу папку пользователя, Документы, Рабочий стол, Библиотеку, связки ключей и системные файлы невозможно переместить в Корзину из приложения.
- **Быстро и легко**: параллельный сканер на Go, безопасная работа с символическими ссылками, жёсткие ссылки учитываются один раз, используется реальный
  (выделенный) размер на диске. Приложение весит около 7 МБ.
- **Конфиденциально**: без доступа к сети, без телеметрии, без учётной записи.
- **Другие инструменты**: рекомендации (включая забытые проекты и инструменты разработчика), карта диска, история,
  дубликаты, деинсталлятор, автоматическая очистка, перемещение на внешний диск и оповещения в строке меню. [Подробнее ниже](#инструменты).
- **Командная строка**: команда `desahogo` сканирует, очищает и даёт рекомендации прямо в Терминале.
  [Подробнее ниже](#командная-строка).
- **Продолжает работать в фоне**: после закрытия окна Desahogo продолжает работать в строке меню, без
  значка в Dock, поэтому оповещения и автоматическая очистка продолжают работать. Выйти можно через **Завершить Desahogo** или ⌘Q, а включив
  **Открывать при входе**, вы запустите его скрытым в строке меню.
- **Говорит на вашем языке**: English, Español, Português (Brasil), Français, Deutsch, Italiano, Nederlands,
  日本語, 简体中文, 한국어, Русский и Türkçe; язык выбирается автоматически по настройкам macOS и меняется в любой момент.
  [Добавьте свой](CONTRIBUTING.md#add-a-language).
- **Для любого экрана**: нативный полноэкранный режим (зелёная кнопка или ⌃⌘F), двойное нажатие на верхнюю панель для увеличения и
  макет, который растёт вместе с окном.

<div align="center">
<img src="desahogo_docs/screenshots/clean.png" alt="Окно быстрой очистки" width="440"/>
<img src="desahogo_docs/screenshots/scanning.png" alt="Идёт сканирование" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/done-es.png" alt="Desahogo на испанском языке" width="880"/>
</div>

## Инструменты

Помимо обзора, в боковом меню Desahogo есть ещё шесть разделов (⌘1–⌘7):

| Инструмент | Что делает |
| --- | --- |
| **Рекомендации** | Подсказывают, *что сделать*, и выполняют это одним нажатием с помощью официальной команды каждого инструмента: `docker system prune`, `brew cleanup`, `xcrun simctl delete unavailable`, старые файлы поддержки устройств и архивы Xcode, Загрузки, которые вы не открывали 90 дней, и большие файлы, не тронутые 6 месяцев. Также показывают **локальные снимки Time Machine** и очищаемое пространство, которое macOS скрывает в Finder. См. [что обнаруживается для разработчиков](#рекомендации-для-разработчиков). |
| **Карта диска** | Интерактивная древовидная карта всего диска. Нажмите на папку, чтобы открыть её, вернитесь по цепочке навигации, покажите любую папку или переместите её в Корзину. |
| **История** | Каждое сканирование сохраняет небольшую сводку, а свободное место измеряется с течением времени. Смотрите график свободного места (7 дней, 30 дней, 90 дней или всё время) и *что выросло* между двумя сканированиями, по папкам и категориям: «Docker +3,2 ГБ за эту неделю». |
| **Дубликаты** | Находит одинаковые файлы сначала по размеру, затем по хешу. Всегда сохраняет хотя бы одну копию, отмечает клоны APFS (они освобождают меньше места) и позволяет выбрать, какие копии отправить в Корзину. |
| **Деинсталлятор** | Удаляет приложение вместе с его остатками в `~/Library` (Application Support, Caches, Preferences, Containers…), точно сопоставляя их по bundle id или имени. |
| **Строка меню и оповещения** | Свободное место всегда видно в строке меню, быстрые действия и уведомление, когда места становится меньше порога (по умолчанию 10 ГБ). |
| **Автоматическая очистка** | В Настройках выберите, какие безопасные источники очищать ежедневно, еженедельно или ежемесячно: кэши приложений, журналы, DerivedData Xcode, кэши симулятора, npm и Gradle, кэши пакетов, кэши Slack/Discord/Spotify, файлы поддержки устройств и зависимости забытых проектов. Всё попадает в **Корзину**, безвозвратные действия никогда не выполняются, а уведомление сообщает, сколько места освобождено («Desahogo освободил 3,2 ГБ»). |
| **Перемещение на внешний диск** | Для больших файлов, которые вы хотите сохранить (видео, ISO, резервные копии iPhone): выберите подключённый диск в Обзоре или на Карте диска. Каждый файл копируется, считывается обратно и проверяется по SHA-256; оригинал отправляется в Корзину только после проверки копии. |
| **Настройки** | Порог оповещения, параметры строки меню, работа после закрытия окна, открытие при входе, язык и автоматическая очистка. |

**Безопасность прежде всего:** удаляемые файлы всегда попадают в Корзину. Действия, удаляющие безвозвратно (Docker, Homebrew,
симуляторы, снимки, модели Ollama), помечены как *Безвозвратно*, показывают точную команду, которая будет выполнена, и требуют явного
подтверждения. Команды берутся из фиксированного списка разрешённых; интерфейс отправляет только идентификатор.

<div align="center">
<img src="desahogo_docs/screenshots/recommendations.png" alt="Рекомендации" width="440"/>
<img src="desahogo_docs/screenshots/map.png" alt="Карта диска" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/duplicates.png" alt="Дубликаты" width="440"/>
<img src="desahogo_docs/screenshots/uninstaller.png" alt="Деинсталлятор" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/history.png" alt="История" width="440"/>
<img src="desahogo_docs/screenshots/move.png" alt="Перемещение на внешний диск" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/settings.png" alt="Настройки с автоматической очисткой" width="440"/>
</div>

### Рекомендации для разработчиков

Рекомендации также ищут место, которое оставляют инструменты разработчика:

| Рекомендация | Что находит | Как очищает |
| --- | --- | --- |
| **Забытые проекты** | `node_modules`, `.venv`, `target` (Rust), `bin`/`obj` (.NET), `build`, `Pods` и `.gradle` в проектах, которые вы не трогали больше 90 дней | Корзина; `npm install`, `dotnet build` и подобные команды создают их заново |
| **Среды выполнения симулятора iOS** | Версии симулятора, загруженные Xcode (5–8 ГБ каждая); самая новая для каждой платформы по умолчанию не выбрана | `xcrun simctl runtime delete` (безвозвратно) |
| **Android** | Эмуляторы (по умолчанию не выбраны: в них ваши приложения и данные) и системные образы SDK | Корзина |
| **Модели ИИ** | Модели Ollama и LM Studio | `ollama rm` (безвозвратно) или Корзина для LM Studio |
| **Кэши пакетов** | Загрузки pip, Cargo, NuGet и CocoaPods | Корзина |
| **conda** | Кэш пакетов | `conda clean --all` (безвозвратно) |
| **Кэши приложений** | Кэши Slack, Discord и Spotify; пропускаются, пока приложение открыто | Корзина |

Разверните любую карточку, чтобы увидеть каждый элемент и выбрать, что очистить.

## Что делает быстрая очистка

Быстрая очистка перемещает в Корзину **содержимое** этих папок. Сами папки остаются, а приложения и
инструменты при следующем запуске создают заново всё, что им нужно:

| Расположение | Что содержит | Что будет дальше |
| --- | --- | --- |
| `~/Library/Caches` | Временные файлы приложений (браузеры, Spotify, Homebrew…) | Приложения создадут их заново; первый запуск может быть немного медленнее |
| `~/Library/Logs` | Старые журналы диагностики и сбоев | Ничего: это просто история |
| `~/Library/Developer/Xcode/DerivedData` | Результаты сборки Xcode | Xcode пересоберёт проект в следующий раз |
| `~/Library/Developer/CoreSimulator/Caches` | Кэши симулятора iOS | Создаются заново при открытии симулятора |
| `~/.npm/_cacache` | Загруженные пакеты npm | npm загрузит их снова при необходимости |
| `~/.gradle/caches` | Зависимости и кэши сборки Gradle | Gradle загрузит или соберёт их снова |

Перед подтверждением вы видите, сколько занимает каждая папка, и можете отключить любую из них. Ваши
документы, фото, проекты, `node_modules` и установленные приложения никогда не затрагиваются.

Элементы, которые используются или защищены macOS, пропускаются, и приложение показывает, какие именно. **Важно:**
место по-настоящему освобождается, когда вы очищаете Корзину. В конце Desahogo предлагает сделать это с отдельным
подтверждением.

## Командная строка

Команда `desahogo` использует то же ядро на Go, что и приложение:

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

Любая команда выполняется в пробном режиме, если не указан `--yes`, а `--yes` только перемещает элементы в **Корзину**.
Рекомендации, которые запускают команду или удаляют безвозвратно, никогда не выполняются из Терминала: выводится их точная
команда, чтобы вы могли запустить её из приложения, где её можно подтвердить. Добавьте `--json` для
машиночитаемого вывода. Программа никогда ничего не спрашивает и не использует сеть. Коды выхода: `0` успех, `1` ошибка,
`2` ошибка использования.

## Установка

### Загрузка

1. Загрузите **[Desahogo.dmg](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)**.
2. Откройте его и перетащите **Desahogo** в **Программы**.
3. При первом запуске macOS сообщит, что не может проверить разработчика (см. [почему](#почему-появляется-предупреждение-gatekeeper)).
   Откройте **Системные настройки → Конфиденциальность и безопасность**, прокрутите вниз и нажмите **Все равно открыть**.
   Или выполните один раз в Терминале:

   ```bash
   xattr -dr com.apple.quarantine /Applications/Desahogo.app
   ```

### Homebrew

```bash
brew install --cask p0nd4/tap/desahogo
```

Cask снимает признак карантина за вас, поэтому приложение открывается без предупреждения. Чтобы обновить:

```bash
brew update && brew upgrade --cask desahogo
```

### Предоставьте полный доступ к диску (рекомендуется)

macOS скрывает Почту, Сообщения, Safari и другие защищённые папки от всех приложений, пока вы этого не разрешите.
Чтобы сканировать абсолютно всё: **Системные настройки → Конфиденциальность и безопасность → Доступ к диску → включите Desahogo**,
затем откройте приложение заново. Если разрешения нет, Desahogo показывает баннер с быстрой ссылкой.

### Разрешите уведомления (для оповещений)

Оповещения о нехватке места и сводка автоматической очистки — это уведомления macOS. Поскольку Desahogo не
нотаризован, macOS может молча блокировать их. Откройте **Настройки → Оповещения о нехватке места → Открыть настройки уведомлений**
(или **Системные настройки → Уведомления → Desahogo**), включите **Разрешить уведомления** и проверьте с помощью **Отправить
тестовое оповещение**. Если macOS всё равно отказывает, Desahogo сообщит вам об этом, а не сделает вид, что оповещение отправлено.

### Почему появляется предупреждение Gatekeeper

Desahogo бесплатен, имеет открытый исходный код и распространяется без платной учётной записи Apple Developer, поэтому он
**подписан ad hoc, но не нотаризован**. Код, который вы запускаете, — это код из этого репозитория, собранный
[GitHub Actions](.github/workflows/release.yml) для каждого выпуска. Вы всегда можете [собрать его сами](#сборка-из-исходного-кода).

## Сборка из исходного кода

Требования: macOS 11+, Go 1.26+, Node 22+, Xcode Command Line Tools и Wails CLI.

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
git clone https://github.com/P0ND4/desahogo.git
cd desahogo/desahogo_app

wails dev                                  # run with hot reload
wails build -platform darwin/universal     # build/bin/Desahogo.app
```

Собрать DMG (нужен `brew install create-dmg`):

```bash
scripts/make-dmg.sh v0.1.0                 # dist/Desahogo.dmg
```

Собрать инструмент командной строки (только Go и Xcode Command Line Tools, без Node и Wails):

```bash
cd desahogo_app && go build -o desahogo ./cmd/desahogo   # ./desahogo help
scripts/make-cli.sh v0.1.0                 # dist/desahogo-cli-0.1.0-macos-universal.tar.gz (from the repo root)
```

Посмотреть интерфейс в браузере с демонстрационными данными (без Wails):

```bash
cd desahogo_app/frontend && npm install && npm run dev
# open http://localhost:5173/?demo=done   (scenes: idle, scanning, done, clean, cleaned)
# add &section=recommendations|spaceMap|history|duplicates|uninstaller|settings to open a tool
```

## Тесты

```bash
cd desahogo_app/frontend && npm test && npm run build   # frontend unit tests + typecheck
cd .. && go test -race ./...                             # Go tests (needs frontend/dist)
```

## Архитектура

Чистая / гексагональная архитектура: бизнес-правила не выполняют ввод-вывод и полностью покрыты модульными тестами.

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

## Выпуск версии

Отправьте тег, и GitHub Actions соберёт универсальный DMG и архив инструмента командной строки и опубликует выпуск:

```bash
git tag v0.1.0 && git push origin v0.1.0
```

Чтобы автоматически обновлять cask Homebrew и формулу `desahogo-cli`, создайте репозиторий `<owner>/homebrew-tap` (хотя бы с
README в `main`), добавьте в него SSH-ключ развёртывания с правом записи и сохраните закрытый ключ как секрет
`HOMEBREW_TAP_DEPLOY_KEY` этого репозитория.

## Журнал изменений

Смотрите [CHANGELOG.md](CHANGELOG.md), чтобы узнать, что изменилось в каждой версии, или
[страницу выпусков](https://github.com/P0ND4/desahogo/releases).

## Участие в разработке

Мы рады вашему участию! Прочитайте **[руководство для участников](CONTRIBUTING.md)** (на английском) о настройке, архитектуре,
тестировании и процессе pull request. Ветка `main` защищена: каждое изменение проходит через pull request, который
проходит CI и одобряется мейнтейнером.

Пожалуйста, сохраняйте правила безопасности: Desahogo никогда ничего не удаляет безвозвратно без явного действия
пользователя, а быстрая очистка затрагивает только данные, которые создаются заново сами. Нашли проблему безопасности? Сообщите о ней
[конфиденциально](https://github.com/P0ND4/desahogo/security/advisories/new).

## Лицензия

[MIT](LICENSE). Цветовая палитра вдохновлена градиентом Gemini от Google. Desahogo не связан
с Google или Apple.
