---
type: Reference
title: "Decisões sobre o relatório para o curador"
description: "Alcance, conteúdo, formato, entrega e comparação do relatório opcional de cada coleção: evidência, alternativas recusadas, motivo e consequências."
tags: [limpeza, relatorio, curador, colecoes, decisoes]
status: stable
---

# Decisões sobre o relatório para o curador

Este documento explica **por que** o relatório é assim. O conteúdo está em [O relatório para o curador](./processo.md#o-relatório-para-o-curador). As decisões foram tomadas pelo responsável em 2026-12-31, no ticket [Definir o relatório para os curadores de cada herbário](https://github.com/edalcin/BiodiversidadeDB/issues/158).

## Como ler

- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. Alcance

**Evidência.** Medida na RAW em 2026-12-31. O tipo é o reino da maioria dos registros do conjunto. Os erros são só três: reino com grafia errada, coordenada 0,0 e coordenada fora do intervalo.

| Conjuntos de dados | Quantidade | Registros | Com esses erros |
| --- | ---: | ---: | ---: |
| Herbários brasileiros | 234 | 8.014.935 | 17.773 |
| Coleções zoológicas brasileiras | 366 | 3.958.446 | 374.661 |
| Brasileiros sem reino informado | 32 | 177.014 | 2.434 |
| Estrangeiros, via GBIF | 1.516 | 3.288.328 | 771 |

| Opção | `judge` |
| --- | ---: |
| Todas, inclusive estrangeiras | 0,68 |
| **Adotada:** todas as brasileiras | 0,30 |
| Só herbários brasileiros, como no pedido original | 0,02 |

**Motivo.** As coleções zoológicas concentram 95% desses erros entre as brasileiras. As estrangeiras têm poucos, chegam pelo GBIF, e não direto da coleção, e um relatório em português serviria pouco a elas.

**Consequências.** As estrangeiras aparecem só no [relatório de rodada](./processo.md#o-relatório-de-rodada).

## 2. Unidade

| Opção | `judge` |
| --- | ---: |
| **Adotada:** por conjunto de dados | 0,99 |
| Por coleção física | 0,01 |

**Motivo.** É a unidade do relatório de rodada, e a correção é feita no sistema que publica cada conjunto. Os códigos de instituição e coleção variam ou faltam, então agrupar exigiria uma lista mantida à mão.

**Consequências.** Uma coleção publicada em dois conjuntos, como `hub` e `ub_herbario`, tem dois relatórios. Cada um informa o outro conjunto e quantas amostras se repetem.

## 3. Conteúdo

| Opção | `judge` |
| --- | ---: |
| **Adotada:** três grupos, pela certeza | 0,99 |
| Tudo, registro a registro | 0,01 |
| Só erros | 0,00 |

**Motivo.** Separa o que o curador pode corrigir direto do que ele precisa avaliar. Uma data que diverge de dois outros herbários pode estar certa.

**Consequências.** O que falta sem valor proposto aparece só como total. Listar cada registro sem coordenada, 57,5% da base, não acrescentaria informação.

## 4. Formato

| Opção | `judge` |
| --- | ---: |
| **Adotada:** página HTML e planilha CSV | 0,98 |
| Só página HTML | 0,02 |
| Só planilha XLSX | 0,00 |

**Motivo.** A página serve para entender; o CSV, para filtrar e levar ao sistema da coleção. O XLSX exigiria uma dependência nova.

**Consequências.** O CSV é feito para o Excel em português: UTF-8 com BOM, ponto e vírgula e vírgula decimal nas coordenadas, porque o Excel pode ler `10.333` como dez mil trezentos e trinta e três. Quem importar o arquivo em outro sistema precisa saber disso, e a página informa.

## 5. Entrega

| Opção | `judge` |
| --- | ---: |
| **Adotada:** servidor web, entrega por link | 0,91 |
| Pasta local, entrega pelo responsável | 0,09 |
| Envio automático por e-mail | 0,00 |

**Motivo.** Segue o relatório de rodada, e um link é mais fácil de enviar do que dois arquivos.

**Consequências.** O relatório é público. Por isso leva o [aviso](./processo.md#o-aviso), e o comando só gera o que foi pedido de forma explícita. O programa nunca envia nada: o contato é do responsável.

## 6. O que mudou desde o relatório anterior

| Opção | `judge` |
| --- | ---: |
| **Adotada:** resumo do que mudou na fonte | 0,98 |
| Nada | 0,02 |
| Acompanhamento por item | 0,00 |

**Motivo.** É constatação, e não [ação de curadoria](https://github.com/edalcin/BiodiversidadeDB/issues/159), que está fora deste processo. A comparação usa o valor publicado, e não a presença do item na lista, para não confundir uma regra alterada com uma correção da coleção.

**Consequências.** Os relatórios anteriores ficam guardados. O comando lê também a RAW, porque só ela tem o valor publicado de um campo padronizado. Um valor alterado não é necessariamente um valor corrigido, e um registro cujo `occurrenceID` mudou parece ter saído da fonte.
