---
type: Reference
title: "Decisões sobre os níveis de qualidade"
description: "Como a base limpa classifica nome, local e data de cada ocorrência, e como marca o que falta: evidência, alternativas recusadas, motivo e consequências."
tags: [limpeza, qualidade, niveis, ibge, consolidacao, decisoes]
status: stable
---

# Decisões sobre os níveis de qualidade

Este documento explica **por que** os níveis são assim. Os critérios, com o diagrama e a consulta comparável à do IBGE, estão em [Níveis de qualidade](./processo.md#níveis-de-qualidade). As decisões foram tomadas pelo responsável em 2026-12-31, no ticket [Definir os níveis de qualidade da base limpa](https://github.com/edalcin/BiodiversidadeDB/issues/148).

## Como ler

- As contagens marcadas como **aproximadas** foram feitas em 2026-12-31 na RAW (15.438.723 ocorrências), com regras simplificadas: sem correções, sem catálogos nacionais e sem retirar rejeitados ou redundantes. São ordens de grandeza, não o resultado esperado da base limpa.
- As demais contagens são da [medição da RAW](./pesquisa/medicao-da-raw.md).
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.
- Os critérios do IBGE estão em [Critérios do IBGE e de Veiga](./pesquisa/criterios-ibge-e-veiga.md#2-níveis).

## 1. Forma do nível

**Evidência** (aproximada).

| Situação | Registros | % |
| --- | ---: | ---: |
| Espécie, coordenada precisa, mês e ano | 3.912.594 | 25,3 |
| Espécie e mês, sem coordenada | 5.452.314 | 35,3 |
| Só falta a espécie | 1.291.830 | 8,4 |
| Só falta o mês | 263.841 | 1,7 |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** nível por dimensão e nível geral | 0,98 |
| Só um nível geral | 0,01 |
| Só atinge ou não o Nível 1 | 0,01 |

**Motivo.** Cada uso pede uma dimensão. Um mapa precisa da coordenada; uma lista de espécies por estado, só do nome e da UF. Um nível único misturaria os 35,3% que só não têm coordenada com registros quase vazios.

**Consequências.** São quatro colunas: `taxonLevel`, `spaceLevel`, `timeLevel` e `qualityLevel`. A última é o pior valor das outras três.

## 2. Escala

**Evidência** (aproximada). Sem coordenada, 27,3% dos registros têm município e 22,3% só a UF. Sem gênero, 6,6% têm família e 2,1% não têm nada.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** três níveis, como no IBGE 2022 | 1,00 |
| Quatro níveis, separando município de UF e família de nada | 0,00 |

**Motivo.** A escala é a mesma nas três dimensões e se compara com a do IBGE. Município e família já podem ser filtrados nas próprias colunas.

**Consequências.** O nível 2 de local não diz se há município. O IBGE 2025 só publica o Nível 1; os Níveis 2 e 3 só se comparam com a edição de 2022.

## 3. Coordenada de nível 1

**Evidência.**

| Marca | Registros | O IBGE 2025 reprova no Nível 1? |
| --- | ---: | --- |
| Menos de 2 casas decimais | 588.181 | Sim |
| Incerteza acima de 1.110 m | 369.119 | Sim |
| Até 500 m da sede municipal | 364.541 | Sim |
| Até 1 km do centroide de município ou UF | 45.188 | Sim |
| Ponto e município divergem | 242.405 | Não testa |
| Ponto discrepante para a espécie | 83.268 | Não testa |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** ficam fora as que o IBGE reprova | 0,98 |
| Ficam fora as seis | 0,02 |
| Nenhuma fica fora | 0,00 |

**Motivo.** As quatro primeiras indicam que o ponto não representa bem o local da coleta. As duas últimas são alertas: a UF confirma 89% dos pontos discrepantes, e o município publicado pode ser o lado errado da divergência.

**Consequências.** Datum ausente e "não conferido com a UF" também não baixam o nível. A ciência cidadã não tem a isenção que o IBGE dá no teste de sede municipal, como já decidido em Space.

## 4. Espécie fora dos catálogos nacionais

**Evidência.** Até 1.084.797 registros têm nome de espécie fora dos catálogos, antes de retirar os rejeitados. No IBGE 2025, o caso equivalente é 8,2% dos registros.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** cai para o nível 2 | 0,50 |
| Nível 1, com a marca | 0,50 |

**Motivo.** O IBGE 2025 usa o mesmo critério, e os catálogos nacionais já são a única autoridade para o nome aceito.

**Consequências.** Identificações possivelmente corretas ficam no nível 2: espécies recentes, exóticas, lacunas do catálogo e grupos que ele não cobre, como bactérias. A marca "fora do catálogo nacional" permite recuperá-las. O nível 1 pode mudar quando o catálogo for atualizado. Continuam no nível 1 o nome com aceito ambíguo (53.276) e o infraespecífico do qual só a espécie está no catálogo (82.421).

## 5. Redundância

**Evidência.** São 1.370.340 registros redundantes além do primeiro de cada grupo, e cerca de 714 mil cópias da mesma amostra.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** não altera o nível | 1,00 |
| O não principal cai para o nível 2, como no IBGE | 0,00 |

**Motivo.** Quase todos os redundantes são [espécimes distintos](./decisoes-consolidacao.md). Repetição não torna um registro pior.

**Consequências.** Contar só o nível geral 1 dá mais registros que o critério do IBGE. Para comparar, é preciso filtrar também o principal do grupo redundante.

## 6. Valor copiado de duplicata

**Evidência.** Até 793.890 registros poderiam receber coordenada de uma duplicata de herbário.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** conta, com a marca | 0,95 |
| Não conta | 0,05 |

**Motivo.** O nível descreve o que se vê na linha. A propagação já exige fonte confiável e sem discordância.

**Consequências.** O nível é calculado na consolidação, depois da propagação. A identificação da coleta não sobe o nível de nome, porque fica em campo próprio. Quem quiser só o que cada herbário publicou filtra pela marca de propagação.

## 7. Como marcar o que falta

| Opção | `judge` |
| --- | ---: |
| **Adotada:** marcas `sem_*` na lista `flags` | 0,99 |
| Coluna própria | 0,01 |
| Não marcar | 0,00 |

**Motivo.** A marca já é definida como algo que falta ou que merece atenção. O prefixo separa os dois tipos.

**Consequências.** São oito marcas, em lista fechada. Coletor, número e tombo vazios não são marcados, porque não entram nos níveis; podem ser tratados no [relatório para os curadores](https://github.com/edalcin/BiodiversidadeDB/issues/158).

## 8. Período de coleta

**Evidência.** Cerca de 68 mil registros têm período. `year` e `month` ficam vazios quando diferem entre o início e o fim. Não foi medido quantos cruzam a virada do mês ou do ano.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** pelas colunas `year` e `month` | 0,82 |
| Pela duração: até 31 dias, nível 1; até 366, nível 2 | 0,18 |

**Motivo.** A regra é a mesma das outras datas, e todo registro com nível 1 de data tem `month` preenchido.

**Consequências.** Um período curto que cruza a virada do ano, como `2020-12-22/2021-01-06`, fica no nível 3, embora a data seja conhecida. A marca "período" e o `eventDate` mostram que ela existe.
