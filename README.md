<p align="center">
  <img src="recursos/icone.svg" alt="Ícone do Biodiversidade.Online" width="128" height="128">
</p>

<h1 align="center">Biodiversidade.Online</h1>

<p align="center">
  <strong>A biodiversidade do Brasil em um único arquivo.</strong><br>
  Fauna, flora, fungos e coleções científicas, reunidos em um banco DuckDB no seu computador.
</p>

<p align="center">
  <a href="https://github.com/edalcin/BiodiversidadeDB/releases/tag/v7.0"><img src="https://img.shields.io/badge/vers%C3%A3o-7.0-2C7A58" alt="Versão 7.0"></a>
  <a href="https://doi.org/10.5281/zenodo.25767002"><img src="https://zenodo.org/badge/DOI/10.5281/zenodo.25767002.svg" alt="DOI 10.5281/zenodo.25767002"></a>
  <img src="https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.25 ou mais novo">
  <img src="https://img.shields.io/badge/DuckDB-arquivo%20local-FFF000?logo=duckdb&logoColor=black" alt="DuckDB, arquivo local">
  <img src="https://img.shields.io/badge/padr%C3%A3o-Darwin%20Core-2C7A58" alt="Padrão Darwin Core">
  <a href="LICENSE"><img src="https://img.shields.io/badge/licen%C3%A7a-GPL%20v3-2EA44F" alt="Licença GPL v3"></a>
</p>

<p align="center">
  <a href="https://web.dalc.in/BiodiversidadeDB/"><strong>Ver o dashboard: dados, estatísticas e mapas</strong></a>
</p>

<p align="center">
  <a href="#o-que-você-pode-perguntar">Exemplos</a> ·
  <a href="#de-onde-vêm-os-dados">Fontes</a> ·
  <a href="#instalar-e-executar">Instalar</a> ·
  <a href="#o-banco-de-dados">Banco de dados</a> ·
  <a href="#como-funciona-por-dentro">Arquitetura</a> ·
  <a href="#documentação">Documentação</a>
</p>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/carga-escuro.png">
  <img src="docs/imagens/carga-claro.png" alt="Terminal com uma carga em andamento: cinco fontes concluídas e a sexta em 65 por cento">
</picture>

Dados sobre espécies brasileiras estão espalhados por centenas de coleções, cada uma com o seu arquivo. O Biodiversidade.Online baixa esses arquivos, padroniza os registros em [Darwin Core](https://dwc.tdwg.org/) e grava tudo em um banco que você consulta com SQL. O programa roda no seu computador, sem servidor.

## O que você pode perguntar

A carga de 2026-12-29 reuniu:

| Registros | |
|---:|---|
| **15.438.723** | espécimes de coleções brasileiras e estrangeiras |
| **3.288.328** | deles guardados em 1.516 coleções de outros países |
| **314.188** | nomes de animais, plantas, algas e fungos |
| **189.694** | são espécies com nome aceito (plantas, algas e fungos) ou válido (animais) |

As consultas abaixo foram feitas nessa base.

### O que se sabe sobre uma espécie?

Nome aceito ou válido, estados e nomes populares, a partir dos catálogos oficiais. Para plantas, algas e fungos, também endemismo e domínios fitogeográficos.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/especie-escuro.png">
  <img width="720" src="docs/imagens/especie-claro.png" alt="Consulta sobre o pau-brasil, com endemismo, domínio Mata Atlântica, oito estados e quatro nomes populares">
</picture>

### Quais coleções a guardam?

Cada registro informa a coleção de origem, a data, o local e o coletor. Coleções brasileiras e estrangeiras aparecem juntas.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/coletas-escuro.png">
  <img width="720" src="docs/imagens/coletas-claro.png" alt="Consulta com as seis coleções que têm mais registros de pau-brasil">
</picture>

### O que as coleções guardam?

Cruze as coleções com os catálogos para resumir registros por família, estado, década ou instituição.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/familias-escuro.png">
  <img width="720" src="docs/imagens/familias-claro.png" alt="Consulta com as seis famílias com mais registros; Fabaceae lidera com 800.797">
</picture>

Mais exemplos em [Banco de dados](docs/banco-de-dados.md#consultas).

## Ver sem instalar

| Página | O que mostra |
|---|---|
| [Dashboard da base limpa](https://web.dalc.in/BiodiversidadeDB/) | Mapas, qualidade dos registros, estados, décadas, espécies, coleções e o que a limpeza mudou |
| [Resumo da base original](https://web.dalc.in/BiodiversidadeDB/resumo.html) | Táxons e ocorrências como as coleções publicaram |

> [!NOTE]
> A base limpa é uma **prévia**. A limpeza foi feita automaticamente e não foi verificada por um especialista. As regras ainda estão em revisão, e os números vão mudar.

## De onde vêm os dados

| Origem | O que traz |
|---|---|
| [Flora e Funga do Brasil](https://ipt.jbrj.gov.br/jbrj/resource?r=lista_especies_flora_brasil) | Plantas, algas e fungos: nomes, sinônimos e distribuição |
| [Catálogo Taxonômico da Fauna do Brasil](https://ipt.jbrj.gov.br/jbrj/resource?r=catalogo_taxonomico_da_fauna_do_brasil) | Animais: nomes, sinônimos e distribuição |
| 647 coleções brasileiras | Espécimes de herbários, museus e coleções zoológicas, publicados em IPTs como SiBBr, JABOT e speciesLink |
| Coleções estrangeiras, via [GBIF](https://www.gbif.org/) | Cerca de 3,3 milhões de espécimes coletados no Brasil e guardados em outros países. Requer uma conta gratuita |

Entram só coleções formadas principalmente por espécimes preservados (`PRESERVED_SPECIMEN`). A lista fica em [`ipt_sources.csv`](ipt_sources.csv) e se atualiza no início de cada carga, a partir dos inventários dos IPTs e do GBIF. Contagens de 2026-12-29.

> [!IMPORTANT]
> Os dados pertencem às instituições que os publicam. Ao usá-los, cite as coleções de origem. Para as coleções estrangeiras, cite também o DOI do download do GBIF, que aparece no relatório final e na tabela `ingest_runs`.

## O que ele faz com os registros

| Etapa | O que muda |
|---|---|
| **Seleção** | Dos catálogos, ficam espécies, subespécies, variedades e formas. |
| **Vocabulário** | `NOME_ACEITO` vira `accepted`, `ESPECIE` vira `species`, e assim por diante. |
| **Tipos** | Datas, coordenadas e contagens deixam de ser texto. Uma data de coleta ilegível vai para `verbatimEventDate`, se esse campo estiver vazio. |
| **Coordenadas** | Valores impossíveis são marcados em `hasSuspectCoordinates`, não apagados. |
| **Identificadores** | Flora e Fauna repetem números. O `taxonID` ganha o prefixo `P` ou `A`. Ocorrências sem identificador recebem um, formado pelo número de catálogo. |
| **Atualização** | Fontes sem mudança são puladas. Registros retirados da origem saem do banco. |

Grafias de país e estado ficam como cada coleção as publicou. A lista completa está em [Harmonizações](docs/harmonizacoes-darwin-core.md).

## Em preparação: limpeza, evidências e edição anual

Estas etapas **ainda não existem no programa**. As três primeiras já estão especificadas; a edição anual está em planejamento. O [dashboard](https://web.dalc.in/BiodiversidadeDB/) mostra uma prévia da limpeza, feita com código de teste:

- **Limpeza das ocorrências:** rotinas que testam e corrigem nomes, locais e datas, sem alterar a base original. Amostras da mesma coleta guardadas em herbários diferentes ajudam a completar e corrigir umas às outras.
- **Relatório para os curadores:** um comando separado e opcional vai gerar, para cada coleção brasileira, um relatório com o que deveria ser corrigido ou acrescentado nos dados da sua coleção. O objetivo é que a correção seja feita na fonte e chegue a todos que usam esses dados.
- **Verificação de evidências:** confere se há material em coleção que comprove o que a Flora e Funga do Brasil e o Catálogo da Fauna declaram para cada espécie.
- **Edição anual dos relatórios:** páginas e um PDF por ano, publicados a partir deste repositório, com comparativo entre os anos. A primeira analisará os dados até 2026.

Acompanhe na [especificação da limpeza](dataClean/index.md) no [relatório para o curador](dataClean/processo.md#o-relatório-para-o-curador), na [verificação de evidências](dataClean/evidencias.md) e na [edição anual](docs/edicao-anual.md).

## Instalar e executar

**Requisitos:** [Go](https://go.dev/dl/) 1.25 ou mais novo e um compilador C, exigido pelo driver do DuckDB. No Windows:

```powershell
winget install -e --id BrechtSanders.WinLibs.POSIX.UCRT
```

No Linux e no macOS, o gcc ou o clang do sistema costuma bastar.

```bash
git clone https://github.com/edalcin/BiodiversidadeDB.git
cd BiodiversidadeDB
go run .
```

A primeira compilação demora mais, por causa do DuckDB. A carga completa levou cerca de 1 hora e gerou um arquivo de 3,8 GB. No fim, o terminal mostra o resumo, como nesta demonstração com 10 fontes:

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/relatorio-escuro.png">
  <img src="docs/imagens/relatorio-claro.png" alt="Fim da carga: dez fontes com sucesso e 1.811.921 registros inseridos em 3 minutos e 33 segundos">
</picture>

Se alguma fonte estiver fora do ar, o programa termina com `exit status 3`, mas grava todas as outras. Execute de novo mais tarde para tentar as que faltaram.

Pode interromper com <kbd>Ctrl</kbd>+<kbd>C</kbd>. Na próxima execução, as fontes concluídas são puladas.

### Opções

| Comando | O que faz |
|---|---|
| `go run .` | Atualiza a lista de fontes e depois o banco |
| `go run . -skip-update-sources` | Atualiza só o banco, com a lista atual |
| `go run . -update-sources` | Atualiza só a lista de fontes |
| `go run . -update-sources -dry-run` | Mostra o que mudaria na lista, sem gravar |
| `go run . -dry-run` | Baixa e valida tudo, sem gravar |

Para gerar um executável em `bin/`: `go build -trimpath -ldflags="-s -w" -o bin/ .`

### Configuração

Tudo é opcional. Para mudar algo, copie [`.env.example`](.env.example) para `.env`.

| Variável | Padrão | Para que serve |
|---|---|---|
| `DB_PATH` | `./biodiversidade.duckdb` | Onde gravar o banco |
| `IPT_SOURCES_CSV` | `./ipt_sources.csv` | Lista de fontes |
| `GBIF_USER`, `GBIF_PWD` | vazio | Conta do gbif.org para as coleções estrangeiras. Use o nome de usuário, não o e-mail |
| `CACHE_DIR` | cache do usuário | Pasta dos downloads. Cada arquivo é apagado depois de processado |
| `BULK_BATCH_SIZE` | `5000` | Registros por lote, até 10.000 |
| `HTTP_TIMEOUT_MIN` | `30` | Limite de cada download, em minutos |
| `LOG_LEVEL`, `LOG_FORMAT` | `info`, `text` | Detalhe e formato do log |

> [!WARNING]
> Bancos criados antes de 2026-12-29 usam `taxonID` sem prefixo. Apague o arquivo e faça uma carga nova.

## O banco de dados

Abra o arquivo com a [CLI do DuckDB](https://duckdb.org/docs/installation/), Python, R ou qualquer ferramenta compatível:

```bash
duckdb -readonly biodiversidade.duckdb
```

| Tabela | Conteúdo |
|---|---|
| `taxon` | Nomes de animais, plantas, algas e fungos: aceitos ou válidos, e sinônimos |
| `occurrence` | Espécimes das coleções |
| `taxon_distribution` | Estados de ocorrência; na Flora, também endemismo, domínios e vegetação |
| `taxon_vernacular_name` | Nomes populares |
| `taxon_species_profile` | Forma de vida e habitat |
| `taxon_reference` | Referências bibliográficas |
| `taxon_types_and_specimen` | Tipos e espécimes de referência |
| `taxon_resource_relationship` | Relações entre nomes |
| `dataset` | Versão do arquivo (`dwcaVersion`), licença, citação e demais metadados de cada conjunto de dados |
| `ingest_runs` | Histórico das cargas, por fonte |

As colunas seguem os termos do Darwin Core. Chaves, cuidados e consultas prontas estão em [Banco de dados](docs/banco-de-dados.md).

## Como funciona por dentro

```mermaid
flowchart LR
    I["IPTs<br/>catálogos e coleções"] --> L["Leitura<br/>arquivos DwC-A"]
    G["GBIF<br/>coleções estrangeiras"] --> L
    L --> H["Harmonização<br/>Darwin Core"]
    H --> D[("biodiversidade.duckdb")]
    D --> Q["Suas consultas SQL"]
```

Um único programa em Go processa as fontes em sequência, porque o DuckDB aceita um processo de escrita por vez.

| Parte | Responsabilidade |
|---|---|
| [`main.go`](main.go) | Opções, ordem das fontes, progresso e relatório |
| [`internal/ingest`](internal/ingest) | Lista de fontes, GBIF e harmonização |
| [`internal/dwca`](internal/dwca) | Download e leitura dos arquivos Darwin Core |
| [`internal/duckstore`](internal/duckstore) | Esquema, gravação em massa e auditoria |
| [`internal/config`](internal/config) | Variáveis de ambiente |

Diagramas C4 e tratamento de falhas em [Arquitetura](docs/arquitetura.md).

### Verificar o código

```bash
go test ./...
go vet ./...
```

## Documentação

- [Banco de dados](docs/banco-de-dados.md): tabelas, chaves e consultas.
- [Harmonizações](docs/harmonizacoes-darwin-core.md): o que muda em cada registro.
- [Arquitetura](docs/arquitetura.md): diagramas, etapas e falhas.
- [Decisões de arquitetura](docs/adr/index.md): os motivos das escolhas.
- [Edição anual dos relatórios](docs/edicao-anual.md): o que a edição vai conter, ainda em planejamento.
- [Limpeza das ocorrências](dataClean/index.md): especificação aprovada, ainda sem código, e problemas medidos na base.
- [Glossário](CONTEXT.md): termos do projeto.
- [Próximos passos](docs/proximosPassos.md): estado atual e pendências.

Encontrou um problema ou tem uma ideia? [Abra uma issue](https://github.com/edalcin/BiodiversidadeDB/issues).

## Autores e licença

[Eduardo Dalcin](https://github.com/edalcin) e [Henrique Pinheiro](https://github.com/Phenome). Código sob a licença [GPL v3](LICENSE).
