---
type: Reference
title: "Decisões sobre o identificador da coleta numerada"
description: "Como o gatheringID é formado, quem o recebe, como coletas iguais são diferenciadas e o que acontece quando ele muda: evidência, alternativas recusadas, motivo e consequências."
tags: [limpeza, duplicatas, herbario, consolidacao, identificador, decisoes]
status: stable
---

# Decisões sobre o identificador da coleta numerada

Este documento explica **por que** as regras são assim. As regras em si, com o diagrama, estão em [O identificador da coleta](./processo.md#o-identificador-da-coleta). As decisões foram tomadas pelo responsável em 2026-12-31, no ticket [Definir o identificador da coleta numerada](https://github.com/edalcin/BiodiversidadeDB/issues/156).

## Como ler

- As contagens usam a base de trabalho da [medição das coletas numeradas](./pesquisa/medicao-das-coletas-numeradas.md), com os valores da RAW, e só registros com sobrenome e número. Os grupos foram formados pelas três chaves da regra C5. **As regras C6 a C9 não foram aplicadas:** nenhum grupo foi dividido, e os registros sem número ou sem coletor ficaram de fora. A data de consenso contou todas as amostras, sem o nível de confiança.
- Na consolidação, as três rotinas já terão tratado os dados, e os totais vão mudar.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. De onde sai o identificador

**Evidência.** O maior conjunto, `jbrj_rb`, foi retirado, e os identificadores dos 7.583.533 registros restantes foram recalculados:

| Identificador | Registros em que mudou |
| --- | ---: |
| Valores de consenso | 26.115 (0,3%) |
| Menor `occurrenceID` do grupo, simulado pela ordem dos registros | 895.674 (11,8%) |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** valores de consenso, em texto legível | 1,00 |
| `occurrenceID` de uma amostra | 0,00 |
| Código permanente, guardado entre rodadas | 0,00 |

**Motivo.** É legível, reproduzível a partir da mesma RAW e quase não muda entre cargas. Um código permanente exigiria manter uma tabela fora das bases, que são refeitas a cada rodada.

**Consequências.** O identificador pode se repetir entre coletas diferentes, o que exige a decisão 3. Regra I1.

## 2. Quem recebe

**Evidência.** São 1.620.741 grupos com duas ou mais amostras. Sem duplicata, há 2.788.792 registros com data completa, 342.922 só com o ano e 336.481 sem data.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** todos com coletor confiável e número | 0,98 |
| Só com data completa | 0,02 |
| Só quem tem duplicata | 0,00 |

**Motivo.** A coleta existe mesmo com uma só amostra conhecida. Contar valores distintos do campo passa a contar coletas.

**Consequências.** Ter o identificador não quer dizer ter duplicata: isso fica em marca própria. Regra I2.

## 3. Coletas diferentes com o mesmo identificador

**Evidência.** Sem data completa, 190.187 grupos (3,7%), com 204.907 registros, repetem o identificador de outro. Acrescentar campos não resolve: com inicial, família e UF, 108.352 ainda se repetem; com município e espécie também, 82.793. Além deles, 7.797 grupos com data completa têm duas ou mais divergências e podem ser divididos pela C6 em partes com os mesmos valores.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** código curto no final, só nos repetidos | 0,95 |
| Número de ordem, só nos repetidos | 0,01 |
| Inicial, família e UF em todos | 0,00 |
| Deixar repetido e marcar | 0,04 |

**Motivo.** Cada identificador aponta para uma só coleta. O número de ordem mudaria em várias coletas quando surgisse uma nova.

**Consequências.** Uma coleta que era única ganha o código quando surge outra com os mesmos valores. O código também muda se mudar o menor `occurrenceID` do grupo. Regra I4.

## 4. Datas empatadas

**Evidência.** Há 98.272 grupos com mais de uma data completa, e 42.396 empatam. Em 97% dos empates, cada data vem de um só herbário.

| Datas empatadas | Grupos | Parte comum |
| --- | ---: | --- |
| Mesmo ano e mês | 11.691 | `2004-03` |
| Mesmo ano, meses diferentes | 17.876 | `2004` |
| Anos diferentes | 12.829 | nenhuma |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** só a parte comum | 0,73 |
| Data mais antiga | 0,20 |
| Data da amostra mais confiável | 0,07 |

**Motivo.** Segue o princípio da rotina Time: a data traz só o que as fontes sustentam.

**Consequências.** Cerca de 3.500 desses grupos passam a repetir o identificador de outro e ganham o código curto. O `eventDate` de cada amostra não muda por causa disso. Regra I3.

## 5. Mudança entre cargas

**Evidência.** O identificador muda quando uma amostra nova altera a data de consenso, quando grupos se juntam ou se dividem, ou quando surge outra coleta com os mesmos valores.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** vale só na versão da base, sem histórico | 0,97 |
| Tabela de mudanças opcional | 0,03 |
| Manter o identificador antigo | 0,00 |

**Motivo.** O resultado depende só da RAW e das regras, nunca das rodadas anteriores. Manter o antigo faria o texto contradizer os dados.

**Consequências.** Quem citar um `gatheringID` deve citar a versão da base. Para comparar duas bases, usa-se o `occurrenceID` das amostras. Uma tabela de mudanças pode ser gerada depois, a partir de duas bases guardadas. Regra I6.

## 6. Nome do campo

| Opção | `judge` |
| --- | ---: |
| **Adotada:** `gatheringID` | 0,52 |
| `numberedCollectionID` | 0,38 |
| `coletaNumeradaID` | 0,10 |
| `eventID` | 0,00 |

**Motivo.** As colunas da base são em inglês, e "gathering" é o termo do Código de Nomenclatura de algas, fungos e plantas (ICN). Em Darwin Core, "collection" é o acervo, e `eventID` identifica um evento que pode reunir vários números.

**Consequências.** O sentido não é idêntico ao do ICN, que exige um só táxon: a nossa coleta pode ter identificações divergentes (P9). `gatheringID` não é um termo do Darwin Core.

## Deduções das regras acima

Não foram perguntas separadas. Foram apresentadas no resumo final e aprovadas pelo responsável.

| Caso | Tratamento | De onde vem |
| --- | --- | --- |
| Escrita | Minúsculas, sem acento, com sobrenome da C3 e número da C4 | Decisão 1 |
| Código curto | 8 primeiros caracteres do SHA-256 do menor `occurrenceID` do grupo. Se ainda houver repetição, a consolidação para com erro | Decisão 3 |
| Quem vota na data | Amostras de confiança alta ou média, com data aprovada nos testes. Cópias da mesma exsicata contam uma vez | Regras P1 e C2 |
| Quando é calculado | Depois do reconhecimento e antes da propagação, para que um valor propagado não vire evidência | Regra P1 |
| Ligados sem número ou sem coletor | Recebem o identificador da coleta, mas não votam na data | Regras C8 e C9 |
| Registros rejeitados | Também levam o identificador, para achar as outras amostras | Uso na curadoria |

## O que ainda falta

- **Medir** com as regras C6 a C9 aplicadas e os valores já tratados pelas rotinas.
- **Definir** onde a coluna e as marcas ficam, no ticket [Definir o contrato das bases geradas pelas rotinas](https://github.com/edalcin/BiodiversidadeDB/issues/147).
