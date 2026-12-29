---
type: Architecture
title: Arquitetura
description: Diagramas C4, etapas de uma carga e o que acontece quando algo falha.
tags: [arquitetura, c4, ingestao]
---

# Arquitetura

O Biodiversidade.Online é um único programa em Go. Ele atualiza a lista de fontes, baixa os arquivos Darwin Core, harmoniza os registros e os grava em um arquivo DuckDB. Não há servidor.

Os três primeiros diagramas seguem os níveis do [modelo C4](https://c4model.com/).

## Contexto

```mermaid
flowchart TB
    op(["<b>Operador</b><br/>Executa e consulta"])
    app["<b>biodiversidade-online</b><br/>Baixa, harmoniza e grava<br/>dados de biodiversidade"]
    db[("<b>biodiversidade.duckdb</b><br/>Arquivo local em Darwin Core")]
    tax["<b>Catálogos de táxons</b><br/>Flora e Funga do Brasil<br/>Fauna do Brasil"]
    ipt["<b>IPTs de coleções</b><br/>SiBBr, JABOT, speciesLink<br/>e outros"]
    gbif["<b>GBIF</b><br/>Registro de datasets<br/>e download de ocorrências"]
    op -->|executa| app
    op -->|consulta com SQL| db
    app -->|grava| db
    app -->|baixa DwC-A| tax
    app -->|lê inventários e baixa DwC-A| ipt
    app -->|descobre fontes e pede<br/>coleções estrangeiras| gbif
```

## Contêineres

```mermaid
flowchart TB
    op(["<b>Operador</b>"])
    ext["<b>IPTs e GBIF</b>"]
    subgraph local["Computador do operador"]
        bin["<b>biodiversidade-online</b><br/>Go, linha de comando"]
        csv["<b>ipt_sources.csv</b><br/>Lista de fontes, versionada"]
        db[("<b>biodiversidade.duckdb</b><br/>Táxons, ocorrências, metadados e auditoria")]
    end
    op -->|executa| bin
    bin -->|HTTPS| ext
    bin -->|lê e atualiza| csv
    bin -->|uma conexão de escrita| db
```

## Componentes

```mermaid
flowchart TB
    subgraph bin["biodiversidade-online"]
        main["<b>main</b><br/>Opções, ordem das fontes,<br/>progresso e relatório"]
        config["<b>internal/config</b><br/>Variáveis de ambiente e .env"]
        ingest["<b>internal/ingest</b><br/>Lista de fontes, GBIF<br/>e harmonização"]
        dwca["<b>internal/dwca</b><br/>Download e leitura de DwC-A"]
        store["<b>internal/duckstore</b><br/>Esquema, gravação em massa<br/>e auditoria"]
    end
    ext["<b>IPTs e GBIF</b>"]
    db[("<b>biodiversidade.duckdb</b>")]
    main -->|carrega| config
    main -->|executa por fonte| ingest
    ingest -->|lê registros| dwca
    ingest -->|grava lotes| store
    ingest -->|inventários e pedidos| ext
    dwca -->|baixa arquivos| ext
    store -->|SQL e Appender| db
```

Completam o programa `internal/verbose` (log e sinais) e `internal/version` (versão).

## Etapas de uma carga

```mermaid
sequenceDiagram
    participant P as Programa
    participant I as IPTs
    participant G as GBIF
    participant D as DuckDB
    P->>I: Lê os inventários
    P->>G: Procura datasets de publicadores brasileiros
    P->>P: Atualiza ipt_sources.csv
    P->>G: Pede as coleções estrangeiras (se houver conta)
    loop Cada fonte, táxons primeiro
        P->>I: Baixa o DwC-A
        alt Versão já gravada
            P->>P: Pula a fonte
        else Versão nova
            P->>D: Grava em lotes
            P->>D: Remove o que saiu da fonte
        end
        P->>D: Grava versão e metadados em dataset
        P->>D: Registra em ingest_runs
    end
    P->>G: Baixa o arquivo pedido
    P->>D: Grava as coleções estrangeiras e seus metadados
```

## Gravação

Cada lote entra em uma tabela temporária pelo Appender do DuckDB. Depois, um `INSERT ... SELECT` copia tudo para a tabela final. Registros que já existem são apagados e inseridos de novo.

O DuckDB confere chaves estrangeiras contra os dados já confirmados. Por isso, ao atualizar táxons, as linhas de extensão são apagadas e confirmadas antes das linhas de `taxon`.

Medições em 2026-12-29, em um computador com Windows 11:

| Teste | Antes | Agora |
|---|---:|---:|
| Ocorrências (20.464 registros) | 810/s | 13.136/s |
| Táxons com extensões (20.000 lidos) | 204/s | 4.407/s |

Com registros sintéticos, a velocidade caiu de 24 mil para 17 mil por segundo ao chegar a 1 milhão de ocorrências.

## Quando algo falha

| Situação | O que acontece |
|---|---|
| GBIF fora do ar na atualização das fontes | O CSV não muda e a carga segue com ele. |
| Um IPT não responde ao inventário | As linhas dele no CSV ficam como estão. |
| Falha ao baixar ou ler uma fonte | O erro vai para o relatório e a carga passa à próxima fonte. |
| Carga interrompida | Execute de novo. Fontes concluídas são puladas; a interrompida é refeita. |
| GBIF falha nas coleções estrangeiras | As fontes IPT e os dados estrangeiros já gravados não são afetados. |

### Códigos de saída

| Código | Significado |
|---:|---|
| 0 | Sem erros |
| 1 | Erro não classificado |
| 2 | Configuração |
| 3 | Download ou rede |
| 4 | Arquivo DwC-A |
| 5 | DuckDB |
| 130 | Interrompido pelo operador |

Se várias fontes falham, o programa devolve o maior código.

## Decisões

Os motivos estão nas [decisões de arquitetura](./adr/index.md).
