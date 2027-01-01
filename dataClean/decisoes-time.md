---
type: Reference
title: "Decisões da rotina Time"
description: "Cada decisão sobre as regras de data, com a evidência, as alternativas recusadas, o motivo e as consequências."
tags: [limpeza, tempo, datas, decisoes]
status: stable
---

# Decisões da rotina Time

Este documento explica **por que** as regras são assim. As regras em si, com os diagramas, estão em [Regras da rotina Time](./processo.md#regras-da-rotina-time). As decisões foram tomadas pelo responsável em 2026-12-30, no ticket [Definir as regras da rotina Time](https://github.com/edalcin/BiodiversidadeDB/issues/146).

## Como ler

- As contagens vêm da [medição da base RAW](./pesquisa/medicao-da-raw.md), com 15.438.723 ocorrências, ou de consultas feitas durante a decisão, sobre a mesma cópia. Elas mostram o tamanho do problema, não o número de registros que cada regra vai alterar ou rejeitar, que ainda não foi medido.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

As regras já fixadas para todo o processo estão em [O destino de cada registro](./processo.md#o-destino-de-cada-registro) e [Quando a rotina altera um valor](./processo.md#quando-a-rotina-altera-um-valor).

## 1. Onde tratar as datas que a ingestão não converte

**Evidência.** 2.467.481 registros têm `year` e não têm `eventDate`, muitos por causa de datas sem zero à esquerda, como `1977-5-11`. Em 2.304.761, `year`, `month` e `day` formam uma data válida. Desses, 177.077 não têm `verbatimEventDate`, o que sugere que a fonte só informou os três campos.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** só na rotina Time | 0,47 |
| Só na ingestão, com nova carga | 0,00 |
| Nos dois, com issue separada para a ingestão | 0,53 |

**Motivo.** O preenchimento em Time é necessário de qualquer modo e resolve a RAW atual sem nova carga. O agente havia recomendado tratar nos dois lugares; o responsável preferiu não mexer na ingestão.

**Consequências.** Fica como limitação conhecida: uma `dateIdentified` que não converte é descartada na ingestão, sem cópia do texto. Regra D3.

## 2. Dia e mês inventados pela ingestão

**Evidência.** `1845` vira `1845-01-01`, em 296.962 registros, e `1965-11` vira `1965-11-01`. No total, 383.908 registros estão no dia 1 com `month` e sem `day`.

| Opção | `judge` |
| --- | ---: |
| Esvaziar `eventDate` | 0,02 |
| Manter a data e marcar a precisão | 0,96 |
| **Adotada:** data parcial em texto | 0,02 |

**Motivo.** Contraria o `judge`. Quem ignora a marca de precisão leria um dia que nunca existiu. A data parcial é aceita pelo Darwin Core e também serve aos registros que só têm ano e mês, sem inventar o dia 1.

**Consequências.** `eventDate` deixa de ser `TIMESTAMP` nas bases geradas, o que afeta o ticket [Definir o contrato das bases](https://github.com/edalcin/BiodiversidadeDB/issues/147). Consultas por dia precisam converter o texto. Regras D3, D10 e D11.

## 3. Os outros 1º de janeiro

**Evidência.** 80.622 registros declaram dia 1 e mês 1, e 64.499 não têm `year` para conferir. Nos declarados, o excesso em relação a um dia médio de janeiro é grande até 1900 (36.396 contra 355) e pequeno desde 2000 (15.919 contra 12.533).

| Opção | `judge` |
| --- | ---: |
| **Adotada:** só o ano, em todos | 0,86 |
| Só o ano, salvo confirmação pelo texto original | 0,09 |
| Só marcar | 0,00 |
| Rejeitar | 0,05 |

**Motivo.** Segue o IBGE 2025 e trata os dois grupos do mesmo modo. A exceção pelo texto original salvaria só cerca de 1.350 registros.

**Consequências.** Até cerca de 28 mil datas reais perdem dia e mês, recuperáveis pelo rastro, e com isso o Nível 1 do IBGE. É uma exceção à regra de que valor suspeito rejeita. Regra D10.

## 4. Datas típicas de campo vazio

**Evidência.** `1899-12-30` e `1899-12-31` somam 4.744 registros, 98% de `mzusp_carcinologia_01`. `1700-01-01` soma 5.793, quase todos do herbário de Philip Barker Webb, cujas outras datas vão de 1764 a 1899.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** esvaziar só as três | 0,99 |
| Esvaziar também todo primeiro dia de século e `1970-01-01` | 0,01 |
| Rejeitar as três | 0,00 |

**Motivo.** Só com o ano, essas datas afirmariam 1899 ou 1700, que são falsos. É o mesmo tratamento da coordenada 0,0. As de 1800, 1900, 2000 e 1970 aparecem em dezenas de conjuntos, em geral em proporção parecida com a dos anos vizinhos.

**Consequências.** Parte dos 2.651 registros de `1900-01-01` pode ficar com um ano falso, porque há um excesso nesse ano. A marca "primeiro dia de século" permite filtrá-los. Regras D2 e D10.

## 5. Datas impossíveis

**Evidência.** 998 registros com ano de 1 a 1499, 461 com data futura, 956 com dia que não existe e cerca de 300 com mês ou dia fora do intervalo, sem confirmação.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** rejeitar todas | 0,96 |
| Aproveitar a parte válida | 0,04 |
| Esvaziar todas | 0,00 |

**Motivo.** É a regra geral. Em `1984-11-31`, o erro pode estar no dia ou no mês, e um curador pode recuperar a data pela etiqueta.

**Consequências.** Os cerca de 1.576 registros com o ano no campo do mês ou do dia são corrigidos antes, porque `eventDate` confirma. Regras D12, D13 e D14.

## 6. Data só no texto original, com ano de 4 dígitos

**Evidência.** 95.079 registros. Nos formatos ambíguos, como `5/1/1969`, a ordem está provada pelo próprio conjunto em 13.735 casos: 8.105 em dia/mês e 5.630 em mês/dia.

| Opção | `judge` |
| --- | ---: |
| Só leitura inequívoca | 0,70 |
| **Adotada:** inequívoca, mais a ordem do conjunto | 0,30 |
| Supor dia/mês | 0,00 |
| Não preencher | 0,00 |

**Motivo.** Contraria o `judge`, que não recebeu essa contagem. Supor dia/mês erraria os 5.630 registros que usam a outra ordem.

**Consequências.** Amplia a [política de correção](./processo.md#quando-a-rotina-altera-um-valor): as outras datas do conjunto passam a valer como evidência, só para a ordem de dia e mês. O mínimo de 20 provas é um valor próprio. Regra D5.

## 7. Ano de 2 dígitos

**Evidência.** 247.484 registros, 238.732 do `inpa_herbario`. Nesse conjunto a ordem dia/mês está provada, mas falta o século: dos 8.705 registros com ano completo, 257 são anteriores a 1900.

| Opção | `judge` |
| --- | ---: |
| Só marcar | 0,05 |
| **Adotada:** lista revisada por conjunto | 0,95 |
| Supor o século | 0,00 |

**Motivo.** Supor o século é estimar. Um só conjunto, o `inpa_herbario`, concentra 96% dos casos.

**Consequências.** Um conjunto só entra quando os próprios dados publicados sustentam o século, com revisão do responsável. O projeto não consulta as coleções. Regra D6.

**Evidência posterior (2026-12-31).** As [coletas numeradas](./pesquisa/medicao-das-coletas-numeradas.md#inpa-coletor-trocado-e-século-da-data) mostram o século em 105.105 registros do INPA que têm duplicata em outro herbário. De 15 a 99, quase todos são do século XX; de 00 a 14, 99,3% são do século XXI.

**Decisão sobre o `inpa_herbario` (2026-12-31).** O conjunto entra na lista: finais 00 a 14 viram 20xx, e 15 a 99 viram 19xx, com a marca "século deduzido".

| Opção | `judge` |
| --- | ---: |
| **Adotada:** preencher as 238.732 datas pelo corte | 0,68 |
| Preencher só as 105.105 com duplicata | 0,17 |
| Não preencher | 0,15 |

- **Motivo.** O corte acerta 99,9% dos casos conferidos; nos finais 00 a 14, 99,3%.
- **Risco.** As outras 133.627 datas não têm duplicata para conferir. Parte pode ser do século XIX, como 257 dos registros com ano completo. A marca permite filtrar ou desfazer.
- **Validade.** O corte vale para a versão medida. Uma versão nova, com coletas de 2015 em diante, exige medir de novo.

## 8. Período de coleta

**Evidência.** Cerca de 68 mil registros trazem um período no texto original. Em cerca de 58 mil, a data disponível é só um ponto dele, em geral o início. Cerca de 7,7 mil não têm outra data.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** intervalo ISO, início/fim | 0,97 |
| Só o início | 0,02 |
| Só marcar | 0,01 |

**Motivo.** É o único formato que não afirma um dia falso, e o Darwin Core o aceita.

**Consequências.** Um período que cruza anos fica sem `year` e `month`. O ticket [Definir os níveis de qualidade](https://github.com/edalcin/BiodiversidadeDB/issues/148) precisa dizer como avaliá-lo. Regra D8.

## 9. Identificação anterior à coleta

**Evidência.** Em 22.181 registros sem correção possível, o ano da identificação é anterior ao da coleta. Em 9.841 a identificação cai em 1905, e 9.782 desses são da coleção `esa`. Os outros 12.340 estão em 273 conjuntos.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** rejeitar | 0,99 |
| Só marcar | 0,00 |
| Esvaziar `dateIdentified` | 0,01 |

**Motivo.** A incoerência prova que há um erro, e ele pode estar na data de coleta.

**Consequências.** Cerca de 9,8 mil registros da `esa` são rejeitados por um defeito em campo secundário. O relatório por conjunto deve mostrar isso. As 3.921 identificações de 1905 que a conta da planilha explica são corrigidas. Regra D15.

## 10. Dia 1 que não dá para conferir

**Evidência.** 218.233 registros têm só `eventDate`, no dia 1 de um mês que não é janeiro, contra 57.306 em um dia médio. Cerca de três em cada quatro parecem inventados.

| Opção | `judge` |
| --- | ---: |
| Manter e marcar | 0,16 |
| **Adotada:** ficar só com ano e mês | 0,84 |
| Ignorar | 0,00 |

**Motivo.** Na maioria dos casos o dia é falso. Ano e mês ficam, e são o que o IBGE exige para o Nível 1.

**Consequências.** Cerca de 57 mil datas reais perdem o dia, recuperável pelo rastro. O dia é mantido quando o texto original o confirma. Regra D11.

## Deduções das regras acima

Não foram perguntas separadas. Foram apresentadas no resumo final e aprovadas pelo responsável.

| Caso | Tratamento | De onde vem |
| --- | --- | --- |
| Sem data nenhuma | Marca, sem rejeitar | Regra geral do processo |
| Zero em ano, mês ou dia, e texto como `S.D.` | Vira vazio | Ausência declarada, como em Taxonomy e Space |
| `eventDate` sem `year` | Preenche `year`, `month` e `day` com o que restar da data | Política de correção |
| `eventDate` diferente de `year`, `month` e `day` | Período não é conflito. O texto original confirma um lado, ou o registro é rejeitado | Política de correção e decisão 8 |
| `eventDate` de 1905 por erro de planilha | Corrige: a conta confere com `year` nos 180 casos | Política de correção |
| Número de planilha no texto original | Converte e preenche | Política de correção; IBGE 2022, p. 30 |
| Limite da data futura | Data da carga da RAW | Resultado repetível |
| Coleta entre 1500 e 1899 | Válida, sem marca | Ticket [Distribuir os testes](https://github.com/edalcin/BiodiversidadeDB/issues/143) |
| `dateIdentified` | Mesmos tratamentos de `eventDate` | Decisões 3, 4 e 5 |

## O que ainda falta

- **Medir** quantos registros cada regra altera e rejeita.
- **Montar as listas:** textos de ausência e séculos por conjunto, que já tem o `inpa_herbario`. Como são feitas: [Decisões sobre as listas](./decisoes-listas.md).
- **Estimar o tamanho do rastro.** D3, D4, D10, D11 e D16 alteram milhões de registros. O ticket [Definir o contrato das bases](https://github.com/edalcin/BiodiversidadeDB/issues/147) precisa considerar esse volume.

## Fontes

- Ribeiro, B. R. et al. (2022). bdc: A toolkit for standardizing, integrating and cleaning biodiversity data. *Methods in Ecology and Evolution*, 13, 1421–1428. <https://doi.org/10.1111/2041-210X.13868>. Detalhe das funções em [Testes do bdc e do CoordinateCleaner](./pesquisa/testes-bdc-coordinatecleaner.md).
- IBGE (2022 e 2025). *Avaliação dos dados sobre a biodiversidade brasileira*. Critérios em [Critérios do IBGE e estrutura de Veiga 2017](./pesquisa/criterios-ibge-e-veiga.md).
