---
type: Reference
title: "Decisões sobre os atributos verificáveis"
description: "Quais atributos declarados pela Flora e pela Fauna as ocorrências podem comprovar, e o que o relatório mostra de cada um: evidência, alternativas recusadas, motivo e consequências."
tags: [verificacao-de-evidencias, atributos, flora, fauna, endemismo, testemunho, decisoes]
status: stable
---

# Decisões sobre os atributos verificáveis

Este documento classifica **cada atributo declarado** pela Flora e Funga do Brasil e pelo Catálogo Taxonômico da Fauna do Brasil, conforme o que as ocorrências podem dizer sobre ele. As decisões foram tomadas pelo responsável em 2027-01-02, no ticket [Classificar os atributos por verificabilidade](https://github.com/edalcin/BiodiversidadeDB/issues/174), do [mapa da verificação](https://github.com/edalcin/BiodiversidadeDB/issues/168).

O significado de cada atributo está na [pesquisa dos atributos](https://github.com/edalcin/BiodiversidadeDB/blob/research/atributos-taxonomicos/dataClean/pesquisa/atributos-das-bases-taxonomicas.md). O que serve de prova está em [Decisões sobre o que vale como evidência](./decisoes-evidencia.md).

## A classificação

```mermaid
flowchart TD
    A(["Atributo declarado<br/>para a espécie"]) --> Q{"O que a falta de registro<br/>ou de texto diz?"}
    Q -->|"Há uma lacuna<br/>a avaliar"| V["Verificável"]
    Q -->|"Nada, mas um achado<br/>é útil"| P["Verificável em parte"]
    Q -->|"Nada, e a base quase<br/>não fala do atributo"| N["Não verificável"]
    V --> V1["Evidência ou<br/>inconsistência"]
    P --> P1["Mostra o achado,<br/>nunca acusa"]
    N --> N1["Não conferido,<br/>com o motivo"]
```

| Atributo | Flora | Fauna | Classe | O que o relatório mostra |
| --- | --- | --- | --- | --- |
| UF | sim | sim | Verificável | Evidência ou inconsistência |
| Bioma | sim | sem dado | Verificável | Evidência ou inconsistência |
| Presença no Brasil, sem UF declarada | sim | sim | Verificável | Evidência ou inconsistência |
| Forma de vida e hábitat | sim | sim | Em parte | Número de coletas com texto compatível e trechos |
| Vegetação | sim | sem dado | Em parte | O mesmo |
| Endemismo | sim | sem dado | Em parte | Coletas em outro país, a conferir |
| Testemunhos citados | sim | não cita | Em parte | Localizado ou não, e com que nome |
| Origem | sim | sim | Não verificável | "Não conferido", com o motivo |
| Outros países | não declara | sim | Não verificável | O mesmo |
| Nomes populares | sim | sim | Não verificável | O mesmo |

- **Inconsistência** é a declaração de um atributo verificável sem nenhuma evidência. Não quer dizer que o catálogo esteja errado: a falta de registro, sozinha, não prova ausência.
- **"Sem dado"** quer dizer que a carga não traz o atributo. Se uma carga futura trouxer, ele segue a mesma classe da outra base.

## Como ler

- As contagens vêm da [medição das evidências](./pesquisa/medicao-das-evidencias.md) e de consultas à mesma base, com a [prévia da base limpa](../docs/proximosPassos.md#prévia-da-base-limpa). São ordens de grandeza.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. Forma de vida, hábitat e vegetação

**Evidência.** Só aparecem no texto livre das etiquetas. Na Flora, 61% a 66% das declarações testadas têm texto compatível; na Fauna, 10% das de hábitat. A palavra separa bem alguns valores e mal outros:

| Valor | Aparece nas que declaram | Aparece nas que não declaram |
| --- | ---: | ---: |
| Liana/volúvel/trepadeira | 92% | 7% |
| Epífita | 91% | 4% |
| Erva | 85% | 36% |
| Terrícola | 65% | 44% |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** verificáveis em parte, mostra o achado e nunca acusa | 0,92 |
| Verificáveis nos valores com palavra confiável | 0,07 |
| Não verificáveis | 0,01 |

**Motivo.** Uma etiqueta sem a palavra é só uma etiqueta curta. O texto pode apoiar a declaração, mas não pô-la em dúvida.

**Consequências.** As palavras de busca ficam em uma lista revisada pelo responsável, como as [listas de equivalências](./processo.md#as-listas-de-equivalências). Valor sem palavra aprovada, como `Desconhecida` e `VIDA_LIVRE_INDIVIDUAL`, aparece como "não conferido". `Terrícola` tende ao mesmo destino.

## 2. Endemismo

**Evidência.** 1.510 espécies declaradas endêmicas pela Flora têm 7.820 coletas em outro país, todas na base de rejeitados, como fora de escopo. Um exemplo é `Piper anonifolium`, com coletas na Bolívia, na Guiana e na Guiana Francesa. Em 643 espécies, a coleta é uma só, e há país mal preenchido, como `Capital`.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** verificável em parte, com as coletas estrangeiras a conferir | 0,81 |
| Coleta estrangeira é inconsistência | 0,15 |
| Não verificável | 0,04 |

**Motivo.** Nenhuma coleta no Brasil comprova o endemismo, mas uma no exterior pode contrariá-lo. Ela também pode ser identificação errada, cultivo ou país trocado. Além disso, vem da base de rejeitados, que não comprova nada.

**Consequências.** Quando só a infraespécie é declarada endêmica, como em 393 espécies, entram só as coletas estrangeiras identificadas como essa infraespécie ([dedução aprovada na especificação](https://github.com/edalcin/BiodiversidadeDB/issues/179)). Essas coletas têm seção própria no relatório. Não são indício, porque não apoiam a declaração. A ausência delas também não diz nada: a base reúne coletas feitas no Brasil, e as estrangeiras são parciais.

## 3. Origem, outros países e nomes populares

**Evidência.**

- **Origem:** um espécime não mostra se a espécie é nativa. A única pista, o cultivo, já é [marca da evidência](./decisoes-evidencia.md#a-regra).
- **Outros países:** 32.940 táxons da Fauna os declaram, mas a base reúne coletas feitas no Brasil.
- **Nomes populares:** de 56.262 declarações espécie × nome, 1.306 (2%) têm o mesmo nome em alguma ocorrência.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** não verificáveis, listados como "não conferidos" | 0,64 |
| Verificáveis em parte | 0,34 |
| Fora do relatório | 0,02 |

**Motivo.** O relatório é claro sobre o limite da base e se concentra no que dá para conferir.

## 4. Testemunhos citados

**Evidência.** São 322.790 testemunhos de espécies avaliadas:

| Situação | Testemunhos |
| --- | ---: |
| Localizados, com a mesma espécie | 250.494 |
| Localizados só com outra espécie do gênero | 2.649 |
| Com código ou número, mas não localizados | 45.209 |
| Sem código nem número para procurar | 24.438 |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** verificável em parte, localizado ou não e com que nome | 0,99 |
| Não localizado é inconsistência | 0,00 |
| Só como indício da UF | 0,01 |

**Motivo.** O testemunho não localizado pode ser de um herbário que não publica os dados ou ter grafia diferente. Já o localizado com outro nome é útil à Flora.

**Consequências.** O relatório destaca os que estão com outro nome. O código de barras sozinho engana: só vale se o gênero também for o mesmo ([medição](./pesquisa/medicao-das-evidencias.md#testemunhos-citados-pela-flora)). Isso não muda o uso do testemunho como [indício da UF](./decisoes-evidencia.md#4-testemunho-citado-sem-ocorrência-na-uf).

## Dedução das regras acima

Não foi uma pergunta separada. Foi apresentada no resumo final e aprovada pelo responsável.

**Presença no Brasil:** a espécie que declara o Brasil, mas nenhuma UF, é comprovada por qualquer coleta da base limpa que [valha como evidência](./decisoes-evidencia.md#a-regra). Assim, a cultivada de espécie não exótica é só indício, o que atinge 5 espécies da Flora ([dedução aprovada na especificação](https://github.com/edalcin/BiodiversidadeDB/issues/179)).

| | Flora | Fauna |
| --- | ---: | ---: |
| Espécies nessa situação | 2.599 | 1.019 |
| ↳ com ocorrência na base limpa | 1.285 | 337 |

Outras 3.987 espécies da Flora e 39.588 da Fauna não declaram nem UF nem país. Elas formam o grupo [distribuição não declarada](./decisoes-fora-do-declarado.md#3-espécies-sem-nenhuma-uf-declarada).
