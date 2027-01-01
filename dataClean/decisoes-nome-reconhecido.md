---
type: Reference
title: "Decisões sobre o nome reconhecido"
description: "O que conta como nome reconhecido pelo Catalogue of Life, e que diferenças de grafia são o mesmo nome: evidência, alternativas recusadas, motivo e consequências."
tags: [limpeza, taxonomia, catalogue-of-life, nomenclatura, decisoes]
status: stable
---

# Decisões sobre o nome reconhecido

Este documento explica **por que** as regras T9 e T10 decidem assim. As regras, com o diagrama e a lista de variantes, estão em [Quando o COL reconhece um nome](./processo.md#quando-o-col-reconhece-um-nome). As decisões foram tomadas pelo responsável em 2027-01-01, no ticket [Definir o que conta como nome reconhecido pelo GBIF](https://github.com/edalcin/BiodiversidadeDB/issues/180).

## Como ler

- As contagens usam o COL26 e a carga de 2026-12-29, pelo método da [pesquisa da lista](./pesquisa/lista-gbif-e-gnparser.md). São ordens de grandeza e se sobrepõem. Não são o total de correções nem de rejeitados.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.
- ICZN é o código dos animais. ICN, ou Código de Madri, é o de plantas, algas e fungos.

## 1. Lista

**Evidência.** Entre 1.065.244 registros com espécie ou infraespécie fora dos catálogos nacionais:

| Reconhecido por | Registros |
| --- | ---: |
| COL XR e Backbone | 812.973 |
| Só pelo Backbone de 2023 | 30.872 |
| Só pelo COL XR | 27.534 |
| Nenhum | 193.865 |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** só o COL XR | 0,98 |
| Só o Backbone | 0,00 |
| Basta um dos dois | 0,02 |

**Motivo.** O COL XR é a taxonomia principal do GBIF e continua sendo atualizado. Os nomes mais frequentes só do Backbone são, em boa parte, variantes de grafia e nomes antigos.

**Consequências.** Parte dos 30.872 registros pode ser rejeitada. Trocar a edição muda o resultado: entre duas edições com dois meses de diferença, 423 registros mudaram de situação.

## 2. Grafia igual ou aproximada

**Evidência.** Com grafia igual, 224.737 registros ficam sem reconhecimento. Em 18.108 deles, o COL tem o mesmo nome com outra terminação de gênero, como `Liophis cobellus` e `cobella`. Em 10.408 destes não há candidata nacional única.

| Opção | `judge` |
| --- | ---: |
| Só a grafia igual | 0,07 |
| **Adotada:** igual, ou diferença só na terminação | 0,93 |
| Qualquer grafia parecida | 0,00 |

**Motivo.** O epíteto adjetivo concorda com o gênero, e a terminação errada é corrigida sem criar outro nome (ICZN 31.2 e 34.2; ICN 23.5 e 32.2). Já uma letra diferente basta para separar dois nomes (ICZN 57.6), salvo nas variantes da decisão 4.

**Ajuste pelos códigos.** A primeira medição aceitava qualquer troca entre terminações, até `peplis` por `peplus`, e dava 20.885 registros. As trocas passaram a valer só dentro de cada grupo. O ICN cita `Euphorbia peplis` e `E. peplus` como nomes que não se confundem (Art. 53, Ex. 15).

**Consequências.** O programa não distingue adjetivo de substantivo, que não muda de terminação. Por isso nunca calcula a terminação certa: só usa a grafia que a lista já traz.

## 3. Conflito com a T9

**Pergunta.** Se o COL reconhece a grafia original, a T9 ainda pode corrigi-la pela nacional?

**Evidência.** São 47.580 registros:

| Segundo o COL, as duas grafias são | Só muda a terminação | Outra diferença |
| --- | ---: | ---: |
| O mesmo táxon | 4.435 | 12.048 |
| Táxons diferentes | 71 | 9.113 |
| Não tem a grafia nacional | 3.475 | 18.438 |

| Opção | `judge` |
| --- | ---: |
| Nunca | 0,82 |
| **Adotada:** só quando muda a terminação, salvo táxons diferentes no COL | 0,08 |
| Também quando o COL diz que é o mesmo táxon | 0,10 |

**Motivo.** O responsável divergiu do `judge`. Se mudar só a terminação é o mesmo nome, a espécie está no catálogo nacional, e marcá-la como ausente seria erro nosso. A terceira opção usaria o COL como prova para alterar um valor, o que a [ADR 0002](./adr/0002-gbif-so-como-diagnostico.md) evita.

**Consequências.** Até 7.910 registros são corrigidos. Casos como `Ilex theizans` e `theezans` ficam na base limpa, com a grafia nacional como sugestão.

## 4. Variantes de grafia dos códigos

**Evidência.** Medida só com as variantes do ICZN 58, sem a vogal de ligação (58.12):

| Situação | Registros | Exemplo |
| --- | ---: | --- |
| O COL não reconhece, e uma candidata nacional só difere assim | 20.758 | `Trichilia clausseni` e `claussenii` |
| O COL reconhece, e a candidata nacional só difere assim | 10.623 | `Pinnularia maior` e `major` |
| ↳ táxons diferentes no COL, protegidos | 604 | `Ilex theaezans` e `theezans` |
| Sem candidata nacional única, com a variante no COL | 6.462 | `Anops kingii` e `kingi` |

Entre 2.349.988 espécies aceitas do COL, 1.383 têm no mesmo gênero outra aceita que só difere assim.

| Opção | `judge`, só com o ICZN | `judge`, com os dois códigos |
| --- | ---: | ---: |
| **Adotada:** como a terminação, com lista fechada | 0,45 | 0,80 |
| Só evitam a rejeição | 0,32 | 0,04 |
| Como erro de grafia comum | 0,23 | 0,16 |

**Motivo.** O ICZN trata essas grafias como idênticas para homonímia (Art. 58). O ICN manda corrigir a variante para a forma publicada (Arts. 61.2 e 61.4).

**Consequências.** Nenhum programa confere origem e significado: `calidus` e `callidus` são palavras diferentes. A candidata única, a proteção do COL e o rastro limitam o risco. As diferenças próprias do ICN (terminação grega, vogal de ligação, hífen e `ü`) não entraram na medição conjunta. Só o hífen foi contado à parte: 3.096 registros com candidata nacional.

## 5. Situação do nome

**Evidência.** 10.399 registros só constam como `ambiguous synonym`, e 183 só como `misapplied`.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** todas contam | 0,99 |
| Todas, menos `misapplied` | 0,01 |
| Só aceitos e sinônimos simples | 0,00 |

**Motivo.** O nome mal aplicado não serve para aquele táxon (ICZN 49), mas existe. A T7 já trata o nome ambíguo assim.

## 6. Reino diferente

**Evidência.** Em cerca de 15.980 registros, o COL só tem o nome em outro reino. Em 12.714, a ocorrência diz `Plantae`, e o COL, `Fungi`, sobretudo líquens. Em 52, é animal contra planta ou fungo, como o nematoide `Heterodera marioni` em `Plantae`.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** só animal contra planta ou fungo impede | 0,94 |
| Nada impede | 0,05 |
| Toda diferença impede | 0,01 |

**Motivo.** Líquens, algas e protozoários mudaram de reino, e isso não é erro. Já o mesmo nome pode valer para um animal e para uma planta, porque os códigos são independentes (ICZN 1.4): o conflito sugere homônimo ou nome trocado.

## 7. Só o epíteto

**Evidência.** 72.643 registros trazem só um epíteto, com o gênero em `genus`. A maior parte vem das aves do Museu Goeldi.

| `specificEpithet` | Registros | Nome montado e reconhecido |
| --- | ---: | --- |
| Igual ao epíteto | 38.050 | 37.209 |
| Diferente: o epíteto é da subespécie | 34.116 | 31.708 como subespécie, mais 1.584 só como espécie |
| Vazio | 477 | 401 |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** montar com `genus` e `specificEpithet` | 0,77 |
| Montar só com `genus` | 0,22 |
| Não montar | 0,01 |

**Motivo.** O nome da subespécie tem três palavras (ICZN 5.2). Montar só com `genus`, a regra anterior, rejeitaria cerca de 25 mil registros bons e formaria nome errado em 8.830, como `Thalurania furcatoides`. O epíteto começa com minúscula, e o gênero, com maiúscula (ICZN 28): `carbo` não é o gênero `Carbo`.

**Consequências.** Cerca de 1.740 registros são rejeitados. O ICN exige o termo do nível abaixo de espécie (Art. 24.1), então os 132 registros de plantas e fungos dependem de `taxonRank`.

## 8. Subfamília, tribo e afins

**Evidência.** Sem os epítetos soltos, 67.190 registros só de gênero ou acima não estão em nenhuma lista. Destes, 17.975 são subfamílias, tribos ou subtribos em registros de família reconhecida; 9.668 aparecem na classificação superior dos próprios catálogos.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** aceitar, com a terminação do nível e a família reconhecida | 0,99 |
| Rejeitar | 0,01 |
| Não rejeitar nenhum nome só de gênero ou acima | 0,00 |

**Motivo.** Os códigos fixam a terminação desses níveis (ICZN 29.2), e a família confirma que não é texto solto. Ela também evita confundir com subtribo um gênero como `Agyrtrina`.

**Consequências.** Os outros 49.215 registros, como `Tartarugas` e `Melanogromyza`, dependem das listas ou são rejeitados.

## Deduções das regras acima

Não foram perguntas separadas. Foram apresentadas no resumo final e aprovadas pelo responsável.

| Caso | Tratamento |
| --- | --- |
| `Incertae sedis` como nome inteiro (14.144 registros) | Vira vazio, pela T1. No meio do nome, sai só do nome usado na busca |
| Códigos do COL que não são nomes | Descartados ao carregar a lista |
| Infraespécie de que o COL só tem a espécie (13.330 registros) | Reconhecida, com a marca da T8 |
| Nome em mais de um reino | Vale o do registro. Sem reino, conta como reconhecido |
| Bactérias, em reinos como `Bacillati` | Equivalem a `Bacteria`, com a marca "grupo sem referência nacional" |
| Nome na classificação superior dos catálogos nacionais | Conta como presente neles |

## O que ainda falta

- **Recontar** os rejeitados da T10 com todas as regras, na implementação.
- **Relatórios** da comparação com o COL: ticket [Definir os relatórios de comparação dos nomes com o Catalogue of Life](https://github.com/edalcin/BiodiversidadeDB/issues/181).

## Fontes

- International Commission on Zoological Nomenclature (1999). *International Code of Zoological Nomenclature*, 4ª edição. <https://code.iczn.org/>
- International Association for Plant Taxonomy. *International Code of Nomenclature for algae, fungi, and plants* (Código de Madri). <https://www.iaptglobal.org/_functions/code/madrid>, consultado em 2027-01-01.
- Bánki, O. et al. (2026). *Catalogue of Life* (Version 2026). <https://doi.org/10.48580/dh22g>
