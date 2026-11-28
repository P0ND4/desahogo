<div align="center">

<img src="desahogo_docs/assets/icon-256.png" width="128" alt="Ícone do Desahogo"/>

# Desahogo

**Dê espaço para o seu Mac respirar.**

Veja *tudo* o que há no seu disco, organizado por categoria, e libere espaço com segurança em um clique.
Código aberto, nativo, apenas para macOS.

[English](README.md) · [Español](README.es.md) · **Português (Brasil)** · [Français](README.fr.md) · [Deutsch](README.de.md) · [Italiano](README.it.md) · [Nederlands](README.nl.md) · [日本語](README.ja.md) · [简体中文](README.zh-Hans.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [Türkçe](README.tr.md)

*Esta tradução pode estar desatualizada em relação ao README em inglês.*

[![Download DMG](https://img.shields.io/badge/Download-Desahogo.dmg-9B72CB?style=for-the-badge&logo=apple&logoColor=white)](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)
[![Homebrew](https://img.shields.io/badge/brew-install-4285F4?style=for-the-badge&logo=homebrew&logoColor=white)](#homebrew)

[![CI](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml/badge.svg)](https://github.com/P0ND4/desahogo/actions/workflows/ci.yml)
![macOS 11+](https://img.shields.io/badge/macOS-11%2B-131314)
![Apple Silicon & Intel](https://img.shields.io/badge/Apple%20Silicon%20%26%20Intel-universal-131314)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/License-MIT-D96570)](LICENSE)

<img src="desahogo_docs/screenshots/done.png" alt="Painel do Desahogo mostrando o uso do disco por categoria" width="900"/>

</div>

## Por quê

SSDs pequenos enchem rápido, e a maior parte do espaço vai para coisas que você nunca vê: imagens do Docker, builds do Xcode,
simuladores, `node_modules`, caches de apps, registros… O Desahogo percorre **cada arquivo do seu disco de inicialização**
(milhões de arquivos em cerca de 30 segundos), agrupa tudo em categorias e mostra exatamente o que está ocupando o seu espaço.

## Recursos

- **Análise do disco inteiro por categoria**: Aplicativos, Sistema, Dados de apps, Caches, Registros, Desenvolvedor, Downloads,
  Fotos, Vídeos, Áudio, Documentos, Arquivos e instaladores, Backups de dispositivos, Lixo e Outros.
- **O que importa, agrupado**: cada `.app`, pasta de cache, `node_modules`, build de projeto do Xcode ou backup de iPhone
  aparece como um único item com o seu tamanho real e número de arquivos.
- **Maiores arquivos** de todo o disco.
- **Limpeza rápida**: um botão que só mexe em dados que os apps recriam sozinhos (caches de apps, registros, DerivedData do Xcode,
  caches do simulador, caches do npm e do Gradle). Você vê o tamanho de cada um antes de confirmar.
  [O que exatamente ela limpa](#o-que-a-limpeza-rápida-faz).
- **Nunca apaga pelas suas costas**: tudo vai para o **Lixo**, então você pode restaurar. Esvaziar o
  Lixo é uma ação separada e explícita.
- **Proteção**: sua pasta pessoal, Documentos, Mesa, Biblioteca, Chaveiros e os arquivos do sistema nunca podem ser enviados ao Lixo pelo app.
- **Rápido e leve**: analisador concorrente em Go, seguro com links simbólicos, conta hardlinks uma única vez e usa o tamanho real
  (alocado) em disco. O app tem cerca de 7 MB.
- **Privado**: sem acesso à rede, sem telemetria, sem conta.
- **Mais ferramentas**: recomendações (incluindo projetos esquecidos e ferramentas de desenvolvimento), mapa do espaço, histórico,
  duplicados, desinstalador, limpeza automática, mover para um disco externo e alertas na barra de menus. [Veja abaixo](#ferramentas).
- **Linha de comando**: o comando `desahogo` analisa, limpa e recomenda pelo Terminal.
  [Veja abaixo](#linha-de-comando).
- **Continua funcionando em segundo plano**: ao fechar a janela, o Desahogo continua ativo na barra de menus, sem
  ícone no Dock, para que os alertas e a limpeza automática continuem funcionando. Encerre com **Encerrar Desahogo** ou ⌘Q, e ative
  **Abrir ao iniciar sessão** para que ele inicie oculto na barra de menus.
- **Fala o seu idioma**: English, Español, Português (Brasil), Français, Deutsch, Italiano, Nederlands,
  日本語, 简体中文, 한국어, Русский e Türkçe, escolhido automaticamente a partir do macOS e alterável a qualquer momento.
  [Adicione o seu](CONTRIBUTING.md#add-a-language).
- **Feito para qualquer tela**: tela cheia nativa (botão verde ou ⌃⌘F), clique duplo na barra superior para ampliar e um
  layout que cresce com a janela.

<div align="center">
<img src="desahogo_docs/screenshots/clean.png" alt="Janela da limpeza rápida" width="440"/>
<img src="desahogo_docs/screenshots/scanning.png" alt="Análise em andamento" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/done-es.png" alt="Desahogo em espanhol" width="880"/>
</div>

## Ferramentas

Além da visão geral, o Desahogo tem uma barra lateral com mais seis seções (⌘1–⌘7):

| Ferramenta | O que faz |
| --- | --- |
| **Recomendações** | Diz *o que fazer* e faz com um clique usando o comando oficial de cada ferramenta: `docker system prune`, `brew cleanup`, `xcrun simctl delete unavailable`, suporte a dispositivos e arquivos antigos do Xcode, Downloads que você não abre há 90 dias e arquivos grandes intocados há 6 meses. Também lista os **instantâneos locais do Time Machine** e o espaço purgável que o macOS esconde do Finder. Veja [o que ele detecta para desenvolvedores](#recomendações-para-desenvolvedores). |
| **Mapa do espaço** | Um treemap interativo do disco inteiro. Clique em uma pasta para abri-la, volte pela trilha de navegação, mostre ou envie qualquer pasta ao Lixo. |
| **Histórico** | Cada análise salva um pequeno resumo, e o espaço livre é medido ao longo do tempo. Veja um gráfico do seu espaço livre (7 dias, 30 dias, 90 dias ou tudo) e *o que cresceu* entre duas análises, por pasta e por categoria: "Docker +3,2 GB esta semana". |
| **Duplicados** | Encontra arquivos idênticos por tamanho e depois por hash. Sempre mantém pelo menos uma cópia, sinaliza clones APFS (que liberam menos espaço) e deixa você escolher quais cópias vão para o Lixo. |
| **Desinstalador** | Remove um app junto com os seus restos em `~/Library` (Application Support, Caches, Preferences, Containers…), identificados exatamente pelo bundle id ou pelo nome. |
| **Barra de menus e alertas** | Espaço livre sempre visível na barra de menus, ações rápidas e uma notificação quando você fica abaixo do seu limite (10 GB por padrão). |
| **Limpeza automática** | Nos Ajustes, escolha quais fontes seguras limpar diariamente, semanalmente ou mensalmente: caches de apps, registros, DerivedData do Xcode, caches do simulador, do npm e do Gradle, caches de pacotes, caches do Slack/Discord/Spotify, arquivos de suporte a dispositivos e dependências de projetos esquecidos. Tudo vai para o **Lixo**, nunca executa ações permanentes, e uma notificação informa quanto foi liberado ("O Desahogo liberou 3,2 GB"). |
| **Mover para um disco externo** | Para arquivos grandes que você quer manter (vídeos, ISOs, backups de iPhone): escolha um disco conectado na Visão geral ou no Mapa de espaço. Cada arquivo é copiado, lido de volta e verificado com SHA-256; o original só vai para o Lixo depois que a cópia é verificada. |
| **Ajustes** | Limite de alerta, opções da barra de menus, continuar ativo ao fechar a janela, abrir ao iniciar sessão, idioma e limpeza automática. |

**Segurança em primeiro lugar:** remoções de arquivos sempre vão para o Lixo. Ações que apagam permanentemente (Docker, Homebrew,
simuladores, instantâneos, modelos do Ollama) são marcadas como *Permanente*, mostram o comando exato que será executado e exigem uma
confirmação explícita. Os comandos vêm de uma lista fixa de permissões; a interface só envia um ID.

<div align="center">
<img src="desahogo_docs/screenshots/recommendations.png" alt="Recomendações" width="440"/>
<img src="desahogo_docs/screenshots/map.png" alt="Mapa do espaço" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/duplicates.png" alt="Duplicados" width="440"/>
<img src="desahogo_docs/screenshots/uninstaller.png" alt="Desinstalador" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/history.png" alt="Histórico" width="440"/>
<img src="desahogo_docs/screenshots/move.png" alt="Mover para um disco externo" width="440"/>
<br/>
<img src="desahogo_docs/screenshots/settings.png" alt="Ajustes com a limpeza automática" width="440"/>
</div>

### Recomendações para desenvolvedores

As recomendações também procuram o espaço que as ferramentas de desenvolvimento deixam para trás:

| Recomendação | O que encontra | Como limpa |
| --- | --- | --- |
| **Projetos esquecidos** | `node_modules`, `.venv`, `target` (Rust), `bin`/`obj` (.NET), `build`, `Pods` e `.gradle` dentro de projetos que você não mexe há mais de 90 dias | Lixo; `npm install`, `dotnet build` e similares os recriam |
| **Runtimes do simulador iOS** | Versões do simulador baixadas pelo Xcode (5–8 GB cada); a mais recente de cada plataforma começa desmarcada | `xcrun simctl runtime delete` (permanente) |
| **Android** | Emuladores (desmarcados por padrão: guardam seus apps e dados) e imagens de sistema do SDK | Lixo |
| **Modelos de IA** | Modelos do Ollama e do LM Studio | `ollama rm` (permanente) ou Lixo para o LM Studio |
| **Caches de pacotes** | Downloads do pip, Cargo, NuGet e CocoaPods | Lixo |
| **conda** | Cache de pacotes | `conda clean --all` (permanente) |
| **Caches de apps** | Caches do Slack, Discord e Spotify, ignorados enquanto o app está aberto | Lixo |

Expanda qualquer cartão para ver cada item e escolher quais limpar.

## O que a limpeza rápida faz

A limpeza rápida move o **conteúdo** destas pastas para o Lixo. As pastas em si permanecem, e os apps e
ferramentas recriam o que precisarem na próxima vez que forem executados:

| Local | O que contém | O que acontece depois |
| --- | --- | --- |
| `~/Library/Caches` | Arquivos temporários de apps (navegadores, Spotify, Homebrew…) | Os apps os recriam; a primeira abertura pode ser um pouco mais lenta |
| `~/Library/Logs` | Registros antigos de diagnóstico e de falhas | Nada: são histórico |
| `~/Library/Developer/Xcode/DerivedData` | Produtos de build do Xcode | O Xcode recompila o projeto na próxima vez |
| `~/Library/Developer/CoreSimulator/Caches` | Caches do Simulador iOS | Recriados quando o simulador é aberto |
| `~/.npm/_cacache` | Pacotes do npm baixados | O npm baixa de novo quando necessário |
| `~/.gradle/caches` | Dependências e caches de build do Gradle | O Gradle baixa ou compila de novo |

Antes de confirmar, você vê quanto cada um ocupa e pode desativar qualquer um. Ela nunca mexe nos seus
documentos, fotos, projetos, `node_modules` ou apps instalados.

Itens em uso ou protegidos pelo macOS são ignorados, e o app mostra quais foram. **Importante:** o
espaço só é liberado de fato quando você esvazia o Lixo. O Desahogo oferece fazer isso no final, com uma
confirmação separada.

## Linha de comando

O comando `desahogo` reutiliza o mesmo núcleo em Go do app:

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

Todo comando é uma simulação a menos que você passe `--yes`, e `--yes` só move itens para o **Lixo**.
Recomendações que executam um comando ou apagam permanentemente nunca são executadas pelo Terminal: o seu
comando exato é exibido para que você o execute pelo app, onde ele pode ser confirmado. Adicione `--json` para uma
saída legível por máquina. Ele nunca faz perguntas e nunca usa a rede. Códigos de saída: `0` ok, `1` erro,
`2` erro de uso.

## Instalação

### Download

1. Baixe **[Desahogo.dmg](https://github.com/P0ND4/desahogo/releases/latest/download/Desahogo.dmg)**.
2. Abra-o e arraste o **Desahogo** para **Aplicativos**.
3. Na primeira vez, o macOS dirá que não pode verificar o desenvolvedor (veja [por quê](#por-que-o-aviso-do-gatekeeper)).
   Abra **Ajustes do Sistema → Privacidade e Segurança**, role para baixo e clique em **Abrir Mesmo Assim**.
   Ou execute uma vez no Terminal:

   ```bash
   xattr -dr com.apple.quarantine /Applications/Desahogo.app
   ```

### Homebrew

```bash
brew install --cask p0nd4/tap/desahogo
```

O cask remove o atributo de quarentena para você, então ele abre sem o aviso. Para atualizar:

```bash
brew update && brew upgrade --cask desahogo
```

### Conceda Acesso Total ao Disco (recomendado)

O macOS esconde Mail, Mensagens, Safari e outras pastas protegidas de todos os apps até que você permita.
Para analisar absolutamente tudo: **Ajustes do Sistema → Privacidade e Segurança → Acesso Total ao Disco → ative o Desahogo**,
depois reabra o app. O Desahogo mostra um aviso com um atalho quando a permissão está faltando.

### Permita as notificações (para os alertas)

Os alertas de pouco espaço e o resumo da limpeza automática são notificações do macOS. Como o Desahogo não é
notarizado, o macOS pode bloqueá-las silenciosamente. Abra **Ajustes → Alertas de pouco espaço → Abrir ajustes de notificações**
(ou **Ajustes do Sistema → Notificações → Desahogo**) e ative **Permitir notificações**, depois use **Enviar alerta
de teste** para conferir. Se o macOS continuar recusando, o Desahogo avisa você em vez de fingir que o alerta foi enviado.

### Por que o aviso do Gatekeeper?

O Desahogo é gratuito e de código aberto e é distribuído sem uma conta paga de Apple Developer, por isso é
**assinado ad hoc, mas não notarizado**. O código que você executa é o código deste repositório, compilado pelo
[GitHub Actions](.github/workflows/release.yml) a cada versão. Você sempre pode [compilá-lo você mesmo](#compilar-a-partir-do-código-fonte).

## Compilar a partir do código-fonte

Requisitos: macOS 11+, Go 1.26+, Node 22+, Xcode Command Line Tools e a CLI do Wails.

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
git clone https://github.com/P0ND4/desahogo.git
cd desahogo/desahogo_app

wails dev                                  # run with hot reload
wails build -platform darwin/universal     # build/bin/Desahogo.app
```

Gerar um DMG (requer `brew install create-dmg`):

```bash
scripts/make-dmg.sh v0.1.0                 # dist/Desahogo.dmg
```

Compilar a ferramenta de linha de comando (só Go e as Xcode Command Line Tools, sem Node nem Wails):

```bash
cd desahogo_app && go build -o desahogo ./cmd/desahogo   # ./desahogo help
scripts/make-cli.sh v0.1.0                 # dist/desahogo-cli-0.1.0-macos-universal.tar.gz (from the repo root)
```

Ver a interface no navegador com dados de demonstração (sem Wails):

```bash
cd desahogo_app/frontend && npm install && npm run dev
# open http://localhost:5173/?demo=done   (scenes: idle, scanning, done, clean, cleaned)
# add &section=recommendations|spaceMap|history|duplicates|uninstaller|settings to open a tool
```

## Testes

```bash
cd desahogo_app/frontend && npm test && npm run build   # frontend unit tests + typecheck
cd .. && go test -race ./...                             # Go tests (needs frontend/dist)
```

## Arquitetura

Arquitetura limpa / hexagonal: as regras de negócio não fazem entrada/saída e são totalmente cobertas por testes unitários.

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

## Publicar uma versão

Envie uma tag e o GitHub Actions compila o DMG universal e o tarball da ferramenta de linha de comando e publica a versão:

```bash
git tag v0.1.0 && git push origin v0.1.0
```

Para atualizar automaticamente o cask do Homebrew e a fórmula `desahogo-cli`, crie o repositório `<owner>/homebrew-tap` (com pelo menos um
README em `main`), adicione a ele uma chave de deploy SSH com acesso de escrita e guarde a chave privada como o secret
`HOMEBREW_TAP_DEPLOY_KEY` deste repositório.

## Histórico de alterações

Consulte o [CHANGELOG.md](CHANGELOG.md) para ver o que mudou em cada versão, ou a
[página de versões](https://github.com/P0ND4/desahogo/releases).

## Contribuir

Contribuições são bem-vindas! Leia o **[guia de contribuição](CONTRIBUTING.md)** (em inglês) para configuração, arquitetura,
testes e o processo de pull request. A `main` é protegida: toda mudança passa por um pull request que
passa no CI e é aprovado pelo mantenedor.

Mantenha as regras de segurança intactas: o Desahogo nunca apaga nada permanentemente sem uma ação explícita do
usuário, e a limpeza rápida só atinge dados que se recriam sozinhos. Encontrou um problema de segurança? Relate-o
[em particular](https://github.com/P0ND4/desahogo/security/advisories/new).

## Licença

[MIT](LICENSE). A paleta de cores é inspirada no degradê do Gemini, do Google. O Desahogo não tem vínculo
com o Google nem com a Apple.
