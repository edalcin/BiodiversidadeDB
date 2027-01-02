# Biodiversidade.Online — Base DuckDB de Espécies e Ocorrências

Script Go único que baixa DwC-A de fontes IPT (taxa + ocorrências) e grava um arquivo DuckDB local, harmonizado em Darwin Core. Sem servidor web, sem Bun, sem TypeScript, sem MongoDB, sem Docker/CI.

## Documentação

Comece por [`docs/proximosPassos.md`](docs/proximosPassos.md) (estado atual) e [`docs/index.md`](docs/index.md) (índice). O README traz a visão geral; [`docs/arquitetura.md`](docs/arquitetura.md), os diagramas C4; [`docs/banco-de-dados.md`](docs/banco-de-dados.md), as tabelas e consultas.

Ao mudar o comportamento do programa, atualize esses documentos no mesmo commit.

## Stack

- **Go 1.25+** — único runtime necessário
- **DuckDB** — arquivo local único (`biodiversidade.duckdb`, gitignored), via `github.com/marcboeker/go-duckdb` (CGO — exige compilador C no PATH)
- **Dependências diretas**: `go-duckdb` e `godotenv` apenas

## Layout

```
/
├── main.go                # Único ponto de entrada (fauna+flora, depois ocorrências, sequencial)
├── ipt_sources.csv        # Registro único de fontes IPT (coluna tipo: taxa | ocorrencias)
├── internal/
│   ├── config/             # .env loading + validação
│   ├── dwca/                # Parser DwC-A streaming (sem deps externas)
│   ├── ingest/               # Harmonização: filtro rank, PT→EN, coerção, merge de extensões
│   ├── duckstore/             # Upsert idempotente, delete-not-seen, auditoria (ingest_runs)
│   ├── verbose/                # slog wrapper + signal handling
│   └── version/                 # versão via ldflags
├── dataClean/              # Especificação da limpeza pós-carga das ocorrências (sem código ainda)
├── docs/adr/               # Decisões de arquitetura
├── docs/arquitetura.md      # Diagramas C4 e fluxo da carga
├── docs/banco-de-dados.md   # Tabelas, chaves e consultas
├── docs/imagens/            # Telas do README (claro e escuro)
├── docs/edicao-anual.md     # Conteúdo da edição anual dos relatórios
├── recursos/icone.svg       # Ícone do projeto
├── referencias/             # PDFs de terceiros (IBGE, bdc); fora de docs/, que será o site
├── CONTEXT.md                 # Glossário de domínio
└── go.mod / go.sum
```

## Comandos principais

```bash
# CGO é obrigatório (driver DuckDB) — defina CC se necessário no Windows
export CGO_ENABLED=1

# Compilar
go build -trimpath -ldflags="-s -w" -o bin/ .

# Testes e análise estática
go test ./...
go vet ./...

# Dry run (sem gravação no DuckDB nem no ipt_sources.csv)
go run . --dry-run

# Só atualizar ipt_sources.csv / só ingerir com o CSV atual
go run . -update-sources
go run . -skip-update-sources
```

## Regras obrigatórias

- **Nunca criar branch** — todos os commits vão para `main` diretamente
- **Nunca commitar credenciais** — usar `.env` local (gitignored); `.env.example` apenas com placeholders/defaults
- **Nunca adicionar dependências externas** sem justificativa forte — stdlib Go resolve a maior parte
- **Sem Docker, sem workflows GitHub** — execução manual/agendada pelo operador
- **Nunca versionar `biodiversidade.duckdb`** — gerado pela execução, gitignored
- **NEVER CANCEL** builds ou testes — todos completam em segundos

## Configuração

Todas as variáveis têm defaults sensatos (ver `.env.example`):

```dotenv
DB_PATH=./biodiversidade.duckdb
IPT_SOURCES_CSV=./ipt_sources.csv
# demais variáveis têm defaults em internal/config/config.go
```

## Convenções de código

- Pacotes em `internal/` são compartilhados por todo o pipeline (um único binário agora, não mais três)
- `main.go`: parse flags → config.Load → duckstore.Connect → LoadIPTSources → refreshSources (atualiza o CSV, ADR 0006) → ingest.Run por fonte → download do GBIF com coleções estrangeiras (ADR 0007, exige GBIF_USER/GBIF_PWD) → exit code
- Logging via `log/slog` com handler configurável (text/json); usar `log.Info/Warn/Error` com campos estruturados
- Erros tipados: `*config.ConfigError` → exit 2; download → exit 3; archive → exit 4; duckdb → exit 5
- Testes unitários em `internal/dwca/` e `internal/ingest/` usando stdlib `testing`; sem mocks de banco

## Arquitetura — Posição atual

Este repositório é de propósito único: baixar, harmonizar e gravar dados de espécies e ocorrências num único arquivo DuckDB. As páginas de visualização e os futuros relatórios de rodada ficam só no servidor web (`S:\appsdata\web.dalc.in\BiodiversidadeDB`, <https://web.dalc.in/BiodiversidadeDB/>), nunca neste repositório, nem os programas que geram os dados delas. **Em transição:** a [ADR 0008](docs/adr/0008-resultados-no-github-pages.md) decidiu publicar uma edição anual pelo GitHub Pages, em `docs/<ano>/`. Até a revisão no [ticket 192](https://github.com/edalcin/BiodiversidadeDB/issues/192), a regra acima vale para as páginas atuais, e nenhuma página entra em `docs/`, nem protótipo. Não há mais suite multi-contexto (Curadoria/Enriquecimento/Apresentação foram removidos do escopo).

Ver `docs/arquitetura.md` para os diagramas C4. Ver `docs/adr/` para as decisões de arquitetura (DuckDB, script único, esquema fixo, tabelas de extensão).

## Regras de transformação de `taxon` (fauna/flora)

- **Filtro de rank**: aceitar somente `ESPECIE`, `SUB_ESPECIE`, `VARIEDADE`, `FORMA` (PT) ou `SPECIES`, `SUBSPECIES`, `VARIETY`, `FORM` (EN), case-insensitive. Grupos supra-específicos rejeitados (`internal/ingest/taxa_transform.go:shouldKeepTaxon`).
- **Extensões normalizadas**: `distribution.txt`, `vernacularname.txt`, `speciesprofile.txt`, `resourcerelationship.txt`, `reference.txt`, `typesandspecimen.txt` viram tabelas próprias (`taxon_*`), FK `taxonID`, com a mesma lógica de merge/dedup de antes. A Flora publica forma de vida, hábitat e vegetação em um JSON na coluna `lifeForm` de `speciesprofile.txt`; a vegetação vai para `taxon_distribution` (`parseFloraProfile`).
- **IDs**: `taxonID` e as referências a outros táxons levam prefixo de origem, `P` (flora) ou `A` (fauna) (`prefixTaxonIDs`).
- **Campos computados**: `canonicalName` (`genus + specificEpithet [+ infraspecificEpithet]`), `flatScientificName` (`scientificName` lowercase + strip non-alphanum).
- **Schema-alvo**: colunas fixas Darwin Core em `internal/duckstore/schema.go` (ver [ADR 0003](docs/adr/0003-esquema-fixo-darwin-core.md)).

## Metadados dos conjuntos de dados

A tabela `dataset` (uma linha por `datasetID`) guarda o EML da versão carregada, lido em `internal/dwca/eml.go`. `dwcaVersion` vem do sufixo `/v<versão>` do `packageId`, nunca de `dateStamp`. É texto: `1.10` ≠ `1.1`.

## Identificador de `occurrence`

`resolveID` (`internal/ingest/pipeline.go`): `occurrenceID` só com dígitos ganha o prefixo `<tag>:`; ausente, vira `instituição:coleção:catálogo`. A chave é única entre todas as fontes, então um ID local repetido sobrescreve o registro de outra coleção.

## Agent skills

### Issue tracker

Issues live as GitHub issues, managed via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Domain docs

Single-context layout (`CONTEXT.md` + `docs/adr/` at the repo root). See `docs/agents/domain.md`.
