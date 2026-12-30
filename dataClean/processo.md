---
type: Reference
title: "Processo de limpeza e qualificação das ocorrências"
description: "Diagramas do fluxo das rotinas Taxonomy, Space e Time, da consolidação e do destino de cada registro."
status: draft
---

# Processo de limpeza e qualificação das ocorrências

Este documento mostra só o que já foi decidido no [mapa do processo](https://github.com/edalcin/BiodiversidadeDB/issues/137). As rotinas ainda não foram implementadas. As regras de Taxonomy já estão definidas; as de Space e Time entram quando forem decididas. Os termos estão no [glossário](./CONTEXT.md).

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

## Onde fica cada teste

O limiar e o efeito de cada teste são definidos nos tickets de regras ([decisão](https://github.com/edalcin/BiodiversidadeDB/issues/143)).

```mermaid
flowchart TD
    T(["Um teste das referências"]) --> F{"Entra no catálogo?"}
    F -->|Não| X["Fica de fora,<br/>com o motivo registrado"]
    F -->|Sim| D{"De quais dimensões são<br/>os campos que ele usa?"}
    D -->|Só nome| TAX["Taxonomy"]
    D -->|Só espaço| SPA["Space"]
    D -->|Só tempo| TIM["Time"]
    D -->|Mais de uma| CON["Consolidação"]
    D -->|Nenhuma| CON
```

O teste fica na rotina dona dos campos que ele usa. Se usa campos de duas dimensões, ou de nenhuma, fica na consolidação, que trabalha com os valores já corrigidos.

| Onde | Testes |
| --- | --- |
| **Taxonomy** | Nome ausente, ou montável com `genus` e `specificEpithet`; escrita do nome (família anteposta, `sp.`, `cf.`, híbrido, codificação corrompida); nível de identificação; coerência entre nome, gênero, epíteto, família e reino; grafia de `kingdom`, `family` e `taxonRank`; correspondência com a referência, sinônimos e nomes aproximados; grupo incompatível com o tipo de coleção |
| **Space** | País, UF e município (grafia, ausência, valor em campo trocado); coleta fora do Brasil; coordenada ausente, recuperável dos campos `verbatim*`, fora do intervalo, zero ou com latitude igual à longitude; troca de sinal ou de eixo; ponto fora do Brasil, contando terra e mar; divergência entre o ponto e o país, a UF ou o município; casas decimais e incerteza declarada; sede municipal, centroides e sede de instituição; coordenada muito frequente em local improvável |
| **Time** | Data ausente ou recuperável; ano, mês e dia válidos, com ano mínimo 1500, como no IBGE; data futura; coerência entre `eventDate`, `year`, `month` e `day`; 1º de janeiro, primeiro dia de século e data zero de planilha; coerência com `dateIdentified` |
| **Consolidação** | `basisOfRecord` e `occurrenceStatus`; planta, fungo ou anfíbio no mar (nome e ponto); ponto discrepante para a espécie (nome e ponto); redundância e duplicatas (nome, ponto e data) |

O grupo incompatível com o tipo de coleção usa também o conjunto de dados, mas o que ele avalia é o nome. Por isso fica em Taxonomy.

Testes das referências que ficam de fora:

| Teste | Motivo |
| --- | --- |
| Raio em torno de capitais | A sede municipal já inclui as capitais |
| Sede do GBIF | Fica em Copenhague, e o ponto fora do Brasil já é testado |
| Área natural da espécie | Não há polígonos das espécies |
| Pontos artificiais (`aohi`) | Não há referência local. A coordenada muito frequente cobre uma parte |
| Área urbana como teste isolado | Só entra como condição da coordenada muito frequente |
| Ano mínimo 1900, do bdc | Reprovaria coletas históricas legítimas |
| Mar e país do CoordinateCleaner | Os limites do IBGE cobrem os dois |
| Junção de conjuntos, filtros, mapas e relatórios do bdc | Não são testes. A junção já acontece na ingestão |

Altitude e profundidade também não são testadas, porque nenhuma das referências as testa.

## O destino de cada registro

Duas situações levam à rejeição: estar fora de escopo, ou ter um valor errado ou suspeito que não foi corrigido. A falta de informação não rejeita: o registro fica na base limpa, com a marcação do que falta.

Está fora de escopo o registro que não documenta a presença de um organismo atual no Brasil: fóssil, registro de ausência ou coleta feita em outro país. Ele é rejeitado mesmo sem erro, com o motivo "fora de escopo".

```mermaid
flowchart TD
    A(["Uma ocorrência da base RAW"]) --> S{"Está fora de escopo?<br/>fóssil, ausência ou<br/>coleta fora do Brasil"}
    S -->|Sim| R
    S -->|Não| B{"Algum valor presente<br/>está errado ou suspeito?"}
    B -->|Não| D{"Falta alguma<br/>informação?"}
    B -->|Sim| C{"Todos esses valores<br/>foram corrigidos?"}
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
| `FossilSpecimen` (62 registros) | Base de rejeitados, fora de escopo |
| `occurrenceStatus` indica ausência (77 registros) | Base de rejeitados, fora de escopo |
| País declarado estrangeiro (515.041 registros) | Base de rejeitados, fora de escopo |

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

## Regras da rotina Taxonomy

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/144). Os catálogos nacionais, isto é, a Flora e Funga do Brasil e o Catálogo Taxonômico da Fauna do Brasil, definem o nome aceito. Eles já estão nas tabelas `taxon` da base RAW. A lista de nomes do GBIF é consultada só para os nomes que eles não têm: ajuda a decidir o destino do registro, mas nunca altera um valor ([ADR 0002](./adr/0002-gbif-so-como-diagnostico.md)). O motivo de cada regra e as alternativas recusadas estão em [Decisões da rotina Taxonomy](./decisoes-taxonomy.md).

### O caminho do nome

```mermaid
flowchart TD
    A(["scientificName de uma ocorrência"]) --> L["Limpa a escrita e troca<br/>ausência declarada por vazio"]
    L --> V{"O nome está vazio?"}
    V -->|Sim| M{"genus e specificEpithet<br/>formam um nome?"}
    M -->|Não| INC["Base limpa:<br/>marca o que falta"]
    M -->|Sim| PRE["Preenchimento"]
    V -->|Não| Q
    PRE --> Q{"Há termo de incerteza?<br/>cf., aff., gr. ou ?"}
    Q -->|Sim| GEN["Vale só até gênero.<br/>O termo vai para<br/>identificationQualifier"]
    Q -->|Não| N
    GEN --> N{"O nome está nos<br/>catálogos nacionais?"}

    N -->|"Sim, com um só aceito"| ACE["Preenche o nome aceito"]
    N -->|"Sim, com vários ou nenhum"| DES{"Reino, família e autoria<br/>levam a um só aceito?"}
    DES -->|Sim| ACE
    DES -->|Não| AMB["Base limpa: marca<br/>nome ambíguo"]
    N -->|"Só a espécie do<br/>nome infraespecífico"| ESP["Usa a espécie aceita<br/>e marca o nível"]
    N -->|Não| G{"O GBIF reconhece<br/>o nome?"}

    G -->|Sim| FORA["Base limpa: marca fora<br/>do catálogo nacional"]
    G -->|Não| C{"Há uma só grafia parecida,<br/>com confirmação forte?"}
    C -->|Sim| COR["Correção da grafia"]
    COR --> ACE
    C -->|Não| REJ["Rejeita e guarda<br/>a sugestão, se houver"]
```

"Base limpa" e "Rejeita" indicam o efeito desta parte. O registro ainda passa pelos testes abaixo, e um só motivo basta para rejeitá-lo.

### A coerência entre os campos

```mermaid
flowchart TD
    A(["Nome já tratado"]) --> E{"genus e specificEpithet<br/>combinam com o nome?"}
    E -->|"Sim, ou a sinonímia<br/>explica a diferença"| F
    E -->|"Não, e não formam<br/>nome reconhecido"| E1["Corrige pelo nome,<br/>se ele for reconhecido"]
    E -->|"Não, e formam outra<br/>espécie reconhecida"| R["Rejeita"]
    E1 --> F{"Família e reino combinam<br/>com a referência?"}
    F -->|Sim| T
    F -->|"Vazio ou inválido"| F1["Preenche ou corrige<br/>pela referência"]
    F -->|"Outra família válida"| F2["Mantém e marca<br/>classificação diferente"]
    F -->|"Outro reino válido"| R
    F -->|"Inválido, sem referência<br/>para corrigir"| R
    F1 --> T["taxonRank é deduzido<br/>do nome"]
    F2 --> T
    T --> K{"O grupo combina com<br/>o tipo de coleção?"}
    K -->|Não| R
    K -->|Sim| OK(["Passou nos testes<br/>de Taxonomy"])
```

### Catálogo de regras

As contagens são da [medição da RAW](./pesquisa/medicao-da-raw.md), se sobrepõem e mostram o tamanho do problema, não quantos registros cada regra vai rejeitar.

| Regra | Situação | Tratamento | Rejeita? | Registros | Fonte |
| --- | --- | --- | --- | ---: | --- |
| T1 | Texto que declara ausência em nome, família ou reino, como `Indeterminada` e `Nada consta` | Vira vazio, por lista revisada pelo responsável | Não | não medido | Própria |
| T2 | Família antes do nome, inicial minúscula, espaços sobrando ou codificação corrompida | Padronização em `scientificName`, com a autoria mantida. O nome sem autoria, usado na busca, fica em campo separado | Não | 947 a 103.023 por defeito | bdc, `bdc_clean_names` |
| T3 | Grafia de `kingdom`, `family` e `taxonRank`, como `Animallia`, `POACEAE` e `specie` | Padronização por lista revisada | Não | 308.231 em `kingdom` | Própria |
| T4 | `scientificName` vazio, com `genus` e `specificEpithet` | Preenchimento | Não | 185.827 | Própria. O bdc só marca |
| T5 | `cf.`, `aff.`, `gr.` ou `?` | O nome não muda. Vale só até gênero, o termo é copiado para `identificationQualifier` e a espécie citada não recebe nome aceito | Não | 116.096 | IBGE 2025, critério 2.2; bdc, `bdc_clean_names` |
| T6 | Nome nos catálogos nacionais, com um só aceito | Preenche `acceptedNameUsage` e `acceptedNameUsageID`. `scientificName` não muda | Não | 10.780.212 | IBGE 2025, critério 2.1; bdc, `bdc_query_names_taxadb` |
| T7 | Mais de um aceito, ou nenhum | Desambigua por reino, família e autoria. Se não chegar a um só, deixa o aceito vazio e marca | Não | 53.276 | bdc, `bdc_query_names_taxadb`, sem a desambiguação |
| T8 | Nome infraespecífico, e só a espécie está no catálogo | Usa a espécie aceita e marca "correspondência no nível de espécie" | Não | 82.421 | Própria |
| T9 | Grafia parecida com a de um nome do catálogo | Corrige só com [confirmação forte](#quando-a-grafia-é-corrigida). Senão, guarda a sugestão | Não | 139.078 com candidata única | bdc, `bdc_query_names_taxadb`, com exigência maior |
| T10 | Nome fora dos catálogos nacionais e não corrigido | Se o GBIF reconhece, marca "fora do catálogo nacional". Se não, rejeita | Só se o GBIF não reconhece | 1.084.797 | IBGE 2025, critério 6.2 |
| T11 | `genus` ou `specificEpithet` diverge do nome | Sinonímia não é problema. Campos que não formam nome reconhecido são corrigidos pelo nome. Se formam outra espécie, rejeita | Só no conflito real | 417.731 em `genus`, 91.383 no epíteto | Própria |
| T12 | Família ou reino difere da referência | Preenche o vazio e corrige o inválido. Família válida é mantida e marcada "classificação diferente" | Só reino válido em conflito | 507.004 em `family`, 88 em `kingdom` | Própria |
| T13 | Texto que não é nome nem declara ausência, como `Lixo ou Problemáticos` e `-48`, sem correção possível | Rejeita | Sim | até 109.307 em `kingdom` | Própria |
| T14 | `taxonRank` vazio, inválido ou contraditório | O nome decide. Se não permite deduzir, fica vazio e marcado | Não | 7.225.035 vazios, 66.540 contraditórios | Própria |
| T15 | Planta ou fungo em conjunto com pelo menos 95% de animais, ou o inverso | Rejeita | Sim | 206 | Própria |

Detalhes:

- **Gênero ou família sem espécie:** a T10 também vale. `Astyanax sp.` é incompleto, não errado. Um gênero que nem os catálogos nem o GBIF reconhecem rejeita o registro.
- **Grupo que os catálogos não cobrem**, como bactérias: segue a T10, com a marcação "grupo sem referência nacional".
- **`ssp.`** indica subespécie, não incerteza. O bdc trata como incerteza.
- **Híbrido** é legítimo, e o sinal `×` permanece no nome.
- **Só o epíteto**, como `carbo`: corrigido apenas se `genus` completar um nome reconhecido.
- **Epíteto igual ao gênero:** `Ameiva ameiva` é legítimo. `Miconia` + `Miconia` cai na T11.

### Quando a grafia é corrigida

São três condições, todas obrigatórias:

1. O GBIF não reconhece o nome original.
2. Há uma única candidata nos catálogos nacionais, com similaridade de pelo menos 0,9.
3. Há uma destas confirmações:
   - só muda a terminação de gênero gramatical do epíteto, como `Uranoscodon superciliosum` para `superciliosus`;
   - outro campo do registro, como `genus` ou `specificEpithet`, traz a parte corrigida com a grafia da candidata.

A família não serve de confirmação, porque espécies do mesmo gênero têm a mesma família: `Microlicia parviflora` e `parvifolia` passariam.

### Exemplos resolvidos

O destino supõe que o registro passa em todos os outros testes.

| Registro | O que acontece | Regras | Destino |
| --- | --- | --- | --- |
| `Pipridae Chiroxiphia caudata` | `scientificName` vira `Chiroxiphia caudata` | T2 | Base limpa |
| Nome vazio, `genus` = `Aedes`, `specificEpithet` = `aegypti` | `scientificName` é preenchido com `Aedes aegypti` | T4 | Base limpa |
| `Lathyrus cf. linearifolius` | Vale só até `Lathyrus`; `cf.` é copiado para `identificationQualifier` | T5, T14 | Base limpa, identificação incerta |
| `Melipona seminigra abunensis` | O nome aceito é o da espécie | T8 | Base limpa, correspondência no nível de espécie |
| `Uranoscodon superciliosum`, se o GBIF não o reconhece | Vira `Uranoscodon superciliosus`, porque só muda a terminação | T9 | Base limpa, com rastro da correção |
| `Bufo marinus`, se o GBIF o reconhece | Nada muda | T10 | Base limpa, fora do catálogo nacional |
| `Erytholamprus`, sem outro campo que confirme, se o GBIF não o reconhece | Guarda a sugestão `Erythrolamprus` | T9, T10 | Base de rejeitados |
| `Ocotea pulchella`, com `genus` = `Mespilodaphne` | Nada muda, porque a sinonímia explica | T11 | Base limpa |
| `Artibeus jamaicensis`, com `specificEpithet` = `planirostris` | Não se sabe qual espécie vale | T11 | Base de rejeitados |
| `Gonatodes humeralis`, com `family` = `Gekkonidae` | A família é mantida | T12 | Base limpa, classificação diferente |
| `Ficus paraensis`, com `kingdom` = `Animalia` | O reino conflita com o da referência | T12 | Base de rejeitados |
| Nome `Indeterminada`, sem `genus` | O nome vira vazio | T1 | Base limpa, incompleto |
| `Uroxys`, com `taxonRank` = `espécie` | O nível vira `gênero` | T14 | Base limpa, incompleto |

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
