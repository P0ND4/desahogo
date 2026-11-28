<div align="center">

<img src="desahogo_docs/assets/icon-256.png" width="128" alt="Icono de Desahogo"/>

# Desahogo

**Dale a tu Mac espacio para respirar.**

Mira *todo* lo que hay en tu disco, ordenado por categorías, y libera espacio de forma segura con un clic.
Código abierto, nativo, solo para macOS.

[English](README.md) · **Español** · [Português (Brasil)](README.pt-BR.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Nederlands](README.nl.md) · [日本語](README.ja.md) · [简体中文](README.zh-Hans.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [Türkçe](README.tr.md)

[![Descargar DMG](https://img.shields.io/badge/Descargar-Desahogo.dmg-9B72CB?style=for-the-badge&logo=apple&logoColor=white)](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)
[![Homebrew](https://img.shields.io/badge/brew-install-4285F4?style=for-the-badge&logo=homebrew&logoColor=white)](#homebrew)

[![CI](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml/badge.svg)](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml)
![macOS 11+](https://img.shields.io/badge/macOS-11%2B-131314)
![Apple Silicon e Intel](https://img.shields.io/badge/Apple%20Silicon%20e%20Intel-universal-131314)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
[![Licencia: MIT](https://img.shields.io/badge/Licencia-MIT-D96570)](LICENSE)

<img src="desahogo_docs/screenshots/done-es.png" alt="Panel de Desahogo con el uso del disco por categorías" width="900"/>

</div>

## Por qué

Los SSD pequeños se llenan rápido, y la mayor parte del espacio se va en cosas que nunca ves: imágenes de
Docker, compilaciones de Xcode, simuladores, `node_modules`, cachés de apps, registros… Desahogo recorre
**cada archivo de tu disco de arranque** (millones de archivos en unos 30 segundos), los agrupa por
categorías y te muestra exactamente qué está ocupando tu espacio.

## Funciones

- **Análisis de todo el disco por categorías**: Aplicaciones, Sistema, Datos de apps, Cachés, Registros,
  Desarrollo, Descargas, Fotos, Vídeos, Audio, Documentos, Comprimidos e instaladores, Copias de
  dispositivos, Papelera y Otros.
- **Lo importante, agrupado**: cada `.app`, carpeta de caché, `node_modules`, compilación de Xcode o copia
  de iPhone aparece como un solo elemento con su tamaño real y su número de archivos.
- **Archivos más grandes** de todo el disco.
- **Limpieza rápida**: un botón que solo toca datos que las apps vuelven a generar solas. Ves el tamaño de
  cada cosa antes de confirmar. [Qué limpia exactamente](#qué-hace-la-limpieza-rápida).
- **Nunca borra a tus espaldas**: todo va a la **Papelera**, así que puedes recuperarlo. Vaciar la Papelera
  es una acción aparte y explícita.
- **Protección**: tu carpeta personal, Documentos, Escritorio, Librería, Llaveros y los archivos del
  sistema nunca se pueden mandar a la Papelera desde la app.
- **Rápida y ligera**: analizador concurrente en Go, seguro con enlaces simbólicos, cuenta los enlaces
  duros una sola vez y usa el tamaño real en disco. La app pesa unos 7 MB.
- **Privada**: sin acceso a internet, sin telemetría, sin cuentas.
- **Más herramientas**: recomendaciones (incluidos proyectos olvidados y herramientas de desarrollo), mapa de
  espacio, historial, duplicados, desinstalador, limpieza automática, mover a un disco externo y alertas en
  la barra de menús. [Ver abajo](#herramientas).
- **Línea de comandos**: el comando `desahogo` analiza, limpia y recomienda desde la terminal.
  [Ver abajo](#línea-de-comandos).
- **Sigue funcionando en segundo plano**: al cerrar la ventana, Desahogo sigue activo en la barra de menús,
  sin icono en el Dock, así que las alertas y la limpieza automática siguen funcionando. Sal con **Salir de
  Desahogo** o ⌘Q, y activa **Abrir al iniciar sesión** para que arranque oculto en la barra de menús.
- **Habla tu idioma**: English, Español, Português (Brasil), Français, Deutsch, Italiano, Nederlands,
  日本語, 简体中文, 한국어, Русский y Türkçe, elegido automáticamente según tu macOS y con selector en la app.
  [Añade el tuyo](CONTRIBUTING.md#add-a-language).
- **Para cualquier pantalla**: pantalla completa nativa (botón verde o ⌃⌘F), doble clic en la barra
  superior para ampliar la ventana y un diseño que crece con ella.

<div align="center">
<img src="desahogo_docs/screenshots/scanning.png" alt="Análisis en curso" width="440"/>
<img src="desahogo_docs/screenshots/clean.png" alt="Limpieza rápida" width="440"/>
</div>

## Herramientas

Además del resumen, Desahogo tiene una barra lateral con seis secciones más (⌘1–⌘7):

| Herramienta | Qué hace |
| --- | --- |
| **Recomendaciones** | Te dice *qué hacer* y lo hace con un clic usando el comando oficial de cada herramienta: `docker system prune`, `brew cleanup`, `xcrun simctl delete unavailable`, soporte de dispositivos y archivos antiguos de Xcode, Descargas que no abres desde hace 90 días y archivos grandes sin tocar desde hace 6 meses. También muestra las **instantáneas locales de Time Machine** y el espacio purgable que Finder no enseña. Consulta [qué detecta para desarrolladores](#recomendaciones-para-desarrolladores). |
| **Mapa de espacio** | Un treemap interactivo de todo el disco. Haz clic en una carpeta para abrirla, vuelve con las migas de pan y muestra o manda a la Papelera cualquier carpeta. |
| **Historial** | Cada análisis guarda un pequeño resumen y el espacio libre se mide a lo largo del tiempo. Muestra un gráfico de tu espacio libre (7 días, 30 días, 90 días o todo) y *qué creció* entre dos análisis, por carpeta y por categoría: "Docker +3,2 GB esta semana". |
| **Duplicados** | Encuentra archivos idénticos por tamaño y después por hash. Siempre conserva al menos una copia, marca los clones de APFS (que liberan menos espacio) y te deja elegir qué copias van a la Papelera. |
| **Desinstalar apps** | Elimina una app junto con sus restos en `~/Library` (Application Support, Caches, Preferences, Containers…), buscados por coincidencia exacta del identificador o del nombre. |
| **Barra de menús y alertas** | El espacio libre siempre visible en la barra de menús, acciones rápidas y una notificación cuando bajas del umbral (10 GB por defecto). |
| **Limpieza automática** | En Ajustes, elige qué fuentes seguras limpiar cada día, semana o mes: cachés de apps, registros, DerivedData de Xcode, cachés del simulador, npm y Gradle, cachés de paquetes, cachés de Slack/Discord/Spotify, archivos de soporte de dispositivos y dependencias de proyectos olvidados. Todo va a la **Papelera**, nunca ejecuta acciones permanentes y una notificación te dice cuánto liberó ("Desahogo liberó 3,2 GB"). |
| **Mover a un disco externo** | Para archivos grandes que quieres conservar (vídeos, ISOs, copias del iPhone): elige un disco conectado desde el Resumen o el Mapa de espacio. Cada archivo se copia, se vuelve a leer y se comprueba con SHA-256; el original va a la Papelera solo después de verificar su copia. |
| **Ajustes** | Umbral de aviso, opciones de la barra de menús, seguir abierto al cerrar la ventana, abrir al iniciar sesión, idioma y limpieza automática. |

**La seguridad primero:** los archivos siempre van a la Papelera. Las acciones que borran de forma
permanente (Docker, Homebrew, simuladores, instantáneas, modelos de Ollama) aparecen como *Permanente*, muestran el comando
exacto que se ejecutará y piden una confirmación explícita. Los comandos salen de una lista cerrada; la
interfaz solo envía un identificador.

<div align="center">
<img src="desahogo_docs/screenshots/recommendations.png" alt="Recomendaciones" width="440"/>
<img src="desahogo_docs/screenshots/map-es.png" alt="Mapa de espacio" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/duplicates.png" alt="Duplicados" width="440"/>
<img src="desahogo_docs/screenshots/uninstaller.png" alt="Desinstalar apps" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/history-es.png" alt="Historial" width="440"/>
<img src="desahogo_docs/screenshots/move.png" alt="Mover a un disco externo" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/settings.png" alt="Ajustes con la limpieza automática" width="440"/>
</div>

### Recomendaciones para desarrolladores

Las recomendaciones también buscan el espacio que dejan las herramientas de desarrollo:

| Recomendación | Qué encuentra | Cómo limpia |
| --- | --- | --- |
| **Proyectos olvidados** | `node_modules`, `.venv`, `target` (Rust), `bin`/`obj` (.NET), `build`, `Pods` y `.gradle` dentro de proyectos que no tocas desde hace más de 90 días | Papelera; `npm install`, `dotnet build` y similares los regeneran |
| **Runtimes de simuladores de iOS** | Versiones del simulador que descargó Xcode (5–8 GB cada una); la más reciente de cada plataforma empieza sin seleccionar | `xcrun simctl runtime delete` (permanente) |
| **Android** | Emuladores (sin seleccionar por defecto: guardan tus apps y datos) e imágenes del SDK | Papelera |
| **Modelos de IA** | Modelos de Ollama y LM Studio | `ollama rm` (permanente) o Papelera para LM Studio |
| **Cachés de paquetes** | Descargas de pip, Cargo, NuGet y CocoaPods | Papelera |
| **conda** | Caché de paquetes | `conda clean --all` (permanente) |
| **Cachés de apps** | Cachés de Slack, Discord y Spotify, omitidas mientras la app está abierta | Papelera |

Despliega cualquier tarjeta para ver cada elemento y elegir cuáles limpiar.

## Qué hace la limpieza rápida

La limpieza rápida mueve a la Papelera el **contenido** de estas carpetas. Las carpetas en sí se quedan, y
las apps y herramientas vuelven a crear lo que necesiten la próxima vez que se usen:

| Ubicación | Qué contiene | Qué pasa después |
| --- | --- | --- |
| `~/Library/Caches` | Archivos temporales de las apps (navegadores, Spotify, Homebrew…) | Las apps los regeneran; la primera apertura puede ir algo más lenta |
| `~/Library/Logs` | Registros antiguos de diagnóstico y fallos | Nada: son historial |
| `~/Library/Developer/Xcode/DerivedData` | Productos de compilación de Xcode | Xcode recompila el proyecto la próxima vez |
| `~/Library/Developer/CoreSimulator/Caches` | Cachés del simulador de iOS | Se regeneran al abrir el simulador |
| `~/.npm/_cacache` | Paquetes de npm descargados | npm los vuelve a descargar cuando hagan falta |
| `~/.gradle/caches` | Dependencias y cachés de compilación de Gradle | Gradle los vuelve a descargar o compilar |

Antes de confirmar ves cuánto ocupa cada una y puedes desactivar las que quieras. Nunca toca tus
documentos, fotos, proyectos, `node_modules` ni ninguna app instalada.

Los elementos que están en uso o que macOS protege se omiten, y la app te muestra cuáles fueron.
**Importante:** el espacio se libera de verdad cuando vacías la Papelera. Desahogo te ofrece hacerlo
al terminar, con una confirmación aparte.

## Línea de comandos

El comando `desahogo` reutiliza el mismo núcleo en Go que la app:

```bash
brew install p0nd4/tap/desahogo-cli
```

```bash
desahogo scan --top 10           # espacio por categoría y los 10 archivos más grandes
desahogo free                    # espacio libre del disco de arranque
desahogo clean --dry-run         # qué movería la limpieza rápida (por defecto)
desahogo clean --yes             # moverlo a la Papelera
desahogo recommend               # recomendaciones y cuánto liberaría cada una
desahogo recommend apply old_downloads --yes   # aplicar una recomendación de Papelera
desahogo dupes --min-size 50MB   # archivos duplicados en tu carpeta personal (solo lectura)
desahogo help clean              # opciones y ejemplos de un comando
```

Todos los comandos son una simulación salvo que pases `--yes`, y `--yes` solo mueve elementos a la
**Papelera**. Las recomendaciones que ejecutan un comando o borran de forma permanente nunca se ejecutan
desde la terminal: se muestra su comando exacto para que lo ejecutes desde la app, donde se puede
confirmar. Añade `--json` para obtener una salida legible por máquinas. Nunca pide confirmación y nunca usa
la red. Códigos de salida: `0` correcto, `1` error, `2` error de uso.

## Instalación

### Descarga

1. Descarga **[Desahogo.dmg](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)**.
2. Ábrelo y arrastra **Desahogo** a **Aplicaciones**.
3. La primera vez, macOS dirá que no puede verificar al desarrollador (ver [por qué](#por-qué-aparece-el-aviso-de-gatekeeper)).
   Abre **Ajustes del Sistema → Privacidad y seguridad**, baja hasta el final y pulsa **Abrir igualmente**.
   O ejecuta una vez en Terminal:

   ```bash
   xattr -dr com.apple.quarantine /Applications/Desahogo.app
   ```

### Homebrew

```bash
brew install --cask p0nd4/tap/desahogo
```

El cask quita la marca de cuarentena por ti, así que se abre sin el aviso. Para actualizar:

```bash
brew update && brew upgrade --cask desahogo
```

### Concede acceso total al disco (recomendado)

macOS oculta Mail, Mensajes, Safari y otras carpetas protegidas a todas las apps hasta que lo permites.
Para analizarlo absolutamente todo: **Ajustes del Sistema → Privacidad y seguridad → Acceso total al
disco → activa Desahogo** y vuelve a abrir la app. Desahogo muestra un aviso con un acceso directo cuando
falta el permiso.

### Permite las notificaciones (para las alertas)

Las alertas de poco espacio y el resumen de la limpieza automática son notificaciones de macOS. Como
Desahogo no está notarizado, macOS puede bloquearlas sin avisar. Abre **Ajustes → Alertas de poco espacio →
Abrir ajustes de notificaciones** (o **Ajustes del Sistema → Notificaciones → Desahogo**), activa **Permitir
notificaciones** y pulsa **Enviar alerta de prueba** para comprobarlo. Si macOS aún las rechaza, Desahogo te
lo dice en lugar de fingir que la alerta se envió.

### Por qué aparece el aviso de Gatekeeper

Desahogo es gratis y de código abierto, y se distribuye sin una cuenta de pago de Apple Developer, así que
está **firmado ad-hoc pero no notarizado**. El código que ejecutas es el de este repositorio, compilado por
[GitHub Actions](.github/workflows/release.yml) en cada versión. Siempre puedes
[compilarlo tú mismo](#compilar-desde-el-código).

## Compilar desde el código

Requisitos: macOS 11+, Go 1.26+, Node 22+, Xcode Command Line Tools y la CLI de Wails.

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
git clone https://github.com/P0ND4/desahogo.git
cd desahogo/desahogo_app

wails dev                                  # ejecutar con recarga en caliente
wails build -platform darwin/universal     # build/bin/Desahogo.app
```

Crear un DMG (necesita `brew install create-dmg`):

```bash
scripts/make-dmg.sh v0.0.0-local           # dist/Desahogo.dmg
```

Compilar la herramienta de línea de comandos (solo Go y las Xcode Command Line Tools, sin Node ni Wails):

```bash
cd desahogo_app && go build -o desahogo ./cmd/desahogo   # ./desahogo help
scripts/make-cli.sh v0.0.0-local           # dist/desahogo-cli-0.0.0-local-macos-universal.tar.gz (desde la raíz)
```

Ver la interfaz en el navegador con datos de demostración (sin Wails):

```bash
cd desahogo_app/frontend && npm install && npm run dev
# abre http://localhost:5173/?demo=done   (escenas: idle, scanning, done, clean, cleaned)
# añade &section=recommendations|spaceMap|history|duplicates|uninstaller|settings para abrir una herramienta
```

## Tests

```bash
cd desahogo_app/frontend && npm test && npm run build   # tests del frontend + comprobación de tipos
cd .. && go test -race ./...                             # tests de Go (necesita frontend/dist)
```

## Arquitectura

Arquitectura limpia / hexagonal: las reglas de negocio no hacen entrada/salida y están cubiertas por tests.

```
desahogo/
├── desahogo_app/                 app de escritorio con Wails
│   ├── main.go                   raíz de composición de la app
│   ├── cmd/desahogo/             raíz de composición de la línea de comandos
│   ├── internal/                 un paquete de Go por funcionalidad, con los tests junto al código
│   │   ├── domain/               reglas puras: category, cleanup, recommendation, history, autoclean, duplicates, apps, settings, volume
│   │   ├── application/          casos de uso: scan (con mapa de espacio e historial), clean, recommendations, duplicates, uninstaller, autoclean, move, monitor
│   │   │   └── ports/            interfaces de las que dependen los casos de uso (Walker, TrashBin, DiskStats, …)
│   │   ├── infrastructure/
│   │   │   ├── fswalk/           recorrido concurrente de archivos y medidor de tamaño
│   │   │   ├── filehash/         hashes de inicio/fin y completos para duplicados
│   │   │   ├── filecopy/         copia en streaming verificada con SHA-256 para mover a un disco
│   │   │   ├── execrun/          ejecutor de comandos de una lista cerrada (sin shell)
│   │   │   ├── appinfo/          datos de las apps (Info.plist, último uso)
│   │   │   ├── settingsfile/     ajustes en un JSON privado
│   │   │   ├── historyfile/      historial privado de análisis y espacio libre
│   │   │   ├── autocleanlog/     registro privado de la limpieza automática
│   │   │   ├── loginitem/        LaunchAgent que abre Desahogo al iniciar sesión
│   │   │   ├── oplock/           bloqueo que impide que la app y la CLI limpien a la vez
│   │   │   └── macos/            trash, system, volumes, syscmd, window, statusitem (barra de menús), notify
│   │   └── interfaces/
│   │       ├── desktop/          bindings de Wails, eventos y menús
│   │       └── cli/              comandos, opciones y salida de desahogo
│   └── frontend/                 React + TypeScript + Tailwind (atomic design, i18n)
│       ├── src/app/              contenedor de la app, providers y atajos de teclado
│       ├── src/features/         una carpeta por sección: components, containers, hooks, lib
│       ├── src/shared/           atoms → templates, hooks y lib que usan varias funcionalidades
│       ├── src/i18n/             catálogos de idiomas y provider
│       └── tests/                tests unitarios, con la misma estructura que src/
├── desahogo_docs/                icono y capturas
├── packaging/homebrew/           plantillas del cask y de la fórmula de la CLI
├── scripts/                      make-dmg.sh, make-cli.sh, update-cask.sh, changelog-section.sh
└── .github/workflows/            CI y publicación
```

## Publicar una versión

Ver la sección [Releases](CONTRIBUTING.md#releases) de la guía de contribución: se cierra la versión en el
[CHANGELOG](CHANGELOG.md), se sube un tag y GitHub Actions compila el DMG universal y el paquete de la línea de
comandos, publica la versión con sus notas y actualiza el cask y la fórmula `desahogo-cli` de Homebrew.

## Changelog

Consulta [CHANGELOG.md](CHANGELOG.md) para ver qué cambió en cada versión, o la
[página de versiones](https://github.com/P0ND4/desahogo/releases).

## Contribuir

¡Las contribuciones son bienvenidas! Lee la **[guía de contribución](CONTRIBUTING.md)** (en inglés) para
la configuración, la arquitectura, los tests y el proceso de pull requests. `main` está protegido: cada
cambio entra por un pull request que pasa el CI y aprueba el mantenedor.

Mantén intactas las reglas de seguridad: Desahogo nunca borra nada de forma permanente sin una acción
explícita del usuario, y la limpieza rápida solo toca datos que se regeneran solos. ¿Encontraste un
problema de seguridad? Repórtalo [en privado](https://github.com/P0ND4/desahogo/security/advisories/new).

## Licencia

[MIT](LICENSE). La paleta de colores está inspirada en el degradado de Gemini de Google. Desahogo no está
afiliado a Google ni a Apple.
