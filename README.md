# TimeTracker

**Português** | [English](README.en.md)

App desktop para controlar as horas dedicadas a cada projeto/tarefa. Um clique no card
inicia a tarefa; trocar de card pausa a anterior. Tudo local, sem conta, sem nuvem.

Feito com **Go + Wails v2**. Frontend em HTML/CSS/JS puro, sem Node nem bundler.

<p align="center">
  <img src="docs/timetrack.png" alt="Tela de tarefas" width="340">
  <img src="docs/relatorio.png" alt="Tela de relatório" width="340">
</p>

## Motivação

Quem trabalha em vários projetos e alterna entre código, alinhamentos, suporte e decisões
técnicas chega ao fim do dia sem clareza real de para onde o esforço foi. Sem visibilidade,
perde-se previsibilidade. Planilhas dependem de disciplina manual; ferramentas tradicionais
criam atrito demais no meio da rotina.

O TimeTracker dá rastreabilidade sem interromper o fluxo de trabalho: um clique troca de
contexto, e o acumulado do dia fica sempre visível.

### Decisões de projeto

- **Fricção zero ganha de feature.** Em ferramenta de acompanhamento, qualquer clique extra
  leva ao abandono. Por isso roda offline, com arquivos locais e sem login.
- **Precisão gera confiança nos dados.** Arredondar o total do dia para HH:MM fazia o número
  "pular" na tela. O total é exibido com precisão de segundos.
- **Simplicidade arquitetural.** Go + Wails v2 com frontend em HTML/CSS/JS puro, sem Node nem
  bundler. Backend dividido por responsabilidade (config, storage, timer, report), com
  testes unitários, persistência em JSON e histórico append-only em JSONL, num único executável.

## Funcionalidades

- Cards de tarefa coloridos, com total acumulado do dia (precisão de segundos)
- Apenas uma tarefa ativa por vez
- Janela sempre no topo; posição e tamanho lembrados
- Recuperação de interrupção (queda de energia/fechamento abrupto) sem perder o tempo
- Relatório por período com exportação CSV
- Dados em arquivos locais (`data/`): `current.json`, `daily-summary.json`, `sessions.jsonl`

## Configuração

Copie `config.example.json` para `config.json` e edite suas tarefas:

```json
{ "tasks": [ { "id": "projeto_a", "name": "Projeto A", "color": "#2563EB" } ] }
```

Se `config.json` não existir, um padrão é criado ao abrir. O arquivo e a pasta `data/`
ficam ao lado do executável e não são versionados.

## Build

Requisitos: Go 1.25+, WebView2 (já presente no Windows 11).

Com o CLI do Wails (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`):

    wails build

Só com Go (o exe sai sem ícone/manifest do Windows):

    go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o build/bin/TimeTracker.exe .

## Desenvolvimento

    wails dev      # serve frontend/ direto do disco; recarregue a janela ao editar
    go test ./...  # testes do backend (config, storage, timer, report)

## Estrutura

    main.go, app.go      bindings Wails, janela, ticker
    internal/config      carga do config.json
    internal/storage     persistência (JSON/JSONL)
    internal/timer       regras de negócio: seleção, pausa, recuperação
    internal/report      agregação por período e CSV
    frontend/            UI (index.html, app.js, styles.css)

## Licença

MIT
