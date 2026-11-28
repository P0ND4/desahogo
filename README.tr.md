<div align="center">

<img src="desahogo_docs/assets/icon-256.png" width="128" alt="Desahogo simgesi"/>

# Desahogo

**Mac'inize nefes alacak alan açın.**

Diskinizdeki *her şeyi* kategorilere göre görün ve tek tıklamayla güvenle yer açın.
Açık kaynak, yerel, yalnızca macOS için.

[English](README.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Nederlands](README.nl.md) · [日本語](README.ja.md) · [简体中文](README.zh-Hans.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · **Türkçe**

*Bu çeviri İngilizce README'nin gerisinde kalmış olabilir.*

[![Download DMG](https://img.shields.io/badge/Download-Desahogo.dmg-9B72CB?style=for-the-badge&logo=apple&logoColor=white)](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)
[![Homebrew](https://img.shields.io/badge/brew-install-4285F4?style=for-the-badge&logo=homebrew&logoColor=white)](#homebrew)

[![CI](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml/badge.svg)](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml)
![macOS 11+](https://img.shields.io/badge/macOS-11%2B-131314)
![Apple Silicon & Intel](https://img.shields.io/badge/Apple%20Silicon%20%26%20Intel-universal-131314)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/License-MIT-D96570)](LICENSE)

<img src="desahogo_docs/screenshots/done.png" alt="Disk kullanımını kategorilere göre gösteren Desahogo paneli" width="900"/>

</div>

## Neden

Küçük SSD'ler hızla dolar ve alanın büyük kısmı hiç görmediğiniz şeylere gider: Docker imajları, Xcode derlemeleri,
simülatörler, `node_modules`, uygulama önbellekleri, günlükler… Desahogo **başlangıç diskinizdeki her dosyayı** tarar
(yaklaşık 30 saniyede milyonlarca dosya), bunları kategorilere ayırır ve alanınızı tam olarak neyin kapladığını gösterir.

## Özellikler

- **Tüm diski kategoriye göre tarama**: Uygulamalar, Sistem, Uygulama verileri, Önbellekler, Günlükler, Geliştirici, İndirilenler,
  Fotoğraflar, Videolar, Ses, Belgeler, Arşivler ve yükleyiciler, Aygıt yedekleri, Çöp Sepeti ve Diğer.
- **Önemli olanlar gruplanmış**: her `.app`, önbellek klasörü, `node_modules`, Xcode proje derlemesi veya iPhone yedeği
  gerçek boyutu ve dosya sayısıyla tek bir öğe olarak görünür.
- **En büyük dosyalar**: tüm disk genelinde.
- **Hızlı temizlik**: yalnızca uygulamaların kendiliğinden yeniden oluşturduğu verilere dokunan tek bir düğme (uygulama önbellekleri, günlükler, Xcode
  DerivedData, simülatör önbellekleri, npm ve Gradle önbellekleri). Onaylamadan önce her birinin boyutunu görürsünüz.
  [Tam olarak neyi temizlediği](#hızlı-temizlik-ne-yapar).
- **Asla arkanızdan silmez**: her şey **Çöp Sepeti**'ne gider, böylece geri yükleyebilirsiniz. Çöp Sepeti'ni
  boşaltmak ayrı ve açık bir işlemdir.
- **Güvenlik koruması**: ana klasörünüz, Belgeler, Masaüstü, Kitaplık, anahtar zincirleri ve sistem dosyaları uygulamadan asla Çöp Sepeti'ne taşınamaz.
- **Hızlı ve hafif**: eşzamanlı Go tarayıcısı, sembolik bağlantılara karşı güvenli, sabit bağlantıları bir kez sayar ve diskteki gerçek
  (ayrılmış) boyutu kullanır. Uygulama yaklaşık 7 MB'tır.
- **Gizli**: ağ erişimi yok, telemetri yok, hesap yok.
- **Daha fazla araç**: öneriler (unutulan projeler ve geliştirici araçları dahil), alan haritası, geçmiş,
  kopyalar, kaldırıcı, otomatik temizlik, harici diske taşıma ve menü çubuğu uyarıları. [Aşağıya bakın](#araçlar).
- **Komut satırı**: `desahogo` komutu Terminal'den tarar, temizler ve öneride bulunur.
  [Aşağıya bakın](#komut-satırı).
- **Arka planda çalışmaya devam eder**: pencereyi kapattığınızda Desahogo menü çubuğunda, Dock simgesi olmadan
  çalışmaya devam eder; böylece uyarılar ve otomatik temizlik çalışmayı sürdürür. **Desahogo'dan Çık** veya ⌘Q ile çıkın ve
  menü çubuğunda gizli olarak başlaması için **Girişte aç**'ı açın.
- **Sizin dilinizi konuşur**: English, Español, Português (Brasil), Français, Deutsch, Italiano, Nederlands,
  日本語, 简体中文, 한국어, Русский ve Türkçe; macOS'e göre otomatik seçilir ve istediğiniz zaman değiştirilebilir.
  [Kendi dilinizi ekleyin](CONTRIBUTING.md#add-a-language).
- **Her ekran için**: yerel tam ekran (yeşil düğme veya ⌃⌘F), yakınlaştırmak için üst çubuğa çift tıklama ve
  pencereyle birlikte büyüyen bir yerleşim.

<div align="center">
<img src="desahogo_docs/screenshots/clean.png" alt="Hızlı temizlik penceresi" width="440"/>
<img src="desahogo_docs/screenshots/scanning.png" alt="Tarama sürüyor" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/done-es.png" alt="İspanyolca Desahogo" width="880"/>
</div>

## Araçlar

Genel bakışın ötesinde, Desahogo'nun kenar çubuğunda altı bölüm daha vardır (⌘1–⌘7):

| Araç | Ne yapar |
| --- | --- |
| **Öneriler** | Size *ne yapmanız gerektiğini* söyler ve her aracın resmi komutuyla tek tıklamada yapar: `docker system prune`, `brew cleanup`, `xcrun simctl delete unavailable`, eski Xcode aygıt desteği dosyaları ve arşivleri, 90 gündür açmadığınız İndirilenler ve 6 aydır dokunulmamış büyük dosyalar. Ayrıca **yerel Time Machine anlık görüntülerini** ve macOS'in Finder'da gizlediği temizlenebilir alanı listeler. [Geliştiriciler için neleri algıladığına](#geliştiriciler-için-öneriler) bakın. |
| **Alan haritası** | Tüm diskin etkileşimli bir ağaç haritası. Açmak için bir klasöre tıklayın, gezinti yolu ile geri dönün, herhangi bir klasörü gösterin veya Çöp Sepeti'ne taşıyın. |
| **Geçmiş** | Her tarama küçük bir özet kaydeder ve boş alan zaman içinde ölçülür. Boş alanınızın grafiğini (7 gün, 30 gün, 90 gün veya tümü) ve iki tarama arasında *neyin büyüdüğünü* klasöre ve kategoriye göre görün: "Docker bu hafta +3,2 GB". |
| **Kopyalar** | Aynı dosyaları önce boyuta, sonra hash'e göre bulur. Her zaman en az bir kopyayı tutar, APFS klonlarını (daha az alan açarlar) işaretler ve hangi kopyaların Çöp Sepeti'ne gideceğini seçmenize izin verir. |
| **Kaldırıcı** | Bir uygulamayı `~/Library` içindeki kalıntılarıyla birlikte (Application Support, Caches, Preferences, Containers…) kaldırır; bunlar bundle id veya ada göre tam olarak eşleştirilir. |
| **Menü çubuğu ve uyarılar** | Boş alan her zaman menü çubuğunda görünür, hızlı eylemler sunar ve eşiğinizin (varsayılan olarak 10 GB) altına düştüğünüzde bildirim gönderir. |
| **Otomatik temizlik** | Ayarlar'da hangi güvenli kaynakların günlük, haftalık veya aylık temizleneceğini seçin: uygulama önbellekleri, günlükler, Xcode DerivedData, simülatör, npm ve Gradle önbellekleri, paket önbellekleri, Slack/Discord/Spotify önbellekleri, aygıt desteği dosyaları ve unutulan proje bağımlılıkları. Her şey **Çöp Sepeti**'ne gider, asla kalıcı işlem çalıştırmaz ve bir bildirim ne kadar yer açtığını söyler ("Desahogo yer açtı: 3,2 GB"). |
| **Harici bir diske taşı** | Saklamak istediğiniz büyük dosyalar için (videolar, ISO'lar, iPhone yedekleri): Genel Bakış'tan veya Alan haritasından bağlı bir disk seçin. Her dosya kopyalanır, geri okunur ve SHA-256 ile doğrulanır; orijinal yalnızca kopyası doğrulandıktan sonra Çöp Sepeti'ne gider. |
| **Ayarlar** | Uyarı eşiği, menü çubuğu seçenekleri, pencere kapatıldığında çalışmaya devam etme, girişte açma, dil ve otomatik temizlik. |

**Önce güvenlik:** dosya silme işlemleri her zaman Çöp Sepeti'ne gider. Kalıcı olarak silen işlemler (Docker, Homebrew,
simülatörler, anlık görüntüler, Ollama modelleri) *Kalıcı* olarak etiketlenir, çalıştırılacak komutun tam halini gösterir ve açık bir
onay gerektirir. Komutlar sabit bir izin listesinden gelir; arayüz yalnızca bir kimlik gönderir.

<div align="center">
<img src="desahogo_docs/screenshots/recommendations.png" alt="Öneriler" width="440"/>
<img src="desahogo_docs/screenshots/map.png" alt="Alan haritası" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/duplicates.png" alt="Kopyalar" width="440"/>
<img src="desahogo_docs/screenshots/uninstaller.png" alt="Kaldırıcı" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/history.png" alt="Geçmiş" width="440"/>
<img src="desahogo_docs/screenshots/move.png" alt="Harici bir diske taşı" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/settings.png" alt="Otomatik temizlik ile Ayarlar" width="440"/>
</div>

### Geliştiriciler için öneriler

Öneriler, geliştirici araçlarının geride bıraktığı alanı da arar:

| Öneri | Ne bulur | Nasıl temizler |
| --- | --- | --- |
| **Unutulan projeler** | 90 günden uzun süredir dokunmadığınız projelerdeki `node_modules`, `.venv`, `target` (Rust), `bin`/`obj` (.NET), `build`, `Pods` ve `.gradle` | Çöp Sepeti; `npm install`, `dotnet build` ve benzerleri bunları yeniden oluşturur |
| **iOS simülatörü çalışma ortamları** | Xcode'un indirdiği simülatör sürümleri (her biri 5–8 GB); her platformun en yenisi seçilmemiş olarak başlar | `xcrun simctl runtime delete` (kalıcı) |
| **Android** | Emülatörler (varsayılan olarak seçili değil: uygulamalarınızı ve verilerinizi içerirler) ve SDK sistem imajları | Çöp Sepeti |
| **Yapay zekâ modelleri** | Ollama ve LM Studio modelleri | `ollama rm` (kalıcı) veya LM Studio için Çöp Sepeti |
| **Paket önbellekleri** | pip, Cargo, NuGet ve CocoaPods indirmeleri | Çöp Sepeti |
| **conda** | Paket önbelleği | `conda clean --all` (kalıcı) |
| **Uygulama önbellekleri** | Slack, Discord ve Spotify önbellekleri; uygulama açıkken atlanır | Çöp Sepeti |

Her öğeyi görmek ve hangilerinin temizleneceğini seçmek için herhangi bir kartı genişletin.

## Hızlı temizlik ne yapar

Hızlı temizlik bu klasörlerin **içeriğini** Çöp Sepeti'ne taşır. Klasörlerin kendisi kalır ve uygulamalar ile
araçlar bir sonraki çalıştırmada ihtiyaç duyduklarını yeniden oluşturur:

| Konum | Ne içerir | Sonra ne olur |
| --- | --- | --- |
| `~/Library/Caches` | Uygulamaların geçici dosyaları (tarayıcılar, Spotify, Homebrew…) | Uygulamalar bunları yeniden oluşturur; ilk açılış biraz daha yavaş olabilir |
| `~/Library/Logs` | Eski tanılama ve çökme günlükleri | Hiçbir şey: bunlar yalnızca geçmiştir |
| `~/Library/Developer/Xcode/DerivedData` | Xcode derleme çıktıları | Xcode projeyi bir dahaki sefere yeniden derler |
| `~/Library/Developer/CoreSimulator/Caches` | iOS Simülatörü önbellekleri | Simülatör açıldığında yeniden oluşturulur |
| `~/.npm/_cacache` | İndirilmiş npm paketleri | npm gerektiğinde bunları yeniden indirir |
| `~/.gradle/caches` | Gradle bağımlılıkları ve derleme önbellekleri | Gradle bunları yeniden indirir veya derler |

Onaylamadan önce her birinin ne kadar yer kapladığını görür ve istediğinizi kapatabilirsiniz. Belgelerinize,
fotoğraflarınıza, projelerinize, `node_modules` klasörlerine veya yüklü uygulamalara asla dokunmaz.

Kullanımda olan veya macOS tarafından korunan öğeler atlanır ve uygulama hangileri olduğunu gösterir. **Önemli:**
alan gerçekte Çöp Sepeti'ni boşalttığınızda açılır. Desahogo bunu sonunda, ayrı bir
onayla yapmayı önerir.

## Komut satırı

`desahogo` komutu uygulamayla aynı Go çekirdeğini kullanır:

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

`--yes` vermediğiniz sürece her komut bir deneme çalıştırmasıdır ve `--yes` öğeleri yalnızca **Çöp Sepeti**'ne taşır.
Bir komut çalıştıran veya kalıcı olarak silen öneriler asla Terminal'den çalıştırılmaz: tam
komutları yazdırılır, böylece onaylanabileceği uygulamadan çalıştırabilirsiniz. Makine tarafından okunabilir
çıktı için `--json` ekleyin. Asla soru sormaz ve asla ağı kullanmaz. Çıkış kodları: `0` başarılı, `1` hata,
`2` kullanım hatası.

## Kurulum

### İndirme

1. **[Desahogo.dmg](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)** dosyasını indirin.
2. Açın ve **Desahogo**'yu **Uygulamalar** klasörüne sürükleyin.
3. İlk seferde macOS geliştiriciyi doğrulayamadığını söyleyecektir ([nedenine](#gatekeeper-uyarısı-neden-çıkıyor) bakın).
   **Sistem Ayarları → Gizlilik ve Güvenlik**'i açın, aşağı kaydırın ve **Yine de Aç**'a tıklayın.
   Veya Terminal'de bir kez çalıştırın:

   ```bash
   xattr -dr com.apple.quarantine /Applications/Desahogo.app
   ```

### Homebrew

```bash
brew install --cask p0nd4/tap/desahogo
```

Cask karantina işaretini sizin yerinize kaldırır, böylece uygulama uyarı olmadan açılır. Güncellemek için:

```bash
brew update && brew upgrade --cask desahogo
```

### Tam Disk Erişimi verin (önerilir)

macOS, siz izin verene kadar Mail, Mesajlar, Safari ve diğer korumalı klasörleri tüm uygulamalardan gizler.
Kesinlikle her şeyi taramak için: **Sistem Ayarları → Gizlilik ve Güvenlik → Tam Disk Erişimi → Desahogo'yu etkinleştirin**,
ardından uygulamayı yeniden açın. İzin eksik olduğunda Desahogo kısayol içeren bir başlık gösterir.

### Bildirimlere izin verin (uyarılar için)

Az alan uyarıları ve otomatik temizlik özeti macOS bildirimleridir. Desahogo noter onaylı olmadığı için
macOS bunları sessizce engelleyebilir. **Ayarlar → Az alan uyarıları → Bildirim ayarlarını aç**'ı
(veya **Sistem Ayarları → Bildirimler → Desahogo**'yu) açın ve **Bildirimlere İzin Ver**'i etkinleştirin, ardından kontrol etmek için **Deneme
uyarısı gönder**'i kullanın. macOS yine de reddederse Desahogo, uyarı gönderilmiş gibi davranmak yerine bunu size söyler.

### Gatekeeper uyarısı neden çıkıyor

Desahogo ücretsiz ve açık kaynaktır ve ücretli bir Apple Developer hesabı olmadan dağıtılır; bu nedenle
**ad hoc olarak imzalanmıştır ancak noter onaylı değildir**. Çalıştırdığınız kod bu depodaki koddur ve her sürümde
[GitHub Actions](.github/workflows/release.yml) tarafından derlenir. Her zaman [kendiniz derleyebilirsiniz](#kaynak-koddan-derleme).

## Kaynak koddan derleme

Gereksinimler: macOS 11+, Go 1.26+, Node 22+, Xcode Command Line Tools ve Wails CLI.

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
git clone https://github.com/P0ND4/desahogo.git
cd desahogo/desahogo_app

wails dev                                  # run with hot reload
wails build -platform darwin/universal     # build/bin/Desahogo.app
```

Bir DMG paketleyin (`brew install create-dmg` gerekir):

```bash
scripts/make-dmg.sh v0.1.0                 # dist/Desahogo.dmg
```

Komut satırı aracını derleyin (yalnızca Go ve Xcode Command Line Tools; Node veya Wails gerekmez):

```bash
cd desahogo_app && go build -o desahogo ./cmd/desahogo   # ./desahogo help
scripts/make-cli.sh v0.1.0                 # dist/desahogo-cli-0.1.0-macos-universal.tar.gz (from the repo root)
```

Arayüzü tarayıcıda demo verileriyle önizleyin (Wails gerekmez):

```bash
cd desahogo_app/frontend && npm install && npm run dev
# open http://localhost:5173/?demo=done   (scenes: idle, scanning, done, clean, cleaned)
# add &section=recommendations|spaceMap|history|duplicates|uninstaller|settings to open a tool
```

## Testler

```bash
cd desahogo_app/frontend && npm test && npm run build   # frontend unit tests + typecheck
cd .. && go test -race ./...                             # Go tests (needs frontend/dist)
```

## Mimari

Temiz / altıgen mimari: iş kuralları G/Ç yapmaz ve tamamen birim testleriyle kapsanır.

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

## Sürüm yayımlama

Bir etiket gönderin; GitHub Actions evrensel DMG'yi ve komut satırı aracının tarball arşivini derler ve sürümü yayımlar:

```bash
git tag v0.1.0 && git push origin v0.1.0
```

Homebrew cask'ini ve `desahogo-cli` formülünü otomatik olarak güncellemek için `<owner>/homebrew-tap` deposunu oluşturun (`main` üzerinde en az bir
README ile), ona yazma erişimi olan bir SSH dağıtım anahtarı ekleyin ve özel anahtarı bu deponun
`HOMEBREW_TAP_DEPLOY_KEY` gizli değeri olarak saklayın.

## Değişiklik günlüğü

Her sürümde nelerin değiştiğini görmek için [CHANGELOG.md](CHANGELOG.md) dosyasına veya
[sürümler sayfasına](https://github.com/P0ND4/desahogo/releases) bakın.

## Katkıda bulunma

Katkılarınızı bekliyoruz! Kurulum, mimari, testler ve pull request süreci için **[katkı rehberini](CONTRIBUTING.md)** (İngilizce) okuyun.
`main` korumalıdır: her değişiklik, CI'dan geçen ve bakımcı tarafından onaylanan bir pull request üzerinden gelir.

Lütfen güvenlik kurallarını koruyun: Desahogo, kullanıcının açık bir işlemi olmadan hiçbir şeyi kalıcı olarak silmez ve
hızlı temizlik yalnızca kendini yeniden oluşturan verileri hedefler. Bir güvenlik sorunu mu buldunuz?
[Gizli olarak](https://github.com/P0ND4/desahogo/security/advisories/new) bildirin.

## Lisans

[MIT](LICENSE). Renk paleti Google'ın Gemini renk geçişinden esinlenmiştir. Desahogo'nun Google veya Apple ile
bir bağlantısı yoktur.
