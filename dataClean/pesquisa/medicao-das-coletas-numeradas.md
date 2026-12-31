---
type: Research
title: "Coletas numeradas na base RAW"
description: "Quantas coletas numeradas a base RAW tem, com que segurança cada chave as reconhece, o que se repete entre conjuntos e quanto as duplicatas podem completar."
tags: [qualidade-de-dados, duplicatas, herbario, medicao, duckdb, ocorrencias]
---

# Coletas numeradas na base RAW

Medição da [issue 154](https://github.com/edalcin/BiodiversidadeDB/issues/154), feita em 2026-12-31. **Não decide quais regras o projeto adota**: isso cabe a [como reconhecer uma coleta numerada](https://github.com/edalcin/BiodiversidadeDB/issues/155) e a [o que propagar](https://github.com/edalcin/BiodiversidadeDB/issues/157). Os métodos comparados estão em [Métodos de reconhecimento de duplicatas de herbário](./duplicatas-de-herbario.md).

## O que mais importa para as decisões

1. **Cerca de 1,27 milhão de coletas têm amostras em dois ou mais herbários**, com 3,84 milhões de registros, pela chave sobrenome, número e data completa.
2. **A data é a melhor proteção contra homônimos.** Com ela, 2,4% dos grupos reúnem coletores de iniciais diferentes. Sem ela, só com a família, são 10,2%.
3. **Família ou UF diferente raramente indica homônimo.** Nas amostras lidas, a causa comum é classificação (`Cordiaceae` e `Boraginaceae`), divisão de estados (GO e TO, MT e MS) ou erro.
4. **O INPA publica `Mike Hopkins` como coletor de todos os registros.** São 249.919. Mesmo assim, 105.145 podem ser ligados a uma coleta por número, data e família, e a ligação também revela o século da data.
5. **A mesma exsicata aparece em dois conjuntos** em pelo menos 647 mil registros. O maior caso é o herbário UB, publicado como `hub` e `ub_herbario`.
6. **Sem número, a espécie é indispensável.** Coletor, data e espécie acertam a coleta em 95,7% dos testes. Com a família no lugar da espécie, só em 83,9%.
7. **O ganho é grande, mas a coordenada diverge.** 793.890 registros poderiam receber coordenada, porém em 23% dos grupos com duas ou mais fontes os pontos ficam a mais de 10 km.

## Como foi medido

- **Registros:** 10.462.472, de 839 conjuntos. São plantas, fungos, cromistas, protistas e algas, mais os registros sem reino, ou com outro reino, de conjuntos em que mais da metade é desses grupos.
- **Leitura em cópia.** O sha256 da RAW era o mesmo antes e depois (`6153cd34…22c62f6`).
- **Coletor:** último sobrenome da primeira pessoa, sem acento. `Filho`, `Neto` e `Júnior` são ignorados. Textos como `s.col.` e `REFLORA provisional entry` contam como ausentes.
- **Número:** `recordNumber` sem pontuação e sem as letras iniciais. `PSACF1580` vira `1580`, e `16692 A` vira `16692A`. `s.n.` conta como ausente. Na falta dele, usa `fieldNumber` ou o número escrito junto do primeiro coletor em `recordedBy`.
- **Data completa:** exige ano, mês e dia. O 1º de janeiro conta só como ano, porque a ingestão o cria.
- **Família:** nomes antigos foram equiparados, como `Leguminosae` e `Fabaceae`. **Espécie:** duas primeiras palavras do nome, trocadas pelo nome aceito quando há um só.

## O que os registros têm

| Situação | Registros |
| --- | ---: |
| Coletor, número e data completa | 7.240.307 |
| Coletor e número, só com o ano | 661.350 |
| Coletor e número, sem ano | 424.735 |
| Coletor, sem número | 1.548.885 |
| Número, sem coletor (79% do INPA) | 309.891 |
| Sem coletor e sem número | 277.346 |

O número está em `fieldNumber`, e não em `recordNumber`, em vários herbários estrangeiros, como P e S: 199.817 registros. No Naturalis, `recordNumber` traz também o coletor, como `Riedel, L 484`.

## Chaves comparadas

Só grupos com registros de dois ou mais conjuntos. As divergências são a porcentagem dos grupos com dois ou mais valores no campo. "Inicial" é a primeira inicial do coletor, o melhor sinal de homônimo.

| Chave | Grupos | Registros | Família | UF | Data | Inicial |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| **Sobrenome, número e data** | 1.398.205 | 4.105.436 | 4,0% | 2,5% | – | 2,4% |
| ↳ número com as letras iniciais | 1.382.488 | 4.007.466 | 3,9% | 2,4% | – | 2,3% |
| ↳ só os algarismos | 1.397.131 | 4.121.373 | 4,2% | 2,5% | – | 2,4% |
| ↳ mais inicial | 1.369.839 | 4.000.008 | 3,8% | 2,3% | – | – |
| ↳ mais família | 1.371.761 | 4.002.456 | – | 2,3% | – | 2,2% |
| ↳ mais município | 1.121.596 | 2.894.805 | 3,4% | 0,7% | – | 1,6% |
| Sobrenome, número e ano | 1.569.088 | 4.920.266 | 13,5% | 11,7% | 14,7% | 11,1% |
| Sobrenome e número | 1.445.977 | 6.250.483 | 29,9% | 26,8% | 33,0% | 24,6% |
| Sobrenome, algarismos e família (ParseGBIF) | 1.609.887 | 5.163.466 | – | 11,1% | 15,5% | 10,3% |
| Família, sobrenome, número e município (plantR 1) | 1.229.285 | 3.230.149 | – | 0,7% | 6,3% | 1,9% |
| Família, ano, número e município (plantR 2) | 1.207.956 | 3.179.787 | – | 0,7% | 4,7% | 3,5% |
| Espécie, sobrenome, número e ano (plantR 3) | 1.221.316 | 3.543.587 | 2,0% | 2,6% | 4,8% | 2,5% |
| Ano, sobrenome, número e município (plantR 4) | 1.207.481 | 3.167.419 | 4,0% | 0,7% | 4,5% | 1,9% |
| Número, data e família, sem coletor | 1.402.139 | 4.128.650 | – | 2,8% | – | 4,1% |

- **As letras do número pesam pouco.** Tirar as iniciais acrescenta cerca de 98 mil registros sem aumentar a divergência.
- **Exigir o município** reduz a divergência de UF, mas perde 29% dos registros, em parte por falta do campo.
- O [resultado preliminar](./medicao-da-raw.md#redundância) de 12% de famílias diferentes caiu para 4,0% depois de equiparar os nomes antigos.

### Chaves combinadas

Unir registros que coincidem em qualquer chave, como faz o plantR, reúne mais e arrisca mais.

| Conjunto de chaves | Grupos | Registros | Dependem de ligação indireta | Sobrenomes diferentes |
| --- | ---: | ---: | ---: | ---: |
| As quatro do plantR | 1.513.958 | 4.549.854 | 99.787 | 61.626 |
| Sobrenome, número e data, mais as quatro do plantR | 1.556.540 | 4.784.390 | 88.666 | 61.822 |
| Sobrenome, número e data, mais plantR 1 e 3 | 1.541.897 | 4.674.777 | 67.921 | 0 |

"Ligação indireta": nenhuma chave, sozinha, cobre o grupo inteiro. A terceira combinação mantém 98% dos registros da segunda e nunca mistura sobrenomes.

## Homônimos

Entre os 1.398.205 grupos por sobrenome, número e data:

| Situação | Grupos | % |
| --- | ---: | ---: |
| Sem divergência conhecida de família, UF ou inicial | 1.284.902 | 91,9 |
| Só a família diverge | 50.286 | 3,6 |
| Só a UF diverge | 28.228 | 2,0 |
| Só a inicial diverge | 28.643 | 2,0 |
| **Inicial e também família ou UF divergem: homônimo provável** | 4.393 | 0,3 |
| Família e UF divergem, com a mesma inicial | 1.753 | 0,1 |

- **Exemplos de homônimo:** `L. N. Silva` e `R. R. Silva`, número 72, em 2001-11-02, na Bahia e em Mato Grosso do Sul.
- **Concentração:** `Silva` tem o maior número de grupos com família e UF divergentes, 625, seguido de `Santos`, 229. Números baixos são os mais expostos.
- **A inicial também erra.** `Aparecida da Silva, M` e `Silva, M.A.` são a mesma pessoa. Por isso ela serve de alerta, não de prova.
- **Coletor institucional:** `Biodiversidade` aparece como sobrenome em 3.207 grupos.

## A mesma exsicata em mais de um conjunto

Mesmo herbário, mesmo tombo ou código de barras e mesmo sobrenome, em conjuntos diferentes: **647.382 registros**. O número também coincide na maioria.

| Herbário | Conjuntos | Pares com mesmo coletor | Também com mesmo número |
| --- | --- | ---: | ---: |
| UB | `hub` e `ub_herbario` | 226.738 | 207.591 |
| R | `r_herbario` e `r_herbarium` | 40.361 | 29.488 |
| UFACPZ | `ufac` e `ufacpz` | 24.103 | 22.575 |
| R, algas | `R-Algae` e `herbarior_algae` | 15.365 | 303 |
| HJ | `hj_herbario` e `hj_herbarium` | 11.564 | 11.525 |
| R, briófitas | `mnrj_herbarior_briophyta` e `r-criptogamos` | 5.284 | 2.636 |
| R, fungos | `R-Fungi` e `herbarior_fungi` | 4.566 | 2.441 |

- `ub_herbario` tem 225.701 registros: praticamente todo ele se repete em `hub`.
- São pares, não registros: um tombo pode coincidir com mais de um. Nas algas do R há 15.365 pares para cerca de 3.400 registros em cada conjunto.
- **Tropicos Specimens Non-MO** (72.506 registros) descreve amostras de outros herbários, sem o tombo deles. Só se reconhece a repetição por herbário, coletor e número. Nesse critério, 4.517 coletas repetem o NY em dois conjuntos.
- **Duplicatas reais no mesmo conjunto existem:** 150.651 coletas têm duas ou mais amostras no mesmo herbário e conjunto, com 352.837 registros. RB, NY e K são os maiores. Excluir pares do mesmo conjunto perderia esses casos.

### Quantos herbários por coleta

| Herbários | Coletas | Registros |
| ---: | ---: | ---: |
| 2 | 730.109 | 1.551.055 |
| 3 | 285.715 | 914.152 |
| 4 | 128.715 | 553.994 |
| 5 | 63.464 | 344.845 |
| 6 | 31.899 | 210.043 |
| 7 | 15.460 | 119.148 |
| 8 ou mais | 14.422 | 147.641 |

Total: 1.269.784 coletas e 3.840.878 registros. É um número melhor que o de grupos por conjunto, porque não conta a exsicata publicada duas vezes.

## Registros sem número

O teste esconde o número de registros que o têm e verifica se as outras evidências levam à mesma coleta, em outro herbário. "Acerto" vale para os casos em que só há um número possível.

| Evidência | Acerto | Sem número, ligados a uma só coleta | A mais de uma |
| --- | ---: | ---: | ---: |
| Coletor, data e espécie | 95,7% | 110.755 | 16.066 |
| Coletor, data, município e espécie | 95,6% | 61.148 | 6.825 |
| Coletor, data, coordenada (cerca de 1 km) e espécie | 96,7% | 14.438 | 1.318 |
| Data, coordenada (cerca de 1 km) e espécie, sem coletor | 96,2% | 15.446 | 1.564 |
| Data, município e espécie, sem coletor | 94,7% | 67.362 | 9.033 |
| Coletor, data e família | 83,9% | 105.219 | 96.468 |
| Coletor, data, município e família | 82,3% | 64.583 | 48.572 |

- **O acerto real deve ser menor.** O teste usa registros que têm número. Um registro `s.n.` pode ser uma coleta que nunca foi numerada.
- De 1.548.885 registros com coletor e sem número, cerca de 7% se ligam a uma única coleta pela evidência de maior alcance. `jpb`, com 64.012 registros, não publica número algum.

## INPA: coletor trocado e século da data

- `recordedBy` traz `Mike Hopkins` em 249.919 dos 249.920 registros. O [GBIF mostra o mesmo](https://api.gbif.org/v1/occurrence/search?institutionCode=INPA&collectionCode=INPA-Herbario&limit=0&facet=recordedBy&facetLimit=5), consultado em 2026-12-31: o defeito é da publicação, não da nossa ingestão. É provável que seja o curador, e não o coletor. **Usado como está, junta coletas sem relação.**
- As datas têm ano de dois dígitos, como `25/03/58`, e por isso ficam sem `eventDate`.
- Por número, dia, mês, final do ano e família, 113.035 dos 233.498 registros elegíveis coincidem com outro herbário. Em **105.145**, com um só sobrenome, como `Prance` em 15.501.
- **Coincidência por acaso é rara.** Com o dia trocado de propósito, só 1.007 registros encontram par, menos de 1% do total acima.
- **O século aparece no outro herbário**, em 105.105 registros:

| Final do ano | Século XIX | Século XX | Século XXI |
| --- | ---: | ---: | ---: |
| 00 a 14 | 0 | 97 | 13.718 |
| 15 a 99 | 8 | 91.282 | 0 |

Nenhum final de 15 em diante é do século XXI. O corte em 15 acerta 99,9% dos casos conferidos. É evidência para a [regra D6](../processo.md#catálogo-de-regras-de-time).

## Datas dentro da mesma coleta

Grupos com a mesma família, sobrenome, número e município, em dois ou mais conjuntos: 1.229.285.

| Situação | Grupos |
| --- | ---: |
| Mesma data completa em todos | 991.484 |
| Uma só data completa, ausente em algum registro | 133.253 |
| Nenhum com data completa | 33.795 |
| **Datas diferentes** | 70.753 |

A data completa poderia ser preenchida em **151.182** registros. Entre os 68.523 grupos com exatamente duas datas:

| Diferença | Grupos |
| --- | ---: |
| Só o mês | 20.039 |
| Mais de um campo, em anos diferentes | 16.700 |
| Só o ano | 10.215 |
| 2 a 7 dias | 6.224 |
| 1 dia | 5.383 |
| Mais de 7 dias, no mesmo mês | 4.294 |
| Mais de um campo, no mesmo ano | 4.096 |
| Dia e mês trocados | 1.464 |
| Exatamente 100 anos | 108 |

Um único campo diferente sugere erro de digitação ou de leitura da etiqueta. Exigir a data igual perde esses grupos, como a amostra de CEPEC em Forzza 2843.

## O que poderia ser propagado

Base: 1.186.509 coletas em dois ou mais herbários, com 3.538.302 registros, **sem divergência de família nem de UF**.

| Atributo | Sem o valor | Uma duplicata tem |
| --- | ---: | ---: |
| Coordenada | 1.710.930 | 793.890 |
| Determinador | 1.128.992 | 787.167 |
| Altitude | 2.598.927 | 684.357 |
| Hábitat | 3.246.381 | 629.764 |
| Município | 746.181 | 552.301 |
| Incerteza da coordenada | 3.421.024 | 343.196 |
| UF | 317.872 | 305.251 |
| Localidade | 341.770 | 281.552 |
| Espécie | 426.025 | 255.896 |
| Família | 13.410 | 11.773 |

**Concordância**, nos grupos com valores de dois ou mais herbários:

| Atributo | Grupos | Concordam |
| --- | ---: | ---: |
| Município, com grafia igual | 972.565 | 87,6% |
| Espécie, pelo nome aceito | 1.010.152 | 83,2% |
| Altitude mínima | 265.632 | 88,4% |
| Coordenada, a até 200 m | 553.117 | 60,9% |
| Coordenada, a até 2 km | 553.117 | 73,4% |

- **Distância maior entre as coordenadas do grupo:** mais de 10 km em 22,6% e mais de 111 km em 9,6%.
- Dos 793.890 registros sem coordenada, 536.146 têm só um herbário como fonte, sem como conferir. Em 107.120, as fontes concordam a até 2 km. Em 132.254, divergem em 10 km ou mais.
- A diferença de município pode ser só de grafia.

## Forzza 2843

Com sobrenome, número e data, mais as chaves plantR 1 e 3, **as sete amostras com número ficam em um só grupo**, inclusive K000976359 (dia e mês trocados), MO (só o ano) e CEPEC (ano errado). A do RB, sem número, liga-se por coletor, data, município e espécie à amostra do SP, com um único número possível. Nenhum dos métodos pesquisados reunia as oito.

## O que levar para as decisões

Insumos, não escolhas feitas.

Para [como reconhecer uma coleta numerada](https://github.com/edalcin/BiodiversidadeDB/issues/155):

- Sobrenome, número e data como chave principal; família com município, ou espécie com ano, para aceitar data ausente ou errada.
- Coletor institucional ou fixo precisa de tratamento próprio, com o INPA como primeiro caso.
- Divergência de família ou UF, sozinha, não deve separar um grupo. A da inicial junto com outra, sim.
- Ligar registro sem número só com a espécie, e só quando houver uma coleta possível.
- Reconhecer antes a exsicata publicada duas vezes, por herbário e tombo.

Para [o que propagar](https://github.com/edalcin/BiodiversidadeDB/issues/157):

- Coordenada pede regra para fontes divergentes. A maior parte do ganho vem de uma só fonte.
- UF e município têm ganho alto. O município concorda em 87,6% dos grupos.

## Limites da medição

- **Sobrenome não é pessoa.** Não foi usado dicionário de coletores. Grafias diferentes, como `Dusén` e `Dusen`, coincidem, mas erros de digitação não.
- **Coletor principal** é o primeiro do texto. Se um herbário inverte a ordem, a amostra fica fora do grupo.
- **Não há gabarito.** Homônimos foram estimados por divergência e por leitura de 36 grupos. Nenhuma amostra foi conferida por especialista.
- **Valores da RAW.** Na consolidação, as três rotinas já terão tratado datas, UF e nomes, e os totais vão mudar.
- **Animais ficaram fora.** 487.194 registros de `Animalia` têm `recordNumber`, mas a duplicata de herbário não se aplica a eles do mesmo modo.
- **Herbário** foi deduzido de `collectionCode` e `institutionCode`. Códigos genéricos, como `Botany`, foram trocados pelo da instituição.
