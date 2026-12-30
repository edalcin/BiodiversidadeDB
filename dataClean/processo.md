---
type: Reference
title: "Processo de limpeza e qualificação das ocorrências"
description: "Diagramas do fluxo das rotinas Taxonomy, Space e Time, da consolidação e do destino de cada registro."
status: draft
---

# Processo de limpeza e qualificação das ocorrências

Este documento mostra só o que já foi decidido no [mapa do processo](https://github.com/edalcin/BiodiversidadeDB/issues/137). As rotinas ainda não foram implementadas. Os diagramas com as regras de cada rotina entram quando elas forem definidas. Os termos estão no [glossário](./CONTEXT.md).

A divisão em Taxonomy, Space e Time segue o pacote bdc (Ribeiro et al. 2022, p. 1422). O IBGE 2025 avalia os registros nas mesmas três dimensões (p. 12).

## Visão geral

Cada rotina lê a base RAW e grava a sua própria base. Nenhuma depende do resultado de outra. A consolidação junta os três resultados e gera as duas bases finais.

```mermaid
flowchart TD
    RAW[("Base RAW<br/>biodiversidade.duckdb<br/>nunca é alterada")]

    RAW -->|só leitura| TAX["Taxonomy<br/>nomes científicos"]
    RAW -->|só leitura| SPA["Space<br/>coordenadas e localidade"]
    RAW -->|só leitura| TIM["Time<br/>datas de coleta"]

    TAX --> BTAX[("Base da rotina<br/>Taxonomy")]
    SPA --> BSPA[("Base da rotina<br/>Space")]
    TIM --> BTIM[("Base da rotina<br/>Time")]

    TAX -.-> REL["Relatórios da rodada"]
    SPA -.-> REL
    TIM -.-> REL

    BTAX --> CON["Consolidação<br/>junta os resultados e aplica<br/>os testes que cruzam dimensões"]
    BSPA --> CON
    BTIM --> CON
    RAW -->|só leitura| CON
    CON -.-> REL

    CON --> CLEAN[("Base limpa<br/>biodiversidade.clean.duckdb")]
    CON --> REJ[("Base de rejeitados<br/>biodiversidade.rejected.duckdb")]
    REJ --> CUR["Curadoria por<br/>especialistas"]
```

## Uma rodada, passo a passo

O operador dispara cada comando à mão. As três rotinas podem rodar em qualquer ordem, e é possível repetir só uma delas. Depois de repetir uma rotina, basta refazer a consolidação.

```mermaid
sequenceDiagram
    actor OP as Operador
    participant RAW as Base RAW
    participant ROT as Rotina de limpeza
    participant BR as Base da rotina
    participant CON as Consolidação
    participant FIM as Bases finais

    loop Taxonomy, Space e Time, em qualquer ordem
        OP->>ROT: dispara a rotina
        ROT->>RAW: lê as ocorrências
        ROT->>ROT: testa e corrige
        ROT->>BR: grava correções e resultados dos testes
        ROT-->>OP: entrega o relatório da rodada
    end

    OP->>CON: dispara a consolidação
    CON->>BR: confere se as três bases vieram da mesma RAW
    alt Bases de RAWs diferentes
        CON-->>OP: recusa e informa o motivo
    else Mesma RAW
        CON->>CON: junta os resultados e cruza dimensões
        CON->>FIM: grava a base limpa e a de rejeitados
        CON-->>OP: entrega o relatório da rodada
    end
```

## O destino de cada registro

Só um valor presente, errado ou suspeito, que nenhuma rotina conseguiu corrigir, leva à rejeição. A falta de informação não rejeita: o registro fica na base limpa, com a marcação do que falta.

```mermaid
flowchart TD
    A(["Uma ocorrência da base RAW"]) --> B{"Algum valor presente<br/>está errado ou suspeito?"}
    B -->|Não| D{"Falta alguma<br/>informação?"}
    B -->|Sim| C{"As rotinas corrigiram<br/>todos esses valores?"}
    C -->|Não| R[("Base de rejeitados<br/>com os motivos")]
    C -->|Sim| D
    D -->|Não| L1[("Base limpa<br/>registro completo")]
    D -->|Sim| L2[("Base limpa<br/>registro incompleto,<br/>com o que falta marcado")]
    R --> E["Curadoria por especialistas"]
```

Exemplos:

| Registro | Destino |
| --- | --- |
| Sem coordenadas, com nome e data válidos | Base limpa, marcado como incompleto |
| Latitude 95, sem correção possível | Base de rejeitados |

## Quando a rotina altera um valor

Vale para as três rotinas ([decisão](https://github.com/edalcin/BiodiversidadeDB/issues/142)). A evidência que confirma uma correção pode ser outro campo do registro, uma tabela de referência ou uma lista de equivalências revisada pelo responsável. Essas listas ficam em arquivos versionados em `dataClean/`.

```mermaid
flowchart TD
    A(["Um campo de uma ocorrência"]) --> V{"O campo está vazio?"}

    V -->|Sim| P{"Outros campos do registro<br/>determinam um único valor,<br/>sem estimar?"}
    P -->|Não| INC["Marca o que falta"]
    P -->|Sim| PRE["Preenchimento"]

    V -->|Não| L{"O valor está em uma lista<br/>de equivalências revisada?"}
    L -->|Sim| PAD["Padronização"]
    L -->|Não| E{"O valor está errado<br/>ou suspeito?"}
    PAD --> E
    E -->|Não| OK["Valor mantido"]
    E -->|Sim| C{"Há uma única correção possível,<br/>confirmada por evidência<br/>independente?"}
    C -->|Sim| COR["Correção"]
    C -->|Não| MAR["Mantém o original,<br/>marca o problema e guarda<br/>a sugestão, se houver"]

    COR --> T{"O valor novo passa<br/>nos testes da rotina?"}
    PRE --> T
    T -->|Não| VOL["Volta ao original<br/>e marca o problema"]
    T -->|Sim| REG[("Correções e preenchimentos<br/>uma linha por campo alterado<br/>em cada ocorrência")]
    PAD -.-> RES[("Resumo das padronizações<br/>uma linha por troca de valor,<br/>com a contagem")]
```

| Caso | Tratamento |
| --- | --- |
| `Animallia` | Padronização para `Animalia` |
| Latitude e longitude trocadas, e uma só troca leva à UF declarada | Correção |
| Uma só troca leva ao Brasil, mas não há UF para conferir | Marca e guarda a sugestão |
| `Microlicia parviflora`, parecido com `parvifolia` | Marca e guarda a sugestão, porque pode ser outra espécie |
| Sem `eventDate`, com `year`, `month` e `day` válidos | Preenchimento |
| Sem coordenada, com UF e município | Marca o que falta. O centroide do município não é usado |

**Sinônimo não é erro.** `scientificName` não muda. O nome aceito entra em `acceptedNameUsage` e `acceptedNameUsageID`.

O motivo de haver dois níveis de registro está na [ADR 0001](./adr/0001-rastro-em-dois-niveis.md).

## Tamanho do problema

Medido em 15.438.723 ocorrências. A lista completa está em [Problemas da base RAW por dimensão](./pesquisa/medicao-da-raw.md).

| Rotina | Falta informação | Exemplo de erro |
| --- | --- | --- |
| Taxonomy | 22,8% sem nome de espécie | 308.231 com `kingdom` mal escrito, como `Animallia` |
| Space | 57,5% sem coordenada | 60.934 com coordenada 0,0 |
| Time | 13,2% sem data nem ano | 956 com dia que não existe, como 31 de novembro |

## Fontes

- Ribeiro, B. R. et al. (2022). bdc: A toolkit for standardizing, integrating and cleaning biodiversity data. *Methods in Ecology and Evolution*, 13, 1421–1428. <https://doi.org/10.1111/2041-210X.13868>
- IBGE (2025). *Avaliação dos dados sobre a biodiversidade brasileira 2025*.
