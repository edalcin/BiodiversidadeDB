---
type: Reference
title: "Decisões sobre a separação entre nome e autoria"
description: "Como o nome é separado da autoria, o que acontece com a fórmula de híbrido e para onde vai a autoria: evidência, alternativas recusadas, motivo e consequências."
tags: [limpeza, taxonomia, autoria, gnparser, hibridos, decisoes]
status: stable
---

# Decisões sobre a separação entre nome e autoria

Este documento explica **por que** o nome é separado da autoria desta forma. As regras, com o diagrama, estão em [Como nome e autoria são separados](./processo.md#como-nome-e-autoria-são-separados). As decisões foram tomadas pelo responsável em 2027-01-01, no ticket [Decidir como separar nome e autoria](https://github.com/edalcin/BiodiversidadeDB/issues/162).

## Como ler

- As contagens usam a carga de 2026-12-29 e a expressão regular da prévia, descrita na [pesquisa do gnparser](./pesquisa/lista-gbif-e-gnparser.md#parte-2-gnparser). São ordens de grandeza.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.
- ICZN é o código dos animais. ICN, ou Código de Madri, é o de plantas, algas e fungos.

## 1. Ferramenta

**Evidência.** No gabarito de 314.188 nomes da tabela `taxon`:

| | Expressão regular em SQL | gnparser v1.15.0 |
| --- | ---: | ---: |
| Nome certo | 99,82% | 99,81% |
| Autoria certa | 98,97% | 98,85% |
| Módulos novos no projeto | 0 | 11 |

Nos 608.174 textos distintos da RAW, as duas concordam em 95,1%. A expressão regular vai melhor com `cf.`, família antes do nome e maiúsculas. O gnparser vai melhor com fórmulas de híbrido e gênero com hífen. Ele não dispensa a limpeza nem a lista de ausência: lê `Nada consta` como espécie.

| Opção | `judge` |
| --- | ---: |
| Só SQL, sem gnparser em nenhum momento | 0,67 |
| **Adotada:** SQL no programa, e gnparser só como conferência na validação | 0,32 |
| gnparser no programa, para todos os nomes | 0,00 |
| Misto: SQL, e gnparser para os casos em que ele é melhor | 0,01 |

**Motivo.** A decisão divergiu do `judge`. A expressão regular foi escrita olhando esta base, o que a favorece na medição. Uma leitura independente mostra erros que passariam despercebidos, sobretudo em cargas futuras, e não cria dependência.

**Consequências.** O gnparser roda como executável avulso, fora do `go.mod`, e pode estar em qualquer versão. Uma divergência não altera dado: aponta o que rever na regra. Quantas conferir cabe ao ticket [Definir como validar as regras](https://github.com/edalcin/BiodiversidadeDB/issues/166).

## 2. Fórmula de híbrido

**Pergunta.** O que fazer com um registro que cita as duas espécies cruzadas, como `Rhinella crucifer x ornata`?

**Evidência.** São cerca de 600 registros, com 160 textos, em que as duas espécies são reconhecidas. Em 597, elas são do mesmo gênero. Sem regra própria, o texto viraria `rhinella crucifer ornata`, uma subespécie que não existe.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** vale até gênero, com marca | 1,00 |
| Vale a primeira espécie citada | 0,00 |
| Rejeitar | 0,00 |

**Motivo.** Nenhum dos códigos trata a fórmula como nome de espécie: o ICN a define como expressão (Art. H.2.1), e o ICZN exclui nomes dados a híbridos como tais (Art. 1.3.3). Atribuir o registro a uma das espécies seria falso, e rejeitá-lo descartaria uma identificação correta. É o mesmo princípio da [identificação incerta](./decisoes-taxonomy.md).

**Consequências.** Se os gêneros diferem, como em `Chiroxiphia caudata X Antilophia galeata`, o registro vale até a família. Se uma das espécies não é reconhecida, a T10 rejeita. O híbrido com nome próprio, como `Citrus ×limon`, não é fórmula e segue as regras comuns. Regra T16.

## 3. Destino da autoria

**Pergunta.** O que fazer com a autoria que está só dentro do nome?

**Evidência.**

| Onde está a autoria | Registros |
| --- | ---: |
| Só em `scientificName` | 2.920.955 |
| Só em `scientificNameAuthorship` | 4.163.680 |
| Nos dois | 2.950.904 |
| Em nenhum | 4.793.934 |

Quando está nos dois, é igual em 99,6% dos registros. Boa parte das diferenças mais frequentes é erro de leitura, como `ssp` tomado por autoria.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** preencher `scientificNameAuthorship`, com rastro | 0,99 |
| Só uso interno, na busca e na T7 | 0,01 |
| Gravar em um campo novo | 0,00 |

**Motivo.** A política já permite preencher um campo vazio com dados do próprio registro. A concordância mostra que a leitura é confiável.

**Consequências.** A tabela `change` recebe até 2,9 milhões de linhas. Campo já preenchido não muda: se divergir do nome, o registro só recebe marca. Regra T17.

## Deduções das regras acima

Não foram perguntas separadas. Foram apresentadas no resumo final e aprovadas pelo responsável.

| Caso | Tratamento |
| --- | --- |
| O nome termina com o mesmo texto de `scientificNameAuthorship` | O trecho é retirado direto, sem depender da expressão regular |
| `ssp`, `s.l.`, `sp. nov.`, `var.polycarpa` | Nunca são lidos como autoria |
| `form.`, `f. var.`, partículas como `ten Hove`, gênero com hífen | Erros conhecidos da prévia. São corrigidos na regra e viram casos de teste |
| Nome abaixo de espécie | Vale só a autoria do último nome. Em `Vriesea carinata Wawra var. carinata`, `Wawra` é autor da espécie, e o campo não é preenchido |
| `cf.`, `aff.` e fórmula de híbrido | Não preenchem a autoria, porque o registro não vale até espécie |
| Híbrido com nome próprio | O `×` ou `x` sai só do nome usado na busca |
| Nome que a regra não consegue ler | Sem regra nova: segue a T10 ou a T13 |

## O que ainda falta

- **Escrever a expressão definitiva** e medir de novo o acerto, na implementação. Os 99,82% são da versão da prévia.

## Fontes

- Mozzherin, D. gnparser. <https://doi.org/10.5281/zenodo.18248840>
- International Commission on Zoological Nomenclature (1999). *International Code of Zoological Nomenclature*, 4ª edição. <https://code.iczn.org/>
- International Association for Plant Taxonomy. *International Code of Nomenclature for algae, fungi, and plants* (Código de Madri). <https://www.iaptglobal.org/_functions/code/madrid>, consultado em 2027-01-01.
