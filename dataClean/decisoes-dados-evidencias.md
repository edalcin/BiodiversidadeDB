---
type: Reference
title: "Decisões sobre os dados e o comando da verificação de evidências"
description: "O que a verificação lê e grava, o comando, a página publicada, as rodadas anteriores e as versões: evidência, alternativas recusadas, motivo e consequências."
tags: [verificacao-de-evidencias, bases, comandos, contrato, rastreabilidade, decisoes]
status: stable
---

# Decisões sobre os dados e o comando da verificação de evidências

Este documento define **o que a verificação lê e grava, e quando ela roda**. As decisões foram tomadas pelo responsável em 2027-01-02, no ticket [Definir os dados gerados, o comando e o lugar da etapa no processo](https://github.com/edalcin/BiodiversidadeDB/issues/178), do [mapa da verificação](https://github.com/edalcin/BiodiversidadeDB/issues/168).

A página está em [Decisões sobre o relatório de evidências por espécie](./decisoes-relatorio-evidencias.md). O contrato geral das bases está em [As bases geradas](./processo.md#as-bases-geradas), e o dos comandos, em [Comandos e configuração](./processo.md#comandos-e-configuração).

## O fluxo

```mermaid
flowchart TD
    CON["dataclean consolidar"] --> L[("Base limpa e<br/>base de rejeitados")]
    L --> CMD["dataclean evidencias<br/>opcional"]
    REF["Mapa de biomas e<br/>lista de palavras"] --> CMD
    CMD --> Q{"As duas bases são da<br/>mesma consolidação?"}
    Q -->|Não| X["Para: código 6"]
    Q -->|Sim| V["Verifica todas<br/>as espécies"]
    V --> C{"Passou nas<br/>conferências?"}
    C -->|Não| F["Falha: a base e a<br/>página ficam como estavam"]
    C -->|Sim| B[("biodiversidade.evidence.duckdb<br/>substituída inteira")]
    B --> W["Página no servidor web,<br/>substituída"]
    B --> R[("Resumo da rodada,<br/>guardado")]
    R -.->|"quanto cada<br/>total mudou"| W
```

## A base

`biodiversidade.evidence.duckdb` fica em `CLEAN_DIR`. Tabelas e colunas têm nomes em inglês, e marcas e motivos, em português, como nas outras bases.

| Tabela | Uma linha por |
| --- | --- |
| `species` | Espécie avaliada, com os totais |
| `declaration` | Atributo declarado: valor, situação, marcas, indícios e contagens |
| `outside_declaration` | Lugar com coleta que o catálogo não declara, inclusive nas espécies com [distribuição não declarada](./decisoes-fora-do-declarado.md#3-espécies-sem-nenhuma-uf-declarada) |
| `species_occurrence` | Ocorrência ligada a uma espécie, com UF, bioma, coleta e se vale como evidência ou como indício |
| `voucher` | Testemunho citado, com a ocorrência localizada, se houver |
| `cleaning_run` e `reference_data` | O mesmo que nas [outras bases](./processo.md#as-tabelas) |

A base não copia os outros campos da ocorrência. Para vê-los, junta-se com a base limpa ou a de rejeitados por `occurrenceID`.

## Como ler

- As contagens usam a [prévia da base limpa](../docs/proximosPassos.md#prévia-da-base-limpa). São ordens de grandeza.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. Onde gravar

| Opção | `judge` |
| --- | ---: |
| **Adotada:** base própria | 1,00 |
| Tabelas na base limpa | 0,00 |
| Só os arquivos da página | 0,00 |

**Motivo.** A base limpa continua escrita por um só comando, e uma nova consolidação não apaga a verificação em silêncio. Sem base, não haveria como fazer perguntas que a página não previu.

## 2. Quantas ocorrências

**Evidência.** São 10,7 milhões de registros ligados a uma espécie, com os rejeitados. Uma tabela de teste com a ligação completa ocupou 238 MB. Entre os pares espécie × UF com coleta, a mediana é de 4 coletas, 71% têm até 10 e o maior tem 9.204.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** todas na base, até dez exemplares por lugar na página | 0,99 |
| Todas na base e na página | 0,01 |
| Dez na base e na página | 0,00 |

**Motivo.** Com todas na base, qualquer número da página pode ser conferido. Na página, dez mostram por inteiro a maioria dos casos.

**Consequências.** Os dez são de coletas diferentes, com prioridade para conjuntos de dados diferentes e, dentro deles, para as coletas mais recentes. Assim, um só herbário não ocupa todos os lugares.

## 3. Comando

| Opção | `judge` |
| --- | ---: |
| **Adotada:** `dataclean evidencias`, que grava e publica | 0,86 |
| Um comando para gravar e outro para publicar | 0,12 |
| Dentro de `consolidar` | 0,02 |

**Motivo.** Segue o padrão dos outros comandos, e o responsável escolhe quando publicar.

## 4. Rodadas anteriores

**Evidência.** Com dez exemplares por lugar, as fichas somam cerca de 710 MB, ou uns 140 MB compactadas, pela taxa das quatro fichas do protótipo.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** substituir a página e guardar um resumo por rodada | 0,95 |
| Substituir tudo | 0,04 |
| Guardar todas as páginas | 0,01 |

**Motivo.** O link enviado às equipes sempre abre o resultado atual, e o servidor não acumula centenas de MB.

**Consequências.** O resumo traz a situação de cada declaração e de cada caso fora do declarado. Como mostrar caso a caso o que mudou entre rodadas ainda não foi decidido, mas os dados ficam guardados desde a primeira.

## 5. Mudança grande nos totais

| Opção | `judge` |
| --- | ---: |
| **Adotada:** publicar e avisar quanto cada total mudou | 0,27 |
| Parar, como as rotinas, até o responsável aceitar | 0,06 |
| Não comparar | 0,67 |

**Motivo.** O responsável divergiu do `judge`, que teve pouca segurança (0,50 de confiança). A comparação usa o resumo que já fica guardado e explica à equipe do catálogo por que os números mudaram. A [parada](./processo.md#quando-a-rodada-para) protege contra a rejeição errada de registros, e aqui nenhum registro muda.

## Deduções das decisões acima

Não foram perguntas separadas. Foram apresentadas no resumo final e aprovadas pelo responsável.

| Caso | Tratamento |
| --- | --- |
| Requisitos | A base limpa e a de rejeitados vêm da mesma consolidação. Se não, código 6 |
| Alvo | Não tem: verifica sempre todas as espécies |
| `-dry-run` | Processa tudo e mostra os totais, sem gravar nem publicar |
| Versões | A base e a página informam o SHA-256 da RAW, a versão do programa, a data da consolidação e a `dwcaVersion` da Flora e da Fauna |
| Base desatualizada | Ao terminar, `consolidar` avisa se a verificação existente é de uma consolidação anterior |
| Publicação | Subpasta `evidencias/` em `WEB_DIR`, com a lista de espécies compactada e um arquivo compactado por gênero. O maior, `Solanum`, tem 4,6 MB antes de compactar |
| Espécies sem família | São 5.580 na Flora. A lista mostra a ordem ou, sem ela, a classe, e o filtro também as procura |
| Mapa de biomas | O do IBGE de 2019 entra no manifesto `referencias.csv`. Falta verificar a licença |
| Palavras de busca | As de forma de vida, hábitat, vegetação e cultivo ficam em uma lista versionada, revisada pelo responsável |
