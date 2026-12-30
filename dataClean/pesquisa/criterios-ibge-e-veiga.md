---
type: Research
title: Critérios do IBGE (2022 e 2025) e estrutura de Veiga et al. 2017
description: Critérios, limiares e funções que o IBGE aplica às ocorrências nas duas edições, o que mudou entre elas, e os conceitos de Veiga et al. 2017 que podem estruturar o catálogo de regras e os relatórios.
tags: [qualidade-de-dados, ibge, bdc, coordinatecleaner, veiga-2017, darwin-core]
---

# Critérios do IBGE (2022 e 2025) e estrutura de Veiga et al. 2017

Pesquisa da issue [#139](https://github.com/edalcin/BiodiversidadeDB/issues/139), parte do mapa [#137](https://github.com/edalcin/BiodiversidadeDB/issues/137). Descreve o que as fontes dizem. **Não decide quais regras o projeto adota.**

## Fontes e convenções

| Sigla | Documento | Página citada |
|---|---|---|
| **I22** | IBGE, *Avaliação dos dados sobre a biodiversidade brasileira 2022* | impressa no rodapé (página do PDF = impressa + 3) |
| **I25** | IBGE, *Avaliação dos Dados sobre a Biodiversidade Brasileira 2025* | impressa no rodapé (página do PDF = impressa + 2) |
| **V17** | Veiga et al. 2017, *PLoS ONE* 12(6): e0178731, [doi](https://doi.org/10.1371/journal.pone.0178731) | impressa (igual à do PDF) |

- **[calc]**: conta feita aqui com números publicados.
- **[gráf]**: valor lido por medição das barras de um gráfico sem rótulos; aproximado.
- **[leitura]**: interpretação deste levantamento, não afirmação da fonte.
- **[não verificado]**: a fonte não esclarece, ou depende de documento não consultado.

As tabelas de critérios foram conferidas na imagem das páginas: Quadro 2 de I22 (p. 19-20) e Apêndice 1 de I25 (p. 68-70).

## Resumo

1. A edição de 2025 é a mais explícita e trata os dados de 2022 com "os mesmos procedimentos de triagem e limpeza, aprimorados" (I25, p. 9).
2. Entraram em 2025: compatibilidade entre conjunto de dados e grupo biológico, incerteza da coordenada (≤ 1 110 m), coordenada excessivamente frequente e 1º de janeiro. Saiu o teste de sede de instituição. Mudaram a redundância e o teste de sede municipal.
3. Nível 1 é, nas duas edições, espécie + coordenada aprovada + mês e ano + não redundante. Os Níveis 2 e 3 só existem em 2022.
4. Falhar no Nível 1 **não significa estar errado**: a maior causa é ausência de coordenada. I25 (p. 33) diz que os testes "não visam excluir dados, mas sim identificar lacunas".
5. Os percentuais das duas edições não são diretamente comparáveis. A comparação correta é a do próprio IBGE, com os dados de 2022 reanalisados: 31,50% → 34,07% de Nível 1 (I25, p. 34).
6. Veiga et al. separam **o que se exige** (Dimension, Criterion, Enhancement), **como se testa** (Specification, Mechanism) e **o que se obteve** (Measure, Validation, Amendment). Essa separação serve de esqueleto para catálogo e relatórios.

## 1. Critérios do IBGE

A coluna "Tipo de falha" é **[leitura]**: separa ausência, erro e suspeita, distinção que o IBGE não faz de forma sistemática. "n.d." = função não declarada na tabela da fonte.

### 1.1 Triagem

Quem falha na triagem sai da análise.

| Critério (nº em I25) | 2022 (I22) | 2025 (I25) | O que mudou | Tipo de falha |
|---|---|---|---|---|
| Registro denota presença (1.1) | `occurrenceStatus` denota presença; função n.d. (p. 19) | Igual (p. 68) | Nada | Fora de escopo |
| Natureza do registro válida (1.2) | `basisOfRecord` em Human Observation, MachineObservation, PreservedSpecimen, LivingSpecimen, MaterialSample; `bdc_basisOfRecord_notStandard` (p. 19) | Mesma lista e função (p. 68). O texto explicita a exclusão de fósseis (p. 11) | Só a explicitação | Fora de escopo |
| Conjunto de dados compatível com o grupo biológico (1.3) | Não existe | Avaliação individual de cada conjunto: herbário só admite plantas e fungos; coleção zoológica, só animais; museu generalista, todos (p. 11-12, 68). Função n.d. | **Novo** | Erro |
| Texto indica Brasil ou UF (1.4) | `country` e `stateProvince`; se inválidos, busca em `stateProvince`, `country`, `county`, `municipality`, `locality`. País: `bdc_country_standardized`. UF: código próprio, com (1) correspondência exata de sigla ou nome sem acentos nem caracteres especiais e (2) aproximada por Jaro-Winkler, "parâmetro de **penalidade** igual a 0,2" (p. 19) | Mesmo procedimento; Jaro-Winkler com "parâmetro de **distância máxima** igual a 0,2" (p. 68) | Redação do parâmetro. Penalidade e distância máxima são coisas diferentes; se foi correção de texto ou de método, **[não verificado]** | Fora de escopo, ou recuperação de campo trocado |
| Correção de coordenada transposta (1.5) | Havendo divergência entre texto (país e UF) e coordenada, testa combinações de troca de sinal (N-S, L-O) e de latitude com longitude. Corrige só quando **uma, e somente uma**, transformação é compatível com o texto; a corrigida substitui a original nos testes seguintes. Código próprio (p. 19) | Igual (p. 68) | Nada | Erro corrigível |
| Coordenada no território brasileiro (1.6) | Interseção com polígono, margem de **0,1 grau**. Só terrestre (BC250) para plantas, fungos e anfíbios; terrestre e marinho para os demais. Listado em *Espaço*, embora o texto o descreva na triagem (p. 17, 20) | Mesma margem e mesma divisão; mar conforme o Sistema Costeiro-Marinho atualizado em 2024 (p. 11, 68) | Passou formalmente para a triagem; polígono marinho atualizado | Erro ou fora de escopo |

A unidade da margem está escrita "0,1 arco de grau" nas duas edições. A leitura como 0,1 grau decimal (cerca de 11 km) é **[leitura]**.

**Efeito da triagem.** 2022: 22 688 065 → 22 022 631 registros, redução de cerca de 2,9% (I22, p. 16, 31). 2025: 37 545 375 → 36 765 459; 779 916 excluídos (2,08%), com 30,13% em moluscos (I25, p. 20).

### 1.2 Taxonomia

| Critério (nº em I25) | 2022 (I22) | 2025 (I25) | O que mudou | Tipo de falha |
|---|---|---|---|---|
| Nome em nível de espécie ou infraespecífico (2.1) | Campo `taxonRank`, com o nome processado pelo SiBBr (p. 18-19) | `taxonRank` resultante do *parsing* do SiBBr; exige nome "**válido na taxonomia de referência do SiBBr**" (p. 68) | Exigência de validade explicitada | Ausência (rank superior) ou nome não reconhecido |
| Sem indicador de incerteza na identificação (2.2) | **Não consta do Quadro 2**, mas "Incerteza taxonômica" aparece no Gráfico 2 e no texto (p. 33-34) | `bdc_clean_names` (p. 69) | Formalizado, com função declarada | Suspeita |
| Nome reconhecido em base global (6.2, complementar) | Nomes não resolvidos em espécie passam pelo módulo taxonômico do bdc com a base do GBIF; não altera os níveis (p. 29, 58) | `verbatimScientificName` contra a lista do GBIF. Distingue "nome não reconhecido no Brasil, mas reconhecido globalmente" de "não é nome de espécie" (p. 12, 70) | Virou etapa numerada e causa separada ("Espécie inválida") no Gráfico 3 (p. 30) | Diagnóstico |

O módulo de taxonomia do bdc **não** foi usado na classificação de 2022, porque o SiBBr já aplica uma árvore baseada nos catálogos nacionais (Flora e Funga do Brasil e CTFB), versão de 2019 (I22, p. 18). Com o GBIF como apoio, os registros resolvidos em espécie subiriam de 76,0% para 85,9% (I22, p. 58).

### 1.3 Espaço

| Critério (nº em I25) | 2022 (I22) | 2025 (I25) | O que mudou | Tipo de falha |
|---|---|---|---|---|
| Possui coordenadas (3.1) | `bdc_coordinates_empty` (p. 19) | Igual (p. 69) | Nada | Ausência |
| Latitude e longitude diferentes de 0 (3.2) | `clean_coordinates` (p. 19) | Igual (p. 69) | Nada | Erro ou suspeita |
| Latitude e longitude não idênticas (3.3) | `clean_coordinates` (p. 19) | Igual (p. 69) | Nada | Suspeita |
| Coordenadas válidas em WGS84 (3.4) | `bdc_coordinates_outOfRange` e `clean_coordinates` (p. 19) | Igual (p. 69) | Nada | Erro |
| Coordenada compatível com o texto (3.5) | UF **ou país**; código próprio e `bdc_country_standardized`; listado na triagem (p. 19) | Só **UF**; função n.d.; listado em Espaço (p. 69) | Mudou de etapa; o país ficou nos itens 1.4 a 1.6 | Erro |
| Incerteza declarada razoável (3.6) | Não existe | `coordinateUncertaintyInMeters` **≤ 1 110 m**, só entre os registros que informam o campo (p. 69). Função n.d. | **Novo** | Imprecisão declarada |
| Precisão decimal suficiente (3.7) | **≥ 2 casas decimais**; `bdc_coordinates_precision` (p. 19) | Igual; equivalência declarada: ao menos 1 110 m (p. 69) | Só a equivalência | Imprecisão |
| Não é sede municipal (3.8) | `clean_coordinates`, com a base de capitais e centroides do CoordinateCleaner complementada pelas sedes da BC250; raio não declarado (p. 19) | Até **500 m** do ponto de referência da sede (BC250, camada `lml_cidade_p`). **Ciência Cidadã é isenta** (p. 69). Função n.d. | Raio explícito, camada declarada e isenção | Suspeita |
| Não é centroide do Brasil, UF ou município (3.9) | `clean_coordinates`, mais centroides municipais da BC250 e dois valores alternativos para o Brasil; raio não declarado (p. 19) | "Equivalente ao anterior", com centroides dos polígonos da BC250 e duas coordenadas típicas do centro do Brasil (p. 69). Função n.d. | Referência explicitada. Se a isenção da Ciência Cidadã também vale aqui, **[não verificado]** | Suspeita |
| Não é sede de instituição de pesquisa | Museus, zoológicos e herbários; `clean_coordinates` (p. 19) | **Não consta** do Apêndice 1 nem do Gráfico 3 | **Removido**, sem justificativa no texto | Suspeita |
| Não é excessivamente frequente em local improvável (3.10) | Só análise complementar, sem efeito nos níveis: > 1 000 registros na mesma coordenada, limite "arbitrário" (p. 29-30). Atingiu 30,18% dos registros e 54,86% das aves (p. 59) | Pontos no **1% mais frequente** e em área urbanizada (exceto vazios intraurbanos ou loteamentos vazios) ou a até **1 km** de coordenada de referência de município, UF ou Brasil (p. 69). Função n.d. | **Promovido a critério de Nível 1**, com limiar relativo e condição de local | Suspeita |

### 1.4 Tempo

| Critério (nº em I25) | 2022 (I22, p. 20) | 2025 (I25) | O que mudou | Tipo de falha |
|---|---|---|---|---|
| Data preenchida (4.1) | Pelo menos o ano | Igual (p. 69) | Nada | Ausência |
| Ano válido (4.2) | Entre **1500 e 2022** | Entre **1500 e 2025** (p. 69) | Limite superior acompanha a edição | Erro |
| Mês válido (4.3) | "Possui ano e mês" | Sem observação (p. 69) | Nada aparente | Ausência ou erro |
| Não é o primeiro dia de um século (4.4) | Marca datas como 1700-01-01, prováveis falhas de conversão. Atinge também registros válidos de 2000-01-01, cerca de 0,005% | Igual (p. 69) | Nada | Suspeita |
| Não é 1º de janeiro (4.5) | Não existe | Dia e mês são **desconsiderados**; o ano fica (p. 70) | **Novo** | Suspeita |

Nenhuma das edições declara função do bdc ou do CoordinateCleaner nesta dimensão.

O item 4.5 é diferente dos demais: não reprova a data, rebaixa-a para "só ano". O registro perde o Nível 1 por falta de mês **[leitura]**.

Em 2022, uma amostra de 385 registros por grupo mediu quantas datas reprovadas eram recuperáveis por leitura humana: 0,17% do total de registros; 5,03% em peixes e 2,23% em mamíferos (I22, p. 30, 60). A regra só aceitava leitura inequívoca: `1995/05/11` vale apenas o ano; `1995/05/13` vale o dia; o inteiro `33864` é lido como data de planilha (17/09/1992) (I22, p. 30).

### 1.5 Redundância

| Aspecto | 2022 (I22) | 2025 (I25) |
|---|---|---|
| Nome | Registros redundantes | **Redundância objetiva** (p. 13, 75) |
| Chave | Latitude, longitude, nome científico, **mês e ano** (p. 20-21) | Latitude, longitude, nome científico, **dia, mês e ano** (p. 70) |
| Coordenada | "Mesmos valores exatos" (p. 21) | Arredondada a **3 casas decimais** (p. 70) |
| Função | `cc_dupl` (p. 20) | n.d. |
| Tratamento | Um registro fica no Nível 1; os demais vão para o Nível 2 (p. 21) | Um registro fica no Nível 1; os demais são redundantes (p. 13) |
| Redundância de informação (6.5) | Não existe | Análise hierárquica: registro incompleto só é redundante se um mais completo já traz a mesma informação (p. 13, 70) |

- Incluir o dia torna a chave mais restritiva; arredondar a coordenada a torna mais permissiva. O efeito líquido não é isolado pelo IBGE.
- O critério de escolha do registro mantido não é declarado. I25 (p. 14) admite que a seleção depende da ordem das linhas.
- O tratamento de campos vazios na chave não é declarado **[não verificado]**.
- Pela redundância de informação, 6 261 546 registros fora do Nível 1 (17,03% do total) têm informação única (I25, p. 61).

## 2. Níveis

### 2.1 Definição

| Dimensão | Nível 1 (I22, p. 22; I25, p. 12 e 75) | Nível 2 (só I22, p. 21-22) | Nível 3 (só I22, p. 21-22) |
|---|---|---|---|
| Taxonomia | Espécie ou infraespecífico | Pelo menos gênero | Demais registros |
| Espaço | Coordenada aprovada nos testes | UF, em `stateProvince` ou em `country`/`county`/`municipality` | Demais registros |
| Tempo | Mês e ano válidos | Ano válido | Demais registros |
| Redundância | Não redundante | Sem verificação | Demais registros |

Em 2025, "qualidade do registro" substitui "completude e integridade" (I25, p. 12, 75), e os Níveis 2 e 3 não aparecem.

### 2.2 Resultado

| | 2022, edição original | Dados de 2022 com o método de 2025 | 2025 |
|---|---|---|---|
| Registros após a triagem | 22 022 631 (I22, p. 31) | 22 155 314 (I25, p. 21) | 36 765 459 (I25, p. 20) |
| Nível 1 | 6 173 357 (I22, p. 39) = 28,03% [calc] | 31,50% (I25, p. 34) | 12 527 042 = 34,07% (I25, p. 61) |

### 2.3 Falhas por dimensão

Um registro pode falhar em várias dimensões. Contagens somadas a partir dos diagramas de Venn (I22, Figura 2, p. 36; I25, Figura 3, p. 33) **[calc]**.

| Dimensão | 2022: registros | 2022: % do total | 2025: registros | 2025: % do total | 2025: % dos não Nível 1 |
|---|---|---|---|---|---|
| Espaço | 8,39 milhões | 38,1% | 15 015 139 | 40,8% | 61,9% |
| Taxonomia | 5,31 milhões | 24,1% | 7 619 464 | 20,7% | 31,4% |
| Tempo | 2,09 milhões | 9,5% | 3 152 045 | 8,6% | 13,0% |
| Redundância | 11,46 milhões | 52,0% | 8 855 307 | 24,1% | 36,5% |

Falha em **uma só** dimensão, em % dos não Nível 1 (mesmas figuras):

| | Espaço | Taxonomia | Tempo | Redundância |
|---|---|---|---|---|
| 2022 | 14,5% | 6,2% | 0,6% | 32,2% |
| 2025 | 32,93% | 7,05% | 0,39% | 23,77% |

### 2.4 Falhas por causa

O IBGE publica estes números só em gráfico, com poucos valores no texto. Percentuais sobre o total após a triagem **[calc]**, a partir de valores **[gráf]** (I22, Gráfico 2, p. 33; I25, Gráfico 3, p. 30), salvo os marcados com †, dados no texto ou em tabela.

| Causa (rótulo do gráfico) | 2022: milhões | 2022: % | 2025: milhões | 2025: % |
|---|---|---|---|---|
| Sem coordenadas | 7,04 | 32,0 | 9,45† | 25,7 |
| Redundantes | 5,10 ‡ | 23,2 ‡ | 8,86† | 24,1 |
| Sem espécie | 5,28 | 24,0† | 4,56 | 12,4 |
| Espécie inválida (reconhecida só no GBIF) | — | — | 3,02 | 8,2 |
| Coordenada excessiva | — | — | 3,67 | 10,0 |
| Sem mês | 2,08 | 9,4† | 3,10 | 8,4 |
| Sem data | 1,94 | 8,8† | 2,41 | 6,6 |
| Sede de municípios | 0,55 | 2,5 | sem barra própria | — |
| Coordenadas sem precisão (2022) / aproximadas (2025) | 0,37 | 1,7 | 0,67 | 1,8 |
| Centroide | 0,13 | 0,6 | 0,49 | 1,3 |
| Incerteza taxonômica | 0,25 § | 1,1 § | 0,36 | 0,97† |
| Alta incerteza nas coordenadas | — | — | 0,20 | 0,5 |
| Inconsistência entre coordenada e localização | 0,25 | 1,1 | < 0,05 | < 0,1 |
| Coordenadas inválidas | 0,23 | 1,1 | 0,15 | 0,4 |
| Latitude e longitude idênticas | ≈ 0 | ≈ 0 | 0,07 | 0,2 |
| Sede de instituições | 0,09 | 0,4 | — | — |
| Coordenadas fora do Brasil | < 0,05 | < 0,2 | na triagem | — |
| Primeiro dia do século | < 0,05 | < 0,2 | < 0,05 | < 0,1 |
| Coordenadas iguais a 0; ano inválido | ≈ 0 | ≈ 0 | ≈ 0 | ≈ 0 |

- ‡ Em 2022 a barra "Redundantes" coincide com os 5,104 milhões que falham **só** por redundância na Figura 2. O total de redundantes, somando as interseções, é 11,46 milhões (52,0%). Em 2025 a barra é o total. **As duas barras não são comparáveis.**
- § O texto de 2022 diz "menos de 0,8%" (I22, p. 34); a barra indica cerca de 1,1%. Divergência da fonte.
- Em 2025, "sem espécie" e "espécie inválida" somam os 7,57 milhões do texto (20,6% [calc]; I25, p. 30-31). Parte da falha taxonômica é, portanto, diferença de catálogo.
- 1º de janeiro não tem barra. O caso provavelmente está em "Sem mês" **[leitura]**.
- Em 2025, a sede municipal pode estar em "Centroide de estado/município/Brasil" ou em "Coordenadas aproximadas"; o relatório não diz **[não verificado]**.
- Coordenadas corrigidas por transposição em 2022: 44 463 (0,2%) (I22, p. 34). Número equivalente de 2025 não encontrado no relatório.

### 2.5 Inconsistências encontradas nos relatórios

- I22, Tabela 2 (p. 39): a linha Répteis traz 285 258 no Nível 3, que é o total do grupo; o valor coerente é 62 747. Corrigido isso, o Nível 3 total cai de 5 022 260 para 4 799 749, e a soma dos três níveis fecha com 22 022 631 **[calc]**. Anfíbios tem "62 4004", provável 62 400.
- I25, Figura 3 (p. 33): as áreas somam 24 244 845, e os não Nível 1 são 24 238 417. Diferença de 6 428 **[calc]**.
- I25, Gráfico 4 (p. 32): as barras "Total" batem com o percentual dos **não Nível 1** (Espaço ≈ 61%), não com o percentual do total de registros, como diz o título **[calc]**.
- I25, Figura 1 (p. 10): numera taxonomia como 2.2 e 2.3; o Apêndice 1 usa 2.1 e 2.2.
- I25, Apêndice 1 (p. 69): grafa `bdc_coordeinates_precision`; o nome em I22 é `bdc_coordinates_precision`.

### 2.6 Reprodutibilidade

As duas edições usaram R, com bdc e CoordinateCleaner (I22, p. 29: R 4.0.3; I25, p. 17: R 4.4.2). A de 2025 também cita o pacote `duckdb`. Os scripts são fornecidos "mediante solicitação" (mesmas páginas). Eles resolveriam os pontos **[não verificado]** acima. Os parâmetros passados a `clean_coordinates` não são declarados.

## 3. Veiga et al. 2017

### 3.1 Definições

O framework define nove conceitos em três classes: **DQ Needs**, **DQ Solutions** e **DQ Report** (V17, p. 5). Traduções livres.

| Conceito | Classe | Definição | Pág. |
|---|---|---|---|
| **Use Case** | Needs | Delimita o escopo: tarefa que o usuário faz com os dados. Todo esforço de qualidade deve ser guiado por ele | 6 |
| **Information Element** | Needs | Conteúdo relevante no contexto do uso, simples (`decimalLatitude`) ou composto (coordenadas). Recomenda-se defini-lo por termos de padrões como Darwin Core | 6 |
| **DQ Dimension** | Needs | Atributo mensurável de qualidade, como completude, precisão ou consistência. Precisa de contexto: elemento de informação + tipo de recurso. Mede, mas não diz se a medida é aceitável | 7-8 |
| **DQ Criterion** | Needs | Declaração das medidas aceitáveis, pela qual se julga a adequação ao uso. Ex.: "completude de coordenadas do dataset deve ser 100%" | 8 |
| **DQ Enhancement** | Needs | Declaração de atividade para melhorar a qualidade. Tipos: **prevenção**, **correção** e **recomendação** | 8 |
| **Specification** | Solutions | Descrição formal ou informal do **método** de medir, validar ou melhorar. Um mesmo critério admite várias especificações | 8-9 |
| **Mechanism** | Solutions | O que **implementa** uma ou mais especificações: software, técnica, ferramenta ou pessoa. Pode ser amplo ou específico | 9 |
| **Data Resource** | Report | Dado avaliado. Tipo: registro único ou multirregistro (dataset). O tipo muda a forma de medir | 10 |
| **DQ Assertion** | Report | Resultado de um Mechanism sobre um Data Resource, conforme uma Specification. Tipos: Measure, Validation e Amendment | 10 |

| Asserção | Responde a | Pág. |
|---|---|---|
| **DQ Measure** | uma Dimension: quanto? | 10 |
| **DQ Validation** | um Criterion: conforme ou não conforme? | 10 |
| **DQ Amendment** | um Enhancement: qual mudança se propõe? | 10 |

Toda asserção tem **cinco componentes**: (1) Dimension, Criterion ou Enhancement; (2) Specification; (3) Mechanism; (4) Data Resource; (5) resultado (V17, p. 10; exemplo nas p. 10-11).

- **DQ Profile**: organiza as necessidades de qualidade de um uso, em cinco passos: contexto, elementos valiosos, política de medição (Dimensions), política de validação (Criteria) e política de melhoria (Enhancements) (p. 11-12).
- **DQ Report**: conjunto de asserções atribuídas a um dataset ou registro único, geradas pelas soluções segundo as necessidades do usuário (p. 5). O relatório de *status* mostra, por Data Resource e por perfil, medidas, validações e emendas (p. 12). Cada item do perfil tem uma asserção correspondente; a emenda, só quando aplicável (p. 13).
- **Amendment é proposta.** A palavra foi escolhida por conotar proposta de mudança, com os estados *proposed*, *accepted* e *rejected* (p. 14). A aceitação cabe a curadores ou donos dos dados (p. 12). Em dados distribuídos, prevenção e recomendação importam mais que correção (p. 8).
- **Gestão da qualidade** tem duas abordagens: *Control* (prevenir, corrigir ou propor correção) e *Assurance* (filtrar o que não atende ao uso) (p. 3).

Observações: a Figura 3 (p. 5) usa "Data Source" onde a seção 2.3.1 (p. 10) usa "Data Resource". A prova de conceito e o glossário estão nos apêndices S1 e S2, que não foram consultados **[não verificado]**. O artigo não prescreve códigos de resultado, gravidade nem esquema de tabelas; em 2017 o vocabulário controlado e o esquema de metadados ainda eram trabalho futuro (p. 14).

### 3.2 Como poderia estruturar o catálogo de regras

Possibilidades, não decisões **[leitura]**. Cada regra seria uma linha:

| Campo possível | Conceito | Exemplo com o item 3.7 do IBGE |
|---|---|---|
| Identificador e versão | — (não vem de Veiga) | `SPACE-COORD-PRECISION`, v1 |
| Rotina | — (não vem de Veiga) | Space |
| Elemento de informação | Information Element | `decimalLatitude`, `decimalLongitude` |
| Tipo de recurso | Data Resource | registro único |
| Dimensão | DQ Dimension | precisão |
| Critério | DQ Criterion | a coordenada tem precisão decimal suficiente |
| Especificação e parâmetros | Specification | ≥ 2 casas decimais |
| Melhoria | DQ Enhancement | nenhuma |
| Mecanismo | Mechanism | consulta SQL e versão do programa |
| Fonte | — (não vem de Veiga) | I25, p. 69; I22, p. 19 |

Consequências da estrutura:

- **Dois sentidos de "dimensão".** No IBGE são Taxonomia, Espaço e Tempo, que correspondem às rotinas do projeto. Em Veiga são atributos como completude e precisão. O catálogo precisaria de dois campos com nomes distintos.
- **Limiar separado do critério.** 500 m, 1 km e 1 110 m ficam na Specification; mudar o limiar cria nova versão do método, não nova necessidade.
- **Correção de transposição (1.5)** seria um Enhancement que gera Amendment. A condição "uma, e somente uma" transformação faz parte da Specification.
- **1º de janeiro (4.5)** combina validação com emenda (remover dia e mês).
- **Nível 1** seria um perfil: conjunto de critérios para um uso, não propriedade fixa do dado. O Nível 2 seria outro perfil, menos exigente.
- **Base limpa e base de rejeitados** corresponderiam a *Assurance*; correções e propostas, a *Control*. Veiga trabalha com conforme e não conforme; a distinção do projeto entre **incompleto** e **errado ou suspeito** teria de ser acrescentada, por exemplo pela Dimension (completude ou outra) ou por um campo de motivo.

### 3.3 Como poderia estruturar os relatórios

Possibilidades, não decisões **[leitura]**:

| Parte | Conteúdo | Conceito |
|---|---|---|
| Cabeçalho | Rotina, versão do programa, base RAW de origem, data, perfil aplicado | Mechanism, Data Resource, Profile |
| Medidas | Por regra: avaliados, conformes, não conformes, não avaliáveis; percentuais por dataset | Measure, multirregistro |
| Validações | Por registro e regra: resultado e valor testado | Validation, registro único |
| Emendas | Por registro: campo, valor original, valor proposto, método, estado (proposta, aceita, rejeitada) | Amendment |
| Antes e depois | Medidas da RAW e da base gerada | Measure repetida em dois Data Resources |
| Sobreposição | Falhas em mais de uma dimensão, como nas figuras do IBGE | Agregação de Validations |

O resultado "não avaliável" (falta o valor a testar) não está definido no artigo, mas evita contar ausência como erro. As inconsistências da seção 2.5 sugerem dois cuidados: declarar sempre o denominador de cada percentual e informar se a contagem de uma causa é total ou exclusiva.

## 4. Questões que o levantamento deixa para as decisões de regras

1. Fazer corresponder cada critério do IBGE a "incompleto" ou "errado ou suspeito". A ausência de coordenada, mês ou espécie, principal causa de falha no Nível 1, não é erro.
2. Critérios de imprecisão (3.6 e 3.7) e de suspeita (3.8 a 3.10, 4.4 e 4.5) atingem registros legítimos. O 3.10 marca cerca de 10% dos registros de 2025.
3. O 3.8 depende da categoria do publicador (Ciência Cidadã) e o 1.3, de classificação manual dos conjuntos. O IBGE oferece a tabela de 1.3 para download na página da publicação (I25, p. 12); o arquivo não foi consultado **[não verificado]**.
4. O 3.10 e a redundância dependem do conjunto inteiro, não de um registro isolado: o resultado muda a cada carga.
5. A redundância usa taxonomia, espaço e tempo juntos; cruza as três rotinas.
6. O filtro de território brasileiro varia por grupo taxonômico (plantas, fungos e anfíbios sem mar); também cruza dimensões.
7. "Nome válido" depende do catálogo de referência: 3,02 milhões de registros de 2025 falham por nome reconhecido no GBIF, mas não no catálogo nacional usado pelo SiBBr.
