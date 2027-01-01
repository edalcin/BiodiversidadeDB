---
type: Reference
title: "Decisões sobre as listas de equivalências"
description: "Como as listas de grafias e as demais listas de apoio são montadas, revisadas e usadas: evidência, alternativas recusadas, motivo e consequências."
tags: [limpeza, listas, equivalencias, decisoes]
status: stable
---

# Decisões sobre as listas de equivalências

Este documento explica **por que** as listas funcionam assim. O funcionamento, com o diagrama, está em [As listas de equivalências](./processo.md#as-listas-de-equivalências). As decisões foram tomadas pelo responsável em 2027-01-01, no ticket [Definir como as listas de equivalências são montadas e revisadas](https://github.com/edalcin/BiodiversidadeDB/issues/164).

## Como ler

- As contagens são da carga de 2026-12-29. País, UF e município foram medidos depois da lista provisória da prévia. Reino, família e nível foram comparados direto com os valores válidos, sem lista, e incluem famílias legítimas ausentes dos catálogos nacionais. São ordens de grandeza.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. O que precisa de revisão

**Evidência.**

| Campo | Grafias distintas | Não reconhecidas | Registros |
| --- | ---: | ---: | ---: |
| País | 2.141 | 1.387 | 23.332 |
| UF | 16.707 | 2.816 | 27.318 |
| Município, por UF | 58.419 | 33.173 | 652.843 |
| Reino | 307 | 300 | 483.388 |
| Família | 12.449 | 6.421 | 885.784 |
| Nível | 2.156 | 2.110 | 4.316.787 |

Em município, 7.835 combinações de UF e grafia, com 432.707 registros, diferem do nome oficial só em maiúscula ou acento. Sem essas diferenças, os 5.573 municípios continuam distintos dentro de cada UF.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** só a diferença de conteúdo | 0,60 |
| Toda grafia | 0,40 |
| Nada antes: padronizar por similaridade e conferir depois | 0,00 |

**Motivo.** Revisar `BRASIL` e `Para` gastaria atenção sem dúvida real. Essas trocas continuam visíveis no resumo de padronizações.

**Consequências.** O ajuste por regra só vale se o nome oficial correspondente for único.

## 2. A partir de quantos registros revisar

**Evidência.** Parte dos registros pendentes coberta pela revisão, conforme o mínimo de registros da grafia:

| Campo | Com 100 ou mais | Com 20 ou mais |
| --- | --- | --- |
| País | 56 grafias, 60% | 192 grafias, 85% |
| UF | 44 grafias, 49% | 205 grafias, 75% |
| Município | 623 grafias, 75% | 2.545 grafias, 87% |
| Família | 489 grafias, 94% | 1.344 grafias, 98% |
| Reino | 24 grafias, 99,7% | 36 grafias, 99,8% |
| Nível | 116 grafias, 99,4% | 518 grafias, 99,8% |

| Opção | `judge` |
| --- | ---: |
| 100 em todos os campos, cerca de 1.350 grafias | 0,17 |
| **Adotada:** 20 em país e UF, 100 nos demais, cerca de 1.650 grafias | 0,77 |
| 20 em todos os campos, cerca de 4.800 grafias | 0,05 |
| Sem limite, cerca de 46 mil grafias | 0,01 |

**Motivo.** País e UF decidem se o registro está no escopo e se a coordenada pode ser conferida. Nos outros campos, baixar o mínimo rende pouco.

**Consequências.** O mínimo define só o que é apresentado. O responsável pode incluir qualquer grafia abaixo dele.

## 3. Formato e revisão

| Opção | `judge` |
| --- | ---: |
| **Adotada:** um CSV por lista, com coluna de situação | 0,99 |
| Um CSV único | 0,01 |
| Página de revisão | 0,00 |

**Motivo.** As listas têm colunas diferentes: município precisa da UF, e século, do conjunto de dados. O DuckDB lê CSV direto, e o git guarda o histórico das aprovações. Uma página seria mais um programa para manter.

**Consequências.** As linhas recusadas ficam no arquivo, para não voltarem como sugestão.

## 4. Como as candidatas entram

| Opção | `judge` |
| --- | ---: |
| **Adotada:** comando separado, depois da carga e antes das rotinas | 0,84 |
| Cada rotina acrescenta as suas | 0,02 |
| À mão | 0,14 |

**Motivo.** A revisão acontece antes da rodada, e as rotinas só leem as listas. Se as rotinas gravassem candidatas, mudariam arquivos versionados enquanto os usam.

**Consequências.** O processo ganha um comando. O nome e os parâmetros cabem ao ticket [Definir comandos, parâmetros e configuração](https://github.com/edalcin/BiodiversidadeDB/issues/167).

## 5. Grafia pendente ou fora da lista

| Opção | `judge` |
| --- | ---: |
| **Adotada:** segue as regras como não reconhecida | 1,00 |
| Nunca rejeita enquanto pendente | 0,00 |
| A rotina não roda com pendências | 0,00 |

**Motivo.** Não cria regra nova. País, UF e município não reconhecidos já são só marcados, salvo texto sem sentido. Reino e família inválidos são corrigidos pela espécie (T12) e só rejeitam quando nada os confirma.

**Consequências.** Um registro rejeitado por essa causa volta para a base limpa na rodada seguinte à aprovação da grafia, se não houver outro motivo.

## 6. Listas que não são de grafia

| Opção | `judge` |
| --- | ---: |
| **Adotada:** as detectáveis pelo comando, as demais à mão | 0,96 |
| Todas pelo comando | 0,00 |
| Todas à mão | 0,04 |

**Motivo.** Textos de ausência, pontos típicos e coletores não confiáveis aparecem por contagem. Século, nomes antigos de família e gêneros marinhos são listas curtas, que dependem de análise ou de conhecimento de especialista.

**Consequências.** Cada item mantido à mão traz a sua fonte.

## Deduções das regras acima

Não foram perguntas separadas. Foram apresentadas na última pergunta e aprovadas pelo responsável.

| Caso | Tratamento | De onde vem |
| --- | --- | --- |
| Lista que mudou entre rodadas | O hash de cada lista usada é gravado na rodada, para explicar a mudança de um resultado | Contrato das bases |
| Origem da sugestão | Semelhança com o cadastro oficial. Em país e UF, também o lugar onde caem os pontos dos registros com a grafia | Regra S1: a similaridade só sugere |
| Grafia que não corresponde a um só valor, como `Amazonas/Para` | Sai sem sugestão | Política de correção |

## O que ainda falta

- **Montar e revisar o conteúdo** das listas, na implementação.
- **Definir os limites de detecção** dos textos de ausência, dos pontos típicos e dos coletores não confiáveis, na implementação, com a medição da RAW.
