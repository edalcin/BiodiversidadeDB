---
type: Reference
title: "Decisões sobre a propagação entre duplicatas"
description: "O que uma duplicata de herbário pode completar ou corrigir em outra: evidência, alternativas recusadas, motivo e consequências de cada decisão."
tags: [limpeza, duplicatas, herbario, consolidacao, propagacao, decisoes]
status: stable
---

# Decisões sobre a propagação entre duplicatas

Este documento explica **por que** as regras são assim. As regras em si, com o diagrama, estão em [O que as duplicatas completam e corrigem](./processo.md#o-que-as-duplicatas-completam-e-corrigem). As decisões foram tomadas pelo responsável em 2026-12-31, no ticket [Definir a propagação de atributos entre duplicatas](https://github.com/edalcin/BiodiversidadeDB/issues/157).

## Como ler

- As contagens vêm da [medição das coletas numeradas](./pesquisa/medicao-das-coletas-numeradas.md) ou de consultas durante a decisão, sobre a mesma base de trabalho, com os valores da RAW. Na consolidação, as três rotinas já terão tratado os dados, e os totais vão mudar.
- **Teste do valor escondido:** o valor de um herbário é escondido, e as outras amostras tentam acertá-lo. Mede concordância, não verdade: o valor escondido também pode estar errado. Salvo indicação, usa coletas com o mesmo sobrenome, número e data completa.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. Quem dá e quem recebe

**Evidência.** Concordância entre pares de herbários, por nível de confiança:

| Vínculo | Município igual | Coordenada a até 2 km |
| --- | ---: | ---: |
| Alta | 90,5% | 79,7% |
| Média | 78,9 a 100% | 75,5 a 81,5% |
| Baixa, com número | 83,3 a 100% | 73,8 a 81,2% |
| Duas divergências, já separadas pela C6 | 34 a 100% | 33 a 62% |

Os 100% são da chave 2, que já exige o mesmo município. Os registros ligados sem número ou sem coletor não entraram nesta medição.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** alta e média dão e recebem; baixa só recebe | 0,91 |
| Baixa não dá nem recebe | 0,03 |
| Todos dão e recebem | 0,06 |

**Motivo.** Uma fonte errada contamina a coleta inteira; um receptor errado afeta só um registro. Em Forzza 2843, a amostra com o ano errado, a de CEPEC, tem confiança baixa.

**Consequências.** Todo valor recebido por um registro de confiança baixa leva essa marca. A confiança média não garante a data: em 2027-01-01, a prévia levou a decidir que [data isolada não é fonte](./decisoes-validacao.md#9-forzza-2843-a-data-isolada-como-fonte). Regra P1.

## 2. Quais atributos

**Evidência.** Registros vazios que uma duplicata preencheria, no máximo: coordenada, 793.890; altitude, 684.357; hábitat, 629.764; município, 552.301; UF, 305.251; localidade, 281.552; data completa, 151.182.

| Opção | `judge` |
| --- | ---: |
| Data, UF, município, localidade, altitude e coordenada | 0,54 |
| **Adotada:** os mesmos, mais hábitat | 0,46 |
| Só os testados pelas rotinas: data, UF, município e coordenada | 0,00 |

**Motivo.** O hábitat descreve o local da coleta, não a amostra. Ser texto livre e não testado também vale para a localidade, que já estava na lista.

**Consequências.** A coordenada vai sempre com a incerteza e o datum da mesma fonte. `recordedBy`, `recordNumber` e `occurrenceID` nunca mudam. Regra P2.

## 3. Data, UF, município e altitude vazios

**Evidência.** Acerto no teste do valor escondido e registros vazios em cada situação:

| Fontes | Município | UF | Altitude |
| --- | ---: | ---: | ---: |
| Uma só | 87,8% (285.200) | 98,1% (89.081) | 88,7% (525.163) |
| Várias, todas iguais | 95,9% (224.235) | 99,0% (231.359) | 96,0% (191.679) |
| Discordam, com maioria | 80,5% (41.227) | 89,6% (10.015) | 91,3% (9.127) |
| Empate | 40,0% (72.383) | 49,4% (3.199) | 44,9% (22.165) |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** nenhuma fonte discorda, mesmo com uma só | 0,57 |
| Mais da metade concorda | 0,42 |
| Pelo menos duas concordam e nenhuma discorda | 0,01 |

**Motivo.** Segue a política de preencher só quando os dados determinam um único valor. Na maioria, um em cada cinco municípios sairia errado. Exigir duas fontes perderia mais da metade do ganho em município.

**Consequências.** Com discordância, o campo fica vazio, e os valores são guardados como sugestão. Regra P3.

## 4. Coordenada vazia

**Evidência.** Teste do valor escondido com a fonte mais precisa, em coletas sem divergência de UF:

| Fontes | Acerto a até 2 km | Erro acima de 111 km | Registros vazios |
| --- | ---: | ---: | ---: |
| Uma só | 76,4% | 6,9% | 569.042 |
| ↳ mesmo município nas duas amostras | 82,5% | não medido | 297.940 |
| ↳ município diferente | 74,8% | não medido | 45.311 |
| ↳ município ausente em um lado | 55,1% | não medido | 225.791, com os ausentes nos dois |
| Várias, a até 2 km entre si | 92,0% | 2,2% | 118.874 |
| Várias, de 2 a 10 km | 48,8% | 5,8% | 19.826 |
| Várias, a mais de 10 km | cerca de 50% | 4,8 a 28,9% | 138.412 |

| Opção | `judge` |
| --- | ---: |
| Uma fonte, ou várias a até 2 km | 0,31 |
| **Adotada:** a anterior, mas a fonte única exige o mesmo município | 0,41 |
| Só com duas ou mais fontes a até 2 km | 0,28 |

**Motivo.** Preenche cerca de 417 mil registros e deixa de fora o grupo em que quase metade das coordenadas sairia a mais de 2 km.

**Consequências.** O município precisa ter sido publicado pelas duas amostras: um município propagado viria da própria fonte, e a confirmação seria circular. Em Forzza 2843, a amostra de MBM continua sem coordenada, porque duas das fontes ficam a cerca de 2,3 km uma da outra. O responsável confirmou o limite conhecendo este caso. Regra P4.

## 5. Localidade e hábitat vazios

| Opção | `judge` |
| --- | ---: |
| **Adotada:** um texto inteiro, de uma única fonte | 0,98 |
| Só com fonte única ou textos iguais | 0,00 |
| Juntar os textos diferentes | 0,02 |

**Motivo.** Cada herbário transcreve a etiqueta à sua maneira, e textos diferentes não indicam contradição. Juntar os textos criaria um que nenhum herbário publicou.

**Consequências.** Vale a fonte de maior confiança e, no empate, o texto mais longo. Regra P5.

## 6. Corrigir um valor já preenchido

**Evidência.** Em coletas com o mesmo sobrenome, número, família e município, 35.158 registros têm data válida, mas isolada contra uma data em que dois ou mais herbários concordam, já sem os que também divergem na inicial. Em 23.708, só o dia, o mês ou o ano difere; em 709, dia e mês estão trocados; em 8.680, vários campos diferem, em anos diferentes. Quando dois ou mais herbários concordam e nenhum discorda, acertam a data escondida em 97,1% dos casos.

O herbário CEPEC tem 8.079 dessas datas, cerca de 10% dos seus registros comparáveis, o que sugere um defeito sistemático.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** valores reprovados nos testes e data isolada | 0,92 |
| Só valores reprovados nos testes | 0,07 |
| Nunca corrigir por duplicata | 0,01 |

**Motivo.** Mantém a [política de correção](https://github.com/edalcin/BiodiversidadeDB/issues/142), com candidata única e evidência independente. A novidade é aceitar outra amostra como evidência. Nenhum dos [métodos pesquisados](./pesquisa/duplicatas-de-herbario.md) corrige a data assim: a regra é nossa.

**Consequências.** Exige dois herbários de acordo e nenhuma fonte contrária. Coordenada, município e UF que passam nos testes e só divergem das duplicatas são mantidos e marcados, porque a diferença pode ser de precisão, grafia ou divisão de estados. Regras P6 e P7.

## 7. Identificações diferentes

**Evidência.** Teste do valor escondido, pelo nome aceito:

| Espécies nas outras amostras | Acerto da espécie | Registros sem espécie |
| --- | ---: | ---: |
| Uma fonte | 86,4% | 166.454 |
| Várias, todas iguais | 94,6% | 101.290 |
| Discordam, com maioria | 72,2% | 18.610 |
| Empate | 43,1% | 18.477 |

Em 189.220 coletas há duas ou mais espécies aceitas.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** espécie de consenso em campo próprio | 0,99 |
| Só marcar a divergência | 0,01 |
| A determinação mais recente substitui o nome em todas | 0,00 |

**Motivo.** Data e local são fatos da coleta. A identificação é a opinião de um taxonomista sobre uma amostra física, e um mesmo número pode reunir espécies misturadas. A data da identificação falta em mais da metade dos registros das coletas divergentes.

**Consequências.** O nome publicado nunca muda. `Alcantarea odorata` e `A. heloisae`, em Forzza 2843, são mantidas e marcadas. Regras P8 e P9.

## 8. Onde fica o valor e o rastro

| Opção | `judge` |
| --- | ---: |
| **Adotada:** no próprio campo, com rastro e marca no registro | 0,41 |
| No próprio campo, só com rastro | 0,59 |
| Em colunas separadas | 0,00 |

**Motivo.** O valor propagado é menos seguro que um preenchimento comum, porque vem de outra amostra. A marca permite excluí-lo de uma análise com um filtro simples, sem cruzar tabelas.

**Consequências.** Uma coluna a mais na base. O nome e o formato cabem ao ticket [Definir o contrato das bases geradas pelas rotinas](https://github.com/edalcin/BiodiversidadeDB/issues/147). Regra P10.

## Deduções das regras acima

Não foram perguntas separadas. Foram apresentadas no resumo final e aprovadas pelo responsável.

| Caso | Tratamento | De onde vem |
| --- | --- | --- |
| Registro que seria rejeitado | Se todos os valores que causariam a rejeição forem corrigidos, vai para a base limpa, mesmo com confiança baixa. Fora de escopo nunca é recuperado | Decisão 6 e destino de cada registro |
| Valor que serve de fonte | Só o que passou nos testes. Um valor propagado nunca é fonte de outro | Decisão 1 |
| Data parcial | É completada por uma data compatível. `2004` não discorda de `2004-03-02` | Regra C6 |
| Identificação incerta, com `cf.` ou `aff.` | Conta como sem espécie: pode receber a do consenso, mas não serve de fonte | Regra T5 |

## O que ainda falta

- **Medir** as regras juntas, com os valores já tratados pelas rotinas.
- **Informar os herbários:** o responsável pediu um relatório opcional para os curadores, já definido: [relatório para o curador](./processo.md#o-relatório-para-o-curador).
