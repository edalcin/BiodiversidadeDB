---
type: Reference
title: "Processo de limpeza e qualificação das ocorrências"
description: "Diagramas do fluxo das rotinas Taxonomy, Space e Time, da consolidação e dos seus testes, das coletas numeradas e do seu identificador, da propagação entre duplicatas, dos níveis de qualidade, das bases geradas, da curadoria dos rejeitados, do relatório de rodada, do relatório para o curador, da validação das regras, dos comandos e do destino de cada registro."
status: stable
---

# Processo de limpeza e qualificação das ocorrências

Especificação aprovada pelo responsável em 2027-01-01. Reúne as decisões do [mapa do processo](https://github.com/edalcin/BiodiversidadeDB/issues/137). As rotinas ainda não foram implementadas. As regras de Taxonomy, Space, Time e da consolidação já estão definidas, inclusive as das coletas numeradas. O contrato das [bases geradas](#as-bases-geradas), os [níveis de qualidade](#níveis-de-qualidade), a [curadoria dos rejeitados](#curadoria-dos-rejeitados) e o [relatório de rodada](#o-relatório-de-rodada) também. O [relatório para o curador](#o-relatório-para-o-curador) também está definido, assim como a [validação das regras](#como-as-regras-são-validadas) e os [comandos e a configuração](#comandos-e-configuração). A especificação vai até a constatação e a organização dos problemas: a revisão por especialistas é um trabalho posterior, fora deste processo. Os termos estão no [glossário](./CONTEXT.md).

A divisão em Taxonomy, Space e Time segue o pacote bdc (Ribeiro et al. 2022, p. 1422). O IBGE 2025 avalia os registros nas mesmas três dimensões (p. 12).

## Visão geral

Cada rotina lê a base RAW e grava a sua própria base. Nenhuma depende do resultado de outra. A consolidação junta os três resultados, reconhece as [duplicatas de herbário](#coletas-numeradas-e-duplicatas-de-herbário) e gera as duas bases finais.

```mermaid
flowchart TD
    RAW[("Base RAW<br/>biodiversidade.duckdb<br/>nunca é alterada")]

    RAW -->|só leitura| TAX["Taxonomy<br/>nomes científicos"]
    RAW -->|só leitura| SPA["Space<br/>coordenadas e localidade"]
    RAW -->|só leitura| TIM["Time<br/>datas de coleta"]

    TAX --> BTAX[("Base da rotina<br/>Taxonomy")]
    SPA --> BSPA[("Base da rotina<br/>Space")]
    TIM --> BTIM[("Base da rotina<br/>Time")]

    TAX -.-> REL["Relatório de rodada<br/>no servidor web"]
    SPA -.-> REL
    TIM -.-> REL

    BTAX --> CON["Consolidação<br/>junta os resultados, reconhece<br/>coletas numeradas e aplica os<br/>testes que cruzam dimensões"]
    BSPA --> CON
    BTIM --> CON
    RAW -->|só leitura| CON
    CON -.-> REL

    CON --> CLEAN[("Base limpa<br/>biodiversidade.clean.duckdb")]
    CON --> REJ[("Base de rejeitados<br/>biodiversidade.rejected.duckdb")]
    REJ -.-> CUR["Curadoria por especialistas<br/>(fora deste processo)"]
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
    CON->>BR: confere o SHA-256 da RAW nas três bases
    alt Bases de RAWs diferentes
        CON-->>OP: recusa e informa o motivo
    else Mesma RAW
        CON->>CON: junta os resultados, reconhece coletas e cruza dimensões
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
    R -.-> E["Curadoria por especialistas<br/>(fora deste processo)"]
```

Exemplos:

| Registro | Destino |
| --- | --- |
| Sem coordenadas, com nome e data válidos | Base limpa, marcado como incompleto |
| Latitude 95, sem correção possível | Base de rejeitados |
| `FossilSpecimen` (62 registros) | Base de rejeitados, fora de escopo |
| `occurrenceStatus` indica ausência (77 registros) | Base de rejeitados, fora de escopo |
| País declarado estrangeiro (515.041 registros) | Base de rejeitados, fora de escopo. Se o ponto cai no Brasil, vale a [regra S2](#catálogo-de-regras-de-space) |

## Quando a rotina altera um valor

Vale para as três rotinas ([decisão](https://github.com/edalcin/BiodiversidadeDB/issues/142)). A evidência que confirma uma correção pode ser outro campo do registro, uma tabela de referência ou uma lista de equivalências revisada pelo responsável. Essas listas ficam em arquivos versionados em `dataClean/` e estão descritas em [As listas de equivalências](#as-listas-de-equivalências). Em Time, as outras datas do mesmo conjunto também servem de evidência, mas só para a [ordem de dia e mês](#quando-o-conjunto-prova-a-ordem).

Há ainda o **rebaixamento**, próprio de Time: a parte duvidosa da data sai, e o que é confiável fica, como `1845-01-01`, que vira `1845`. Ele não rejeita o registro e também deixa rastro.

```mermaid
flowchart TD
    A(["Um campo de uma ocorrência"]) --> V{"O campo está vazio?"}

    V -->|Sim| P{"Outros campos do registro<br/>determinam um único valor,<br/>sem estimar?"}
    P -->|Não| INC["Marca o que falta"]
    P -->|Sim| PRE["Preenchimento"]

    V -->|Não| L{"Só difere em maiúscula, acento<br/>ou espaço, ou está em uma lista<br/>de equivalências revisada?"}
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

**Sinônimo não é erro.** `scientificName` não muda. O nome aceito ou válido entra em `acceptedNameUsage` e `acceptedNameUsageID`.

O motivo de haver dois níveis de registro está na [ADR 0001](./adr/0001-rastro-em-dois-niveis.md).

### As listas de equivalências

[Decisão](./decisoes-listas.md). Uma grafia que difere do nome oficial só em maiúscula, acento ou espaço é ajustada por regra, se esse nome for único. As outras dependem de listas revisadas pelo responsável, em `dataClean/listas/`, um CSV por lista.

```mermaid
flowchart TD
    C(["Nova carga da RAW"]) --> CMD["Comando das listas:<br/>procura grafias não reconhecidas"]
    CMD --> MEC{"Só muda maiúscula,<br/>acento ou espaço?"}
    MEC -->|Sim| REG["Ajustada por regra.<br/>Não entra na lista"]
    MEC -->|Não| JA{"Já está na lista?"}
    JA -->|Sim| NADA["Nada muda na lista"]
    JA -->|Não| MIN{"Atinge o mínimo<br/>de registros?"}
    MIN -->|Não| FORA["Fica fora da lista"]
    MIN -->|Sim| PEND["Entra como pendente,<br/>com sugestão, se houver uma só"]
    PEND --> REV["O responsável revisa<br/>em planilha"]
    REV --> APR["Aprovada"]
    REV --> REC["Recusada"]
    APR --> USA["As rotinas padronizam"]
    REC --> NR["As rotinas tratam como<br/>valor não reconhecido"]
    FORA --> NR
    PEND -.->|"Ainda sem revisão"| NR
```

| Lista | Quem preenche | Mínimo de registros |
| --- | --- | ---: |
| País e UF | Comando | 20 |
| Município, por UF, reino, família e nível | Comando | 100 |
| Textos de ausência, por campo; pontos típicos do centro do Brasil; coletores não confiáveis, por conjunto | Comando, com a evidência | a definir na implementação |
| Século, por conjunto; nomes antigos de família; gêneros de plantas marinhas isentos | O responsável, com a fonte | não se aplica |

- **Colunas comuns:** grafia, valor oficial, número de registros, origem da sugestão e situação (`pendente`, `aprovada` ou `recusada`). Cada lista acrescenta as suas, como a UF em município.
- **O comando só acrescenta linhas pendentes.** Ele nunca muda uma linha já revisada. As rotinas só leem as listas e usam só as aprovadas.
- **Grafia não reconhecida** não rejeita por si: valem as regras do campo. O relatório de rodada conta as pendentes.

### Os dados de referência

[Decisão](./decisoes-dados-de-referencia.md). A lista de nomes do Catalogue of Life e os cinco [dados geográficos de Space](#dados-de-referência-de-space) são de terceiros e não entram no repositório. O que fica versionado é o **manifesto**: fonte, versão, URL, SHA-256, licença e crédito de cada um.

```mermaid
flowchart TD
    M[("Manifesto<br/>no repositório")] --> CMD["Comando dos dados<br/>de referência"]
    CMD --> LOC{"A pasta local já tem<br/>o arquivo certo?"}
    LOC -->|Sim| PREP["Prepara para o DuckDB"]
    LOC -->|Não| FON{"A fonte entrega o arquivo<br/>com o SHA-256 do manifesto?"}
    FON -->|Sim| GUARDA["Guarda o original na pasta local<br/>e na cópia privada do servidor"]
    FON -->|Não| SRV{"A cópia do servidor<br/>tem o arquivo certo?"}
    SRV -->|Sim| TRAZ["Copia para a pasta local"]
    SRV -->|Não| ERRO["Para com erro.<br/>A pasta fica como estava"]
    GUARDA --> PREP
    TRAZ --> PREP
    PREP --> ROT["As rotinas conferem o SHA-256<br/>e leem a pasta local, sem rede"]
```

- **Versão fixada:** só muda quando o responsável edita o manifesto. No GRSciColl, que não tem versão, vale a data da consulta.
- **Quando rodar o comando:** na primeira vez e a cada troca de versão. Se falta um arquivo ou o SHA-256 difere, a rotina para no início e diz qual comando rodar.
- **Nada é apagado:** as versões anteriores continuam na pasta local. A cópia no servidor é opcional e nunca fica pública.
- **Só o necessário:** da BC250, a camada das sedes; do GRSciColl, chave, sigla, nome e coordenada, sem contatos pessoais.
- **Registro:** a tabela [`reference_data`](#as-tabelas) das bases geradas e o [relatório de rodada](#o-que-a-página-mostra) trazem a versão, a licença e o crédito de cada dado usado.

## Regras da rotina Taxonomy

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/144). Os catálogos nacionais, isto é, a Flora e Funga do Brasil e o Catálogo Taxonômico da Fauna do Brasil, definem o nome aceito, na Flora, ou válido, na Fauna. Eles já estão nas tabelas `taxon` da base RAW. O Catalogue of Life (COL XR), lista de nomes que o GBIF usa, é consultado só para os nomes que eles não têm: ajuda a decidir o destino do registro, mas nunca altera um valor ([ADR 0002](./adr/0002-gbif-so-como-diagnostico.md)). O que conta como nome reconhecido está [adiante](#quando-o-col-reconhece-um-nome). O motivo de cada regra e as alternativas recusadas estão em [Decisões da rotina Taxonomy](./decisoes-taxonomy.md).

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
    Q -->|"Não, mas é fórmula<br/>de híbrido"| HIB{"As duas espécies<br/>são reconhecidas?"}
    HIB -->|Sim| HG["Base limpa: vale até gênero<br/>ou família, com marca"]
    HIB -->|Não| REJ
    Q -->|Não| N
    GEN --> N{"O nome está nos<br/>catálogos nacionais?"}

    N -->|"Sim, com um só<br/>aceito ou válido"| ACE["Preenche o nome<br/>aceito ou válido"]
    N -->|"Sim, com vários ou nenhum"| DES{"Reino, família e autoria<br/>levam a um só nome<br/>aceito ou válido?"}
    DES -->|Sim| ACE
    DES -->|Não| AMB["Base limpa: marca<br/>nome ambíguo"]
    N -->|"Só a espécie do<br/>nome infraespecífico"| ESP["Usa o nome da espécie<br/>e marca o nível"]
    N -->|Não| C{"Há uma só grafia parecida<br/>nos catálogos nacionais?"}
    C -->|Não| G
    C -->|"Sim, e só muda a terminação<br/>ou uma variante de grafia"| TX{"O COL tem as duas grafias<br/>como táxons diferentes?"}
    TX -->|Não| COR["Correção da grafia"]
    TX -->|Sim| G
    C -->|"Sim, com outra diferença"| IG{"O COL tem a<br/>grafia original?"}
    IG -->|Sim| G
    IG -->|Não| CF{"Outro campo confirma<br/>a grafia nacional?"}
    CF -->|Sim| COR
    CF -->|Não| G
    COR --> ACE
    G{"O COL reconhece<br/>o nome?"}
    G -->|Sim| FORA["Base limpa: marca fora<br/>do catálogo nacional"]
    G -->|Não| REJ["Rejeita e guarda<br/>a sugestão, se houver"]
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
| T1 | Texto que declara ausência em nome, família ou reino, como `Indeterminada`, `Nada consta` e `Incertae sedis` sozinho | Vira vazio, por lista revisada pelo responsável | Não | não medido | Própria |
| T2 | Família antes do nome, inicial minúscula, espaços sobrando ou codificação corrompida | Padronização em `scientificName`, com a autoria mantida. O nome sem autoria, usado na busca, fica em campo separado | Não | 947 a 103.023 por defeito | bdc, `bdc_clean_names` |
| T3 | Grafia de `kingdom`, `family` e `taxonRank`, como `Animallia`, `POACEAE` e `specie` | Padronização por lista revisada | Não | 308.231 em `kingdom` | Própria |
| T4 | `scientificName` vazio, com `genus` e `specificEpithet` | Preenchimento | Não | 185.827 | Própria. O bdc só marca |
| T5 | `cf.`, `aff.`, `gr.` ou `?` | O nome não muda. Vale só até gênero, o termo é copiado para `identificationQualifier` e a espécie citada não recebe nome aceito ou válido | Não | 116.096 | IBGE 2025, critério 2.2; bdc, `bdc_clean_names` |
| T6 | Nome nos catálogos nacionais, com um só aceito ou válido | Preenche `acceptedNameUsage` e `acceptedNameUsageID`. `scientificName` não muda | Não | 10.780.212 | IBGE 2025, critério 2.1; bdc, `bdc_query_names_taxadb` |
| T7 | Mais de um nome aceito ou válido, ou nenhum | Desambigua por reino, família e autoria. Se não chegar a um só, deixa o campo vazio e marca | Não | 53.276 | bdc, `bdc_query_names_taxadb`, sem a desambiguação |
| T8 | Nome infraespecífico, e só a espécie está no catálogo | Usa o nome aceito ou válido da espécie e marca "correspondência no nível de espécie" | Não | 82.421 | Própria |
| T9 | Grafia parecida com a de um nome do catálogo | Corrige só com [confirmação forte](#quando-a-grafia-é-corrigida). Senão, guarda a sugestão | Não | 139.078 com candidata única | bdc, `bdc_query_names_taxadb`, com exigência maior |
| T10 | Nome fora dos catálogos nacionais e não corrigido | Se o [COL reconhece](#quando-o-col-reconhece-um-nome), marca "fora do catálogo nacional". Se não, rejeita | Só se o COL não reconhece | 1.084.797 | IBGE 2025, critério 6.2 |
| T11 | `genus` ou `specificEpithet` diverge do nome | Sinonímia não é problema. Campos que não formam nome reconhecido são corrigidos pelo nome. Se formam outra espécie, rejeita | Só no conflito real | 417.731 em `genus`, 91.383 no epíteto | Própria |
| T12 | Família ou reino difere da referência | Preenche o vazio e corrige o inválido. Família válida é mantida e marcada "classificação diferente" | Só reino válido em conflito | 507.004 em `family`, 88 em `kingdom` | Própria |
| T13 | Texto que não é nome nem declara ausência, como `Lixo ou Problemáticos` e `-48`, sem correção possível | Rejeita | Sim | até 109.307 em `kingdom` | Própria |
| T14 | `taxonRank` vazio, inválido ou contraditório | O nome decide. Se não permite deduzir, fica vazio e marcado | Não | 7.225.035 vazios, 66.540 contraditórios | Própria |
| T15 | Planta ou fungo em conjunto com pelo menos 95% de animais, ou o inverso | Rejeita | Sim | 206 | Própria |
| T16 | Fórmula de híbrido, como `Rhinella crucifer x ornata` | O nome não muda e não recebe nome aceito ou válido. Vale até o gênero comum ou, se os gêneros diferem, até a família. Marca "fórmula de híbrido" | Só se uma das espécies não é reconhecida | cerca de 600 | Própria; ICN, Art. H.2.1; ICZN, Art. 1.3.3 |
| T17 | Autoria só dentro de `scientificName` | [Preenche](#como-nome-e-autoria-são-separados) `scientificNameAuthorship`. Campo já preenchido não muda e, se divergir do nome, só recebe marca | Não | 2.920.955 | Própria |

Detalhes:

- **Gênero ou família sem espécie:** a T10 também vale. `Astyanax sp.` é incompleto, não errado. Um gênero que nem os catálogos nem o COL reconhecem rejeita o registro.
- **Subfamília, tribo e afins:** aceitos com marca, mesmo fora das duas listas, se a terminação é a do nível (`-inae`, `-ini`, `-ina` e `-oidea` em animais; `-oideae`, `-eae` e `-inae` em plantas, algas e fungos) e a família do registro é reconhecida. Um nome que aparece na classificação superior dos catálogos conta como presente neles.
- **Grupo que os catálogos não cobrem**, como bactérias: segue a T10, com a marcação "grupo sem referência nacional". Os reinos em que o COL divide as bactérias, como `Bacillati`, equivalem a `Bacteria`.
- **`ssp.`** indica subespécie, não incerteza. O bdc trata como incerteza.
- **Híbrido** é legítimo, e o sinal `×` permanece no nome. A fórmula, que cita as duas espécies cruzadas, segue a T16.
- **Só o epíteto**, em minúscula: nunca é comparado sozinho com uma lista. Se for igual a `specificEpithet`, ou se este estiver vazio, forma a espécie com `genus`. Se for diferente, é o epíteto da subespécie e forma o nome com os três: `Glyphorynchus` + `spirurus` + `paraensis`. Vale se ao menos a espécie for reconhecida; senão, rejeita. Em plantas, algas e fungos, o nome abaixo de espécie só é montado com o termo de `taxonRank`, como `var.`. Se a palavra for igual a `genus`, é tratada como o gênero.
- **`(Incertae sedis)` no meio do nome**, como em `Atheta (Incertae sedis) iheringi`: sai só do nome usado na busca.
- **Epíteto igual ao gênero:** `Ameiva ameiva` é legítimo. `Miconia` + `Miconia` cai na T11.

### Como nome e autoria são separados

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/162). A separação usa regras próprias em SQL. O motivo de cada escolha está em [Decisões sobre a separação entre nome e autoria](./decisoes-nome-autoria.md).

```mermaid
flowchart TD
    A(["scientificName já limpo"]) --> H{"É fórmula de híbrido?<br/>Duas espécies com × ou x"}
    H -->|Sim| P{"As duas espécies<br/>são reconhecidas?"}
    P -->|Sim| G["Vale até o gênero comum,<br/>ou até a família, com marca"]
    P -->|Não| R["Rejeita"]
    H -->|Não| F{"Termina com o texto de<br/>scientificNameAuthorship?"}
    F -->|Sim| T["Retira esse trecho"]
    F -->|Não| E["A expressão regular<br/>separa nome e autoria"]
    T --> N["Nome sem autoria,<br/>usado na busca"]
    E --> N
    E --> V{"Achou autoria do último<br/>nome, sem cf. nem aff.?"}
    V -->|Não| X["Campo de autoria<br/>não muda"]
    V -->|Sim| C{"scientificNameAuthorship<br/>está vazio?"}
    C -->|Sim| PR["Preenche, com rastro"]
    C -->|Não| M["Não muda. Se divergir,<br/>só marca"]
```

- **`scientificName` não perde a autoria.** O nome sem ela fica em campo separado.
- **Não são autoria:** termos como `ssp`, `s.l.`, `sp. nov.` e `var.`, mesmo colados ao epíteto, como em `var.polycarpa`.
- **Nome abaixo de espécie:** vale só a autoria do último nome. Em `Vriesea carinata Wawra var. carinata`, `Wawra` é autor da espécie, e o campo não é preenchido.
- **Híbrido com nome próprio**, como `Citrus ×limon`, não é fórmula. O `×` sai só do nome usado na busca.
- **Nome que a regra não consegue ler:** segue a T10 ou a T13.
- **Conferência:** na validação das regras, o `gnparser` lê os mesmos nomes, como programa avulso, para listar as divergências. Ele não faz parte do programa nem altera dados.

### Quando a grafia é corrigida

Sempre é preciso haver uma única candidata nos catálogos nacionais, com similaridade de pelo menos 0,9. O resto depende da diferença:

| Diferença para a candidata | Corrige quando | O que o COL impede |
| --- | --- | --- |
| Só a [terminação de gênero ou uma variante de grafia](#terminações-e-variantes-de-grafia), como `Uranoscodon superciliosum` para `superciliosus` | Sempre | A correção, se ele tiver as duas grafias como táxons diferentes |
| Qualquer outra | Outro campo do registro, como `genus` ou `specificEpithet`, traz a parte corrigida com a grafia da candidata | A correção, se ele tiver a grafia original |

O COL pode impedir uma correção, mas nunca a justifica. Quando ele diz que as duas grafias são o mesmo táxon, fora do primeiro caso, a grafia nacional fica só como sugestão.

A família não serve de confirmação, porque espécies do mesmo gênero têm a mesma família: `Microlicia parviflora` e `parvifolia` passariam.

### Quando o COL reconhece um nome

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/180). O motivo de cada item está em [Decisões sobre o nome reconhecido](./decisoes-nome-reconhecido.md).

- **Lista:** Catalogue of Life eXtended Release, na edição anual, com a versão registrada em cada rodada. Códigos que não são nomes, como `BOLD:AEK8033`, são descartados ao carregar.
- **Grafia:** igual, sem contar maiúsculas, acentos, autoria, subgênero, `×` e termo de nível. Também conta a que só difere na terminação de gênero ou em uma variante da tabela abaixo. Nesse caso, o registro leva uma marca própria, e a grafia do COL fica como sugestão.
- **Situação do nome:** qualquer uma conta, até `ambiguous synonym` e `misapplied`. Ela fica registrada.
- **Reino:** animal contra planta ou fungo impede o reconhecimento. Outra diferença, como um líquen em `Plantae`, só recebe a marca "classificação diferente". Se o nome existe em mais de um reino, vale o do registro. Sem reino no registro, conta como reconhecido.
- **Infraespécie** de que o COL só tem a espécie: conta, com a marca "correspondência no nível de espécie".

Reconhecido quer dizer que o nome existe. Não diz que a identificação está certa nem preenche o nome aceito ou válido.

#### Terminações e variantes de grafia

A lista é fechada. Animais seguem o Código Internacional de Nomenclatura Zoológica (ICZN); plantas, algas e fungos, o Código de Madri (ICN).

| Diferença no epíteto | Exemplo | Animais | Plantas, algas e fungos |
| --- | --- | --- | --- |
| Terminação, só dentro do grupo: `-us/-a/-um`, `-er/-(e)ra/-(e)rum`, `-is/-e` | `superciliosum`, `superciliosus` | ICZN 31.2 e 34.2 | ICN 23.5 e 32.2 |
| Terminação grega: `-os/-us`, `-on/-um` | `macrocarpon`, `macrocarpum` | não vale | ICN 53.2, Ex. 14 |
| `-i/-ii`, `-ae/-iae`, `-orum/-iorum`, `-arum/-iarum` | `hayi`, `hayii` | ICZN 58.14 | ICN 60.8 |
| `i` antes de `-ensis` ou `-anus` | `heringeranum`, `heringerianum` | ICZN 58.15 | ICN 60.8, só `-anus` |
| `ae`, `oe` e `e` | `caespitosa`, `cespitosa` | ICZN 58.1 | ICN 61.2 |
| `i`, `y`, `ei` e `j`; `u` e `v` | `maior`, `major` | ICZN 58.2 a 58.4 e 58.13 | ICN 60.5, 60.6 e 61.2 |
| `c`, `k` e `ch`; `ct` e `t` | `pachychrus`, `pachycrus` | ICZN 58.5, 58.8 e 58.10 | ICN 61.2 |
| `th` e `t`; `ph` e `f`; `rh` e `r` | `thibetanus`, `tibetanus` | ICZN 58.6, 58.9 e 58.11 | ICN 53.2, Ex. 14, e 61.2 |
| Consoante simples ou dupla | `belottii`, `bellottii` | ICZN 58.7 | ICN 61.2 |
| `-ae-` no lugar da vogal de ligação `-i-` | `cannaefolia`, `cannifolia` | não vale | ICN 60.11 |
| Hífen | `luteo-rubra`, `luteorubra` | não vale | ICN 60.12 |
| `u` no lugar de `ue`, vindo de `ü` | `mulleri`, `muelleri` | não vale | ICN 60.7 |

Os códigos exigem ainda a mesma origem e significado (ICZN 58) ou o mesmo tipo (ICN 61.2), o que um programa não confere. Por isso a correção pede candidata única, respeita os táxons diferentes do COL e deixa rastro. `Euphorbia peplis` e `peplus`, espécies distintas, não entram: `-is` e `-us` são de grupos diferentes.

### Exemplos resolvidos

O destino supõe que o registro passa em todos os outros testes.

| Registro | O que acontece | Regras | Destino |
| --- | --- | --- | --- |
| `Pipridae Chiroxiphia caudata` | `scientificName` vira `Chiroxiphia caudata` | T2 | Base limpa |
| Nome vazio, `genus` = `Aedes`, `specificEpithet` = `aegypti` | `scientificName` é preenchido com `Aedes aegypti` | T4 | Base limpa |
| `Lathyrus cf. linearifolius` | Vale só até `Lathyrus`; `cf.` é copiado para `identificationQualifier` | T5, T14 | Base limpa, identificação incerta |
| `Rhinella crucifer x ornata` | Vale só até `Rhinella` | T14, T16 | Base limpa, fórmula de híbrido |
| `Myrcia splendens (Sw.) DC.`, com a autoria vazia | `scientificNameAuthorship` é preenchido com `(Sw.) DC.` | T6, T17 | Base limpa |
| `Melipona seminigra abunensis` | O nome válido é o da espécie | T8 | Base limpa, correspondência no nível de espécie |
| `Uranoscodon superciliosum` | Vira `Uranoscodon superciliosus`, porque só muda a terminação | T9 | Base limpa, com rastro da correção |
| `paraensis`, com `genus` = `Glyphorynchus` e `specificEpithet` = `spirurus` | `scientificName` vira `Glyphorynchus spirurus paraensis` | T2 | Base limpa |
| `Microlicia parviflora`, parecido com `parvifolia` | Nada muda, porque o COL tem a grafia original | T9, T10 | Base limpa, fora do catálogo nacional |
| `Bufo marinus`, se o COL o reconhece | Nada muda | T10 | Base limpa, fora do catálogo nacional |
| `Erytholamprus`, sem outro campo que confirme, se o COL não o reconhece | Guarda a sugestão `Erythrolamprus` | T9, T10 | Base de rejeitados |
| `Ocotea pulchella`, com `genus` = `Mespilodaphne` | Nada muda, porque a sinonímia explica | T11 | Base limpa |
| `Artibeus jamaicensis`, com `specificEpithet` = `planirostris` | Não se sabe qual espécie vale | T11 | Base de rejeitados |
| `Gonatodes humeralis`, com `family` = `Gekkonidae` | A família é mantida | T12 | Base limpa, classificação diferente |
| `Ficus paraensis`, com `kingdom` = `Animalia` | O reino conflita com o da referência | T12 | Base de rejeitados |
| Nome `Indeterminada`, sem `genus` | O nome vira vazio | T1 | Base limpa, incompleto |
| `Uroxys`, com `taxonRank` = `espécie` | O nível vira `gênero` | T14 | Base limpa, incompleto |

## Regras da rotina Space

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/145). A rotina trata o local da coleta em duas formas, o texto (país, UF e município) e a coordenada, e compara uma com a outra. Falta de coordenada nunca rejeita: muitos espécimes válidos são anteriores ao GPS e não foram georreferenciados depois. O motivo de cada regra e as alternativas recusadas estão em [Decisões da rotina Space](./decisoes-space.md).

### A coordenada

```mermaid
flowchart TD
    A(["Coordenada de uma ocorrência"]) --> Z{"É 0,0 ou o ponto típico<br/>do centro do Brasil?"}
    Z -->|"Sim, e o município declarado<br/>não contém o ponto"| VZ["Vira vazio"]
    Z -->|"Não, ou o município<br/>contém o ponto"| P{"Tem latitude<br/>e longitude?"}
    VZ --> P
    P -->|Não| VB{"Os campos verbatim trazem<br/>formato claro, compatível<br/>com o local?"}
    VB -->|Não| INC["Base limpa:<br/>marca sem coordenada"]
    VB -->|Sim| PRE["Preenchimento"]
    P -->|Sim| DA["Datum antigo declarado?<br/>Converte para WGS84"]
    PRE --> DA
    DA --> I{"É válida e combina com<br/>o Brasil e a UF, com margem<br/>de 0,1 grau?"}
    I -->|Não| T{"Uma única troca de sinal ou<br/>de eixo leva à UF declarada?"}
    T -->|Sim| COR["Correção"]
    T -->|Não| REJ["Rejeita e guarda<br/>a sugestão, se houver"]
    I -->|Sim| F
    COR --> F{"É muito frequente em local<br/>improvável, ou fica em sede<br/>de instituição?"}
    F -->|Sim| REJ
    F -->|Não| M["Marca imprecisão, sede municipal,<br/>centroide e divergência<br/>com o município"]
    M --> OK(["Passou nos testes<br/>da coordenada"])
```

O diagrama supõe que o país é o Brasil. As duas exceções do teste da UF estão na regra S11.

### O país, a UF e o município

```mermaid
flowchart TD
    A(["country, stateProvince<br/>e municipality"]) --> L["Padroniza por lista revisada e<br/>troca ausência declarada por vazio"]
    L --> P{"Qual é o país?"}

    P -->|Estrangeiro| E{"O ponto está<br/>dentro do Brasil?"}
    E -->|Não| FE["Rejeita:<br/>fora de escopo"]
    E -->|Sim| E1{"A UF declarada é brasileira<br/>e contém o ponto?"}
    E1 -->|Sim| BR["Corrige o país<br/>para Brasil"]
    E1 -->|Não| E2{"O ponto está a até<br/>0,1 grau da fronteira?"}
    E2 -->|Sim| FE
    E2 -->|Não| RC["Rejeita: conflito<br/>entre país e ponto"]

    P -->|"Vazio ou não<br/>reconhecido"| V{"O que indicam<br/>a UF e o ponto?"}
    V -->|Brasil| BR
    V -->|Outro país| FE
    V -->|"Só há ponto, no mar,<br/>fora do Brasil"| V2{"Uma única troca de sinal ou<br/>de eixo leva ao Brasil?"}
    V2 -->|Não| FE
    V2 -->|Sim| RS["Rejeita por coordenada<br/>suspeita e guarda a sugestão"]
    V -->|"Um contradiz<br/>o outro"| RC
    V -->|"Não há UF<br/>nem ponto"| V1{"O campo tem texto<br/>sem sentido?"}
    V1 -->|Sim| RT["Rejeita"]
    V1 -->|Não| INC["Base limpa:<br/>marca país ausente"]

    P -->|Brasil| U
    BR --> U{"A UF é reconhecida?"}
    U -->|Sim| M
    U -->|Não| U1{"Há ponto confiável?"}
    U1 -->|Sim| U2["Preenche ou corrige a UF"]
    U1 -->|"Não, e está vazia"| U3["Marca UF ausente"]
    U1 -->|"Não, e há texto<br/>sem sentido"| RT
    U2 --> M
    U3 --> M["Município: preenche o vazio pelo<br/>ponto confiável. Marca o que<br/>continuar não reconhecido"]
    M --> OK(["Passou nos testes<br/>do local em texto"])
```

**Ponto confiável** é o que pode preencher a UF ou o município. Ele cumpre todas estas condições:

- passou nos testes da coordenada e não é o ponto típico do centro do Brasil;
- tem pelo menos 2 casas decimais e, se declara incerteza, ela é de até 1.110 m;
- está a mais de 0,1 grau da divisa, para a UF, ou a mais de 1.110 m do limite, para o município.

### Catálogo de regras de Space

As contagens são da [medição da RAW](./pesquisa/medicao-da-raw.md), se sobrepõem e mostram o tamanho do problema, não quantos registros cada regra vai rejeitar.

| Regra | Situação | Tratamento | Rejeita? | Registros | Fonte |
| --- | --- | --- | --- | ---: | --- |
| S1 | Grafia de país, UF e município, como `Brazil` e `Pará State`, e texto que declara ausência, como `#n/d` | Padronização por lista revisada. A similaridade só sugere entradas para a lista. Ausência declarada vira vazio | Não | 1.137.394 no país | bdc, `bdc_country_standardized`; IBGE 2025, critério 1.4 |
| S2 | País estrangeiro declarado | Fora de escopo. Se o ponto está no Brasil, a UF desempata | Sim, salvo se a UF confirma o Brasil | 515.041, dos quais 1.361 com ponto no Brasil | Própria |
| S3 | País ausente ou não reconhecido | A UF e o ponto determinam o país. Sem eles, marca o vazio | Só contradição, outro país ou texto sem sentido | 208.335 e 96.811 | bdc, `bdc_country_from_coordinates`, que só usa o ponto |
| S4 | Código e nome de país diferentes, como `Paraguai` com `PA` | Vale o nome, e o código é corrigido | Não | 149 | Própria |
| S5 | UF ausente ou não reconhecida | O ponto confiável preenche ou corrige. Sem ele, marca o vazio | Só texto sem sentido | 1.398.246 e 118.557 | IBGE 2025, critério 1.4, sem o uso do ponto |
| S6 | Município ausente ou fora da lista do IBGE | O ponto confiável preenche o vazio. O nome não reconhecido é mantido e marcado | Não | 6.570.451 e 525.325 | Própria |
| S7 | Coordenada 0,0, ou só latitude ou só longitude | 0,0 vira vazio. Os dois casos são marcados como sem coordenada | Não | 60.934 e 15.459 | Própria. bdc e CoordinateCleaner só marcam |
| S8 | Coordenada nos campos `verbatim*` | Preenche se o formato é claro (graus decimais ou graus, minutos e segundos, com sinal ou hemisfério) e o ponto cai no Brasil, sem contradizer a UF. Sem UF, marca "não conferido com a UF" | Não | até 157.660 | Própria |
| S9 | Fora de ±90 ou ±180, latitude igual à longitude (com o mesmo sinal ou não), ou um só zero incompatível com o local declarado | Correção pela S10, se couber | Sim, se não corrigido | 26.846, 512 e até 1.432 | bdc, `bdc_coordinates_outOfRange`; CoordinateCleaner, `equal` e `zeros` |
| S10 | Sinal ou eixo trocado | Corrige se uma única transformação leva à UF declarada. Senão, guarda a sugestão | Sim, se não corrigido | 60.288 com correção única | IBGE 2025, critério 1.5; bdc, `bdc_coordinates_transposed` |
| S11 | Ponto a mais de 0,1 grau do Brasil, contando terra e mar, ou da UF declarada | Duas exceções na UF: ponto no mar brasileiro não é comparado, e UF antiga explicada por desmembramento é só marcada | Sim | 81.591 e 98.810, antes da S10 | IBGE 2025, critérios 1.6 e 3.5 |
| S12 | Ponto a mais de 0,1 grau do município declarado, na UF certa | Marca "ponto e município divergem" | Não | 242.405 | Própria |
| S13 | Menos de 2 casas decimais, grau inteiro ou incerteza acima de 1.110 m | Três marcações separadas | Não | 588.181, 100.320 e 369.119 | IBGE 2025, critérios 3.6 e 3.7; bdc, `bdc_coordinates_precision` |
| S14 | Até 500 m da sede municipal, ou até 1 km do centroide do município ou da UF | Marca o tipo do ponto | Não, salvo pela S16 | 364.541, 44.576 e 612 | IBGE 2025, critérios 3.8 e 3.9; CoordinateCleaner, `centroids` |
| S15 | Ponto típico do centro do Brasil: até 5 km do centroide, ou em lista revisada | Vira vazio, salvo se o município declarado contém o ponto | Não | cerca de 36 mil | IBGE 2025, critério 3.9 |
| S16 | Coordenada entre as 1% mais frequentes, em área urbana ou a até 1 km de sede ou centroide | Rejeita | Sim | 759.143 | IBGE 2025, critério 3.10 |
| S17 | Até 100 m de instituição de pesquisa | Rejeita | Sim | 8.318 | CoordinateCleaner, `institutions` |
| S18 | Datum da coordenada | Datum antigo declarado, como SAD69, é convertido para WGS84. Ausente ou não reconhecido, usa a coordenada como está e marca | Não | 16.331 em SAD69, 8.589.487 sem datum | Própria |

Detalhes:

- **S2 e S3, rejeição por conflito:** país e ponto que se contradizem vão para a curadoria com esse motivo, e não como fora de escopo.
- **S3, ponto no mar sem país nem UF:** a mais de 0,1 grau do Brasil e do mar brasileiro, o registro está fora de escopo. Se exatamente uma troca de sinal ou de eixo leva o ponto ao Brasil, é rejeitado por coordenada suspeita, com a sugestão, e gera caso para a curadoria. A troca não é aplicada, porque falta a UF que a confirmaria ([decisão](./decisoes-space.md#14-ponto-no-mar-fora-do-brasil-sem-país-nem-uf)).
- **S11, desmembramento:** vale para `Goiás` com ponto em Tocantins e `Mato Grosso` com ponto em Mato Grosso do Sul. Space não lê a data, então a exceção alcança também registros recentes.
- **S16 prevalece sobre a S14:** uma sede municipal é só marcada enquanto a coordenada não estiver entre as 1% mais frequentes.
- **S16, limite:** é o percentil 99 das coordenadas distintas, recalculado a cada rodada, depois das correções e sem os valores esvaziados. Na medição, equivalia a 93 registros. Vazios intraurbanos não contam como área urbana.
- **Ciência cidadã** não tem isenção. O IBGE a isenta no teste de sede municipal, que aqui só marca.
- **SIRGAS 2000** equivale a WGS84 nesses limiares: só o rótulo muda.

### Dados de referência de Space

| Uso | Fonte |
| --- | --- |
| Limites do Brasil, das UFs e dos municípios | Malha municipal do IBGE 2025 |
| Centroides | Calculados da mesma malha |
| Sedes municipais | BC250 2025, camada `lml_cidade_p` |
| Mar brasileiro | Sistema Costeiro-Marinho 2024 |
| Área urbana | Áreas Urbanizadas do IBGE 2022 |
| Instituições de pesquisa | GRSciColl, 225 brasileiras com coordenada |

Como são baixados e versionados está em [Os dados de referência](#os-dados-de-referência). Versões e cuidados de uso estão em [Dados geográficos de referência](./pesquisa/dados-geograficos-de-referencia.md). Licenças e créditos estão em [Licenças dos dados geográficos](./pesquisa/licencas-dos-dados-geograficos.md).

### Exemplos resolvidos de Space

O destino supõe que o registro passa em todos os outros testes.

| Registro | O que acontece | Regras | Destino |
| --- | --- | --- | --- |
| Espécime de 1950, com UF e município, sem coordenada | Nada muda | S7 | Base limpa, sem coordenada |
| `0.0` / `0.0`, com UF e município | A coordenada vira vazio | S7 | Base limpa, sem coordenada |
| `-43.8856` / `-22.6152`, UF `Rio de Janeiro` | Os eixos são trocados | S10 | Base limpa, com rastro da correção |
| `-18731.0` / `-56.7233` | Nenhuma troca resolve | S9, S10 | Base de rejeitados |
| Sem coordenada decimal, `23° 23' 6" S` / `51° 4' 33" W`, UF `Paraná` | A coordenada é preenchida | S8 | Base limpa, com rastro do preenchimento |
| País `Paraguai`, código `PA` | O código é corrigido para `PY` | S4, S2 | Base de rejeitados, fora de escopo |
| País `?`, UF `Bahia`, ponto na Bahia | O país é corrigido para Brasil | S1, S3 | Base limpa |
| Sem país nem UF, ponto `-62.1` / `-58.3333`, na Antártica | Nenhuma troca leva ao Brasil | S3 | Base de rejeitados, fora de escopo |
| Sem país nem UF, `-47.9371` / `-15.9719`, município `Reserva da Marinha` | A troca de eixos leva a Brasília, mas não há UF para confirmar. Guarda a sugestão | S3, S10 | Base de rejeitados, coordenada suspeita |
| UF `Goiás`, ponto em Tocantins | Nada muda | S11 | Base limpa, com marcação |
| Município `Recife`, ponto em Passira | Nada muda | S12 | Base limpa, ponto e município divergem |
| UF `Bahia`, ponto `-10.8339` / `-52.8731`, no centro do Brasil | A coordenada vira vazio | S15 | Base limpa, sem coordenada |
| `-15.7797223` / `-47.9297223`, em Brasília | Coordenada repetida demais, em área urbana | S16 | Base de rejeitados |

## Regras da rotina Time

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/146). A rotina só afirma a parte da data que a fonte sustenta. Por isso `eventDate` passa a ser texto ISO 8601 e pode trazer só o ano (`1845`), ano e mês (`1965-11`), a data completa ou um período (`2020-12-22/2021-01-06`). Falta de data nunca rejeita. O motivo de cada regra e as alternativas recusadas estão em [Decisões da rotina Time](./decisoes-time.md).

### De onde vem a data

```mermaid
flowchart TD
    A(["Campos de data de uma ocorrência"]) --> Z["Troca por vazio os zeros, a ausência<br/>declarada e as datas típicas<br/>de campo vazio"]
    Z --> E{"eventDate está<br/>preenchido?"}
    E -->|Sim| C(["Segue para a conferência"])
    E -->|Não| Y{"Há year?"}
    Y -->|Sim| P1["Preenche com year, month e day,<br/>até onde houver informação"]
    P1 --> C
    Y -->|Não| V{"O que há em<br/>verbatimEventDate?"}
    V -->|"Nada que seja data"| INC["Base limpa:<br/>marca sem data"]
    V -->|"Leitura inequívoca"| P2["Preenche"]
    V -->|"Dia e mês ambíguos"| O{"As outras datas do conjunto<br/>provam a ordem?"}
    O -->|Sim| P2
    O -->|Não| P3["Preenche só o ano"]
    V -->|"Ano de 2 dígitos"| L{"O conjunto está na lista<br/>revisada de séculos?"}
    L -->|Sim| P2
    L -->|Não| SEC["Base limpa: marca<br/>século desconhecido"]
    P2 --> C
    P3 --> C
```

### A conferência da data

```mermaid
flowchart TD
    A(["Data de uma ocorrência"]) --> I{"O texto original<br/>traz um período?"}
    I -->|Sim| INT["eventDate recebe<br/>início/fim"]
    I -->|Não| K{"eventDate combina com<br/>year, month e day?"}
    K -->|"Sim, ou só um<br/>deles existe"| J
    K -->|Não| F{"O texto original ou a conta<br/>da planilha confirma<br/>um dos lados?"}
    F -->|Sim| COR["Correção"]
    F -->|Não| R["Rejeita e guarda a<br/>sugestão, se houver"]
    COR --> J{"O dia ou o mês pode ter<br/>sido inventado?"}
    J -->|"1º de janeiro, ou só<br/>o ano na fonte"| ANO["Fica só o ano"]
    J -->|"Dia 1 sem day<br/>que o confirme"| MES["Ficam ano e mês"]
    J -->|Não| V
    INT --> V{"A data é possível, de 1500<br/>até a carga da RAW?"}
    ANO --> V
    MES --> V
    V -->|Não| R
    V -->|Sim| D{"A identificação é de ano<br/>anterior à coleta?"}
    D -->|"Sim, e não há<br/>correção"| R
    D -->|"Não, ou foi<br/>corrigida"| OK(["Passou nos testes<br/>de Time"])
```

### Catálogo de regras de Time

As contagens são da [medição da RAW](./pesquisa/medicao-da-raw.md) ou foram feitas durante a decisão, sobre a mesma cópia. Elas se sobrepõem e mostram o tamanho do problema, não quantos registros cada regra vai rejeitar.

| Regra | Situação | Tratamento | Rejeita? | Registros | Fonte |
| --- | --- | --- | --- | ---: | --- |
| D1 | Zero em `year`, `month` ou `day`, e texto que declara ausência, como `S.D.` | Vira vazio. Os textos seguem lista revisada pelo responsável | Não | 1.562 com ano 0; 36.055 com mês 0; 40.907 com dia 0 | Própria |
| D2 | `1899-12-30`, `1899-12-31` e `1700-01-01` | Vira vazio, e o registro é marcado "sem data" | Não | 4.744 e 5.793 | IBGE 2025, critério 4.4, com outro efeito |
| D3 | Sem `eventDate`, com `year` | Preenche com `year`, `month` e `day`, até onde houver informação | Não | 2.467.481, dos quais 2.304.761 com data completa | Própria |
| D4 | `eventDate` sem `year` | Preenche `year`, `month` e `day` com o que restar da data depois das outras regras | Não | 2.254.780 | bdc, `bdc_year_from_eventDate`, que só deriva o ano |
| D5 | Data só em `verbatimEventDate`, com ano de 4 dígitos | Preenche o que for inequívoco. Se dia e mês são ambíguos, usa a [ordem provada pelo conjunto](#quando-o-conjunto-prova-a-ordem). Sem prova, só o ano | Não | 95.079 | IBGE 2022, leitura inequívoca, com a ordem do conjunto como acréscimo |
| D6 | Data só em `verbatimEventDate`, com ano de 2 dígitos | Preenche só nos conjuntos de uma lista revisada, com a regra do século sustentada pelos dados publicados, e marca "século deduzido". Hoje a lista tem só o `inpa_herbario`: 00 a 14 vira 20xx, e 15 a 99 vira 19xx. Os demais são marcados "século desconhecido" | Não | 247.484 | Própria |
| D7 | Número de série de planilha em `verbatimEventDate`, como `40723.0` | Converte e preenche | Não | 1.190 | IBGE 2022, p. 30 |
| D8 | Período no texto original, como `22.XII.2020 – 06.I.2021` | `eventDate` recebe início e fim. `year`, `month` e `day` só ficam preenchidos se forem iguais nos dois. Marca "período" | Não | cerca de 68 mil | Própria |
| D9 | `eventDate` difere de `year`, `month` e `day` | Se o texto original confirma um dos lados, corrige. `eventDate` de 1905 que, contado como número de planilha, dá o próprio `year` também é corrigido. Senão, rejeita | Sim, se não corrigido | 1.760 com as duas datas completas, incluídos os períodos | Própria |
| D10 | 1º de janeiro, em qualquer caso | Fica só o ano, com `month` e `day` vazios. Marca "1º de janeiro" e, se for o caso, "primeiro dia de século" | Não | 475.332 | IBGE 2025, critérios 4.4 e 4.5 |
| D11 | Dia 1 dos outros meses, sem `day` que o confirme | Ficam ano e mês. O dia é mantido se o texto original o trouxer | Não | cerca de 350 mil com `month`, sem `day`; 218.233 sem nenhum dos campos | Própria |
| D12 | Ano no campo do mês ou do dia, como `month=2011` | Corrige, quando `eventDate` confirma | Sim, se não corrigido | 1.576 | Própria |
| D13 | Ano anterior a 1500, dia que não existe, mês acima de 12 ou dia acima de 31 | Rejeita | Sim, se não corrigido | 998, 956 e cerca de 300 | IBGE 2025, critérios 4.2 e 4.3 |
| D14 | Data posterior à carga da RAW | Rejeita | Sim, se não corrigido | 461 | IBGE 2025, critério 4.2 |
| D15 | Identificação em ano anterior ao da coleta | Corrige `dateIdentified` de 1905 quando a conta da planilha dá um ano entre o da coleta e o da carga. Senão, rejeita | Sim, se não corrigido | 3.921 corrigíveis e 22.181 sem correção | Própria |
| D16 | `dateIdentified` isolada | 1º de janeiro fica só com o ano, e data típica de campo vazio vira vazio. Data impossível ou futura rejeita | Só a impossível ou futura | 1.747.734 em 1º de janeiro, 110 futuras | Própria |

Detalhes:

- **Coleta entre 1500 e 1899** é válida e não recebe marca. O bdc reprova antes de 1900.
- **D10 vale mesmo com o dia declarado.** Nos anos posteriores a 1950, boa parte dessas datas pode ser real; o original fica no rastro.
- **D14 usa a data da carga da RAW**, não a da execução. Assim, a mesma RAW dá sempre o mesmo resultado.
- **D15 compara só os anos.** A ingestão grava `1997` como `1997-01-01`, e a comparação por dia daria falsos erros.
- **Dia e mês trocados** sem texto que confirme, como `2016-08-06` com `month=6` e `day=8`, são rejeitados pela D9.
- **Período invertido**, como `1973 - 1073`, é data impossível e segue a D13.
- **Início e fim iguais**, como `2007-06-09/2007-06-09`, não são período: vale a data simples.
- **O que não tem recuperação:** a ingestão descarta uma `dateIdentified` que não consegue converter, como `1977-5-11`, sem guardar o texto. Também guarda só o início de um período vindo em `eventDate`. A RAW não permite contar esses casos.

### Quando o conjunto prova a ordem

Em `5/1/1969` não se sabe qual número é o mês. A rotina procura, no mesmo conjunto de dados, datas do mesmo formato em que um dos números passa de 12:

- com pelo menos 20 delas no mesmo sentido e nenhuma no sentido contrário, a ordem está provada e vale para as ambíguas;
- senão, fica só o ano.

| Conjuntos | Datas ambíguas |
| --- | ---: |
| Ordem provada: dia/mês | 8.105 |
| Ordem provada: mês/dia | 5.630 |
| Usam as duas ordens | 1.012 |
| Com menos de 20 provas | 221 |

### Exemplos resolvidos de Time

O destino supõe que o registro passa em todos os outros testes.

| Registro | O que acontece | Regras | Destino |
| --- | --- | --- | --- |
| Sem `eventDate`, com `2004`, `12` e `2` | `eventDate` vira `2004-12-02` | D3 | Base limpa, com rastro do preenchimento |
| `2010`, `0`, `0` | `eventDate` vira `2010` | D1, D3 | Base limpa, só ano |
| `1845-01-01`, só com `year` | `eventDate` vira `1845` | D10 | Base limpa, só ano |
| `1965-11-01`, com `month` e sem `day` | `eventDate` vira `1965-11` | D11 | Base limpa, só ano e mês |
| `1899-12-31`, sem outros campos | A data vira vazio | D2 | Base limpa, sem data |
| Só o texto `12.ix.1993` | `eventDate` vira `1993-09-12` | D5 | Base limpa, com rastro do preenchimento |
| Só o texto `16/08/99`, em conjunto fora da lista | Nada muda | D6 | Base limpa, século desconhecido |
| Só o texto `25/03/58`, no `inpa_herbario` | `eventDate` = `1958-03-25` | D6 | Base limpa, século deduzido |
| `2016-11-01`, texto `XI.2016-II.2017` | `eventDate` vira `2016-11/2017-02` | D8 | Base limpa, período |
| `1905-07-01`, com `year` = `2009` | `eventDate` vira `2009` | D9 | Base limpa, com rastro da correção |
| `2016-08-06`, com `month` = `6` e `day` = `8`, sem texto original | Não se sabe qual vale | D9 | Base de rejeitados |
| `1984`, `11`, `31` | O dia não existe | D13 | Base de rejeitados |
| `2104`, `7`, `20` | Data futura | D14 | Base de rejeitados |
| Coleta em 2014, identificação em 2013 | Não se sabe qual está errada | D15 | Base de rejeitados |

## Coletas numeradas e duplicatas de herbário

Uma coleta costuma gerar várias amostras, enviadas a herbários diferentes. Cada herbário publica a sua com um `occurrenceID` próprio, e a mesma coleta passa a contar como várias ocorrências. O problema está descrito em [Anatomia de uma ocorrência](https://eduardo.dalc.in/anatomia-de-uma-ocorrencia/).

Já está decidido:

- Um **identificador próprio** representa a [coleta numerada](./CONTEXT.md): coletor principal, número e data. Fica em campo separado, o `gatheringID`, e o `occurrenceID` original não muda. Ele não afirma que as amostras vieram do mesmo indivíduo.
- O reconhecimento e a propagação de atributos acontecem **na consolidação**, com os valores já tratados pelas três rotinas e antes de separar a base limpa da base de rejeitados. O valor propagado passa de novo pelos testes.

```mermaid
flowchart TD
    A(["Resultados de Taxonomy,<br/>Space e Time"]) --> J["Junta os três resultados"]
    J --> M["Testa organismo terrestre<br/>no mar e tipo de registro"]
    M --> R["Reconhece as<br/>coletas numeradas"]
    R --> I["Dá a cada coleta um<br/>identificador próprio"]
    I --> P["Propaga atributos<br/>entre as duplicatas"]
    P --> T["Repete os testes nos<br/>valores propagados"]
    T --> X["Marca ponto discrepante,<br/>cópias e redundância"]
    X --> L[("Base limpa")]
    X --> N[("Base de rejeitados")]
```

### Como uma coleta é reconhecida

```mermaid
flowchart TD
    A(["Registro na consolidação"]) --> H{"É material<br/>de herbário?"}
    H -->|Não| NA["Marca: não se aplica"]
    H -->|Sim| CP["Liga as cópias da mesma exsicata,<br/>que contam como uma amostra"]
    CP --> N{"Tem número<br/>de coleta?"}
    N -->|Não| SN{"Coletor, data e espécie levam<br/>a uma só coleta?"}
    N -->|Sim| C{"Tem coletor<br/>confiável?"}
    C -->|Não| SC{"Número, data e família levam<br/>a uma só coleta?"}
    C -->|Sim| K{"Coincide com outra amostra<br/>em uma das três chaves?"}
    K -->|Não| U["Sem duplicata encontrada"]
    K -->|Sim| D{"Quantas divergências entre<br/>inicial, família, UF e data?"}
    D -->|Duas ou mais| X["Não liga: homônimo provável"]
    D -->|"Nenhuma ou uma"| G(["Mesma coleta, com<br/>nível de confiança"])
    SN -->|Sim| B(["Mesma coleta,<br/>confiança baixa"])
    SC -->|Sim| B
    SN -->|Não| Z["Fica sem ligação"]
    SC -->|Não| Z
```

### Catálogo de regras das coletas numeradas

O motivo de cada regra está em [Decisões sobre as coletas numeradas](./decisoes-coletas-numeradas.md). Nenhuma delas rejeita registros nem altera `recordedBy`, `recordNumber` ou `occurrenceID`. São regras do projeto, construídas a partir da [comparação dos métodos publicados](./pesquisa/duplicatas-de-herbario.md) e da [medição na RAW](./pesquisa/medicao-das-coletas-numeradas.md). O mesmo vale para as regras I (identificador) e P (propagação).

| Regra | Situação | Tratamento |
| --- | --- | --- |
| C1 | Alcance | Plantas, fungos, algas, cromistas e protistas, mais os registros sem reino, ou com outro reino, de conjuntos em que mais da metade é desses grupos. Os demais são marcados "não se aplica" |
| C2 | Mesmo herbário, mesmo tombo ou código de barras e mesmo sobrenome, em conjuntos diferentes | São cópias da mesma exsicata: ficam ligadas e contam como uma amostra e uma evidência. Tombo vazio nunca indica cópia |
| C3 | Coletor | Último sobrenome da primeira pessoa citada, sem acento e sem `Filho`, `Neto` ou `Júnior` |
| C4 | Número | Sem pontuação, zeros à esquerda e letras iniciais; as letras finais ficam. Sem `recordNumber`, usa `fieldNumber` ou o número junto do primeiro coletor. `s.n.` conta como ausente |
| C5 | Chaves, todas com sobrenome e número | Basta coincidir em uma: **(1)** data completa; **(2)** família e município; **(3)** espécie e ano |
| C6 | Divergência de inicial, família, UF ou data | Uma só fica no grupo, com marca. Duas ou mais impedem a ligação. Campo vazio e data parcial compatível não divergem. Nomes antigos de família são equiparados antes |
| C7 | Registros incompatíveis unidos por um terceiro | O grupo é dividido, e o terceiro fica sem coleta, com a marca "ambíguo" |
| C8 | Sem número | Liga por coletor, data completa e espécie, só com uma coleta possível. Marca "ligado sem número". Não une duas coletas |
| C9 | Com número, mas sem coletor, ou com coletor da lista de não confiáveis | Liga por número, data completa e família, só com uma coleta possível. Marca "ligado sem coletor". Não une duas coletas |
| C10 | Nível de confiança | Cada registro guarda o nível, a chave que o ligou e o que diverge. Com mais de uma ligação, vale a melhor |

| Nível | Quando |
| --- | --- |
| Alta | Chave 1, sem divergência |
| Média | Chave 1, com uma divergência; ou chave 2 ou 3, sem divergência |
| Baixa | Chave 2 ou 3, com uma divergência; ou ligado sem número ou sem coletor |

### O identificador da coleta

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/156). O campo `gatheringID` traz sobrenome, número e data, como `forzza:2843:2004-03-02`. É igual em todas as amostras da coleta e diferente entre coletas. O motivo de cada regra está em [Decisões sobre o identificador da coleta numerada](./decisoes-identificador.md).

```mermaid
flowchart TD
    A(["Registro, depois do<br/>reconhecimento das coletas"]) --> B{"Tem coletor confiável e número,<br/>ou foi ligado a uma coleta?"}
    B -->|"Não, é ambíguo ou<br/>não se aplica"| V["gatheringID vazio"]
    B -->|Sim| D{"Qual data mais<br/>herbários publicam?"}
    D -->|Uma só| D1["Usa essa data"]
    D -->|Empate| D2["Usa só a parte comum:<br/>ano e mês, ano ou nada"]
    D -->|Nenhuma| D3["Fica sem data"]
    D1 --> M["Monta sobrenome:número:data"]
    D2 --> M
    D3 --> M
    M --> R{"Outra coleta tem<br/>o mesmo texto?"}
    R -->|Não| G(["Grava o gatheringID em<br/>todas as amostras da coleta"])
    R -->|Sim| H["Todas as que se repetem<br/>ganham um código curto"]
    H --> G
```

| Regra | Situação | Tratamento |
| --- | --- | --- |
| I1 | Formato | `sobrenome:número:data`, em minúsculas e sem acento. Sobrenome pela C3, número pela C4 e data ISO, completa ou parcial. Sem data, o trecho some: `forzza:2843` |
| I2 | Quem recebe | Todo registro com coletor confiável e número, mesmo sem duplicata, e os ligados pela C8 ou C9. Fica vazio nos ambíguos (C7), nos não ligados sem número ou sem coletor e nos que "não se aplica" |
| I3 | Data | A data completa publicada por mais herbários, entre amostras de confiança alta ou média e com data aprovada nos testes. Cópias da mesma exsicata contam uma vez. No empate, só a parte comum. Sem data completa, vale a parcial, com o mesmo critério. Sem duplicata, vale a do próprio registro |
| I4 | Coletas diferentes com o mesmo texto | Todas ganham no final `:` e os 8 primeiros caracteres do SHA-256 do menor `occurrenceID` do grupo. Se ainda houver repetição, a consolidação para com erro |
| I5 | Quando é calculado | Depois do reconhecimento e antes da propagação. Um valor propagado não altera o identificador |
| I6 | Validade | Vale só na versão da base. Cada rodada recalcula tudo, sem histórico. Para comparar duas bases, usa-se o `occurrenceID` |

O identificador não indica que há duplicata: isso fica em marca própria. Os registros rejeitados também o levam.

| Exemplo | `gatheringID` |
| --- | --- |
| Forzza 2843, com data de consenso | `forzza:2843:2004-03-02` |
| Empate entre datas do mesmo mês | `forzza:2843:2004-03` |
| Dois homônimos prováveis, com códigos ilustrativos | `silva:72:2001-11-02:a3f9c21b` e `silva:72:2001-11-02:7be04d58` |

### O que as duplicatas completam e corrigem

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/157). Amplia a [política de correção](#quando-a-rotina-altera-um-valor): dentro de uma coleta numerada, outra amostra também serve de evidência. O motivo de cada regra está em [Decisões sobre a propagação entre duplicatas](./decisoes-propagacao.md).

```mermaid
flowchart TD
    A(["Um campo de uma amostra<br/>ligada a uma coleta"]) --> F["Reúne as fontes: amostras de<br/>confiança alta ou média, com valor<br/>que passou nos testes e<br/>não é data isolada"]
    F --> V{"O campo<br/>está vazio?"}

    V -->|Sim| T{"Que campo é?"}
    T -->|"Data, UF, município<br/>ou altitude"| U{"Alguma fonte<br/>discorda?"}
    T -->|Coordenada| C{"Várias fontes a até 2 km,<br/>ou uma só, com o mesmo<br/>município publicado?"}
    T -->|"Localidade<br/>ou hábitat"| X["Copia o texto da fonte<br/>de maior confiança"]
    U -->|Não| P["Propaga o valor"]
    U -->|Sim| S["Fica vazio e guarda<br/>as sugestões"]
    C -->|Sim| P
    C -->|Não| S
    X --> P

    V -->|Não| E{"Foi reprovado nos testes,<br/>ou é uma data isolada?"}
    E -->|Não| M["Mantém o valor e marca<br/>a divergência, se houver"]
    E -->|Sim| D{"Dois herbários de acordo<br/>e nenhuma fonte contra?"}
    D -->|Sim| P
    D -->|Não| O["Mantém o original, marca<br/>e guarda a sugestão"]

    P --> N{"O valor novo passa<br/>nos testes?"}
    N -->|Sim| G[("Grava com rastro<br/>e marca no registro")]
    N -->|Não| O2["Volta ao original e<br/>guarda a sugestão"]
```

| Regra | Situação | Tratamento |
| --- | --- | --- |
| P1 | Quem dá e quem recebe | Confiança alta e média dão e recebem. Baixa só recebe, com marca. Só serve de fonte o valor que passou nos testes e não foi propagado. Data isolada, a de um só herbário contra dois ou mais que concordam, não é fonte nem conta como fonte contrária. Cópias da mesma exsicata contam como uma fonte |
| P2 | Atributos | Data, UF, município, localidade, hábitat, altitude e coordenada, esta em bloco com a incerteza e o datum da mesma fonte |
| P3 | Data, UF, município ou altitude vazios | Preenche se nenhuma fonte discorda, mesmo com uma só. Data parcial é completada por data compatível. Com discordância, guarda as sugestões |
| P4 | Coordenada vazia | Preenche com várias fontes a até 2 km entre si, usando a mais precisa, ou com fonte única, se as duas amostras publicam o mesmo município. Senão, guarda a sugestão |
| P5 | Localidade ou hábitat vazios | Copia um texto inteiro da fonte de maior confiança; no empate, o mais longo |
| P6 | Valor reprovado nos testes | Corrige com pelo menos dois herbários de acordo e nenhuma fonte contrária. Coordenadas concordam a até 2 km |
| P7 | Valor que passa nos testes, mas diverge das duplicatas | A data isolada é corrigida, com a mesma exigência da P6. Os demais são mantidos e marcados |
| P8 | Amostra sem espécie | Se as fontes concordam em uma espécie e a família não diverge, ela entra em campo próprio, como identificação da coleta. O nome publicado não muda. Identificação incerta conta como sem espécie |
| P9 | Espécies diferentes na mesma coleta | Nada muda. Marca "identificações divergentes" |
| P10 | Onde fica | No próprio campo. O rastro guarda valor original, valor novo, regra, `occurrenceID` da fonte, nível de confiança e número de herbários de acordo. O registro traz uma marca com os campos que vieram de duplicatas |

**Registros que seriam rejeitados:** se todos os valores que causariam a rejeição forem corrigidos, o registro vai para a base limpa, mesmo com confiança baixa. O que está fora de escopo nunca é recuperado.

### O que a medição mostrou

- Cerca de 1,27 milhão de coletas têm amostras em dois ou mais herbários, com 3,84 milhões de registros.
- Poderiam receber coordenada de uma duplicata 793.890 registros, mas em 23% dos grupos com duas ou mais fontes os pontos ficam a mais de 10 km.
- Pelo menos 647 mil registros são a mesma exsicata em dois conjuntos, como `hub` e `ub_herbario`. Não são duplicatas de herbário.
- O INPA publica o mesmo nome como coletor de todos os registros. Esse campo não serve para reconhecer as coletas dele.

### Caso de teste: Forzza 2843

As 8 amostras citadas no artigo estão na RAW. Os valores são os da RAW, que podem diferir dos do artigo.

| Amostra | Data | Coordenada | Nome | Dificuldade |
| --- | --- | --- | --- | --- |
| RB00177367 | `2004-03-02` | `-21.8817` / `-41.9433` | `Alcantarea heloisae` | Sem número de coleta |
| SP 371976 | `2004-03-02` | `-21.8817` / `-41.9433` | `Alcantarea heloisae` | |
| K000976360 | `2004-03-02` | `-21.865` / `-41.9433` | `Vriesea` | Duas amostras no mesmo conjunto; só o gênero |
| K000976359 | `2004-02-03` | `-21.8817` / `-41.9433` | `Vriesea` | Dia e mês trocados; só o gênero |
| NY 1018075 | `2004-03-02` | `-21.8757` / `-41.9393` | `Alcantarea odorata` | |
| MBM297705 | `2004-3-2`, só no texto original e nos campos separados | ausente | `Alcantarea odorata` | Sem coordenada |
| MO 3140900 | `2004-01-01` | `-21.8833` / `-41.9333` | `Alcantarea odorata` | 1º de janeiro no lugar da data |
| CEPEC 101880 | `1992-04-02` | `-21.8667` / `-41.9333` | `Alcantarea odorata` | Ano errado |

As regras devem reunir as 8. Resultado das regras aplicadas à mão sobre os valores da RAW já normalizados na medição:

| Amostra | Ligada por | Confiança |
| --- | --- | --- |
| SP, NY, MBM e K000976360 | C5, chave 1 | Alta |
| MO | C5, chave 3, só com o ano | Média |
| K000976359 | C5, chave 2, com MO: a data parcial `2004` não diverge | Média |
| CEPEC | C5, chave 2, com data divergente | Baixa |
| RB | C8, sem número | Baixa |

As 8 recebem o `gatheringID` `forzza:2843:2004-03-02` (I3): entre as amostras de confiança alta ou média, essa é a data completa que mais herbários publicam.

Resultado da propagação, também aplicada à mão:

| Amostra | O que acontece | Regras |
| --- | --- | --- |
| CEPEC | A data vai de `1992-04-02` para `2004-03-02` | P7 |
| K000976359 | A data vai de `2004-02-03` para `2004-03-02` | P7 |
| MO | A data `2004` é completada para `2004-03-02` | P3 |
| MBM | Continua sem coordenada: as fontes K000976360 e MO ficam a cerca de 2,3 km uma da outra. Os valores viram sugestão | P4 |
| As 8 | Os nomes não mudam, e a coleta é marcada "identificações divergentes" | P9 |

## Regras da consolidação

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/149). São os testes que cruzam dimensões, ou que não pertencem a nenhuma. Só fóssil, ausência e organismo terrestre no mar rejeitam. O motivo de cada regra está em [Decisões sobre os testes da consolidação](./decisoes-consolidacao.md).

```mermaid
flowchart TD
    A(["Resultados das três<br/>rotinas, já juntos"]) --> B{"É fóssil ou<br/>registro de ausência?"}
    B -->|Sim| FE["Rejeita:<br/>fora de escopo"]
    B -->|Não| M{"Planta terrestre, fungo ou anfíbio<br/>no mar, a mais de 0,1 grau da costa?"}
    M -->|Sim| RM["Coordenada reprovada"]
    M -->|Não| P
    RM --> P["Coletas numeradas<br/>e propagação"]
    P --> T{"Continua com valor<br/>reprovado nos testes?"}
    T -->|Sim| REJ["Rejeita"]
    T -->|Não| D["Marca o ponto discrepante<br/>para a espécie"]
    D --> G["Marca cópias da mesma amostra<br/>e registros redundantes, com<br/>um principal por grupo"]
    G --> OK[("Base limpa")]
```

| Regra | Situação | Tratamento | Rejeita? | Registros | Fonte |
| --- | --- | --- | --- | ---: | --- |
| X1 | `basisOfRecord` | Padroniza a grafia, como `preservedSpecimen`. `FossilSpecimen` é fora de escopo. Valor não reconhecido é marcado | Só fóssil | 480.873 com outra grafia, 62 fósseis | IBGE 2025, critério 1.2; bdc, `bdc_basisOfRecords_notStandard` |
| X2 | `occurrenceStatus` | `DETECTED` e variações de `present` viram `present`. `absent` e `NOT_DETECTED` viram `absent`, fora de escopo. Vazio ou não reconhecido é marcado | Só ausência | 77 ausências, 7.206.652 vazios | IBGE 2025, critério 1.1 |
| X3 | Organismo terrestre no mar, a mais de 0,1 grau da costa | Reprova a coordenada de planta, fungo e anfíbio. Algas e plantas marinhas são isentas. Animal sem hábitat marinho no catálogo e gênero de planta ou fungo fora do catálogo são só marcados | Sim, se não corrigido | cerca de 12 mil; 1.155 e 696 só marcados | IBGE 2025, critério 1.6, sem a isenção e as marcas |
| X4 | Ponto discrepante para a espécie: distância média acima de Q3 + 5 × IQR | Marca, e indica se a UF e o município publicados confirmam o ponto. Avalia espécies com mais de 7 registros e pelo menos 7 pontos distintos | Não | 83.268 | CoordinateCleaner, `outliers` |
| X5 | Cópia da mesma amostra em conjuntos diferentes | Marca, com grupo e principal. Herbário: regra C2. Coleção zoológica: mesma instituição, coleção, tombo e nome. Tombo repetido no mesmo conjunto não conta | Não | 647.382 em herbários, 66.564 em coleções zoológicas | Própria |
| X6 | Redundância: mesmo nome, coordenada em 3 casas e data completa | Marca, com grupo e principal. O nome é o aceito ou válido ou, sem ele, o publicado sem autoria. Sem um dos campos, não avalia | Não | 1.370.340 além do primeiro de cada grupo | IBGE 2025, p. 13 e 70 |
| X7 | Principal do grupo | O não rejeitado com mais campos preenchidos entre espécie, coordenada, data completa, município, coletor, número e tombo, sem contar os propagados. No empate, o menor `occurrenceID` | – | – | Própria |

**Para contar espécimes**, é preciso filtrar as cópias pelo principal. Redundantes não devem ser filtrados nesse caso: quase todos são espécimes distintos.

Exemplos, supondo que o registro passa em todos os outros testes:

| Registro | O que acontece | Regras | Destino |
| --- | --- | --- | --- |
| Planta coletada na `Serra da Jibóia`, com ponto no oceano | A coordenada é reprovada; uma duplicata ainda pode corrigi-la | X3, P6 | Base de rejeitados, se não corrigida |
| `Halophila` no mar | Nada muda | X3 | Base limpa |
| `Thalurania furcata`, um beija-flor, no mar | Nada muda | X3 | Base limpa, com marcação |
| `Partamona batesi` em Tapauá, AM, longe dos outros pontos da espécie | Nada muda; UF e município confirmam | X4 | Base limpa, com marcação |
| A mesma vespa em `dzup-hymenoptera` e `ufpr_dzup_hymenoptera_01` | As duas são ligadas | X5, X7 | Base limpa, uma delas como principal |
| 1.505 `Braconidae` da mesma coleta, com tombos diferentes | Formam um grupo redundante | X6, X7 | Base limpa, uma como principal |

## Níveis de qualidade

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/148). Cada ocorrência da base limpa recebe um nível para o nome, um para o local, um para a data e um geral. O nível mede quanta informação útil o registro tem, não se ele está certo: o errado já foi rejeitado. O motivo de cada escolha está em [Decisões sobre os níveis de qualidade](./decisoes-niveis.md).

```mermaid
flowchart TD
    A(["Ocorrência aceita na base limpa,<br/>depois da propagação"]) --> T{"Nome"}
    A --> S{"Local"}
    A --> D{"Data"}
    T -->|"Espécie dos catálogos<br/>nacionais, sem incerteza"| T1["1"]
    T -->|"Pelo menos gênero"| T2["2"]
    T -->|"O resto"| T3["3"]
    S -->|"Coordenada sem marca<br/>que baixe o nível"| S1["1"]
    S -->|"Pelo menos UF"| S2["2"]
    S -->|"O resto"| S3["3"]
    D -->|"Ano e mês"| D1["1"]
    D -->|"Só ano"| D2["2"]
    D -->|"O resto"| D3["3"]
    T1 & T2 & T3 & S1 & S2 & S3 & D1 & D2 & D3 --> G[("Nível geral:<br/>o pior dos três")]
```

| Coluna | Nível 1 | Nível 2 | Nível 3 |
| --- | --- | --- | --- |
| `taxonLevel` | Espécie ou abaixo, presente nos catálogos nacionais | Pelo menos gênero. Inclui identificação incerta, fórmula de híbrido de um só gênero e espécie fora dos catálogos nacionais | O resto |
| `spaceLevel` | Coordenada sem as marcas da S13 e da S14 | Pelo menos UF | O resto |
| `timeLevel` | `year` e `month` preenchidos | Só `year` | O resto |
| `qualityLevel` | Os três no nível 1 | O pior dos três é 2 | O pior dos três é 3 |

Fontes: IBGE 2025, Nível 1; IBGE 2022, Níveis 2 e 3. O uso da coluna `qualityLevel` sem a redundância é próprio.

- **Coordenada:** baixam o nível a imprecisa, a de incerteza acima de 1.110 m, a de sede municipal e a de centroide. Divergência de município, ponto discrepante e datum ausente só marcam.
- **Nome:** nome aceito ou válido ambíguo (T7) e correspondência no nível de espécie (T8) continuam no nível 1.
- **Período de coleta:** segue `year` e `month`. Se cruza a virada do mês, fica no nível 2; se cruza a do ano, no nível 3.
- **Valor propagado** de uma duplicata conta. A identificação da coleta (P8) não conta, porque o nome publicado não muda.
- **Redundância e cópias** não alteram o nível.
- **Na base de rejeitados**, as quatro colunas existem, mas ficam vazias.

### O que falta em cada registro

A consolidação grava em `flags` o que falta, sobre os valores finais. A lista é fechada.

| Dimensão | Marcas | Regra |
| --- | --- | --- |
| Nome | `sem_genero`, `sem_especie` | Quem recebe `sem_genero` não recebe `sem_especie` |
| Local | `sem_coordenada`, `sem_uf`, `sem_municipio` | Independentes: um registro pode ter as três |
| Data | `sem_data`, `sem_mes`, `sem_dia` | Só a mais ampla. Um período não recebe nenhuma, porque a marca "período" explica os campos vazios |

- `sem_municipio` e `sem_dia` não baixam o nível.
- Identificação incerta, fórmula de híbrido e espécie fora dos catálogos não recebem `sem_especie`: a espécie foi informada, e `identificationQualifier` ou a marca própria explica o nível.

Exemplos:

| Registro | Nome | Local | Data | Geral | Marcas do que falta |
| --- | ---: | ---: | ---: | ---: | --- |
| Espécie do catálogo, coordenada precisa, `2004-03-02`, com UF e município | 1 | 1 | 1 | 1 | – |
| A mesma, sem coordenada | 1 | 2 | 1 | 2 | `sem_coordenada` |
| `Astyanax sp.`, com coordenada, UF e município, só o ano | 2 | 1 | 2 | 2 | `sem_especie`, `sem_mes` |
| `Rhinella cf. granulosa`, com coordenada na sede municipal | 2 | 2 | 1 | 2 | – |
| Só a família, sem local nem data | 3 | 3 | 3 | 3 | `sem_genero`, `sem_coordenada`, `sem_uf`, `sem_municipio`, `sem_data` |

### Comparar com o Nível 1 do IBGE

O IBGE conta só um registro de cada grupo redundante. Para um número comparável, é preciso `qualityLevel = 1` e, nos grupos redundantes (X6), só o registro principal (X7). O número não será idêntico: as regras de correção, a versão dos catálogos e as fontes de dados são outras.

## As bases geradas

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/147). O motivo de cada escolha e as alternativas recusadas estão em [Decisões sobre as bases geradas](./decisoes-bases.md).

```mermaid
flowchart TD
    A(["O operador dispara<br/>um comando"]) --> H["Calcula o SHA-256<br/>do arquivo da RAW"]
    H --> Q{"É a consolidação?"}
    Q -->|Não| W["Grava em arquivo temporário"]
    Q -->|Sim| S{"As três bases têm o<br/>mesmo SHA-256 da RAW?"}
    S -->|Não| X["Recusa e informa<br/>qual base difere"]
    S -->|Sim| P{"Foram geradas pela mesma<br/>versão do programa?"}
    P -->|Não| AV["Avisa e continua"]
    P -->|Sim| W
    AV --> W
    W --> C{"Passou nas<br/>conferências?"}
    C -->|Não| F["Falha: a base anterior<br/>continua intacta"]
    C -->|Sim| T[("Substitui a<br/>base anterior")]
```

### O contrato em um diagrama

```mermaid
erDiagram
    dataset ||--o{ occurrence : "datasetID (só nas bases finais)"
    occurrence ||--o{ change : "occurrenceID"
    occurrence ||--o{ suggestion : "occurrenceID"
    occurrence }o--o{ flag : "rejectionReasons e flags"
    cleaning_run ||--o{ reference_data : "dados usados"
    review_case ||--|{ review_case_occurrence : "caseID (só em rejeitados)"
    occurrence ||--o{ review_case_occurrence : "occurrenceID (só em rejeitados)"
    standardization {
        resumo uma_linha_por_troca_de_valor
    }
    taxon {
        copia tabelas_taxon_da_RAW
    }
```

### A base de cada rotina

A tabela `occurrence` tem uma linha para cada ocorrência da RAW, com `occurrenceID`, os campos da rotina já com o valor final e as duas listas de resultados. A consolidação busca os outros campos na RAW.

| Rotina | Campos da RAW | Campos novos |
| --- | --- | --- |
| Taxonomy | `scientificName`, `scientificNameAuthorship`, `kingdom`, `family`, `genus`, `specificEpithet`, `taxonRank` | Nome sem autoria, `acceptedNameUsage`, `acceptedNameUsageID`, `identificationQualifier` |
| Space | `country`, `countryCode`, `stateProvince`, `municipality`, `decimalLatitude`, `decimalLongitude`, `geodeticDatum`, `coordinateUncertaintyInMeters` | – |
| Time | `eventDate` e `dateIdentified`, que viram texto, `year`, `month`, `day` | – |

### As tabelas

Têm os mesmos nomes nas bases das rotinas e nas bases finais.

| Tabela | Conteúdo |
| --- | --- |
| `occurrence` | Valores finais, mais `rejectionReasons`, com os motivos de rejeição, e `flags`, com as marcas que não rejeitam |
| `change` | Uma linha por campo alterado em cada ocorrência: valor original, valor novo, tipo, regra e evidência. O tipo é correção, preenchimento, rebaixamento ou propagação |
| `suggestion` | Valores encontrados e não aplicados: `occurrenceID`, campo, valor original, valor sugerido, regra e evidência |
| `standardization` | Resumo das padronizações: uma linha por troca de valor, com a regra e a contagem por conjunto de dados |
| `flag` | Dicionário das marcas e dos motivos: nome, regra, efeito, descrição e fonte |
| `cleaning_run` | Comando, versão do programa, SHA-256 da RAW, total de ocorrências e data da última carga, hash de cada lista usada, início e fim |
| `reference_data` | Uma linha por [dado de referência](#os-dados-de-referência) usado, ligada à de `cleaning_run`: versão, URL, SHA-256, licença, crédito e o que foi modificado |

- **Nomes:** tabelas e colunas em inglês, como no resto do projeto. Marcas e motivos em português, como `ponto_fora_da_uf`.
- **Valor original:** fica só em `change`. O de uma padronização, por registro, exige juntar com a RAW ([ADR 0001](./adr/0001-rastro-em-dois-niveis.md)).
- **Valor reprovado e não corrigido:** continua no campo como foi publicado, com o motivo em `rejectionReasons`.
- **Campo novo**, como o nome aceito ou válido, não gera linha em `change`, porque nenhum valor publicado foi alterado.

### As bases finais

`biodiversidade.clean.duckdb` e `biodiversidade.rejected.duckdb` abrem sozinhas, sem a RAW nem as bases das rotinas:

- `occurrence` traz todas as colunas da RAW, com os valores finais, e os campos novos das rotinas e da consolidação, como `gatheringID` e os quatro [níveis de qualidade](#níveis-de-qualidade).
- As listas das três rotinas e da consolidação são concatenadas. Um valor corrigido por duplicata retira o motivo correspondente. `rejectionReasons` é sempre vazia na base limpa e nunca vazia na de rejeitados.
- `change` e `suggestion` trazem só os registros daquela base. Em um valor propagado, `change` guarda também o `occurrenceID` da fonte, o nível de confiança e o número de herbários de acordo (P10).
- `standardization` descreve a rodada inteira e vai igual para as duas.
- `cleaning_run` traz a linha da consolidação e as das três rotinas. `reference_data` traz os dados usados por todas elas.
- `dataset` e as tabelas `taxon*` são copiadas da RAW sem mudança.

### Conferências antes de substituir

- Rotina: o total é igual ao da RAW, sem `occurrenceID` repetido ou faltando.
- Consolidação: a base limpa e a de rejeitados, somadas, têm exatamente os registros da RAW, e nenhum está nas duas.
- Os quatro comandos: cada regra está na [faixa esperada](#quando-a-rodada-para), ou o responsável aceitou os números.

A base de rejeitados tem mais duas tabelas, descritas em [Curadoria dos rejeitados](#curadoria-dos-rejeitados).

## Curadoria dos rejeitados

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/150). A base de rejeitados sai organizada em **casos**, para uma revisão futura por especialistas, que não faz parte deste processo. Um caso reúne os registros rejeitados pelo mesmo motivo e com o mesmo valor, de qualquer conjunto de dados. O motivo de cada escolha está em [Decisões sobre a curadoria dos rejeitados](./decisoes-curadoria.md).

```mermaid
flowchart TD
    A(["Registro na base<br/>de rejeitados"]) --> F{"Está fora<br/>de escopo?"}
    F -->|Sim| N["Fica na base com o motivo,<br/>sem caso"]
    F -->|Não| C["Entra em um caso<br/>para cada motivo"]
    C --> G["Caso: mesmo motivo<br/>e mesmo valor"]
    G --> T{"Tipo de problema"}
    T -->|Nome| T1["Filtra por reino<br/>e família"]
    T -->|Local| T2["Filtra por UF"]
    T -->|Data| T3["Filtra por conjunto<br/>de dados"]
    T -->|Cruzamento| T4["Filtra por reino<br/>ou UF"]
    T1 & T2 & T3 & T4 --> O["Ordena pelos registros<br/>recuperáveis"]
    O -.-> E(["Revisão por especialistas<br/>(fora deste processo)"])
    E --> D[("Decisões em arquivo<br/>separado, com o caseID")]
```

### O que define um caso

São os campos que o teste avaliou.

| Motivo | Regras | O que define o caso |
| --- | --- | --- |
| Nome não reconhecido, ou texto que não é nome | T10, T13 | O nome ou o texto |
| Nome em conflito com gênero, epíteto ou reino | T11, T12 | A combinação dos campos |
| Grupo incompatível com a coleção | T15 | O reino e o conjunto de dados |
| Coordenada inválida, muito frequente, em instituição ou no mar | S9, S16, S17, X3 | A coordenada |
| Ponto fora do Brasil ou da UF, ou em conflito com o país | S2, S3, S10, S11 | A coordenada e o país ou a UF declarada |
| País ou UF com texto sem sentido | S3, S5 | O texto |
| Data, qualquer motivo | D9, D12 a D16 | A ocorrência |

### As tabelas de curadoria

Existem só na base de rejeitados.

| Tabela | Conteúdo |
| --- | --- |
| `review_case` | Uma linha por caso, com o resumo abaixo |
| `review_case_occurrence` | Liga cada `caseID` a todas as suas ocorrências |

O resumo de cada caso traz:

- `caseID`, derivado do motivo e do valor, igual entre rodadas enquanto os dois não mudam;
- tipo de problema, motivo, descrição e regra;
- valor com problema, e o valor publicado, quando uma rotina o alterou;
- sugestão e evidência, se todos os registros têm a mesma. Se há várias, só o número delas;
- **registros recuperáveis**, em que o caso é o único problema, e o total de registros;
- contagem por conjunto de dados, reino, família e UF, quando se aplicam. Um caso com vários grupos fica sem família;
- até 5 `occurrenceID` de exemplo, de conjuntos diferentes quando possível.

Exemplo, com números inventados: um caso tem 1.000 registros na mesma coordenada, e 900 deles também têm nome não reconhecido. Os recuperáveis são 100, e é esse número que define a posição na fila.

A base só é lida. As decisões ficam fora dela, porque repetir a consolidação a substitui. O registro das decisões e a forma de reaplicá-las [ficaram fora desta especificação](https://github.com/edalcin/BiodiversidadeDB/issues/159).

## O relatório de rodada

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/151). Cada um dos quatro comandos gera, ao terminar, um relatório em HTML no servidor web. O relatório fica público na hora. O motivo de cada escolha está em [Decisões sobre o relatório de rodada](./decisoes-relatorio.md).

```mermaid
flowchart TD
    A(["O operador dispara<br/>um comando"]) --> S{"A pasta do servidor<br/>web está acessível?"}
    S -->|Não| X["Recusa antes de começar"]
    S -->|Sim| R["Executa, confere a faixa<br/>esperada e substitui a base"]
    R -->|falhou ou parou| F["Não gera relatório"]
    R -->|concluiu| N[("Números da rodada<br/>um arquivo por execução,<br/>nunca substituído")]
    N --> P["Página única<br/>com seletor de comando"]
    ANT[("Números das<br/>rodadas anteriores")] --> P
    P --> L(["Leitor escolhe o comando,<br/>a rodada e com qual comparar"])
```

### O que a página mostra

Nesta ordem:

| Parte | Conteúdo | Onde aparece |
| --- | --- | --- |
| Seletores | Comando, rodada e rodada comparada. Cada rodada traz data e hora, versão do programa e início do SHA-256 da RAW | Todos |
| Totais | Base limpa, rejeitados por erro, fora de escopo e registros recuperáveis, com a variação | Consolidação |
| Destino e níveis | Gráficos do destino dos registros e dos [níveis de qualidade](#níveis-de-qualidade) geral, de nome, de local e de data | Consolidação |
| O que mais mudou | As 5 regras com maior variação percentual | Todos |
| Regras | Tabela que pode ser ordenada, com as regras do comando. Na consolidação, traz as de todas as dimensões, com filtro. Cada linha abre a fonte citada, os 5 conjuntos com mais casos e a situação da [amostra conferida](#amostra-conferida) | Todos |
| Conjuntos de dados | Lista com busca e ordenação, e a ficha do conjunto escolhido | Todos |
| Dados de referência | Versão, licença e crédito de cada dado usado, com destaque para o que mudou desde a rodada comparada | Os que usam algum |
| Fontes | Referências completas das regras | Todos |

A página abre na rodada mais recente do comando e a compara com a anterior. Na primeira rodada não há comparação. A página informa se a RAW, a versão do programa ou as duas mudaram: com a mesma RAW, a variação vem das regras ou dos dados de referência.

### Os números

- **Atingidos:** registros distintos em que a regra encontrou a situação.
- **Alterados, marcados e reprovados:** quantos dos atingidos tiveram cada desfecho. Fora de escopo conta como reprovado.
- **Variação:** compara os atingidos das duas rodadas, em cor neutra, porque crescer pode ser bom ou ruim.
- **As linhas não se somam**, porque um registro pode cair em várias regras.
- **Reprovado não é rejeitado** no relatório de uma rotina: uma duplicata de herbário ainda pode corrigir o valor na consolidação.

### A ficha de cada conjunto

- Total de registros e de registros distintos com erro.
- Erros, por regra, com a parte do conjunto que cada um atinge.
- Informação que falta, separada dos erros.
- Problemas do conjunto inteiro, como o mesmo nome em `recordedBy`.

### O aviso

Aparece no início da lista de conjuntos e em cada ficha:

> **Aviso:** este relatório foi gerado automaticamente e não foi verificado por um especialista. Os problemas apontados podem não ser erros da coleção.

### Problemas do conjunto inteiro

São os que atingem quase todos os registros de um conjunto, ou o conjunto como publicação. Aparecem também no [relatório para o curador](#o-relatório-para-o-curador).

Casos já conhecidos:

| Conjunto | Problema | Registros |
| --- | --- | ---: |
| `inpa_herbario` | O mesmo nome em `recordedBy` | 249.919 |
| `inpa_herbario` | Ano com 2 dígitos | 238.732 |
| `hub` e `ub_herbario` | O mesmo herbário publicado em dois conjuntos | 225.701 em `ub_herbario` |
| `dzup-hymenoptera` e `ufpr_dzup_hymenoptera_01` | A mesma coleção zoológica publicada em dois conjuntos | 28.698 pares |
| `unicamp_hemiptera_01` e `zuec-hem` | A mesma coleção zoológica publicada em dois conjuntos | 4.589 pares |
| `esa` | Identificação em 1905, anterior à coleta | 9.782 |
| Herbário CEPEC | Data isolada contra a de dois ou mais herbários da mesma coleta | 8.079 |

## O relatório para o curador

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/158). Um comando separado e opcional gera, para cada conjunto de dados de uma coleção brasileira, um relatório com o que deveria ser corrigido ou acrescentado na fonte. Vale para herbários e coleções zoológicas. O motivo de cada escolha está em [Decisões sobre o relatório para o curador](./decisoes-relatorio-curador.md).

```mermaid
flowchart TD
    A(["O operador pede um ou mais<br/>conjuntos, ou todos"]) --> Q{"O pedido é<br/>explícito?"}
    Q -->|Não| X["Não gera nada"]
    Q -->|Sim| S{"As bases finais e a RAW têm<br/>o mesmo SHA-256 da RAW?"}
    S -->|Não| Y["Recusa e informa o motivo"]
    S -->|Sim| I["Reúne os itens<br/>do conjunto"]
    I --> G1["Corrigir"]
    I --> G2["Acrescentar"]
    I --> G3["Conferir"]
    G1 & G2 & G3 --> W[("Servidor web:<br/>página HTML e CSV,<br/>com a data")]
    ANT[("Relatório anterior<br/>do conjunto")] -->|"compara o valor<br/>publicado"| W
    W -.-> E(["O responsável envia<br/>o link ao curador"])
```

### Os três grupos

| Grupo | O que entra | Exemplo |
| --- | --- | --- |
| **Corrigir** | Valor com erro. Traz o valor proposto, se houver: correção, rebaixamento ou valor reprovado sem correção | Latitude e longitude trocadas |
| **Acrescentar** | Campo vazio para o qual o processo encontrou um valor: preenchimento ou propagação | Município vindo de uma duplicata em outro herbário |
| **Conferir** | Dúvida em que a coleção pode ter razão: sugestão não aplicada, data isolada, divergência com duplicatas, ponto discrepante | Data diferente da de dois outros herbários |

- **A data isolada fica em Conferir**, mesmo quando a base limpa usa a data das duplicatas.
- **Padronizações** ocupam uma linha por troca de valor, com a contagem, e não entram no CSV.
- **O que falta sem valor proposto** aparece só como total.
- **Fora de escopo** (fóssil, ausência e coleta em outro país) aparece só como total, porque não é erro.

### A página

Nesta ordem: [aviso](#o-aviso), [problemas do conjunto inteiro](#problemas-do-conjunto-inteiro), totais, o que mudou na fonte, exemplos de cada grupo, padronizações e o que falta. A ficha do conjunto, no relatório de rodada, tem um link para ela quando existe.

### O CSV

Uma linha por item, com todos os itens:

| Coluna | Conteúdo |
| --- | --- |
| Grupo | Corrigir, Acrescentar ou Conferir |
| Tombo e `occurrenceID` | Identificam o registro |
| Campo | Nome Darwin Core, como `decimalLatitude` |
| Valor publicado e valor proposto | O proposto fica vazio quando não há |
| Motivo | Em linguagem simples, como "Latitude e longitude trocadas" |
| Evidência | O que sustenta o item. Em um valor vindo de duplicata, o conjunto de dados, o tombo e o `occurrenceID` da fonte |
| Regra | Código da regra, como `S10` |
| Verificação | Informa que o item não foi verificado por um especialista, porque a planilha circula sem a página |

O arquivo abre direto no Excel em português: UTF-8 com BOM, ponto e vírgula e vírgula decimal nas coordenadas.

### O que mudou na fonte

Se há relatório anterior do conjunto, o novo conta, entre os itens dele, quantos tiveram o valor publicado alterado pela coleção, quantos continuam iguais e quantos são de registros que saíram da fonte. São só contagens: não há acompanhamento por item. As regras não dependem da resposta das coleções: a evidência vem sempre dos próprios dados ou das referências.

## O relatório para o catálogo

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/181). Um comando separado e opcional compara os nomes com o Catalogue of Life (COL) e gera um relatório para a equipe da Flora e Funga do Brasil e outro para a do Catálogo Taxonômico da Fauna do Brasil. Nada é alterado nas bases nem nas tabelas `taxon*`. O motivo de cada escolha está em [Decisões sobre o relatório para o catálogo](./decisoes-relatorio-catalogo.md).

```mermaid
flowchart TD
    A(["O operador pede Flora,<br/>Fauna ou os dois"]) --> Q{"O pedido é<br/>explícito?"}
    Q -->|Não| X["Não gera nada"]
    Q -->|Sim| S{"A base da Taxonomy veio<br/>desta RAW e usou esta<br/>edição do COL?"}
    S -->|Não| Y["Recusa e informa o motivo"]
    S -->|Sim| O["Nomes das ocorrências<br/>do Brasil que faltam no<br/>catálogo e existem no COL"]
    S -->|Sim| T["Nomes do catálogo<br/>que divergem do COL"]
    O & T --> V{"É variante de grafia,<br/>ou grafia parecida do<br/>mesmo táxon no COL?"}
    V -->|Sim| G2["Grafia diferente"]
    V -->|"Não, e vem das<br/>ocorrências"| G1["Falta no catálogo"]
    V -->|"Não, vem do catálogo<br/>e está no COL"| G3["Situação diferente"]
    V -->|"Não, vem do catálogo<br/>e não está no COL"| G4["Ausente do COL"]
    G1 & G2 & G3 & G4 --> W[("Servidor web:<br/>página HTML e CSV,<br/>com a data")]
    ANT[("Relatório anterior<br/>do catálogo")] -->|"o que mudou"| W
    W -.-> E(["O responsável envia<br/>o link à equipe"])
```

### Os quatro grupos do catálogo

Cada nome aparece em um só grupo. Entram espécies e níveis abaixo, sem identificações incertas nem fórmulas de híbrido.

| Grupo | O que entra | Exemplo |
| --- | --- | --- |
| **Falta no catálogo** | Nome usado em coletas do Brasil, ausente do catálogo e [reconhecido pelo COL](#quando-o-col-reconhece-um-nome). Separa o aceito no COL, o sinônimo cujo nome aceito está no catálogo e o sinônimo cujo nome aceito também falta | `Bufo marinus` |
| **Grafia diferente** | Duas grafias que só diferem em uma [variante dos códigos](#terminações-e-variantes-de-grafia), ou grafias parecidas que o COL diz serem o mesmo táxon | `Ilex theizans` e `theezans` |
| **Situação diferente** | Nome aceito em um e não aceito no outro, ou sinônimo de nomes aceitos diferentes | Sinônimo no catálogo e aceito no COL |
| **Ausente do COL** | Nome do catálogo sem correspondência no COL. Pode ser lacuna do próprio COL | `Scinax divae` |

Sinônimo de grafia distinta, como `Bufo marinus` e `Rhinella marina`, não é caso de grafia. Um nome só parecido com outro também não conta como grafia diferente, porque pode ser outra espécie. Ele fica no seu grupo, com o outro nome na coluna "parecido com".

Um nome do catálogo fica no relatório desse catálogo. Um nome que falta é dividido pelo reino no COL: animais no da Fauna; plantas, algas e fungos no da Flora e Funga. Grupos que nenhum dos dois cobre, como bactérias, aparecem só como total.

### A página e os CSV do catálogo

A página mostra, nesta ordem: aviso, versões comparadas, totais por grupo, o que mudou e a lista de cada grupo, com busca e filtro por número de registros. Em Falta no catálogo, os nomes com mais coleções e registros vêm primeiro, e nenhum é omitido por ter poucos.

> **Aviso:** este relatório foi gerado automaticamente e não foi verificado por um especialista. Divergir do Catalogue of Life não é erro do catálogo nacional.

Cada grupo tem um CSV, no formato do [relatório para o curador](#o-csv), com uma linha por nome:

| Coluna | Conteúdo |
| --- | --- |
| Nome, autoria e identificador | Como estão no catálogo ou, se o nome falta nele, no COL |
| Situação e nome aceito ou válido no catálogo | Vazios quando o nome falta nele |
| Situação, nome aceito e identificador no COL | Vazios quando o nome está ausente do COL |
| Parecido com | Nome de grafia próxima, se houver |
| Registros, coleções, UFs e período | Evidência nas ocorrências do Brasil |
| Exemplos | Até três `occurrenceID` |
| Verificação | Informa que o item não foi verificado por um especialista |

A página cita a edição e o DOI do COL, que pede crédito (CC BY 4.0), e a versão do catálogo nacional.

### O que mudou desde o relatório anterior

Se há relatório anterior do mesmo catálogo, o novo conta quantos nomes entraram e saíram de cada grupo e separa a origem: o catálogo nacional, a edição do COL, as ocorrências ou uma regra alterada. Não há acompanhamento por nome.

## Como as regras são validadas

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/166). São três defesas, e cada uma pega um tipo de falha. O motivo de cada escolha está em [Decisões sobre a validação das regras](./decisoes-validacao.md).

| Defesa | Quando | O que pega |
| --- | --- | --- |
| Casos de teste | A cada mudança no código | Regra escrita errado |
| Amostra conferida | Antes de validar a base limpa, e quando a regra muda ou dispara a parada | Regra que faz o que foi escrito, mas erra em registros reais |
| Parada da rodada | Em toda rodada | Número muito diferente do esperado |

```mermaid
flowchart TD
    R(["Regra escrita<br/>ou alterada"]) --> T{"Passa nos<br/>casos de teste?"}
    T -->|Não| COD["Corrige o código"] --> T
    T -->|Sim| ROD["Rodada grava a base nova<br/>com nome provisório"]
    ROD --> F{"Todas as regras na<br/>faixa esperada?"}
    F -->|Não| PARA["Para: a base anterior<br/>fica intacta e nada<br/>é publicado"]
    PARA --> AC{"O responsável<br/>aceita os números?"}
    AC -->|Não| REV["Revê a regra"]
    AC -->|Sim| SUB["Substitui a base e<br/>publica o relatório"]
    F -->|Sim| SUB
    SUB --> AM{"A regra precisa<br/>de amostra?"}
    AM -->|Não| OK(["Nada mais a conferir"])
    AM -->|Sim| CONF["O responsável confere<br/>10 maiores casos<br/>e 30 sorteados"]
    CONF --> L{"1 erro nos 10 maiores<br/>ou 3 nos 30?"}
    L -->|Não| APR(["Regra aprovada"])
    L -->|Sim| REV
    REV --> R
```

### Casos de teste

- Cada uma das 84 regras tem no mínimo um caso que ela atinge e um parecido que não pode atingir. Se há limiar, há também um de cada lado dele.
- Os registros são reais, copiados só com os campos que a regra usa e com o `occurrenceID` de origem. Registros construídos, identificados como tais, entram só em limites e combinações sem exemplo real.
- A latitude acima de 90°, que passou na prévia, e [Forzza 2843](#caso-de-teste-forzza-2843) são casos obrigatórios.

### Amostra conferida

| Grupo | Regras |
| --- | --- |
| Podem rejeitar (23) | T10 a T13, T15, T16; S2, S3, S5, S9 a S11, S16, S17; D9, D12 a D16; X1 a X3 |
| Deduzem um valor sem rejeitar (12) | T9; S6, S8; D5 a D7; P3 a P8 |

- **Sorteio:** um registro de cada um dos 10 casos com mais registros e de 30 outros casos distintos, sorteados. Aqui, caso é o conjunto de registros com o mesmo problema e o mesmo valor. Regra com menos de 40 casos é conferida por inteiro. A mesma base dá sempre a mesma amostra.
- **Resposta:** "certo", "errado" ou "não dá para saber". Errado é rejeitar um registro bom ou gravar um valor falso. "Não dá para saber" não conta como erro, mas o total aparece no resultado.
- **Reprovação:** 1 erro entre os 10 maiores casos, ou 3 ou mais entre os 30 sorteados. Todo erro vira caso de teste.
- **Ordem:** a S16 é a primeira. Se for reprovada, passa a só marcar em área urbana e a rejeitar apenas a até 1 km de sede ou centroide.
- **Nome e autoria:** o `gnparser` lê todos os nomes distintos, e a mesma amostra é tirada das divergências.
- **Registro:** casos e respostas ficam em CSV, em `dataClean/validacao/`.

A base limpa só é considerada validada quando todas essas regras estão aprovadas. Até lá, o [relatório de rodada](#o-relatório-de-rodada) mostra quais estão pendentes ou reprovadas.

### Quando a rodada para

Uma regra está fora da faixa quando os registros que ela altera ou reprova variam mais de 25%, para mais ou para menos, **e** mais de 1.000 registros.

| Rodada | Compara com | Para quando |
| --- | --- | --- |
| Primeira | O tamanho do problema medido na RAW | Passa da medição além da faixa. Ficar abaixo é esperado, porque outras regras corrigem antes |
| Seguintes | A última rodada aceita, em proporção ao total da RAW | Sai da faixa, para mais ou para menos |

- Regra sem tamanho medido também para a primeira rodada, para o responsável aceitar o número.
- Rodada dentro da faixa conta como aceita.
- Uma regra só ganha faixa própria quando as rodadas mostrarem que ela dispara à toa.

### O que é medido

Cada rodada registra, por regra, os registros atingidos, alterados, marcados e reprovados, e, por comando, o tempo e o tamanho das bases. Tempo e tamanho não param a rodada.

## Comandos e configuração

[Decisão](https://github.com/edalcin/BiodiversidadeDB/issues/167). O processo é um segundo programa, o `dataclean`, em `dataClean/`. O programa de carga não muda. O motivo de cada escolha está em [Decisões sobre comandos e configuração](./decisoes-comandos.md).

```mermaid
flowchart TD
    CARGA(["Carga da RAW"]) --> CAND["dataclean candidatas"]
    REF["dataclean referencias<br/>na primeira vez e a cada<br/>troca de versão"] --> ROT
    CAND --> REV["O responsável revisa as listas"]
    REV --> ROT["dataclean taxonomy, space, time"]
    ROT --> CON["dataclean consolidar"]
    ROT -.->|"número fora do esperado"| PAR["Rodada parada: código 7"]
    CON -.->|"número fora do esperado"| PAR
    PAR -.->|"o responsável aceita"| ACE["dataclean aceitar"]
    ROT -.-> AMO["dataclean amostra"]
    CON -.-> AMO
    CON -.-> CUR["dataclean relatorio-curador"]
    ROT -.-> CAT["dataclean relatorio-catalogo<br/>usa a base da Taxonomy"]
    CON -.-> EVI["dataclean evidencias<br/>usa as bases finais"]
```

| Subcomando | O que faz | Alvo | `-dry-run` | Exige `WEB_DIR` |
| --- | --- | --- | --- | --- |
| `referencias` | Baixa e confere os dados de referência | não tem | não | não |
| `candidatas` | Acrescenta grafias pendentes às listas | não tem | não | não |
| `taxonomy`, `space`, `time` | As três rotinas | não tem | sim | sim |
| `consolidar` | Gera a base limpa e a de rejeitados | não tem | sim | sim |
| `amostra` | Gera a amostra para o responsável conferir | regras ou `-todos` | não | não |
| `aceitar` | Conclui uma rodada parada, sem processar de novo | `taxonomy`, `space`, `time`, `consolidar` ou `-todos` | não | sim |
| `relatorio-curador` | Relatório para os curadores | conjuntos de dados ou `-todos` | não | sim |
| `relatorio-catalogo` | Relatórios para a Flora e a Fauna | não tem | não | sim |
| `evidencias` | [Verificação de evidências](./evidencias.md) das bases taxonômicas | não tem | sim | sim |

Todos aceitam `-config`, `-log-level` e `-version`. Compilação: `go build -o bin/dataclean ./dataClean`.

### Caminhos

Vêm do mesmo `.env` da carga.

| Variável | Conteúdo | Padrão |
| --- | --- | --- |
| `DB_PATH` | Base RAW | `./biodiversidade.duckdb` |
| `CLEAN_DIR` | Bases geradas | pasta da RAW |
| `REF_DIR` | Dados de referência, fora do git | `./dados-de-referencia` |
| `REF_COPY_DIR` | Cópia privada no servidor, opcional | vazio |
| `WEB_DIR` | Pasta do servidor web, com as subpastas `rodadas/`, `curadores/`, `catalogo/` e `evidencias/` | vazio |

Os arquivos versionados são lidos do disco, na pasta `dataClean/`: o manifesto `referencias.csv`, as listas, `faixas.csv` e a validação. Uma edição vale na próxima rodada, sem recompilar.

### O que o operador ajusta

Só as exceções de faixa de parada por regra, em `faixas.csv`, cada uma com o motivo. Limiares das regras, tamanho da amostra e mínimos das candidatas ficam no código.

`-dry-run` processa todas as regras em um arquivo temporário, mostra o resumo por regra no terminal e apaga o arquivo. Não substitui a base e não publica.

### Códigos de saída

| Código | Significado |
| ---: | --- |
| 0 | Sucesso |
| 2 | Configuração inválida, inclusive `WEB_DIR` inacessível |
| 3 | Falha no download dos dados de referência |
| 5 | Erro do DuckDB |
| 6 | Requisito não atendido: dado de referência ou base de rotina ausente ou incompatível |
| 7 | Rodada parada, aguardando `aceitar` |
| 130 | Interrompido |

## Tamanho do problema

Medido em 15.438.723 ocorrências. A lista completa está em [Problemas da base RAW por dimensão](./pesquisa/medicao-da-raw.md).

| Rotina | Falta informação | Exemplo de erro |
| --- | --- | --- |
| Taxonomy | 22,8% sem nome de espécie | 308.231 com `kingdom` mal escrito, como `Animallia` |
| Space | 57,5% sem coordenada | 60.934 com coordenada 0,0 |
| Time | 13,2% sem data nem ano | 956 com dia que não existe, como 31 de novembro |

## Fontes

- Ribeiro, B. R. et al. (2022). bdc: A toolkit for standardizing, integrating and cleaning biodiversity data. *Methods in Ecology and Evolution*, 13, 1421–1428. <https://doi.org/10.1111/2041-210X.13868>
- IBGE (2022). *Avaliação dos dados sobre a biodiversidade brasileira 2022*.
- IBGE (2025). *Avaliação dos Dados sobre a Biodiversidade Brasileira 2025*.
- Veiga, A. K. et al. (2017). A conceptual framework for quality assessment and management of biodiversity data. *PLoS ONE*, 12(6), e0178731. <https://doi.org/10.1371/journal.pone.0178731>. Trabalha com conforme e não conforme; a separação entre registro incompleto e registro errado é acréscimo do projeto ([levantamento](./pesquisa/criterios-ibge-e-veiga.md#3-veiga-et-al-2017)).
- Zizka, A. et al. (2019). CoordinateCleaner. *Methods in Ecology and Evolution*. <https://doi.org/10.1111/2041-210X.13152>. As regras seguem o [código e a documentação do pacote](./pesquisa/testes-bdc-coordinatecleaner.md).
- International Commission on Zoological Nomenclature (1999). *International Code of Zoological Nomenclature*, 4ª edição. <https://code.iczn.org/>
- International Association for Plant Taxonomy. *International Code of Nomenclature for algae, fungi, and plants* (Código de Madri). <https://www.iaptglobal.org/_functions/code/madrid>
- Bánki, O. et al. (2026). *Catalogue of Life* (Version 2026). <https://doi.org/10.48580/dh22g>

Os PDFs do IBGE, de Ribeiro et al. e de Veiga et al. estão em [`docs/referencias/`](../docs/referencias/).
