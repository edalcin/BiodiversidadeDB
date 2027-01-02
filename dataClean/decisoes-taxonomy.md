---
type: Reference
title: "Decisões da rotina Taxonomy"
description: "Cada decisão sobre as regras de nomes, com a evidência, as alternativas recusadas, o motivo e as consequências."
tags: [limpeza, taxonomia, decisoes]
status: stable
---

# Decisões da rotina Taxonomy

> Em 2027-01-01, a lista do GBIF foi definida como o Catalogue of Life (COL XR), e a T9 e a T10 foram detalhadas. Onde este documento diz "GBIF", vale o que está em [Decisões sobre o nome reconhecido](./decisoes-nome-reconhecido.md).

Este documento explica **por que** as regras são assim. As regras em si, com os diagramas, estão em [Regras da rotina Taxonomy](./processo.md#regras-da-rotina-taxonomy). As decisões foram tomadas pelo responsável em 2026-12-30, no ticket [Definir as regras da rotina Taxonomy](https://github.com/edalcin/BiodiversidadeDB/issues/144).

## Como ler

- As contagens vêm da [medição da base RAW](./pesquisa/medicao-da-raw.md), com 15.438.723 ocorrências. Elas mostram o tamanho do problema, não o número de registros que cada regra vai alterar ou rejeitar, que ainda não foi medido.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

As decisões partem de regras já fixadas para todo o processo:

- Só se rejeita um registro com valor errado ou suspeito não corrigido, ou fora de escopo. Falta de informação não rejeita.
- Só se corrige com candidata única, confirmada por evidência independente ([política de correção](./processo.md#quando-a-rotina-altera-um-valor)).
- Sinônimo não é erro, e `scientificName` não muda por causa dele.

## 1. Lista de referência de nomes

**Pergunta.** Qual lista de nomes a rotina usa?

**Evidência.** Entre os registros com nome de espécie, 90,5% têm destino claro nas tabelas `taxon`. Outros 1.084.797 têm nome não encontrado, dos quais 772.553 são do Brasil. Em 589.069 desses, o gênero existe na referência. Muitos são nomes antigos de animais, como `Bufo marinus` e `Hyla geographica`.

| Opção | `judge` |
| --- | ---: |
| Só as tabelas `taxon` | 0,15 |
| **Adotada:** catálogos nacionais, com o GBIF como diagnóstico | 0,85 |
| Catálogos nacionais e GBIF com o mesmo peso | 0,00 |

**Motivo.** Mantém uma só autoridade taxonômica e ainda separa um nome legítimo ausente do catálogo de um texto sem sentido. O IBGE 2025 faz a mesma distinção (critério 6.2).

**Consequências.** A lista do GBIF precisa ser baixada, e a sua versão registrada em cada rodada. Regras T6 e T10; [ADR 0002](./adr/0002-gbif-so-como-diagnostico.md).

## 2. Nome não encontrado

**Pergunta.** O que fazer com o registro cujo nome não está nos catálogos nacionais e não foi corrigido?

| Opção | `judge` |
| --- | ---: |
| Rejeitar todos | 0,09 |
| **Adotada:** o GBIF decide se o registro fica ou é rejeitado | 0,69 |
| Não rejeitar nenhum | 0,22 |

**Motivo.** Estar fora do catálogo nacional não prova erro. Estar fora das duas listas é suspeito, e a regra geral manda rejeitar o suspeito.

**Consequências.** O GBIF influencia o destino do registro, embora nunca altere um valor. Espécies recém-descritas podem faltar nas duas listas e ir para a curadoria mesmo estando certas. Falta medir quantos dos 772.553 o GBIF reconhece. Regra T10.

## 3. Correção de grafia por nome parecido

**Pergunta.** Quando a busca aproximada pode alterar um nome?

**Evidência.** Com similaridade de pelo menos 0,9, há candidata única para 139.078 registros e empate em 1.682. `Uranoscodon superciliosum` para `superciliosus` é acerto. `Microlicia parviflora` para `parvifolia` pode ser troca de espécie (739 registros).

| Opção | `judge` |
| --- | ---: |
| Nunca corrigir, só sugerir | 0,02 |
| **Adotada:** corrigir só com confirmação forte | 0,98 |
| Corrigir por similaridade e família igual | 0,00 |

**Motivo.** A similaridade sozinha não é evidência independente. A família também não: espécies do mesmo gênero têm a mesma família, e o caso de `Microlicia` passaria. As confirmações aceitas estão em [Quando a grafia é corrigida](./processo.md#quando-a-grafia-é-corrigida).

**Consequências.** Erros evidentes, como `Erytholamprus` por `Erythrolamprus`, são rejeitados se nenhum outro campo confirmar a grafia. A sugestão segue com o registro para o curador. Um nome que o GBIF reconhece nunca é corrigido por essa via; em 2027-01-01, [abriu-se exceção](./decisoes-nome-reconhecido.md#3-conflito-com-a-t9) para a terminação e as variantes de grafia. Regra T9.

## 4. Nome ambíguo

**Pergunta.** O que fazer quando o nome leva a mais de um nome aceito ou válido, ou a nenhum, nos catálogos nacionais?

**Evidência.** 5.657 registros têm mais de um nome aceito ou válido, 5.413 têm sinônimo de mais de um deles, e 42.206 têm nome sem situação ou sem nome aceito ou válido ligado.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** desambiguar e, se não der, marcar | 0,91 |
| Desambiguar e, se não der, rejeitar | 0,00 |
| Só marcar, sem desambiguar | 0,09 |

**Motivo.** O nome publicado pela coleção existe. A dúvida está na referência, não no registro, então falta informação, mas não há erro.

**Consequências.** `acceptedNameUsage` e `acceptedNameUsageID` ficam vazios quando reino, família e autoria não bastam. Não foi medido quantos casos eles resolvem. Regra T7.

## 5. Identificação incerta

**Pergunta.** Como tratar `cf.`, `aff.`, `gr.` e `?` no nome?

**Evidência.** São 116.096 registros, e 106.701 citam uma espécie, como `Lathyrus cf. linearifolius`.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** manter, valendo só até gênero | 0,59 |
| Manter como a espécie citada, com marcação | 0,40 |
| Rejeitar | 0,01 |

**Motivo.** O termo é informação correta do taxonomista, não erro. `aff.` significa "parecida, mas não é esta espécie": contar o registro como a espécie citada criaria uma ocorrência falsa.

**Consequências.** `cf.`, que indica identificação provável, também deixa de contar para a espécie. Foi a decisão menos folgada do conjunto. O texto original permanece em `scientificName`, e o termo copiado em `identificationQualifier` permite rever a escolha sem voltar à RAW. Regra T5.

## 6. Nome contra gênero e epíteto

**Pergunta.** O que fazer quando `genus` ou `specificEpithet` divergem de `scientificName`?

**Evidência.** O gênero difere em 417.731 registros, e o epíteto em 91.383. Em 129.718, o epíteto repete o gênero: `Miconia` + `Miconia` é erro de exportação, mas `Ameiva ameiva` é legítimo.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** rejeitar só o conflito real | 0,98 |
| `scientificName` sempre vale | 0,02 |
| Só marcar a divergência | 0,00 |

**Motivo.** Parte das fontes publica em `genus` o gênero do nome aceito ou válido, o que a sinonímia explica. Já `Artibeus jamaicensis` com `planirostris` são duas espécies, cada uma com seu nome válido: reescrever um campo pelo outro esconderia a dúvida.

**Consequências.** Falta medir quantas divergências a sinonímia explica e, portanto, quantos registros seriam rejeitados. Regra T11.

## 7. Família e reino

**Pergunta.** O que fazer quando o nome é reconhecido, mas a família ou o reino difere da referência?

**Evidência.** A família difere em 507.004 registros. O reino conflita em 88, é inválido em 109.307 e falta em 244.802.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** manter a família válida e rejeitar só o reino em conflito | 0,90 |
| Sempre usar a referência | 0,02 |
| Rejeitar toda divergência | 0,08 |

**Motivo.** Família diferente costuma ser classificação antiga ou outra opinião taxonômica, como `Gonatodes humeralis` em `Gekkonidae`. Reino diferente, como `Ficus paraensis` em `Animalia`, sugere homônimo ou nome trocado.

**Consequências.** Uma família realmente errada também passa para a base limpa, mas com a marcação "classificação diferente". Regra T12.

## 8. Textos que não são nomes

**Pergunta.** Como tratar textos que não são nomes, quando a referência não permite corrigir?

**Evidência.** Há dois tipos. Alguns declaram ausência, como `Indeterminada` e `Nada consta`. Outros são lixo de importação, como `Lixo ou Problemáticos`, `-48` e `01 - 00001 - 05000_2016-5-20_14:41`. Dos 109.307 reinos inválidos, 95.975 são texto de importação, 84% deles de `mzusp_herpetologia_lizards_01`.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** ausência vira vazio, lixo rejeita | 0,95 |
| Tudo vira vazio | 0,03 |
| Tudo rejeita | 0,02 |

**Motivo.** Declarar que não há identificação é informação honesta. O lixo indica que os campos podem ter se deslocado na importação, o que põe o resto do registro em dúvida.

**Consequências.** A lista de textos de ausência precisa ser montada e revisada pelo responsável antes de valer. Quando o nome da espécie é reconhecido, a família e o reino inválidos são corrigidos pela regra T12, e o registro não é rejeitado. Regras T1 e T13.

## 9. Onde fica o nome limpo

**Pergunta.** O nome com a escrita corrigida fica no próprio `scientificName` ou em um campo separado?

**Evidência.** 103.023 registros têm a família antes do nome, 93.781 começam com minúscula, 56.711 têm espaços sobrando e 947 têm codificação corrompida.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** no próprio `scientificName` | 0,99 |
| Só em campo separado | 0,01 |

**Motivo.** São padronizações: o mesmo original sempre vira o mesmo valor novo. A base limpa sai pronta para uso.

**Consequências.** O texto original de cada ocorrência fica só na RAW, custo já aceito na [ADR 0001](./adr/0001-rastro-em-dois-niveis.md). O nome sem autoria, usado na busca, fica em campo separado. Regra T2.

## 10. Nível de identificação

**Pergunta.** Como definir `taxonRank` quando ele falta, é inválido ou contradiz o nome?

**Evidência.** Falta em 7.225.035 registros e tem 2.157 grafias. Em 66.540, diz espécie, mas o nome não é de espécie, como `Uroxys`.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** o nome decide | 0,95 |
| A contradição rejeita | 0,05 |
| Só padronizar grafias | 0,00 |

**Motivo.** O nome é a informação primária, e o nível só o descreve.

**Consequências.** Quando o nome não permite deduzir o nível, `taxonRank` fica vazio e marcado. Um nome com `cf.` recebe nível `gênero`, por coerência com a decisão 5. Regras T3 e T14.

## 11. Infraespécie fora do catálogo

**Pergunta.** Como tratar o nome infraespecífico quando o catálogo só tem a espécie?

**Evidência.** São 82.421 registros, como `Melipona seminigra abunensis`.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** usar a espécie, com marcação | 0,87 |
| Tratar como não encontrado | 0,13 |
| Manter sem nome aceito ou válido | 0,00 |

**Motivo.** Toda ocorrência da subespécie é também da espécie, então o registro entra na contagem certa.

**Consequências.** `scientificName` mantém a infraespécie. Um epíteto infraespecífico mal escrito não é rejeitado, só marcado. Regra T8.

## 12. Grupo incompatível com a coleção

**Pergunta.** Qual o efeito de uma planta ou fungo em conjunto com pelo menos 95% de animais, ou o inverso?

**Evidência.** São 206 registros. Parte é homônimo: `Pertusius`, um animal, aparece como fungo.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** rejeitar | 0,96 |
| Só marcar | 0,04 |

**Motivo.** Segue a regra geral para valor suspeito, e a quantidade cabe em uma revisão manual.

**Consequências.** Casos legítimos, como uma planta hospedeira em coleção zoológica, dependem da curadoria para voltar. Regra T15.

## Deduções das regras acima

Não foram perguntas separadas. Foram apresentadas no resumo final e aprovadas pelo responsável.

| Caso | Tratamento | De onde vem |
| --- | --- | --- |
| Nome só de gênero ou família | Segue a T10: se nem os catálogos nem o GBIF reconhecem, rejeita | Decisão 2 |
| Grupo que os catálogos não cobrem, como bactérias | Segue a T10, com a marcação "grupo sem referência nacional" | Decisão 2 |
| `ssp.` | Indica subespécie, não incerteza. O bdc trata como incerteza | Decisão 5 |

## O que ainda falta

- **Medir** quantos registros cada regra altera e rejeita.
- **Montar as listas de equivalências** de reino, família, nível e textos de ausência, para revisão. Como são feitas: [Decisões sobre as listas](./decisoes-listas.md).
- **Separar nome e autoria:** decidido depois, em [Decisões sobre a separação entre nome e autoria](./decisoes-nome-autoria.md), com as regras T16 e T17.
- **Criar campos:** a tabela `occurrence` não tem `acceptedNameUsage`, `acceptedNameUsageID` nem `identificationQualifier`. Decidido depois, em [Decisões sobre as bases geradas](./decisoes-bases.md).

## Fontes

- Ribeiro, B. R. et al. (2022). bdc: A toolkit for standardizing, integrating and cleaning biodiversity data. *Methods in Ecology and Evolution*, 13, 1421–1428. <https://doi.org/10.1111/2041-210X.13868>. Detalhe das funções em [Testes do bdc e do CoordinateCleaner](./pesquisa/testes-bdc-coordinatecleaner.md#taxonomy).
- IBGE (2025). *Avaliação dos dados sobre a biodiversidade brasileira 2025*. Critérios em [Critérios do IBGE e estrutura de Veiga 2017](./pesquisa/criterios-ibge-e-veiga.md#12-taxonomia).
