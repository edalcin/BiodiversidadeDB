---
type: Research
title: "Problemas da base RAW por dimensão"
description: "Quantas ocorrências da base RAW têm cada problema de taxonomia, espaço e tempo que as referências testam, com valores reais de exemplo."
tags: [qualidade-de-dados, ocorrencias, medicao, duckdb]
---

# Problemas da base RAW por dimensão

Medição da issue [#141](https://github.com/edalcin/BiodiversidadeDB/issues/141), parte do mapa [#137](https://github.com/edalcin/BiodiversidadeDB/issues/137), feita em 2026-12-30. **Não decide quais regras o projeto adota.**

## Como ler

- Total: **15.438.723** ocorrências, em 2.148 conjuntos de dados. Todo percentual usa esse total, salvo indicação.
- As contagens **se sobrepõem**: um registro pode ter vários problemas. Não some as linhas.
- "Conjuntos" é o número de conjuntos de dados com pelo menos um caso. Quando um só conjunto concentra o problema, ele é citado com a sua parte.
- A leitura foi feita numa cópia. O sha256 da RAW era o mesmo antes e depois (`6153cd34…22c62f6`).
- As regras seguem os [testes do bdc e do CoordinateCleaner](./testes-bdc-coordinatecleaner.md) e os [critérios do IBGE](./criterios-ibge-e-veiga.md). Onde a medição se afasta da fonte, está dito em [Limites da medição](#limites-da-medição).

## O que mais importa para as decisões

1. **Falta de informação supera erro.** Sem coordenada: 57,5%. Sem nome de espécie: 22,8%. Sem data nem ano: 13,2%. Pela regra do mapa, nada disso rejeita.
2. **Quase todo o `year` sem `eventDate` é recuperável.** Dos 2.467.481 registros, 2.304.761 (93%) têm ano, mês e dia válidos.
3. **A ingestão cria dias e meses que a fonte não informou.** `1845` vira `1845-01-01`, e `1965-11` vira `1965-11-01` ([`transform.go`](../../internal/ingest/transform.go), linhas 18 a 20). São 296.496 registros em 1º de janeiro só com `year`, e 383.908 no dia 1 sem `day`. Testar 1º de janeiro em `eventDate` sem olhar `month` e `day` mistura isso com datas declaradas.
4. **Muita coordenada "errada" tem uma única correção possível.** 60.288 registros voltam à UF declarada com uma, e só uma, troca de sinal ou de eixo.
5. **Os testes de suspeita atingem muito mais registros que os de erro.** Coordenada frequente em local improvável: 759.143. Sede municipal: 364.541. Fora do intervalo válido: 26.846.
6. **A referência de nomes cobre bem a base.** Entre os registros com nome de espécie, 90,5% têm destino claro em `taxon`: 9.716.151 são aceitos e 1.064.061 são sinônimos com um só aceito. Dos 1.084.797 não encontrados, 312.244 são de fora do Brasil ou não têm país reconhecido como Brasil.
7. **Vários problemas vêm de poucos conjuntos.** Corrigir na fonte pode valer mais que criar regra. Exemplos: `mzusp_ornitologia_01` tem 71% das coordenadas 0,0, e `inpa_herbario` tem 96% das datas com ano de dois dígitos.

## Triagem

| Problema | Registros | % | Observação |
| --- | ---: | ---: | --- |
| `basisOfRecord` ausente | 0 | 0 | |
| `basisOfRecord` com outra grafia | 480.873 | 3,1 | `preservedSpecimen`, `Preservedspecimen`, `PreservedSPecimen`, `humanObservation` |
| `FossilSpecimen` | 62 | < 0,01 | O IBGE exclui fósseis |
| `occurrenceStatus` ausente | 7.206.652 | 46,7 | |
| `occurrenceStatus` indica ausência | 77 | < 0,01 | `absent`, `NOT_DETECTED`, `ABSENT`. Há ainda um `a`, de sentido incerto |
| Planta ou fungo em conjunto zoológico, ou animal em conjunto botânico | 206 | < 0,01 | Pelo menos 95% do conjunto no outro grupo. Parte é homônimo: *Pertusius*, um animal, aparece como fungo |

## Taxonomy

### Nome

| Problema | Registros | % | Conjuntos | Exemplos |
| --- | ---: | ---: | ---: | --- |
| `scientificName` ausente | 609.250 | 3,95 | 334 | |
| ↳ montável com `genus` e `specificEpithet` | 185.827 | 1,20 | 72 | `Psorophora` + `ferox`; `Aedes` + `aegypti` |
| ↳ sem gênero nem família | 165.977 | 1,08 | 238 | |
| Sem espécie, incluídos os sem nome | 3.520.438 | 22,80 | 1.677 | `Ichneumonidae`, `Mammalia`, `Astyanax sp.` |
| Termo de identificação indeterminada (`sp.`, `indet.`) | 315.960 | 2,05 | 343 | `Indeterminada`, `Trigona sp.` |
| Termo de incerteza (`cf.`, `aff.`, `gr.`, `?`) | 116.096 | 0,75 | 297 | `Rhinella gr. granulosa`, `Lathyrus cf. linearifolius` |
| ↳ com espécie indicada | 106.701 | 0,69 | 273 | |
| `ssp.`, que o bdc trata como incerteza | 22.535 | 0,15 | 112 | `Fuchsia regia ssp. serrae P.E.Berry` |
| Família antes do nome | 103.023 | 0,67 | 8 | `Pipridae Chiroxiphia caudata` (`mzusp_ornitologia_01`, 78%) |
| Começa com minúscula | 93.781 | 0,61 | 420 | `carbo` (só o epíteto), `mycotretus scitulus` |
| Espaços sobrando | 56.711 | 0,37 | 159 | `Hypostomus  ancistroides` |
| Híbrido | 2.731 | 0,02 | 203 | `Citrus ×limon`, `Rhinella crucifer x ornata` |
| Codificação corrompida | 947 | < 0,01 | 25 | `MÃ¼ll.Arg.` (`mnrj-echino`, 89%) |

### Coerência entre campos

| Problema | Registros | % | Conjuntos | Exemplos |
| --- | ---: | ---: | ---: | --- |
| `genus` difere do gênero em `scientificName` | 417.731 | 2,71 | 1.043 | `Ocotea pulchella` com `genus` = `Mespilodaphne`. Parte é a fonte publicando o nome aceito em `genus` |
| `specificEpithet` difere | 91.383 | 0,59 | 343 | `Artibeus jamaicensis` com `planirostris` |
| `specificEpithet` repete o gênero | 129.718 | 0,84 | 497 | `Miconia` + `Miconia` (`jbrj_rb`, 76%). `Ameiva ameiva` é legítimo |
| Família difere da referência | 507.004 | 3,28 | 1.080 | `Gonatodes humeralis` em `Gekkonidae`. Inclui mudança de classificação |
| Reino conflita com a referência | 88 | < 0,01 | 11 | `Ficus paraensis` em `Animalia` |

### Reino, família e nível

| Problema | Registros | % | Conjuntos | Exemplos |
| --- | ---: | ---: | ---: | --- |
| `kingdom` ausente | 244.802 | 1,59 | 218 | |
| `kingdom` com grafia errada | 308.231 | 2,00 | 17 | `Animallia` (307.993) |
| `kingdom` inválido | 109.307 | 0,71 | 35 | `Lixo ou Problemáticos`, `Cerambycidae`, `-48` |
| ↳ texto de importação | 95.975 | 0,62 | 9 | `01 - 00001 - 05000_2016-5-20_14:41` (`mzusp_herpetologia_lizards_01`, 84%) |
| `kingdom` em desuso | 51.729 | 0,34 | 60 | `Protista`, `Metazoa`, `Monera` |
| `family` ausente | 395.590 | 2,56 | 969 | |
| `family` sem terminação `-aceae` ou `-idae` | 441.288 | 2,86 | 374 | `Leguminosae-pap`, `Umbelliferae`, `INDETERMINADA`, `Diaporthales` |
| `family` toda em maiúsculas | 2.576.903 | 16,69 | 124 | `POACEAE` |
| `taxonRank` ausente | 7.225.035 | 46,80 | 382 | |
| `taxonRank` com codificação corrompida | 81.486 | 0,53 | 6 | `EspÈcie` (`fiocruz_colfleb`, 90%) |
| `taxonRank` diz espécie, mas o nome não | 66.540 | 0,43 | 172 | `Uroxys` com nível `espécie` |

`taxonRank` tem 2.157 grafias, entre elas `SPECIES`, `specie`, `sp.` e `espécie`, e também nomes de gênero, como `Ludwigia`.

### Correspondência com as tabelas `taxon`

Comparação do nome sem autoria com `canonicalName`. As linhas principais somam o total da base.

| Situação | Registros | % |
| --- | ---: | ---: |
| Aceito | 9.716.151 | 62,93 |
| Sem espécie, não comparado | 3.520.438 | 22,80 |
| Não encontrado | 1.084.797 | 7,03 |
| Sinônimo com um só aceito | 1.064.061 | 6,89 |
| Na referência, mas sem situação ou sem nome aceito ligado | 42.206 | 0,27 |
| Mais de um aceito | 5.657 | 0,04 |
| Sinônimo de mais de um aceito | 5.413 | 0,04 |

- **Não encontrados no Brasil:** 772.553. Em 589.069 o gênero existe na referência. Os mais frequentes são animais, muitos com nome antigo: `Bufo marinus`, `Hyla geographica`, `Cnemidophorus ocellifer`, `Leptodactylus ocellatus`.
- **Correspondência aproximada** (similaridade ≥ 0,9): sugere um nome único para 139.078 registros e empata em 1.682. Exemplos corretos: `Uranoscodon superciliosum` → `superciliosus`, `Erytholamprus` → `Erythrolamprus`. **Exemplo de risco:** `Microlicia parviflora` → `parvifolia` pode ser outra espécie (739 registros).
- **Infraespecíficos:** em 82.421 registros só a espécie foi encontrada, como em `Melipona seminigra abunensis`.

## Space

### Ausência e recuperação

| Problema | Registros | % | Conjuntos | Exemplos |
| --- | ---: | ---: | ---: | --- |
| Sem coordenada | 8.878.632 | 57,51 | 1.798 | |
| ↳ só latitude ou só longitude | 15.459 | 0,10 | 154 | `lon=-60.0` sem latitude (`inpa_herbario`, 41%) |
| ↳ com coordenada nos campos `verbatim*` | 230.115 | 1,49 | 120 | |
| ↳ ↳ decimal e dentro do intervalo | 123.957 | 0,80 | 66 | `-20.36111` / `-51.40722` |
| ↳ ↳ graus e minutos | 33.703 | 0,22 | 38 | `23° 23' 6" S` / `51° 4' 33" W` |
| ↳ com UF e município | 3.836.337 | 24,85 | 450 | |

### Erros e incoerências

| Problema | Registros | % | Conjuntos | Exemplos |
| --- | ---: | ---: | ---: | --- |
| Fora de ±90 ou ±180 | 26.846 | 0,17 | 115 | `-18731.0` / `-56.7233`, provável perda do separador decimal. `hasSuspectCoordinates` marca 26.830 |
| 0,0 | 60.934 | 0,39 | 43 | `mzusp_ornitologia_01`, 71% |
| Só uma das duas é 0 | 1.432 | 0,01 | 65 | `0.0` / `-53.1893` |
| Latitude igual à longitude | 480 | < 0,01 | 85 | `-12.929131` / `-12.929131` |
| Iguais, com sinal trocado | 32 | < 0,01 | 10 | `-9.306667` / `9.306667` |
| Declarado no Brasil, a mais de 0,1 grau do país | 81.591 | 0,53 | 479 | `-47.9567` / `-15.7173`, eixos trocados (`unb_micologia_01`, 29%) |
| UF diverge do ponto em mais de 0,1 grau | 98.810 | 0,64 | 562 | UF `Goiás` e ponto em TO |
| UF diverge dentro da margem de 0,1 grau | 58.183 | 0,38 | 412 | Itatiaia, na divisa de RJ e MG |
| Município diverge do ponto, na mesma UF | 535.221 | 3,47 | 335 | |
| ↳ em mais de 0,1 grau | 242.405 | 1,57 | 289 | `Recife` e ponto em Passira |
| Planta ou fungo no mar, a mais de 0,1 grau da costa | 17.363 | 0,11 | 202 | Pode incluir algas |
| Estrangeiro com ponto dentro do Brasil | 1.361 | 0,01 | 90 | |
| Estrangeiro com ponto em outro país | 5.936 | 0,04 | 119 | `French Guiana` com ponto na fronteira |

**Troca de sinal ou de eixo** (regra do IBGE, sete transformações):

| Resultado | Registros |
| --- | ---: |
| Uma só transformação leva à UF declarada | 60.288 |
| Uma só leva ao Brasil, sem UF para conferir | 1.326 |
| Mais de uma serve | 481 |

O caso mais comum é latitude trocada com longitude: `-43.8856` / `-22.6152`, no RJ.

### Imprecisão e suspeita

| Problema | Registros | % | Conjuntos | Exemplos |
| --- | ---: | ---: | ---: | --- |
| Latitude ou longitude com menos de 2 casas | 588.181 | 3,81 | 964 | `-10.333333` / `-53.2` |
| ↳ as duas com menos de 2 casas | 153.740 | 1,00 | 621 | |
| ↳ ↳ as duas em grau inteiro | 100.320 | 0,65 | 404 | `-18.0` / `-44.0` |
| Incerteza declarada > 1.110 m | 369.119 | 2,39 | 394 | 88% dos 420.681 que informam o campo |
| Até 500 m da sede municipal | 364.541 | 2,36 | 695 | |
| Até 1 km do centroide do município | 44.576 | 0,29 | 479 | |
| Até 1 km do centroide da UF | 612 | < 0,01 | 18 | |
| Até 5 km do centroide do Brasil | 9.925 | 0,06 | 12 | `-10.773109` / `-53.08982` |
| Até 100 m de instituição (GRSciColl) | 8.318 | 0,05 | 178 | |
| Até 1 km da sede do GBIF | 1 | < 0,01 | 1 | Legítimo: coletado em Copenhague |
| Mais de 1.000 registros na mesma coordenada (IBGE 2022) | 859.476 | 5,57 | 498 | |
| 1% mais frequente e em área urbana ou perto de referência (IBGE 2025) | 759.143 | 4,92 | 608 | `-15.7797223` / `-47.9297223`, em Brasília |
| Discrepante para a espécie (`quantile`, 5 × IQR) | 121.598 | 0,79 | — | *Apis mellifera* em `-47.95` / `-15.73`, eixos trocados |

- **Pontos típicos do centro do Brasil.** Os mais usados não caem no centroide calculado: `-10.8339` / `-52.8731` tem 20.646 registros, e `-10.333333` / `-53.2`, 5.636. Um raio de 1 km em torno do centroide só pega 7 registros. A regra precisa de uma lista de pontos.
- **Discrepantes:** 46.741 espécies e 4.637.829 registros puderam ser avaliados. Com 1,5 × IQR seriam 347.016. O cálculo exato, sem amostra, levou menos de 30 segundos no DuckDB, o que contraria a dificuldade "alta" prevista na pesquisa anterior.

### País, UF e município em texto

| Problema | Registros | % | Exemplos |
| --- | ---: | ---: | --- |
| Sem país nem código | 208.335 | 1,35 | |
| País não reconhecido | 96.811 | 0,63 | `Indeterminado`, `?`, `inc.sed.ctr.` |
| ↳ nome de município no campo do país | 8.132 | 0,05 | `Japurá`, `Jacareacanga` |
| Brasil com outra grafia | 1.137.394 | 7,37 | `Brazil`, `BRASIL`, `Brasil (tmp2)`, `Federative Republic of Brazil` |
| Código difere do país | 149 | < 0,01 | `Paraguai` com `PA`, que é Panamá |
| País estrangeiro | 515.041 | 3,34 | |
| Brasil sem UF | 1.398.246 | 9,06 | |
| Brasil com UF não reconhecida | 118.557 | 0,77 | `Estado de Minas Gerais`, `Pará State`, `RondÙnia`, `#n/d` |
| ↳ com candidata por Jaro-Winkler ≥ 0,8 | 53.827 | 0,35 | `Pará State` → PA |
| Brasil sem UF válida, mas com ponto em uma UF | 323.237 | 2,09 | Inclui os pontos típicos do centro do país |
| Brasil sem município | 6.570.451 | 42,56 | |
| Município fora da lista do IBGE para a UF | 525.325 | 3,40 | `Minas Gerais` como município, `Planaltina` no DF |

`geodeticDatum` falta em 8.589.487 registros, e 16.331 declaram SAD69 (`SAD69` e `SAD 69`), que desloca o ponto cerca de 70 m.

## Time

### Ausência e recuperação

| Problema | Registros | % | Conjuntos | Exemplos |
| --- | ---: | ---: | ---: | --- |
| Sem `eventDate` | 4.503.444 | 29,17 | 1.588 | |
| Sem `eventDate` nem `year` | 2.035.963 | 13,19 | 1.560 | |
| ↳ com `verbatimEventDate` | 467.332 | 3,03 | 390 | 102.553 não têm nenhum dígito de 1 a 9: `S.D.`, `[no verbatim date data]` |
| ↳ ↳ com ano de 4 dígitos | 95.079 | 0,62 | 249 | `12.ix.1993`, `10-2009` |
| ↳ ↳ com ano de 2 dígitos | 247.484 | 1,60 | 24 | `16/08/99` (`inpa_herbario`, 96%) |
| ↳ ↳ dia/mês/ano sem ambiguidade | 14.141 | 0,09 | 38 | `21.04.1987` |
| ↳ ↳ dia e mês ambíguos | 15.622 | 0,10 | 43 | `5/1/1969` |
| `year` sem `eventDate` | 2.467.481 | 15,98 | 230 | |
| ↳ recuperável por `year`, `month` e `day` | 2.304.761 | 14,93 | 184 | `2004-12-2` |
| `eventDate` sem `year` | 2.254.780 | 14,60 | 313 | |
| Com ano, sem mês válido | 40.432 | 0,26 | 91 | `2010-0-0` (`hrb`, 64%) |

Ano entre 1500 e 2026 e mês válido, como pede o IBGE: 13.360.970 registros (86,54%). O número inclui meses criados pela ingestão, então está **superestimado em até 296.496 registros**, os que só têm `year` na fonte. Entre os 64.499 em 1º de janeiro sem `year`, não dá para saber quantos são do mesmo tipo.

### Erros

| Problema | Registros | Conjuntos | Exemplos |
| --- | ---: | ---: | --- |
| Ano 0 | 1.562 | 16 | `0-0-0` |
| Ano de 1 a 1499 | 998 | 86 | `0205-09-18`, `1070-9-22` |
| Data futura | 461 | 50 | `2104-7-20`, `3017-03-02` |
| Mês 0 | 36.055 | 53 | Significa "sem mês", não erro (`hrb`, 73%) |
| Dia 0 | 40.907 | 84 | Idem |
| Mês fora de 1 a 12 | 1.375 | 30 | `month=2011`, ano no campo do mês (`colecao_ictio_ufrgs_01`, 79%) |
| Dia fora de 1 a 31 | 652 | 14 | `day=1973` |
| Dia que não existe | 956 | 76 | `1984-11-31` |
| `year` difere de `eventDate` | 481 | 25 | `eventDate=1905-07-01` com `year=2009` |
| `month` difere | 434 | 23 | |
| `day` difere | 2.969 | 62 | |
| ↳ dia e mês trocados | 265 | 3 | `2016-08-06` com `2016-6-8` (`uema_labs_formicidae_01`, 98%) |
| Número de série de planilha em `verbatimEventDate` | 1.190 | 16 | `40723.0` |

**Anos lidos como número de planilha.** O ano `2009`, tratado como número de série, vira 1905-07-01. Isso atinge 180 registros em `eventDate`. Em `dateIdentified`, 13.762 registros têm 1905 com coleta posterior, mas só 3.921 se explicam assim: a conta inversa dá um ano entre o da coleta e 2026. Dos outros 9.841, 9.782 são da coleção `esa` e dão anos sem sentido, como 1828 (corrigido em 2026-12-30, na decisão das [regras de Time](../decisoes-time.md#9-identificação-anterior-à-coleta)).

### Suspeitas

| Problema | Registros | % | Exemplos |
| --- | ---: | ---: | --- |
| 1º de janeiro, total | 475.332 | 3,08 | |
| ↳ a fonte só tinha o ano | 296.496 | 1,92 | `1845` gravado como `1845-01-01` |
| ↳ dia e mês declarados na fonte | 76.897 | 0,50 | `1816-1-1` |
| ↳ `eventDate` sem `year` para conferir | 64.499 | 0,42 | |
| Primeiro dia de século | 12.841 | 0,08 | `1700-01-01` (5.793, quase todos de um conjunto do GBIF) |
| `1899-12-30` ou `1899-12-31`, data zero de planilha | 4.744 | 0,03 | `mzusp_carcinologia_01`, 98% |
| Ano entre 1600 e 1899 | 372.019 | 2,41 | O bdc reprova antes de 1900, mas há coletas históricas legítimas |
| Identificação antes da coleta | 446.945 | 2,89 | |
| ↳ em ano anterior | 26.125 | 0,17 | 13.762 têm identificação em 1905, das quais 3.921 vêm do erro de planilha |

As três parcelas de 1º de janeiro não fecham o total. Dos 37.440 restantes, 34.295 têm ano e mês, mas não o dia, e os outros quase todos têm `year`, `month` e `day` sem `eventDate`.

Comparar datas completas em `dateIdentified` engana: a ingestão grava `1997` como `1997-01-01`, e a coleta de setembro de 1997 parece posterior. Só a comparação por ano é confiável.

## Redundância

| Critério | Grupos | Registros nos grupos | Excedentes |
| --- | ---: | ---: | ---: |
| IBGE 2022: coordenada exata, nome, mês e ano | 659.825 | 2.411.887 | 1.752.062 |
| IBGE 2025: coordenada com 3 casas, nome, dia, mês e ano | 641.855 | 2.257.451 | 1.615.596 |

- Dos excedentes de 2025, 1.266.814 estão em grupos de um só conjunto de dados e 348.782 em grupos com vários.
- **Muitos são espécimes distintos.** O maior grupo tem 1.505 `Braconidae` da mesma coleta, com 1.505 números de catálogo. Em 349.471 grupos há mais de uma combinação de coletor e número.
- Instituição, coleção e catálogo iguais: 20.076 grupos, com 42.352 registros. Parte é campo trocado, como `catalogNumber` = `Insecta` em 582 registros da `INPA_HEM`.
- Mesmo coletor, número, ano e mês em conjuntos diferentes, padrão de duplicata de herbário: 547.988 grupos, com 1.212.834 registros.

**Resultado preliminar com o nome do coletor normalizado** (2026-12-30). Só em plantas, fungos e registros sem reino, com a chave sobrenome do primeiro coletor, número e data completa: 1.354.490 grupos em dois ou mais conjuntos, com 3.912.959 registros. A diferença para a linha acima vem provavelmente de comparar o sobrenome, e não o texto inteiro do coletor. Os totais podem incluir homônimos e a mesma amostra publicada duas vezes. A medição completa está no ticket [Medir as coletas numeradas](https://github.com/edalcin/BiodiversidadeDB/issues/154).

## Limites da medição

- **Separação dos nomes:** feita por expressão regular, não pelo gnparser. Alguns textos passam por nome de espécie, como `Nada consta`. Os números de nomes são uma boa ordem de grandeza, não um resultado final.
- **Correspondência aproximada:** só compara nomes em que o gênero ou o epíteto coincide exatamente. Quem erra nos dois fica de fora.
- **Casas decimais:** zeros finais se perderam na conversão para número. `-15.50` conta como uma casa, o que aumenta a contagem.
- **Limites geográficos:** malha municipal do IBGE 2025, Sistema Costeiro-Marinho 2024 e Natural Earth 1:10m. A margem de 0,1 grau usa polígonos simplificados em 0,001 grau (cerca de 100 m).
- **Sedes, centroides e instituições:** `lml_cidade_p` da BC250 2025; centroides calculados da malha 2025; GRSciColl, só com as 225 instituições brasileiras que têm coordenada.
- **Sede municipal:** o IBGE isenta Ciência Cidadã. A medição não isenta ninguém.
- **Coordenada frequente:** "1% mais frequente" foi lido como as coordenadas distintas com 93 registros ou mais (percentil 99). O IBGE não detalha o cálculo.
- **Discrepantes:** a espécie é formada pelas duas primeiras palavras do nome, sem resolver sinônimos.
- **Não medido:** capitais, a lista de instituições do CoordinateCleaner, áreas naturais das espécies e pontos artificiais (`aohi`), por falta da referência local ou por estarem cobertos por outro teste. Altitude e profundidade não são testadas pelas referências.
