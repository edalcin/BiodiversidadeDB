---
type: Reference
title: "Decisões sobre o relatório de rodada"
description: "Formato, estrutura, local, histórico e números do relatório que cada comando gera: evidência, alternativas recusadas, motivo e consequências."
tags: [limpeza, relatorio, rodada, comparacao, decisoes]
status: stable
---

# Decisões sobre o relatório de rodada

Este documento explica **por que** o relatório é assim. O conteúdo da página está em [O relatório de rodada](./processo.md#o-relatório-de-rodada). As decisões foram tomadas pelo responsável em 2026-12-31, no ticket [Prototipar o relatório de rodada](https://github.com/edalcin/BiodiversidadeDB/issues/151), com um protótipo navegável de três estruturas e, depois, da versão escolhida.

## Como ler

- O protótipo usou problemas medidos na RAW, em 2.148 conjuntos de dados. O destino dos registros, os níveis, os desfechos e as rodadas anteriores eram simulados, porque as rotinas ainda não existem.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. Formato

| Opção | `judge` |
| --- | ---: |
| **Adotada:** página HTML com arquivo de dados | 0,68 |
| Markdown e HTML | 0,27 |
| Markdown com arquivo de números | 0,05 |

**Motivo.** Uma lista de 2.148 conjuntos precisa de busca e ordenação. O estilo e os gráficos da página de resumo da base podem ser reaproveitados.

**Consequências.** O relatório não é lido direto no GitHub.

## 2. Estrutura

| Opção | `judge` |
| --- | ---: |
| Conferência: variação, o que mais mudou e tabela de regras | 0,67 |
| **Adotada:** conferência, mais a lista de conjuntos com ficha | 0,29 |
| Documento lido de cima para baixo | 0,03 |
| Só a lista de conjuntos com ficha | 0,01 |

**Motivo.** O relatório deve registrar os problemas de cada herbário ou coleção, com os totais. A conferência sozinha só mostra os conjuntos com mais casos de cada regra.

## 3. Onde é gravado

| Opção | `judge` |
| --- | ---: |
| Local, com publicação separada | 0,94 |
| **Adotada:** direto no servidor web | 0,05 |
| Só local | 0,01 |

**Motivo.** Decisão do responsável: os relatórios ficam no servidor web, com um aviso sobre a sua origem.

**Consequências.** O relatório fica público assim que o comando termina, inclusive o de um teste. Por isso a lista de conjuntos e cada ficha levam o [aviso](./processo.md#o-aviso). Se a pasta do servidor não está acessível, o comando recusa antes de começar, para não perder o relatório de uma execução longa.

## 4. Rodadas guardadas

| Opção | `judge` |
| --- | ---: |
| Uma por versão da RAW | 0,58 |
| **Adotada:** todas, com escolha na página | 0,41 |
| Só a anterior | 0,01 |

**Motivo.** Os números mudam por uma carga nova ou por uma regra alterada. Guardar uma rodada por RAW perderia o segundo caso: repetir o comando sobre a mesma RAW apagaria o resultado anterior.

**Consequências.** O arquivo do protótipo tem cerca de 0,3 MB. O do relatório real não foi medido. Nada é apagado automaticamente. As [bases](./decisoes-bases.md#7-repetir-um-comando) continuam sem histórico: só os números do relatório ficam.

## 5. Relatórios dos quatro comandos

| Opção | `judge` |
| --- | ---: |
| Quatro páginas próprias | 0,66 |
| **Adotada:** uma página, com seletor de comando | 0,33 |
| Só a consolidação tem página | 0,01 |

**Motivo.** A estrutura serve aos quatro comandos, e só os dados mudam. Quatro páginas repetiriam o mesmo código.

**Consequências.** Destino dos registros e níveis de qualidade aparecem só na consolidação. Nas rotinas, a página explica que um registro reprovado ainda não foi rejeitado.

## 6. Números de cada regra

| Opção | `judge` |
| --- | ---: |
| **Adotada:** registros por desfecho | 0,91 |
| Atingidos na tabela, desfecho ao abrir a linha | 0,07 |
| Só registros atingidos | 0,02 |

**Motivo.** Uma regra que corrigia 60 mil registros e passa a reprová-los tem o mesmo total de atingidos. Só a divisão mostra a mudança.

**Evidência.** No primeiro protótipo, a soma dos casos dava 181.158 erros em uma coleção de 181.091 registros (`ufpr_dzup_coleoptera_01`). Por isso a página conta registros distintos.

**Consequências.** As linhas da tabela não se somam, porque um registro pode cair em várias regras. A página diz isso.

## 7. Variação em cor neutra

O protótipo pintava todo aumento de laranja, inclusive o da base limpa. Crescer pode ser bom ou ruim, conforme a linha, então a variação usa só o sinal e uma cor neutra.
