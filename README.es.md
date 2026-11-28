<div align="center">

<img src="desahogo_docs/assets/icon-256.png" width="128" alt="Icono de Desahogo"/>

# Desahogo

**Dale a tu Mac espacio para respirar.**

Mira *todo* lo que hay en tu disco, ordenado por categorías, y libera espacio de forma segura con un clic.
Código abierto, nativo, solo para macOS.

[English](README.md) · **Español**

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
- **Más herramientas**: recomendaciones, mapa de espacio, duplicados, desinstalador y alertas en la barra de menús. [Ver abajo](#herramientas).
- **Habla tu idioma**: inglés y español, elegido automáticamente según tu macOS y con selector en la app.
  [Añade el tuyo](CONTRIBUTING.md#add-a-language).
- **Para cualquier pantalla**: pantalla completa nativa (botón verde o ⌃⌘F), doble clic en la barra
  superior para ampliar la ventana y un diseño que crece con ella.

<div align="center">
<img src="desahogo_docs/screenshots/scanning.png" alt="Análisis en curso" width="440"/>
<img src="desahogo_docs/screenshots/clean.png" alt="Limpieza rápida" width="440"/>
</div>

## Herramientas

Además del análisis, Desahogo tiene una barra lateral con seis herramientas (⌘1–⌘6):

| Herramienta | Qué hace |
| --- | --- |
| **Recomendaciones** | Te dice *qué hacer* y lo hace con un clic usando el comando oficial de cada herramienta: `docker system prune`, `brew cleanup`, `xcrun simctl delete unavailable`, soporte de dispositivos y archivos antiguos de Xcode, Descargas que no abres desde hace 90 días y archivos grandes sin tocar desde hace 6 meses. También muestra las **instantáneas locales de Time Machine** y el espacio purgable que Finder no enseña. |
| **Mapa de espacio** | Un treemap interactivo de todo el disco. Haz clic en una carpeta para abrirla, vuelve con las migas de pan y muestra o manda a la Papelera cualquier carpeta. |
| **Duplicados** | Encuentra archivos idénticos por tamaño y después por hash. Siempre conserva al menos una copia, marca los clones de APFS (que liberan menos espacio) y te deja elegir qué copias van a la Papelera. |
| **Desinstalar apps** | Elimina una app junto con sus restos en `~/Library` (Application Support, Caches, Preferences, Containers…), buscados por coincidencia exacta del identificador o del nombre. |
| **Barra de menús y alertas** | El espacio libre siempre visible en la barra de menús, acciones rápidas y una notificación cuando bajas del umbral (10 GB por defecto). |
| **Ajustes** | Umbral de aviso, opciones de la barra de menús, seguir abierto al cerrar la ventana e idioma. |

**La seguridad primero:** los archivos siempre van a la Papelera. Las acciones que borran de forma
permanente (Docker, Homebrew, simuladores, instantáneas) aparecen como *Permanente*, muestran el comando
exacto que se ejecutará y piden una confirmación explícita. Los comandos salen de una lista cerrada; la
interfaz solo envía un identificador.

<div align="center">
<img src="desahogo_docs/screenshots/recommendations.png" alt="Recomendaciones" width="440"/>
<img src="desahogo_docs/screenshots/map-es.png" alt="Mapa de espacio" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/duplicates.png" alt="Duplicados" width="440"/>
<img src="desahogo_docs/screenshots/uninstaller.png" alt="Desinstalar apps" width="440"/>
</div>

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

Ver la interfaz en el navegador con datos de demostración (sin Wails):

```bash
cd desahogo_app/frontend && npm install && npm run dev
# abre http://localhost:5173/?demo=done   (escenas: idle, scanning, done, clean, cleaned)
# añade &section=recommendations|spaceMap|duplicates|uninstaller|settings para abrir una herramienta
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
│   ├── main.go                   raíz de composición
│   ├── internal/
│   │   ├── domain/               categorías, clasificador, agregación, reglas de limpieza (puro)
│   │   ├── application/          casos de uso: Scan, QuickClean, Recommendations, Duplicates, Uninstaller, SpaceMap, Monitor + puertos
│   │   ├── infrastructure/
│   │   │   ├── fswalk/           recorrido concurrente de archivos y medidor de tamaño
│   │   │   ├── filehash/         hashes de inicio/fin y completos para duplicados
│   │   │   ├── execrun/          ejecutor de comandos de una lista cerrada (sin shell)
│   │   │   ├── appinfo/          datos de las apps (Info.plist, último uso)
│   │   │   ├── settingsfile/     ajustes en un JSON privado
│   │   │   └── macos/            Papelera, espacio libre y purgable, acceso total, ventana, barra de menús, notificaciones
│   │   └── interfaces/desktop/   bindings de Wails, eventos y menús
│   └── frontend/                 React + TypeScript + Tailwind (atomic design, i18n)
├── desahogo_docs/                icono y capturas
├── packaging/homebrew/           plantilla del cask
├── scripts/                      make-dmg.sh, update-cask.sh, changelog-section.sh
└── .github/workflows/            CI y publicación
```

## Publicar una versión

Ver la sección [Releases](CONTRIBUTING.md#releases) de la guía de contribución: se cierra la versión en el
[CHANGELOG](CHANGELOG.md), se sube un tag y GitHub Actions compila el DMG universal, publica la versión con
sus notas y actualiza el cask de Homebrew.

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
