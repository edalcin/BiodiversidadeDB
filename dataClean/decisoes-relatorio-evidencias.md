---
type: Reference
title: "Decisões sobre o relatório de evidências por espécie"
description: "Como é o relatório que compara as ocorrências com o que a Flora e a Fauna declaram, e como se chega a uma espécie entre 189.800: evidência, alternativas recusadas, motivo e consequências."
tags: [verificacao-de-evidencias, relatorio, flora, fauna, prototipo, decisoes]
status: stable
---

# Decisões sobre o relatório de evidências por espécie

Este documento define **a página em que as equipes dos catálogos veem o resultado da verificação**: a estrutura, a ordem da lista e o conteúdo da ficha de cada espécie. As decisões foram tomadas pelo responsável em 2027-01-02, sobre um protótipo com dados reais, no ticket [Prototipar o relatório por espécie](https://github.com/edalcin/BiodiversidadeDB/issues/177), do [mapa da verificação](https://github.com/edalcin/BiodiversidadeDB/issues/168).

O protótipo foi só local e não foi publicado. O que conta como evidência está em [Decisões sobre o que vale como evidência](./decisoes-evidencia.md).

## A página

```mermaid
flowchart LR
    subgraph L["Lista lateral"]
        F["Filtros: nome,<br/>família e grupo"] --> O["Ordem pelo<br/>tipo de problema"]
    end
    subgraph E["Ficha da espécie"]
        R["Números<br/>principais"] --> M["Mapa dos estados<br/>e botões dos biomas"]
        M -->|"clique em um lugar"| X["Fatos, marcas<br/>e exemplares"]
        M --> T["Etiquetas, testemunhos<br/>e endemismo"]
        T --> N["Atributos não<br/>conferidos"]
    end
    L -->|"escolhe a espécie"| E
```

### A lista

Traz as espécies com [nome aceito ou válido](./CONTEXT.md), com filtro por nome, família e grupo (animais; plantas e algas; fungos). O leitor escolhe a ordem:

| Ordem | Quais espécies entram | Espécies |
| --- | --- | ---: |
| **Fora do declarado, mais coletas** (inicial) | Com coleta em UF não declarada | 43.203 |
| Mais UFs sem evidência | Com UF declarada sem evidência | 92.896 |
| Sem UF declarada, com coletas | Do grupo [distribuição não declarada](./decisoes-fora-do-declarado.md#3-espécies-sem-nenhuma-uf-declarada) | 12.187 |
| Todas, por nome | Todas | 189.800 |

### A ficha

| Parte | Conteúdo |
| --- | --- |
| Alto | Nome, classificação, nomes populares e catálogo; UFs e biomas declarados com evidência, UFs fora do declarado e total de coletas |
| Mapa | Estados em três cores: com evidência, sem evidência e fora do declarado. Os pontos são as coletas com coordenada |
| Ao lado do mapa | UFs de cada situação, com o número de coletas. Depois do clique, os fatos, as marcas e os exemplares do lugar |
| Biomas | Botões abaixo do mapa. Na Fauna, um aviso de que a carga não traz o bioma |
| Em parte | Forma de vida, hábitat, vegetação, testemunhos citados e, para espécie declarada endêmica, as coletas em outro país |
| Não conferido | Origem, outros países e nomes populares, com o motivo |

- **Exemplar:** ano, coletor e número, município, coleção e catálogo, e quem identificou.
- **Sem evidência:** o clique mostra o indício, se houver, ou "nenhum registro".
- **Cor e texto:** a situação também aparece escrita, para não depender só da cor.
- **Aviso fixo:** a verificação é automática e não foi conferida por especialista.

## Como ler

- As contagens usam a [prévia da base limpa](../docs/proximosPassos.md#prévia-da-base-limpa). São ordens de grandeza.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. Estrutura

**Evidência.** O protótipo mostrou quatro casos reais: `Paubrasilia echinata`, com 17 UFs fora do declarado; `Chloroluma gonocarpa`, com 20; `Jabiru mycteria`, com 6 de 14 UFs comprovadas; e `Minuca panema`, com 10 UFs declaradas e nenhuma coleta.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** fila de trabalho com o mapa na ficha | 0,32 |
| Fila de trabalho com uma grade de UFs na ficha | 0,38 |
| Documento em seções, a partir de uma tabela de famílias | 0,28 |
| Mapa, com busca pelo nome da espécie | 0,02 |

**Motivo.** O `judge` ficou dividido. A lista leva direto aos problemas e também filtra por família. O mapa mostra o que a grade esconde: se os casos fora do declarado ficam ao lado da área declarada ou isolados.

## 2. Ordem inicial

**Evidência.** Na ordem por UFs sem evidência, o topo são espécies como `Ascaris lumbricoides`, declaradas em todas as UFs e quase ausentes das coleções. Não há exemplar para conferir. Na ordem por coletas fora do declarado, cada caso do topo traz centenas de exemplares.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** fora do declarado, mais coletas | 0,71 |
| Mais UFs sem evidência | 0,27 |
| Todas, por nome | 0,02 |

**Motivo.** A página deve abrir onde há algo a examinar.

**Consequências.** O número de coletas não basta para julgar o caso. `Platypus trispinosus` abre a lista com 2.266 coletas no Paraná, todas de um só conjunto de dados, e `Chloroluma gonocarpa` tem 605, de 82 conjuntos. Por isso, os fatos ficam sempre ao lado do número.

## O que o protótipo mostrou sobre os dados

Resolvido em [Decisões sobre os dados e o comando da verificação](./decisoes-dados-evidencias.md):

- **Exemplares por lugar:** o protótipo mostrou os seis mais recentes. Serão até dez, de conjuntos de dados diferentes quando possível.
- **Tamanho:** só a lista das 189.800 espécies ocupa 9,4 MB, ou 2,6 MB compactada. Cada ficha com muitas coletas tem cerca de 80 kB, então convém carregá-las uma a uma.
- **Espécies sem família:** 5.580 na Flora, quase todas fungos e algas. O filtro por família não as alcança.
