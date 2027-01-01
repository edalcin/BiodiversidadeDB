---
type: Reference
title: "Decisões sobre comandos e configuração"
description: "Programa, subcomandos, caminhos, simulação, ajustes, códigos de saída e manifesto: alternativas recusadas, motivo e consequências."
tags: [limpeza, comandos, configuracao, decisoes]
status: stable
---

# Decisões sobre comandos e configuração

Este documento explica **por que** o processo é operado assim. O funcionamento, com o diagrama, está em [Comandos e configuração](./processo.md#comandos-e-configuração). As decisões foram tomadas pelo responsável em 2027-01-01, no ticket [Definir comandos, parâmetros e configuração](https://github.com/edalcin/BiodiversidadeDB/issues/167).

## Como ler

- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. Um programa ou vários

| Opção | `judge` |
| --- | ---: |
| **Adotada:** um segundo programa, em `dataClean/`, com um subcomando por tarefa | 0,93 |
| Um executável por comando | 0,05 |
| Subcomandos no programa de carga | 0,02 |

**Motivo.** O código fica em `dataClean/`, como já decidido no mapa, e uma mudança na limpeza não quebra a carga.

**Consequências.** O programa fica no mesmo `go.mod` e reusa os pacotes de `internal/`. A biblioteca padrão basta para os subcomandos.

## 2. Nomes

| Opção | `judge` |
| --- | ---: |
| **Adotada:** `dataclean`, rotinas como na documentação e o resto em português | 0,98 |
| Tudo em inglês | 0,02 |
| Tudo em português | 0,00 |

**Motivo.** O responsável digita o mesmo nome que lê nas decisões.

## 3. De onde vêm os caminhos

| Opção | `judge` |
| --- | ---: |
| **Adotada:** o mesmo `.env` da carga | 0,99 |
| Um `.env` próprio | 0,01 |
| Opções em cada execução | 0,00 |

**Motivo.** Os caminhos mudam de máquina para máquina, quase nunca entre execuções. `WEB_DIR` não tem padrão, porque os relatórios ficam públicos na hora e publicar deve ser uma escolha explícita.

## 4. Simulação

| Opção | `judge` |
| --- | ---: |
| **Adotada:** processar tudo, sem substituir nem publicar | 0,98 |
| Só conferir os requisitos | 0,01 |
| Não ter simulação | 0,01 |

**Motivo.** Todo relatório fica público na hora, inclusive o de um teste. A simulação é o único jeito de experimentar uma regra ou uma lista sem publicar nem trocar a base.

**Consequências.** Uma simulação gasta o mesmo tempo que uma rodada real.

## 5. O que dá para ajustar sem mudar o código

| Opção | `judge` |
| --- | ---: |
| **Adotada:** só as exceções de faixa de parada | 0,75 |
| Nada | 0,24 |
| Todos os valores em um arquivo versionado | 0,01 |
| Todos os valores no `.env` | 0,00 |

**Motivo.** Cada limiar tem fonte citada, casos de teste dos dois lados e uma amostra que precisa ser refeita quando ele muda, então mudá-lo já exige um commit. A exceção de faixa depende dos números que as rodadas mostrarem e não altera o resultado de nenhum registro.

## 6. Como um comando recebe o alvo

| Opção | `judge` |
| --- | ---: |
| **Adotada:** alvo sempre nomeado, ou `-todos` | 0,93 |
| Alvo nomeado, menos em `amostra` | 0,07 |
| Sem alvo, vale tudo | 0,00 |

**Motivo.** `aceitar` troca a base e publica um relatório, e o relatório para o curador também publica. Nada disso deve acontecer por um argumento esquecido.

## 7. Códigos de saída

| Opção | `judge` |
| --- | ---: |
| **Adotada:** os da carga, mais 6 e 7 | 0,99 |
| Só os da carga | 0,01 |
| Apenas 0 e 1 | 0,00 |

**Motivo.** A rodada parada não é um erro: a base nova está pronta e só falta a decisão do responsável. Um código próprio permite que um script a distinga de uma falha.

## 8. Formato do manifesto

| Opção | `judge` |
| --- | ---: |
| **Adotada:** `referencias.csv` | 0,85 |
| JSON | 0,15 |
| YAML | 0,00 |

**Motivo.** É o formato das listas e do `ipt_sources.csv`. São seis itens sem estrutura aninhada, editados à mão. YAML exigiria uma dependência.

## 9. Como os arquivos versionados são lidos

| Opção | `judge` |
| --- | ---: |
| **Adotada:** do disco, como a carga faz | 1,00 |
| Embutidos no executável | 0,00 |
| Caminho em uma variável do `.env` | 0,00 |

**Motivo.** `candidatas` e `amostra` gravam nesses arquivos, e o responsável os edita à mão.

## Deduções das decisões acima

Não foram perguntas separadas. Foram apresentadas no resumo final e aprovadas pelo responsável.

| Caso | Tratamento |
| --- | --- |
| Compilação | `go build -o bin/dataclean ./dataClean` |
| Opções comuns | `-config`, `-log-level` e `-version` |
| `-dry-run` | Só nas três rotinas e em `consolidar` |
| `aceitar` | O alvo é `taxonomy`, `space`, `time` ou `consolidar`. Sem rodada parada, código 6 |
| `amostra -todos` | As 35 regras com amostra, preservando as respostas já dadas |
| `relatorio-catalogo` | Não tem alvo: gera o da Flora e o da Fauna |
| `WEB_DIR` | Exigido pelas rotinas, por `consolidar`, `aceitar` e pelos relatórios. Dispensado em `-dry-run`, `referencias`, `candidatas` e `amostra` |
| Subpastas em `WEB_DIR` | `rodadas/`, `curadores/` e `catalogo/`, sem tocar nas páginas que já estão lá |
| `REF_DIR` | Fica fora do git |

## O que ainda falta

- **Na implementação:** escrever o programa, acrescentar as variáveis novas ao `.env.example` e criar `referencias.csv` e `faixas.csv`.
