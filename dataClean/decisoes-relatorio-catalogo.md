---
type: Reference
title: "Decisões sobre o relatório para o catálogo"
description: "Alcance, leitores, conteúdo, geração e comparação dos relatórios que confrontam os catálogos nacionais com o Catalogue of Life: evidência, alternativas recusadas, motivo e consequências."
tags: [limpeza, relatorio, taxonomia, catalogue-of-life, catalogos-nacionais, decisoes]
status: stable
---

# Decisões sobre o relatório para o catálogo

Este documento explica **por que** o relatório é assim. O conteúdo está em [O relatório para o catálogo](./processo.md#o-relatório-para-o-catálogo). As decisões foram tomadas pelo responsável em 2027-01-01, no ticket [Definir os relatórios de comparação dos nomes com o Catalogue of Life](https://github.com/edalcin/BiodiversidadeDB/issues/181).

## Como ler

- As contagens usam o COL26 XR e a carga de 2026-12-29. São ordens de grandeza: a grafia foi comparada de forma exata, sem maiúsculas, acentos, subgênero, `×` nem termo de nível, e sem aplicar as [variantes dos códigos](./processo.md#terminações-e-variantes-de-grafia). Os totais de cada grupo vão mudar na implementação.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.
- COL é o Catalogue of Life, na edição COL XR.

## Evidência

Nomes das ocorrências coletadas no Brasil que faltam nos catálogos nacionais e existem no COL:

| No COL, o nome é | Nomes | Registros |
| --- | ---: | ---: |
| Aceito | 33.359 | 269.292 |
| Não aceito, e o nome aceito está no catálogo nacional | 22.501 | 269.527 |
| Não aceito, e o nome aceito também falta no catálogo | 13.352 | 71.717 |
| **Total** | **69.212** | **610.536** |

Nomes dos próprios catálogos:

| | Fauna | Flora e Funga |
| --- | ---: | ---: |
| Aceitos (Flora) ou válidos (Fauna) no catálogo | 138.397 | 62.633 |
| ↳ ausentes do COL com essa grafia | 24.143 | 3.393 |
| ↳ presentes no COL, mas não como aceitos | 4.598 | 5.999 |
| Sinônimos no catálogo | 24.063 | 85.403 |
| ↳ aceitos no COL | 4.042 | 5.979 |
| ↳ com outro nome aceito no COL | 1.447 | 13.624 |

Outros 3.692 nomes da Flora e Funga não trazem situação.

## 1. O que é comparado

| Opção | `judge` |
| --- | ---: |
| **Adotada:** os nomes das ocorrências e os dos catálogos, em partes separadas | 0,83 |
| Só os nomes dos catálogos | 0,17 |
| Só os nomes das ocorrências | 0,00 |

**Motivo.** O pedido do responsável trata dos nomes dos catálogos. Os nomes das ocorrências acrescentam a evidência de uso, que ajuda a decidir o que incluir.

**Consequências.** O relatório lê as tabelas `taxon*`, mas não as altera. A limpeza delas continua fora do escopo.

## 2. Para quem

| Opção | `judge` |
| --- | ---: |
| **Adotada:** as equipes dos catálogos nacionais, um relatório para cada | 0,96 |
| As equipes e os curadores das coleções | 0,03 |
| Só o responsável | 0,01 |

**Motivo.** Só as equipes podem incluir um nome ou rever uma grafia. Um nome que falta no catálogo não é erro da coleção, então não entra no [relatório para o curador](./processo.md#o-relatório-para-o-curador).

**Consequências.** O programa nunca envia nada: o contato é do responsável.

## 3. Conteúdo

| Opção | `judge` |
| --- | ---: |
| **Adotada:** tudo, nome a nome, em quatro grupos | 0,97 |
| Nome a nome só o que falta e as grafias; o resto em totais | 0,02 |
| Nome a nome só o que falta | 0,01 |

**Motivo.** Os grupos separam o que a equipe pode avaliar logo, nomes que faltam e grafias, do que é opinião taxonômica ou lacuna do próprio COL.

**Consequências.** A página avisa que divergir do COL não é erro. Os catálogos nacionais continuam sendo a autoridade ([ADR 0002](./adr/0002-gbif-so-como-diagnostico.md)).

## 4. Quando é gerado

| Opção | `judge` |
| --- | ---: |
| **Adotada:** comando separado e opcional | 1,00 |
| Em toda rodada de Taxonomy | 0,00 |
| Em toda consolidação | 0,00 |

**Motivo.** O relatório fica público ao ser gerado, e uma rodada de teste não deve publicar nada para as equipes. Ler a base da rotina Taxonomy evita listar como ausente um nome que só tinha erro de grafia.

**Consequências.** A forma é a do relatório para o curador: página HTML e CSV no servidor web.

## 5. Nomes com poucos registros

**Evidência.** Dos 69.212 nomes que faltam, 17.613 têm 5 registros ou mais.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** todos, ordenados pela evidência | 0,96 |
| Página com mínimo de 5 registros, CSV completo | 0,03 |
| Só os nomes com 5 registros ou mais | 0,01 |

**Motivo.** Espécie rara costuma ter poucos registros, e é a que mais interessa ao catálogo. A ordem deixa os casos mais fortes no início.

**Consequências.** A lista inclui identificações erradas e plantas cultivadas, que o programa não distingue.

## 6. Comparação com o relatório anterior

| Opção | `judge` |
| --- | ---: |
| **Adotada:** resumo do que mudou | 0,99 |
| Nada | 0,01 |
| Acompanhamento por nome | 0,00 |

**Motivo.** Segue o relatório para o curador. O acompanhamento seria [ação de curadoria](https://github.com/edalcin/BiodiversidadeDB/issues/159), fora deste processo. Separar a origem da mudança evita atribuir à equipe o efeito de uma edição nova do COL.

**Consequências.** Os relatórios anteriores ficam guardados, com as versões usadas.

## Deduções das decisões acima

Não foram perguntas separadas. Foram apresentadas no resumo final e aprovadas pelo responsável.

| Ponto | Tratamento |
| --- | --- |
| Grafia diferente | Só conta se a diferença está na lista de variantes dos códigos ou se as grafias são parecidas e o COL diz que são o mesmo táxon |
| Nome só parecido | Fica no seu grupo, com a coluna "parecido com" |
| Nome que cabe em dois grupos | Vale o grupo Grafia diferente |
| Identificação incerta e fórmula de híbrido | Ficam fora, porque não são nomes de espécie |
| Flora ou Fauna | O nome do catálogo fica no seu; o que falta é dividido pelo reino no COL. Grupos que nenhum dos dois cobre, como bactérias, aparecem só como total |
| Nível | Só espécie e abaixo, porque a tabela `taxon` não guarda outros |
| Bases incompatíveis | O comando recusa se a base da Taxonomy veio de outra RAW ou usou outra edição do COL |

**Por que parecido não basta.** Dos 27.494 nomes aceitos ou válidos distintos ausentes do COL, 3.560 têm lá um nome do mesmo gênero com até duas letras de diferença. `Cernotina abreviatta` e `abbreviata` parecem o mesmo nome, mas `Scinax divae` e `danae` são espécies diferentes.

## O que ainda falta

- **Recontar** os grupos com as variantes dos códigos e os nomes já limpos pela rotina Taxonomy, na implementação.
- **Nome e parâmetros do comando:** definidos em [Decisões sobre comandos e configuração](./decisoes-comandos.md).

## Fontes

- Bánki, O. et al. (2026). *Catalogue of Life* (Version 2026). <https://doi.org/10.48580/dh22g>
- International Commission on Zoological Nomenclature (1999). *International Code of Zoological Nomenclature*, 4ª edição. <https://code.iczn.org/>
- International Association for Plant Taxonomy. *International Code of Nomenclature for algae, fungi, and plants* (Código de Madri). <https://www.iaptglobal.org/_functions/code/madrid>
