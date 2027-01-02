---
type: Reference
title: "Decisões sobre os testes da consolidação"
description: "Redundância, cópias da mesma amostra, organismo terrestre no mar, ponto discrepante e tipo de registro: evidência, alternativas recusadas, motivo e consequências de cada decisão."
tags: [limpeza, consolidacao, redundancia, copias, decisoes]
status: stable
---

# Decisões sobre os testes da consolidação

Este documento explica **por que** as regras são assim. As regras em si, com o diagrama, estão em [Regras da consolidação](./processo.md#regras-da-consolidação). As decisões foram tomadas pelo responsável em 2026-12-31, no ticket [Definir os testes que cruzam dimensões na consolidação](https://github.com/edalcin/BiodiversidadeDB/issues/149).

## Como ler

- As contagens foram feitas na RAW durante a decisão, salvo indicação. Na consolidação, as três rotinas já terão tratado os dados, e os totais vão mudar.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. Efeito da redundância

**Evidência.** O IBGE 2025 (p. 13 e 70) chama de redundantes os registros com a mesma coordenada em 3 casas, o mesmo nome e a mesma data. Com `year`, `month` e `day` válidos, são 614.551 grupos, com 1.370.340 registros além do primeiro de cada um. A [medição da RAW](./pesquisa/medicao-da-raw.md#redundância) achou 1.615.596, porque usou outra leitura da data. Em 98,7% dos grupos, todos os registros têm tombos diferentes.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** só marcar | 0,94 |
| Rejeitar os excedentes | 0,03 |
| Não testar | 0,03 |

**Motivo.** Nenhum valor está errado ou suspeito, que é a condição para rejeitar. Quase todos são espécimes distintos: o maior grupo tem 1.505 `Braconidae` da mesma coleta, com 1.505 tombos.

**Consequências.** A marca permite reproduzir o Nível 1 do IBGE, assunto do ticket [Definir os níveis de qualidade da base limpa](https://github.com/edalcin/BiodiversidadeDB/issues/148). Regra X6.

## 2. Cópias da mesma exsicata

**Evidência.** Pelo menos 647.382 registros de herbário são a mesma amostra física em dois conjuntos ([medição](./pesquisa/medicao-das-coletas-numeradas.md)).

| Opção | `judge` |
| --- | ---: |
| **Adotada:** marcar todas e indicar uma principal | 0,54 |
| Fundir em um registro | 0,46 |
| Rejeitar as cópias | 0,00 |

**Motivo.** Cada registro mantém o seu `occurrenceID` e a ligação com o conjunto de origem. A fusão exigiria escolher um `occurrenceID` e decidir qual valor vale quando as cópias discordam. Boa parte do ganho dela já vem da propagação.

**Consequências.** Quem contar registros sem filtrar pelo principal conta a mesma amostra duas vezes. A documentação da base limpa precisa avisar isso. Regra X5.

## 3. Como escolher o principal

**Evidência.** O IBGE não declara o critério e admite que a seleção depende da ordem das linhas (2025, p. 14).

| Opção | `judge` |
| --- | ---: |
| **Adotada:** o mais completo e, no empate, o menor `occurrenceID` | 0,91 |
| O menor `occurrenceID` | 0,09 |
| Lista de prioridade de fontes | 0,00 |

**Motivo.** O filtro deixa o registro mais útil, e a mesma base dá sempre o mesmo resultado. A lista de fontes faria a regra depender da coleção.

**Consequências.** Valores propagados não contam: senão, o valor copiado de outra amostra pesaria na escolha. Regra X7.

## 4. Organismo terrestre no mar

**Evidência.** A regra S11 não compara com a UF os pontos no mar brasileiro. Registros no mar, a mais de 0,1 grau da costa:

| Grupo | Registros |
| --- | ---: |
| Plantas e fungos, total | 17.363 |
| ↳ plantas terrestres | cerca de 11.100 |
| ↳ algas | 4.685 |
| ↳ fungos | 869 |
| ↳ gênero fora do catálogo nacional | 696 |
| ↳ plantas marinhas, como `Halophila` | 22 |
| Anfíbios | 11 |
| Animais sem hábitat marinho no catálogo da fauna | 1.155 |

O grupo foi obtido pelo gênero, nas tabelas `taxon`. O catálogo da fauna informa o hábitat de quase todas as espécies; o da flora não o informa. Outros 41.925 animais não foram encontrados no catálogo pelo nome de espécie.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** rejeitar plantas, fungos e anfíbios, e só marcar os animais | 0,75 |
| Rejeitar também os animais não marinhos | 0,25 |
| Só marcar | 0,00 |

**Motivo.** Segue o IBGE 2025 (critério 1.6, p. 11 e 68) e isenta as algas, que ele não separa. Entre as localidades desses pontos há `Serra da Jibóia` e várias fazendas. Aves e insetos podem voar sobre o mar ou ser coletados em navio.

**Consequências.** Fungos marinhos legítimos também são rejeitados, e a curadoria pode recuperá-los. O gênero fora do catálogo só recebe marca, porque pode ser alga. Regra X3.

## 5. Ponto discrepante para a espécie

**Evidência.** Método `quantile` do CoordinateCleaner, com 5 × IQR. Só com os pontos que as regras principais de Space não rejeitariam, foram avaliados 4.371.314 registros de 43.958 espécies, com 83.268 discrepantes:

| Situação do ponto | Registros |
| --- | ---: |
| UF confirma, sem município declarado | 32.869 |
| UF e município confirmam | 32.836 |
| UF confirma, município diverge | 8.620 |
| Sem UF para conferir | 6.298 |
| No mar | 1.991 |
| Na margem da divisa | 654 |

A medição não aplicou as regras S16 e S17. Sem nenhum filtro, eram 121.598 discrepantes: boa parte era erro que Space já trata.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** só marcar | 0,89 |
| Rejeitar os que a UF não confirma | 0,10 |
| Não testar | 0,01 |
| Rejeitar todos | 0,00 |

**Motivo.** Em 89% dos casos, a UF declarada confirma o ponto. O registro pode ser uma população distante e pouco coletada, uma planta cultivada ou um erro de identificação. Rejeitar por falta de UF contrariaria a regra de que falta de informação não rejeita.

**Consequências.** A marca diz se a UF e o município confirmam o ponto. Só contam os valores publicados: a UF preenchida pelo próprio ponto confirmaria a si mesma. Regra X4.

## 6. Cópias em coleções zoológicas

**Evidência.** Animais com a mesma instituição, coleção e tombo:

| Situação | Grupos |
| --- | ---: |
| Conjuntos diferentes, mesmo nome | 33.282 |
| Conjuntos diferentes, nomes diferentes | 516 |
| Mesmo conjunto | 4.592 |

No primeiro caso, o ano é sempre igual e o coletor só difere em 48 pares. Quase todos vêm de duas coleções publicadas em dois conjuntos: himenópteros da UFPR (28.698) e hemípteros da Unicamp (4.589). No segundo, 502 pares juntam aves e mamíferos da Unisinos com o mesmo número.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** sim, com nome igual | 0,99 |
| Não, só herbários | 0,01 |
| Sim, sem exigir o nome | 0,00 |

**Motivo.** São mais de 33 mil espécimes contados duas vezes. O nome igual evita ligar espécimes diferentes.

**Consequências.** Tombo repetido no mesmo conjunto não indica cópia, porque pode ser um lote. Coletas numeradas e propagação continuam só para herbários. Regra X5.

## Deduções das regras acima

Não foram perguntas separadas. Foram apresentadas no resumo final e aprovadas pelo responsável.

| Caso | Tratamento | De onde vem |
| --- | --- | --- |
| Chave da redundância | A do IBGE 2025. O nome é o aceito ou válido ou, sem ele, o publicado sem autoria. Sem um dos campos, o registro não é avaliado | IBGE 2025, p. 70 |
| Registro rejeitado | Não entra em grupo redundante nem é o principal | Decisão 3 |
| Ordem dos testes | O do mar roda antes da propagação e de novo nos valores propagados. Ponto discrepante e redundância rodam no fim | Regras P1 e P6 |
| Espécies avaliadas no ponto discrepante | Mais de 7 registros e pelo menos 7 pontos distintos aprovados. Cópias contam uma vez | CoordinateCleaner, `outliers` |
| `basisOfRecord` | Grafia padronizada. `FossilSpecimen` é fora de escopo. Valor não reconhecido só é marcado; hoje não há nenhum | Decisão sobre os [testes](https://github.com/edalcin/BiodiversidadeDB/issues/143) |
| `occurrenceStatus` | `DETECTED` e variações de `present` viram `present`; `absent` e `NOT_DETECTED` viram `absent`, fora de escopo. Vazio (7.206.652) e `a` (1) só são marcados | A mesma |

## O que ainda falta

- **Medir** as regras juntas, com os valores já tratados pelas rotinas.
- **Montar a lista** de gêneros de plantas marinhas isentos, a começar por `Halophila` e `Ruppia`, encontrados na medição.
