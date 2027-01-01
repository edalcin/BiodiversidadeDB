---
type: Reference
title: "Decisões sobre a curadoria dos rejeitados"
description: "Como a base de rejeitados se organiza para a revisão por especialistas: evidência, alternativas recusadas, motivo e consequências."
tags: [limpeza, rejeitados, curadoria, casos, decisoes]
status: stable
---

# Decisões sobre a curadoria dos rejeitados

Este documento explica **por que** a base de rejeitados se organiza em casos. A estrutura, com o diagrama e as tabelas, está em [Curadoria dos rejeitados](./processo.md#curadoria-dos-rejeitados). As decisões foram tomadas pelo responsável em 2026-12-31, no ticket [Definir a base de rejeitados para curadoria](https://github.com/edalcin/BiodiversidadeDB/issues/150).

## Como ler

- As contagens foram feitas em 2026-12-31 sobre os dados da [medição da RAW](./pesquisa/medicao-da-raw.md), **antes das correções**. São ordens de grandeza, não o tamanho esperado da base de rejeitados.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. Unidade de trabalho

**Evidência.**

| Motivo | Registros | Valores distintos | Concentração |
| --- | ---: | ---: | --- |
| Coordenada muito frequente em local improvável | 759.143 | 2.018 coordenadas | As 100 maiores somam 261.544 registros |
| Nome de espécie fora dos catálogos nacionais | cerca de 1 milhão | cerca de 105 mil nomes | Os 1.000 mais comuns somam cerca de 514 mil |

O segundo número inclui nomes que o GBIF reconhece e que, por isso, não serão rejeitados. O COL XR reconhece 840.507, com grafia igual ([medição](./pesquisa/lista-gbif-e-gnparser.md#o-que-o-col26-reconhece)). Ele também difere do total de 1.084.797 da medição da RAW, porque a contagem usou um filtro mais simples.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** caso que agrupa registros | 0,99 |
| Registro a registro | 0,01 |

**Motivo.** A mesma pergunta se repete em milhares de registros. No primeiro motivo, são 2.018 avaliações no lugar de 759 mil.

**Consequências.** Um registro com dois motivos entra em dois casos e só volta à base limpa quando os dois são resolvidos.

## 2. Limite do caso

**Evidência.** Separar por conjunto de dados levaria as 2.018 coordenadas a 7.562 casos, e os cerca de 105 mil nomes a 190 mil.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** um só caso por motivo e valor | 0,79 |
| Depende do motivo: por conjunto em local e data | 0,21 |
| Um caso por conjunto | 0,00 |

**Motivo.** Um nome tem a mesma resposta em qualquer coleção. Numa coordenada, ver que várias coleções usam o mesmo ponto ajuda a reconhecer uma referência.

**Consequências.** Uma coleção pode ter coletado de fato em um ponto que outras usam como referência. A contagem por conjunto permite perceber isso e tratar a coleção à parte. Problemas de data dependem do registro inteiro e formam um caso por ocorrência.

## 3. Divisão do trabalho

| Opção | `judge` |
| --- | ---: |
| **Adotada:** por tipo de problema | 1,00 |
| Por grupo taxonômico | 0,00 |
| Por coleção | 0,00 |

**Motivo.** Cada tipo pede um conhecimento diferente. A divisão por coleção já é atendida pelo [relatório para o curador](./processo.md#o-relatório-para-o-curador).

**Consequências.** Há uma só base, sem arquivo por especialista. Um caso com vários grupos taxonômicos fica sem família.

## 4. Registros fora de escopo

**Evidência.** Cerca de 515 mil registros declaram país estrangeiro, 62 são fósseis e 77 são ausências. Pelos motivos de local, seriam rejeitados cerca de 910 mil registros do Brasil.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** não geram casos | 1,00 |
| Geram casos, com prioridade baixa | 0,00 |

**Motivo.** Não há o que corrigir neles.

**Consequências.** Continuam na base, com o motivo. Um registro fora de escopo não entra em nenhum caso, mesmo com outro problema. País e ponto que se contradizem são conflito e geram caso.

## 5. Prioridade

| Opção | `judge` |
| --- | ---: |
| **Adotada:** pelos registros recuperáveis | 0,93 |
| Por faixas alta, média e baixa | 0,06 |
| Pelo total de registros | 0,01 |

**Motivo.** Mostra o ganho real de cada decisão. Um caso com 1.000 registros, dos quais 900 têm outro problema, devolve só 100. As faixas exigiriam pesos arbitrários.

**Consequências.** Casos pequenos, inclusive os de espécies raras, ficam no fim da fila. O especialista pode ordenar de outro jeito pelas demais colunas.

## 6. Conteúdo do caso

| Opção | `judge` |
| --- | ---: |
| **Adotada:** resumo completo | 0,98 |
| Só motivo, valor e contagens | 0,02 |

**Motivo.** O especialista decide a maioria dos casos sem escrever consultas com junções.

**Consequências.** O resumo repete dados de outras tabelas. O tamanho não foi medido, mas há muito menos casos do que registros.

## 7. Onde fica a decisão do especialista

| Opção | `judge` |
| --- | ---: |
| **Adotada:** fora da base, ligada pelo caso | 0,98 |
| Em colunas da própria base | 0,02 |

**Motivo.** Repetir a consolidação [substitui a base inteira](./decisoes-bases.md#7-repetir-um-comando). O trabalho humano não pode ficar em um arquivo que o programa substitui. O DuckDB também não aceita várias pessoas gravando ao mesmo tempo no mesmo arquivo.

**Consequências.** O identificador do caso precisa ser igual entre rodadas, e por isso deriva do motivo e do valor. Se um dos dois muda, o caso é outro. O formato das decisões e a forma de reaplicá-las [ficaram fora desta especificação](https://github.com/edalcin/BiodiversidadeDB/issues/159), por decisão do responsável em 2026-12-31.
