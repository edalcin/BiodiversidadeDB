---
type: Reference
title: "Decisões sobre as bases geradas"
description: "O que as rotinas e a consolidação gravam, como a base RAW é identificada e o que acontece ao repetir um comando: evidência, alternativas recusadas, motivo e consequências."
tags: [limpeza, bases, contrato, consolidacao, rastreabilidade, decisoes]
status: stable
---

# Decisões sobre as bases geradas

Este documento explica **por que** as bases são assim. O contrato em si, com o diagrama e as tabelas, está em [As bases geradas](./processo.md#as-bases-geradas). As decisões foram tomadas pelo responsável em 2026-12-31, no ticket [Definir o contrato das bases geradas pelas rotinas](https://github.com/edalcin/BiodiversidadeDB/issues/147).

## Como ler

- Os tamanhos e tempos foram medidos em 2026-12-31, em uma execução, copiando colunas da RAW (15.438.723 ocorrências) **com os valores sem tratamento**. Não incluem marcas, alterações nem sugestões, porque as rotinas ainda não existem.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. O que a base de cada rotina guarda

**Evidência.**

| Conteúdo | Tamanho | Gravação |
| --- | ---: | ---: |
| Tabela `occurrence` completa | 2.001 MB | 59 s |
| Campos de Taxonomy | 533 MB | 19 s |
| Campos de Space | 348 MB | 12 s |
| Campos de Time | 308 MB | 8 s |

A medição de Taxonomy incluiu campos que a rotina não trata, como `phylum` e `class`. A base real, nessa parte, tende a ser menor.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** campos da dimensão, para todas as ocorrências | 1,00 |
| Cópia completa das ocorrências | 0,00 |
| Só as diferenças | 0,00 |

**Motivo.** Cada rotina pode ser conferida na sua própria base, sem repetir colunas que ela não trata. Uma base só com diferenças não funcionaria bem com a [ADR 0001](./adr/0001-rastro-em-dois-niveis.md): as padronizações não têm linha por ocorrência, e a consolidação teria de refazê-las.

**Consequências.** Ver outro campo, como localidade ou coletor, ao lado do resultado exige juntar com a RAW por `occurrenceID`.

## 2. Como guardar o resultado dos testes

| Opção | `judge` |
| --- | ---: |
| **Adotada:** duas listas na linha da ocorrência | 0,97 |
| Tabela separada de problemas | 0,02 |
| Uma coluna por teste, como no bdc | 0,01 |

**Motivo.** O registro e os seus problemas ficam juntos, e uma regra nova não muda o esquema. A consolidação só concatena as listas.

**Consequências.** A lista mostra o que foi encontrado. Ela não diz quais testes passaram nem quais não puderam ser avaliados.

## 3. Como identificar a RAW

**Evidência.** A RAW não tem identificador próprio e já recebeu ajustes manuais depois da carga. O SHA-256 do arquivo levou 43 s.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** SHA-256 do arquivo | 0,86 |
| Total de ocorrências e data da última carga | 0,14 |
| Identificador gravado pela ingestão | 0,00 |

**Motivo.** É a única opção que percebe qualquer mudança, inclusive um ajuste manual. A ingestão não muda.

**Consequências.** Cada comando gasta esse tempo a mais. Qualquer mudança no arquivo, mesmo fora das ocorrências, obriga a repetir as três rotinas.

## 4. Alterações e sugestões

| Opção | `judge` |
| --- | ---: |
| **Adotada:** duas tabelas | 0,86 |
| Uma tabela com a coluna `tipo` | 0,14 |

**Motivo.** O valor novo de uma alteração está na base; o de uma sugestão, não. Separadas, uma contagem de alterações nunca inclui sugestões por engano. O relatório para os curadores também precisa dessa separação.

**Consequências.** Para ver tudo de um registro, consultam-se as duas tabelas.

## 5. O que as bases finais contêm

| Opção | `judge` |
| --- | ---: |
| **Adotada:** autossuficientes, com `dataset` e `taxon*` | 0,86 |
| Só ocorrências e rastro | 0,13 |
| Só ocorrências | 0,01 |

**Motivo.** Uma base entregue a um especialista leva junto a licença, a citação e os dados do táxon. As tabelas copiadas são pequenas perto das ocorrências: 314.188 táxons e 2.163 conjuntos de dados.

**Consequências.** As bases das rotinas podem ser apagadas depois da consolidação. As tabelas `taxon*` e `dataset` ficam repetidas nas duas bases finais.

## 6. Onde fica o valor original

| Opção | `judge` |
| --- | ---: |
| **Adotada:** só no rastro | 1,00 |
| Coluna original ao lado | 0,00 |

**Motivo.** Evita cerca de 25 colunas quase sempre iguais ao valor final, e o uso da coluna errada por engano.

**Consequências.** O original de uma padronização, por registro, só aparece juntando com a RAW, como a ADR 0001 já aceitou.

## 7. Repetir um comando

| Opção | `judge` |
| --- | ---: |
| **Adotada:** substitui a base anterior só no fim | 0,99 |
| Guarda todas as versões | 0,01 |
| Atualiza a mesma base | 0,00 |

**Motivo.** Uma base pela metade nunca tem o nome da pronta. Se o comando falha, ou para por [número fora do esperado](./decisoes-validacao.md#6-número-fora-do-esperado-durante-a-rodada), a anterior continua intacta.

**Consequências.** Só a última versão fica guardada. Para manter uma rodada, é preciso copiar o arquivo. A comparação entre rodadas usa os números guardados pelo [relatório de rodada](./decisoes-relatorio.md#4-rodadas-guardadas).

## 8. Idioma dos nomes

| Opção | `judge` |
| --- | ---: |
| **Adotada:** estrutura em inglês, marcas em português | 0,49 |
| Tudo em inglês | 0,45 |
| Tudo em português | 0,06 |

**Motivo.** As colunas do projeto já são em inglês. As marcas são lidas e filtradas por especialistas brasileiros, e as regras já usam esses termos em português.

**Consequências.** Um usuário estrangeiro precisará de tradução das marcas. Ela pode entrar depois na tabela `flag`, sem mudar os registros.
