---
type: Research
title: "Testes do bdc e do CoordinateCleaner"
description: "O que cada função da Tabela 1 de Ribeiro et al. 2022 e cada teste de clean_coordinates faz: entrada, regra, limiar, referência e efeito sobre o dado."
tags: [qualidade-de-dados, bdc, coordinatecleaner, ocorrencias, duckdb]
---

# Testes do bdc e do CoordinateCleaner

Pesquisa da [issue 138](https://github.com/edalcin/BiodiversidadeDB/issues/138). Descreve o que o código faz. **Não decide quais regras o projeto adota.**

## Como ler

- **Marca**: cria uma coluna lógica. Nos dois pacotes, `TRUE` = passou e `FALSE` = suspeito ou reprovado.
- **Corrige**: altera ou preenche valor.
- As regras vêm da leitura do código nos commits abaixo. **Nada foi executado**, por não haver R no ambiente. O que é dedução, sem confirmação por teste ou issue, leva **[não executado]**. O que não foi conferido leva **[não verificado]**.
- O material suplementar do artigo (Tabelas S2 a S4) não foi consultado **[não verificado]**.

## Versões e licenças

| Item | Versão e commit lidos | Licença |
|---|---|---|
| bdc | 1.2.0, `main`, [`7155827`](https://github.com/brunobrr/bdc/tree/71558276d2b92ff25f44ded49d12634a2f161e14) (2026-12-15) | [GPL ≥ 3](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/DESCRIPTION) |
| CoordinateCleaner | 3.0.1, `master`, [`9195fb6`](https://github.com/ropensci/CoordinateCleaner/tree/9195fb64154dd20a921a412b5e4d24cc18d3803c) (2025-05-27) | [GPL-3](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/DESCRIPTION) |
| gnparser | README e licença em `8626356`; última versão v1.15.3 | [MIT](https://github.com/gnames/gnparser/blob/8626356b5bfca6a342b28d851beb4188d55c6b5e/LICENSE) |
| rgnparser, taxadb | 0.3.0 e 0.3.0 no CRAN | MIT ([rgnparser](https://cran.r-project.org/package=rgnparser), [taxadb](https://cran.r-project.org/package=taxadb)) |
| stringdist | 0.9.17 no CRAN | [GPL-3](https://cran.r-project.org/package=stringdist) |
| Natural Earth | dado de referência | [Domínio público](https://www.naturalearthdata.com/about/terms-of-use/) |
| world_countries (nomes de países) | `7edbb1e` | [CC BY-SA 4.0](https://github.com/stefangabos/world_countries/tree/7edbb1e30ddc9b616ee07f76a3cad3af2416b618), segundo o GitHub |

- **O CRAN ainda distribui o bdc 1.1.6**, de [2026-01-24](https://cran.r-project.org/package=bdc). O 1.2.0 muda resultados para a mesma entrada: nomes, ano, códigos de país e país × coordenada ([NEWS](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/NEWS.md#L1-L25)). As diferenças relevantes estão anotadas em cada função.
- O artigo usou o CoordinateCleaner 2.0-18 (Tabela 1 do artigo). A versão 3.0 [trocou `sp`, `raster` e `rgeos` por `terra`](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/NEWS.md#L1-L10), e isso alterou o comportamento de alguns testes.
- As tabelas de referência (`countryref`, `institutions`, `aohi`, `country_names.txt`, `animalia_families.txt`) vêm dentro de pacotes GPL e foram compiladas de terceiros. Nenhuma traz licença própria no repositório; as condições de redistribuição de cada fonte estão **[não verificado]**.

## Pontos que mudam o mapa

1. **Vários testes não fazem o que a documentação diz.** Copiar o código e copiar a documentação dão resultados diferentes:
   - `zeros`: o raio efetivo é 0,5 **metro**, não 0,5 grau ([issue 114, aberta](https://github.com/ropensci/CoordinateCleaner/issues/114)).
   - `outliers` em espécies com 10.000 registros ou mais: a aproximação por raster não marca nada ([issue 110, aberta](https://github.com/ropensci/CoordinateCleaner/issues/110)).
   - `outliers` com várias espécies: há relato de marcas em registros errados ([issue 104, aberta](https://github.com/ropensci/CoordinateCleaner/issues/104)).
   - `bdc_coordinates_transposed`: a correção é atribuída por posição, e pode ir para o registro errado **[não executado]**. Ver [a função](#bdc_coordinates_transposed).
2. **Só cinco funções do bdc corrigem ou preenchem dado de ocorrência**: `bdc_country_from_coordinates`, `bdc_country_standardized`, `bdc_coordinates_transposed` e o par de nomes (`bdc_clean_names` e `bdc_query_names_taxadb`). `bdc_year_from_eventDate` deriva um ano. Todo o `clean_coordinates` só marca.
3. **O gnparser é uma biblioteca Go com licença MIT** ([uso em Go](https://github.com/gnames/gnparser/blob/8626356b5bfca6a342b28d851beb4188d55c6b5e/README.md#use-as-a-library-in-go)). A etapa que seria a mais difícil de refazer pode ser chamada direto do Go.
4. **O tipo das colunas já elimina parte dos testes.** Em `occurrence`, `decimalLatitude` e `decimalLongitude` são `DOUBLE` e `eventDate` é `TIMESTAMP` ([`schema.go`](https://github.com/edalcin/BiodiversidadeDB/blob/main/internal/duckstore/schema.go)). A contagem de casas decimais perde os zeros finais, e a extração de ano de texto só faz sentido sobre `verbatimEventDate`.

## Resumo da Tabela 1

A Tabela 1 do artigo lista 23 funções: 22 do bdc e `clean_coordinates`.

| Função | Módulo | Efeito | Limiar padrão | Referência |
|---|---|---|---|---|
| `bdc_standardize_datasets` | Integração | Renomeia e junta | não há | Tabela de configuração do usuário |
| `bdc_scientificName_empty` | Pré-filtro | Marca | não há | não há |
| `bdc_coordinates_empty` | Pré-filtro | Marca | não há | não há |
| `bdc_coordinates_outOfRange` | Pré-filtro | Marca | ±90 e ±180 | não há |
| `bdc_basisOfRecords_notStandard` | Pré-filtro | Marca | lista de 24 valores | Lista no código |
| `bdc_country_from_coordinates` | Pré-filtro | **Preenche** `country` vazio | não há | Natural Earth 1:10m |
| `bdc_country_standardized` | Pré-filtro | **Corrige**, em colunas novas | distância ≤ 2 | `country_names.txt` |
| `bdc_coordinates_transposed` | Pré-filtro | Marca e **corrige** no lugar | 0,2 | Natural Earth 1:10m |
| `bdc_coordinates_country_inconsistent` | Pré-filtro | Marca | 0,1 grau | Natural Earth 1:10m |
| `bdc_coordinates_from_locality` | Pré-filtro | Seleciona registros | não há | não há |
| `bdc_clean_names` | Taxonomy | Marca e **corrige**, em coluna nova | não há | Lista de famílias; gnparser |
| `bdc_query_names_taxadb` | Taxonomy | **Corrige** e anota | similaridade ≥ 0,9 | taxadb 22.12, `gbif` |
| `bdc_filter_out_names` | Taxonomy | Seleciona registros | `accepted` | Coluna `notes` |
| `bdc_coordinates_precision` | Space | Marca | 2 casas | não há |
| `clean_coordinates` | Space | Marca | por teste | por teste |
| `bdc_eventDate_empty` | Time | Marca | não há | não há |
| `bdc_year_outOfRange` | Time | Marca | 1900 até o ano atual | Data do sistema |
| `bdc_year_from_eventDate` | Time | **Deriva** `year` | não há | não há |
| `bdc_create_report`, `bdc_create_figures`, `bdc_quickmap` | Todos | Relatório, figura, mapa | não há | não há |
| `bdc_filter_out_flags` | Todos | Remove colunas de teste | não há | não há |
| `bdc_summary_col` | Todos | Resume as marcas | não há | não há |

## Integração

### bdc_standardize_datasets

- **Entrada:** tabela `metadata` com uma linha por conjunto. Campos obrigatórios: `datasetName`, `fileName`, `scientificName`, `decimalLatitude` e `decimalLongitude` ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_standardize_datasets.R#L242-L249)).
- **Regra:** lê cada CSV, mantém só as colunas mapeadas, renomeia para Darwin Core e cria `database_id = <conjunto>_<nº da linha>` ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_standardize_datasets.R#L151-L160)). Converte tudo em texto, empilha e descarta colunas inteiramente vazias ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_standardize_datasets.R#L212-L223)).
- **Padrões:** `format = "csv"`, `overwrite = FALSE`, `save_database = FALSE`.
- **Efeito:** transforma a estrutura; não testa nem corrige valores.

## Pré-filtro

### bdc_scientificName_empty

- **Entrada:** `scientificName`.
- **Regra:** remove espaços das pontas; reprova se `NA`, vazio ou texto `"NA"` ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_scientificName_empty.R#L29-L36)).
- **Efeito:** marca `.scientificName_empty`. A documentação fala em nome "não interpretável", mas o código só testa ausência.

### bdc_coordinates_empty

- **Entrada:** latitude e longitude.
- **Regra:** converte para número; reprova se qualquer uma for `NA`. Texto não numérico também vira `NA` ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_coordinates_empty.R#L46-L54)).
- **Efeito:** marca `.coordinates_empty`.

### bdc_coordinates_outOfRange

- **Regra:** reprova `lat < -90`, `lat > 90`, `lon < -180` ou `lon > 180`. Os limites são válidos e a coordenada ausente passa ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_coordinates_outOfRange.R#L46-L55)).
- **Efeito:** marca `.coordinates_outOfRange`.

### bdc_basisOfRecords_notStandard

- **Entrada:** `basisOfRecord`.
- **Regra:** passa se o valor, em minúsculas, estiver em `names_to_keep`, também em minúsculas ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_basisOfRecords_notStandard.R#L81-L86)).
- **Padrão `"all"`** ([lista](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_basisOfRecords_notStandard.R#L51-L78)): `Event`, `HUMAN_OBSERVATION`, `HumanObservation`, `LIVING_SPECIMEN`, `LivingSpecimen`, `MACHINE_OBSERVATION`, `MachineObservation`, `MATERIAL_SAMPLE`, `O`, `Occurrence`, `MaterialSample`, `OBSERVATION`, `Preserved Specimen`, `PRESERVED_SPECIMEN`, `preservedspecimen Specimen`, `Preservedspecimen`, `PreservedSpecimen`, `preservedspecimen`, `S`, `Specimen`, `Taxon`, `UNKNOWN`, vazio e `NA`.
- **Efeito:** marca `.basisOfRecords_notStandard`. Ausente e `UNKNOWN` passam. `FossilSpecimen` e `MaterialCitation` reprovam por não estarem na lista. `MachineObservation` passa, embora a Tabela 1 cite "machine observation" como fonte duvidosa.

### bdc_country_from_coordinates

- **Entrada:** latitude, longitude e `country`.
- **Regra:** só trata registro com `country` ausente e coordenada numérica. Aplica `cc_val` e `cc_sea`, intersecta com os países e grava `name_long` ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_country_from_coordinates.R#L89-L147)).
- **Referência:** `ne_countries(scale = "large")`, com nomes ajustados por [`reword-countries.txt`](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/inst/extdata/countries_names/reword-countries.txt).
- **Efeito:** **preenche** `country`, sem coluna de marca. Ponto no mar fica sem país. Geometria plana (s2 desligado).

### bdc_country_standardized

- **Entrada:** `country`.
- **Referência:** [`country_names.txt`](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/inst/extdata/countries_names/country_names.txt), 5.547 linhas: nome em inglês, nome em vários idiomas, alfa-2 e alfa-3. Origem declarada: [Stefan Gabos](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_country_standardized.R#L11-L18).
- **Regra** ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_standardize_country.R#L35-L203)), sobre os valores distintos:
  1. Normaliza: `&` vira `and`, pontuação vira espaço, junta espaços, `Latin-ASCII`, minúsculas.
  2. Procura igualdade com o nome em qualquer idioma.
  3. Procura igualdade com alfa-2 e depois alfa-3. O código prevalece sobre o passo 2.
  4. Para o que sobrou, usa a distância de Levenshtein (`utils::adist`) ≤ 1 e depois ≤ 2. Fica com o primeiro nome de menor distância ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_stdz_cntr.R#L39-L52)).
  5. Valores de `0` a `9` ficam sem resultado.
- **Efeito:** cria `country_suggested` e `countryCode`; não altera a coluna original.
- **Riscos:** distância 2 em texto curto casa com quase tudo: um valor de duas letras que não seja código pode virar um país qualquer. `Brasilia` e `Brazilian Island` são sinônimos de `Brazil` na tabela.
- **1.1.6:** códigos ISO só casavam em maiúsculas ([NEWS](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/NEWS.md#L17)).

### bdc_coordinates_transposed

- **Entrada:** identificador, nome, latitude, longitude, `country` e `countryCode` (alfa-2).
- **Regra** ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_correct_coordinates.R#L53-L183)):
  1. Considera só registros com `countryCode` e coordenada válida.
  2. Usa `clean_coordinates` com `seas` e `countries` para separar o que cai no mar ou fora do país declarado.
  3. Testa sete transformações, nesta ordem ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_coord_trans.R#L46-L52)), com (x, y) = (lon, lat):

     | Ordem | Nova longitude | Nova latitude |
     |---|---|---|
     | 1 | x | −y |
     | 2 | −x | y |
     | 3 | −x | −y |
     | 4 | y | x |
     | 5 | y | −x |
     | 6 | −y | x |
     | 7 | −y | −x |

  4. Aceita a transformação que põe o ponto no país declarado.
  5. Descarta a correção se o ponto **original** estiver dentro do país ampliado por `border_buffer`.
  6. Se mais de uma transformação servir, fica a primeira da ordem. O comentário do código fala em eliminar casos ambíguos, mas isso não acontece ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_correct_coordinates.R#L166-L173)).
- **Padrão:** `border_buffer = 0.2`, documentado em graus (cerca de 22 km).
- **Efeito:** **sobrescreve** latitude e longitude e cria `coordinates_transposed` (`FALSE` = corrigido). A coluna não tem ponto inicial e fica fora do `.summary`. O valor original só é guardado em CSV, com `save_outputs = TRUE`.
- **Atenção, unidade do buffer [não executado]:** o código usa `raster::buffer`, que [documenta a largura em metros para CRS lon/lat](https://github.com/rspatial/raster/blob/df9ddb42429cdd68f213bc5d727db948519760bd/man/buffer.Rd#L25) e hoje [delega ao `terra`](https://github.com/rspatial/raster/blob/df9ddb42429cdd68f213bc5d727db948519760bd/R/buffer.R). O valor 0,2 seria então 0,2 metro.
- **Atenção, atribuição por posição [não executado]:** `w` segue a ordem dos dados, mas `corrected_coordinates` segue a ordem país → transformação. A gravação é posicional, sem chave ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_coordinates_transposed.R#L183-L191)). Se as ordens diferirem, um registro recebe a coordenada de outro. A versão 1.1.6 tem a mesma linha. O teste do pacote confere [apenas as marcas](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/tests/testthat/test-bdc_coordinates_transposed.R#L20-L34), com dados já ordenados por país. Não achei issue sobre isso.

### bdc_coordinates_country_inconsistent

- **Entrada:** latitude, longitude, `country_suggested` e `country_name` (um ou mais países, obrigatório).
- **Regra** ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_coordinates_country_inconsistent.R#L155-L233)): passa se o país declarado estiver em `country_name` **e** o ponto estiver no polígono desse país, ou no buffer sem cair em outro país (por exemplo, no mar).
- Reprova o ponto no buffer que cai em país vizinho.
- Reprova **todo** registro cujo país declarado não esteja em `country_name` ou esteja ausente.
- Coordenada ausente ou fora do intervalo passa.
- **Padrão:** `dist = 0.1` grau (cerca de 11 km no equador), em geometria plana.
- **Referência:** `ne_countries(scale = "large")`.
- **Efeito:** marca `.coordinates_country_inconsistent`.
- **Detalhe:** com vários países, o buffer testado é o de **qualquer** um deles, não só o do país declarado ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_coordinates_country_inconsistent.R#L168-L172)). Assim, um ponto no mar perto do país A passa mesmo declarado como país B.

### bdc_coordinates_from_locality

- **Entrada:** latitude, longitude e `locality`.
- **Regra:** devolve só os registros com coordenada vazia ou fora do intervalo **e** `locality` não vazia e que não comece com `". "` ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_coordinates_from_locality.R#L86-L97)).
- **Efeito:** seleção para revisão. Não georreferencia nem marca a tabela original.

## Taxonomy

### bdc_clean_names

- **Entrada:** vetor de `scientificName`. Trabalha com nomes distintos e não vazios.
- **Saída:** `scientificName`, `.uncer_terms`, `.infraesp_names`, `names_clean` e `quality` ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_clean_names.R#L133-L141)). A ajuda chama a coluna de `name_clean`; o código devolve `names_clean`.
- **Efeito:** marca e **corrige** em coluna nova. O nome original é mantido.
- **Ordem das rotinas** ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_clean_names.R#L109-L114)). Todas ignoram maiúsculas, salvo indicação. Cada termo removido vira um espaço, e os espaços são reduzidos no fim.

**1. Nome de família anteposto** ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_clean_names.R#L154-L251))

- Só em textos com duas ou mais palavras.
- Plantas: remove `[a-zA-Z]+aceae`, `Leguminosae` e `Compositae`, em qualquer posição.
- Animais: se houver `[a-zA-Z]+dae`, compara com a lista `animalia_families.txt`. Se alguma família da lista aparecer no texto, remove **todas** as sequências `[a-zA-Z]+dae`. A lista evita estragar nomes como `Solanum lacerdae`.
- A lista tem 26.123 itens. Apesar do nome, inclui 5.263 com `aceae` e códigos de linhagens microbianas, como `UBA73`. Cada item é usado como expressão regular.
- `Gramineae`, `Palmae`, `Cruciferae`, `Labiatae`, `Umbelliferae` e `Guttiferae` não são tratadas.
- `Rubiaceae Juss.` vira `Juss.`, pois tem duas palavras.

**2. Termos de incerteza** ([detecção](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_clean_names.R#L256-L467), [remoção](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_clean_names.R#L470-L709))

Cada termo é procurado no início ou depois de espaço, seguido de ponto, espaço ou fim do texto.

| Categoria | Termos |
|---|---|
| confer | `cf` |
| affinis | `aff` |
| complex | `complex`, `complexo` |
| genus novum ou genus species | `gen` |
| species | `sp`, `spp`, `ssp`, e `sp`/`spp`/`ssp` seguidos de dígito |
| species incerta | `inc`, e `?` em qualquer posição |
| species inquirenda | `inq` |
| species indeterminabilis | `indet`, `ind`, `indt` |
| species nova | `nov` |
| species proxima | `prox`, `nr` |
| stetit | `stet` |

- Marca `.uncer_terms = FALSE`. Se houver mais de um termo, a categoria registrada é a última da lista.
- **Removidos sem marcar:** `x` isolado (híbrido), `na` e `sem` ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_clean_names.R#L661-L703)). O sinal de híbrido some antes do gnparser.
- **`ssp.` é tratado como incerteza.** O termo é marcado e removido aqui, antes da rotina 4. `Aus bus ssp. cus` recebe `.uncer_terms = FALSE` e não conta como infraespecífico. Com `subsp.` isso não ocorre.
- `complexo` não exige fim de palavra: remove também o início de um epíteto que comece assim.

**3. Outros problemas** ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_clean_names.R#L728-L769))

- Texto vazio vira `NA`.
- Primeira palavra: minúsculas com inicial maiúscula.
- Demais palavras: minúsculas só se tiverem duas ou mais letras, todas maiúsculas e sem ponto. Autores como `DC.` e `L.` são preservados.
- **1.1.6:** todo o texto ia para minúsculas, o que prejudicava a separação da autoria ([NEWS](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/NEWS.md#L15)).

**4. Termos infraespecíficos** ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_clean_names.R#L773-L903))

- Subespécie: `ssp`, `subsp`. Variedade: `var`, `subvar`.
- Forma: `f.`, `f`, `fo.` ou `fo` entre espaços, com diferença de maiúsculas. Não vale se houver `f.` seguido de `&` ou `ex`, para poupar *filius*.
- Marca `.infraesp_names = FALSE` e remove o termo, **mantendo o epíteto**. `Aus bus var. cus` vira `Aus bus cus`.
- `Hook. f.` no meio do nome, seguido de outra palavra, é lido como forma.

**5. gnparser** ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_clean_names.R#L908-L963))

- Translitera com `Latin-ASCII` e remove restos de codificação listados em [`encoding-chars.txt`](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/inst/extdata/encoding-chars.txt).
- `names_clean` recebe `canonicalfull`, ou seja, o nome sem autoria.
- `quality`: 1 = sem problema, 2 = pequeno, 3 = significativo, 4 = sério, 0 = não interpretado ([gnparser](https://github.com/gnames/gnparser/blob/8626356b5bfca6a342b28d851beb4188d55c6b5e/README.md#figuring-out-if-names-are-well-formed)). Não há corte por `quality`.

### bdc_query_names_taxadb

- **Entrada:** nomes limpos, sem autoria.
- **Padrões** ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_query_names_taxadb.R#L179-L189)): `replace_synonyms = TRUE`, `suggest_names = TRUE`, `suggestion_distance = 0.9`, `db = "gbif"`, `rank` e `rank_name` nulos.
- **Referência:** taxadb fixado na versão [`22.12`](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_query_names_taxadb.R#L226-L228). Disponíveis: `itis`, `ncbi`, `col`, `gbif` e `ott`. O artigo fala em dez bases; [`fb`, `slb`, `tpl`, `wd` e `iucn` estão bloqueadas](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_query_names_taxadb.R#L208-L221).

**Busca exata.** Igualdade com `scientificName`, com diferença de maiúsculas ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_filter_name.R#L31-L55)).

**Desambiguação** ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_clean_duplicates.R#L93-L136)):

1. Aplica o filtro de `rank`, se houver. Valor ausente no nível passa.
2. Mais de um registro aceito: `multipleAccepted`, sem dados taxonômicos.
3. Nenhum aceito e sinônimos ligados a mais de um nome aceito: `multipleAccepted`.
4. Caso contrário, fica o aceito, ou o primeiro status em ordem alfabética.

**Busca aproximada**, só para o que não foi achado ([candidatos](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_suggest_names_taxadb.R#L76-L102), [cálculo](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_return_names.R#L26-L54)):

- **Candidatos:** nomes da base que começam com a inicial de **qualquer** nome do lote, com o filtro de `rank`. O resultado depende, portanto, do conjunto de nomes enviado.
- **Distância:** `stringdist` com o método padrão, [OSA](https://github.com/markvanderloo/stringdist/blob/ea57435068c508ca3b023ff866524dd34b429167/pkg/R/stringdist.R#L138), que conta inserção, remoção, substituição e troca de vizinhos.
- **Similaridade:** `1 − d / max(comprimento do nome, comprimento do candidato)`.
- **Aceite:** similaridade ≥ 0,9. Na prática: nenhum erro até 9 caracteres, 1 erro de 10 a 19, 2 erros de 20 a 29.
- **Empate:** primeiro candidato na ordem da base. A ajuda interna diz ordem alfabética, mas o código não ordena.
- O nome sugerido passa de novo pela busca exata e pela desambiguação.
- A coluna `distance` guarda a **similaridade**, e só quando é maior que o limiar.

**Sinônimos.** `synonym` com um só aceito é trocado pelo registro aceito, inclusive o `taxonID` ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_query_names_taxadb.R#L455-L531)). Status diferente de `accepted` e `synonym`, como `heterotypic synonym`, tem os dados apagados ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_query_names_taxadb.R#L576-L584)).

**Valores de `notes`** ([documentação](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_query_names_taxadb.R#L114-L132)): `accepted`, `accepted | replaceSynonym`, `accepted | wasMisspelled`, `accepted | wasMisspelled | replaceSynonym`, `synonym`, `notFound`, `multipleAccepted`, `| noAcceptedName` e sinônimos ambíguos.

- **Efeito:** **corrige** (grafia e sinônimo) e anota. `original_search` guarda o nome enviado.
- **1.1.6:** o sinônimo com vários aceitos era trocado pelo primeiro, e nomes fora da caixa padrão desalinhavam as linhas ([NEWS](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/NEWS.md#L14-L36)).

### bdc_filter_out_names

- **Regra:** mantém registros cuja coluna `notes` **contenha** o texto de `taxonomic_status`, como expressão regular ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_filter_out_names.R#L83-L105)). O padrão `accepted` inclui, assim, `accepted | replaceSynonym` e as demais variantes. `multipleAccepted` não entra, por causa do `A` maiúsculo.
- `opposite = TRUE` devolve o complemento. Para com erro se o status não existir nos dados.
- **Efeito:** seleciona registros.

## Space

### bdc_coordinates_precision

- **Regra:** converte cada coordenada em texto e conta os caracteres depois do ponto. Passa se latitude **e** longitude tiverem pelo menos `ndec` casas ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_coordinates_precision.R#L52-L76)).
- **Padrão:** `ndec = c(0, 1, 2)`, com exigência de todos, o que equivale a 2 casas. O tutorial usa [`c(0, 1)`](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/vignettes/articles/space.Rmd#L59-L66).
- **Efeito:** marca `.rou`.
- **Limite:** zeros finais somem quando a coluna é numérica: `-15.50` conta como uma casa. Número pequeno em notação científica também distorce a contagem.

### clean_coordinates

`CoordinateCleaner::clean_coordinates` só marca. Com `value = "clean"`, remove as linhas marcadas. Nunca corrige.

- **Entrada:** tabela com longitude, latitude, espécie e, se usado, país.
- **Testes ligados por padrão:** `capitals`, `centroids`, `equal`, `gbif`, `institutions`, `outliers`, `seas` e `zeros` ([código](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/clean_coordinates.R#L177-L211)). `validity` roda sempre.
- **Desligados por padrão:** `countries`, `duplicates`, `urban`, `range` e `aohi`.
- `.summary` é o E lógico de todos os testes rodados.
- O nome do teste de área natural no código é [`"range"`](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/clean_coordinates.R#L353-L363); a ajuda diz `ranges`. Nomes desconhecidos são ignorados sem aviso.

| Teste | Coluna | Regra que reprova | Padrão em `clean_coordinates` | Referência |
|---|---|---|---|---|
| `validity` | `.val` | Não numérica, ausente ou fora de ±90/±180. **Para a execução** se houver alguma | sempre ligado | não há |
| `equal` | `.equ` | \|lon\| = \|lat\| | `absolute` | não há |
| `zeros` | `.zer` | lon = 0 **ou** lat = 0, ou ponto no raio de 0/0 | `0.5` | Ponto 0/0 |
| `capitals` | `.cap` | Dentro do raio de uma capital | 10.000 m | `countryref` |
| `centroids` | `.cen` | Dentro do raio do centroide de país ou província | 1.000 m, `both` | `countryref` |
| `seas` | `.sea` | Fora da massa terrestre | escala 50, sem buffer | Natural Earth `land` |
| `urban` | `.urb` | Dentro de área urbana | desligado | Natural Earth `urban_areas`, 1:50m |
| `countries` | `.con` | País no ponto ≠ código declarado | desligado; `iso_a3` | `ne_countries("medium")` |
| `outliers` | `.otl` | Distância média da espécie muito alta | `quantile`, 5 × IQR, mais de 7 registros | não há |
| `gbif` | `.gbf` | Dentro do raio da sede do GBIF | 1.000 m | Ponto 12,58 / 55,67 |
| `institutions` | `.inst` | Dentro do raio de uma instituição | 100 m | `institutions` |
| `range` | `.rang` | Fora do polígono da espécie | desligado; 0 m | Polígonos do usuário (IUCN) |
| `duplicates` | `.dpl` | Repete lon, lat e espécie de linha anterior | desligado | não há |
| `aohi` | `.aohi` | Dentro do raio de um ponto artificial | desligado; `NULL` | `aohi` |

**Notas por teste**

- **validity** ([código](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_val.R#L42-L54); [parada](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/clean_coordinates.R#L248-L253)). Exige filtrar as coordenadas inválidas antes.
- **equal** ([código](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_equ.R#L43-L47)). Comparação exata, sem tolerância.
- **zeros** ([código](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_zero.R#L47-L61)). A ajuda diz 0,5 **grau**. O `terra` atual deduz CRS lon/lat e aplica **0,5 metro** ([issue 114](https://github.com/ropensci/CoordinateCleaner/issues/114), com exemplo executado). Só o zero exato é marcado, na prática. A dedução de CRS é recurso do `terra` e varia com a versão.
- **capitals** ([código](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_cap.R#L103-L123)). O círculo é um polígono de 5 em 5 graus, com `geosphere::destPoint`. O tutorial do bdc usa [2.000 m](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/vignettes/articles/space.Rmd#L75-L112).
- **centroids** ([código](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_cen.R#L72-L79)). `centroids_detail = "provinces"` **não filtra**: o `switch` espera `province`, e o teste roda como `both` **[não executado]**. Se vários centroides cobrirem o ponto, basta um.
- **seas** ([código](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_sea.R#L76-L163)). Baixa o dado da internet. Sem rede, avisa e pula o teste. A escala padrão é 50 aqui e 110 em `cc_sea`. O pacote traz `buffland`, costa ampliada em 1 grau, para poupar mangues e estuários.
- **urban** ([código](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_urb.R#L53-L104)). A ajuda diz que o teste é pulado sem `urban_ref`; o código baixa a referência.
- **countries** ([código](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_coun.R#L112-L125)). Ponto no mar reprova. O padrão no código é `iso_a3`; a ajuda diz `iso_a3_eh`. Com `iso_a3`, França e Noruega reprovam sempre em alguns ambientes ([issue 99](https://github.com/ropensci/CoordinateCleaner/issues/99)).
- **gbif** ([código](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_gbif.R#L33-L87)). A ajuda fala em raio de 1 grau, 0,5 grau e 100 m em lugares diferentes. O código usa 1.000 m, e `clean_coordinates` não expõe esse valor.
- **institutions** ([código](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_inst.R#L47-L126)). A ajuda fala em graus. Com CRS lon/lat, o `terra::buffer` [usa metros](https://github.com/rspatial/terra/blob/464e9e09cdbd7beb894f44b218543403aa7deb6f/man/buffer.Rd).
- **range** ([código](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_iucn.R#L82-L124)). Espécie sem polígono passa.
- **duplicates** ([código](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_dupl.R#L50)). A primeira ocorrência passa, então o resultado depende da ordem das linhas. `clean_coordinates` não permite incluir coletor, número ou data; `cc_dupl` sim, por `additions`.
- **aohi** ([código](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_aohi.R#L38-L104)). O padrão de `aohi_rad` é `NULL`; a ajuda diz 1.000 m, e `cc_aohi` usa 10.000 m. Sem informar `aohi_rad`, a chamada deve falhar **[não executado]**.

Os testes `cc_cap`, `cc_cen`, `cc_gbif` e `cc_inst` têm a opção `verify`, desligada e não exposta em `clean_coordinates`. Ela poupa registros quando há outros da mesma espécie por perto.

**outliers em detalhe** ([seleção](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/clean_coordinates.R#L320-L337), [cálculo](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_outl.R#L269-L394))

1. Entram espécies com **mais de** 7 registros (`outliers_size`) e com pelo menos 7 pontos únicos (`min_occs`, [não configurável aqui](https://github.com/ropensci/CoordinateCleaner/issues/112)).
2. Calcula a distância haversine, em km, entre **todos os pares** da espécie. Distância zero vira ausente, então pontos coincidentes não entram na média.
3. Calcula a distância média de cada registro aos demais.
4. Compara conforme o método:

   | Método | Reprova quando |
   |---|---|
   | `quantile` (padrão) | média > Q3 + 5 × IQR |
   | `mad` | média > mediana + 5 × MAD (`stats::mad`, com constante 1,4826) |
   | `distance` | menor distância > 1.000 km |

   A ajuda descreve o `quantile` como média > 5 × IQR, sem somar o Q3. O código soma.
5. Com 10.000 registros ou mais na espécie, troca os pontos por células de 0,5 grau, com peso pelo número de pontos. A ajuda fala em amostra de 1.000 registros, o que não existe no código.

Defeitos conhecidos ou prováveis:

- **Raster não marca nada.** Relatado na [issue 110](https://github.com/ropensci/CoordinateCleaner/issues/110). Causa provável: o código compara uma tabela inteira com os números das células ([linha 382](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_outl.R#L382)) **[não executado]**.
- **Marca no registro errado com várias espécies.** Relatado na [issue 104](https://github.com/ropensci/CoordinateCleaner/issues/104).
- **Tudo reprovado.** Se nenhuma espécie selecionada tiver 7 pontos únicos, `cc_outl` devolve todos os identificadores ([linhas 134 a 139](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/cc_outl.R#L134-L139)), e `clean_coordinates` os trata como reprovados **[não executado]**.

**Dados de referência do pacote** (contagens feitas nos arquivos `.rda` do commit lido)

| Tabela | Conteúdo | Cuidados |
|---|---|---|
| [`countryref`](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/data/countryref.rda) | 5.305 linhas: 660 de país e 4.645 de província. 604 com capital | Brasil: 2 centroides de país e 27 de unidades da federação. Capital em −47,92 / −15,78, com 2 casas |
| [`institutions`](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/data/institutions.rda) | 11.601 linhas, cerca de 9.770 com coordenada. Brasil: 536, 473 com latitude | A ajuda diz 12.170. Há latitude inválida (174,78) e [erros relatados](https://github.com/ropensci/CoordinateCleaner/issues/96) |
| [`aohi`](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/data/aohi.rda) | 309 pontos: 156 de plantas, 52 de mamíferos, 51 de insetos e 50 de aves | Park et al. 2023, [doi 10.1111/jbi.14543](https://doi.org/10.1111/jbi.14543) |

Fontes declaradas de `countryref`: CIA World Factbook, thematicmapping.org e geo-locate.org. De `institutions`: GBIF, Wikipedia, Geonames, GRBio, Index Herbariorum e BGCI ([documentação](https://github.com/ropensci/CoordinateCleaner/blob/9195fb64154dd20a921a412b5e4d24cc18d3803c/R/CoordinateCleaner-package.R#L60-L122)).

O pacote tem ainda testes por conjunto de dados (`cd_ddmm`, `cd_round`) e para fósseis (`cf_*`), fora de `clean_coordinates` e desta pesquisa.

## Time

### bdc_eventDate_empty

- **Regra:** remove espaços das pontas; reprova se `NA`, vazio, `"NA"`, `"-"` ou `"/"` ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_eventDate_empty.R#L32-L39)).
- **Efeito:** marca `.eventDate_empty`.

### bdc_year_from_eventDate

- **Regra:** extrai a **primeira sequência de quatro dígitos** do texto ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_year_from_eventDate.R#L33-L39)).
- **Efeito:** **deriva** a coluna `year`. O tutorial usa [`verbatimEventDate`](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/vignettes/articles/time.Rmd#L81).
- **A ajuda promete mais do que o código faz:** diz que anos futuros ou anteriores a 1600 viram `NA`, mas não há esse filtro. `0001-01-00` resulta em 1. Uma sequência de cinco dígitos também é aceita, pelos quatro primeiros.

### bdc_year_outOfRange

- **Entrada:** data em texto. Usa a função anterior para obter o ano.
- **Regra:** passa se o ano for ausente ou estiver entre `max(1600, year_threshold)` e o ano atual, com os limites incluídos ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_year_outOfRange.R#L69-L84)).
- **Padrão:** `year_threshold = 1900`.
- **Efeito:** marca `.year_outOfRange`. O resultado muda com a data da execução.
- **1.1.6:** o próprio ano do limiar reprovava; com `year_threshold = NULL`, data ausente também reprovava ([NEWS](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/NEWS.md#L40)).

## Funções de todos os módulos

| Função | Comportamento |
|---|---|
| `bdc_summary_col` | Cria ou refaz `.summary`: `TRUE` só se **todas** as colunas iniciadas por ponto forem `TRUE`. Uma marca ausente deixa o resumo ausente ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_summary_col.R#L26-L55)) |
| `bdc_filter_out_flags` | Remove as **colunas** de teste (iniciadas por ponto) ou as informadas. Não remove registros ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_filter_out_flags.R#L31-L51)) |
| `bdc_create_report` | Conta reprovados por teste da etapa (`prefilter`, `taxonomy`, `space` ou `time`) e devolve tabela HTML; CSV opcional ([documentação](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_create_report.R#L14-L28)). A lista de `space` não inclui `.sea` nem `.con` ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_create_report.R#L118-L137)) |
| `bdc_create_figures` | Barras, mapas e histograma por etapa; não aceita `taxonomy`. `bins_maps = 15` ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_create_figures.R#L68-L90)) |
| `bdc_quickmap` | Mapa de pontos, só com coordenadas válidas. Cor `red` e tamanho 1 ([código](https://github.com/brunobrr/bdc/blob/71558276d2b92ff25f44ded49d12634a2f161e14/R/bdc_quickmap.R)) |

## Dificuldade em Go e SQL no DuckDB

O projeto usa o `go-duckdb` v2.4.3, que embute o [DuckDB 1.4.1](https://github.com/marcboeker/go-duckdb/blob/v2.4.3/README.md). Nada abaixo foi testado no DuckDB.

| Dificuldade | Testes | Motivo |
|---|---|---|
| Baixa | Vazios, intervalo, `basisOfRecord`, ano, `equal`, zero exato, `duplicates`, `.summary`, filtros | Comparações simples. Em `duplicates`, é preciso definir uma ordem estável |
| Baixa a média | `capitals`, `centroids`, `gbif`, `institutions`, `aohi`, raio de `zeros` | Distância haversine até uma lista curta de pontos. O resultado difere um pouco do polígono de 72 lados do original |
| Média | `seas`, `urban`, `countries`, `range`, `bdc_country_from_coordinates`, `bdc_coordinates_country_inconsistent` | Ponto em polígono: exige a extensão `spatial` e polígonos locais |
| Média | Termos de incerteza e infraespecíficos, `bdc_country_standardized` | As expressões regulares não usam recursos avançados. Transliteração e espaços Unicode podem divergir do R |
| Média | `bdc_coordinates_precision` | A coluna `DOUBLE` já perdeu os zeros finais. Só o texto original resolveria |
| Alta | `bdc_coordinates_transposed` | Sete transformações com ponto em polígono, buffer e escolha entre soluções ambíguas |
| Alta | `outliers` | Custo quadrático por espécie. Uma espécie com 100 mil pontos gera cerca de 5 bilhões de pares |
| Alta | Busca aproximada de nomes | Compara cada nome não achado com milhares ou milhões de candidatos |
| Alta em SQL, baixa em Go | gnparser | É uma gramática, não uma expressão regular. Existe como biblioteca Go |

Cuidados técnicos:

- **Extensão `spatial`:** não está entre as [extensões embutidas no `go-duckdb`](https://github.com/marcboeker/go-duckdb/blob/v2.4.3/README.md#duckdb-extensions) (ICU, JSON, Parquet e Autocomplete). O carregamento automático baixa da internet.
- **Ordem dos eixos:** `ST_Distance_Sphere`, `ST_Distance_Spheroid` e `ST_DWithin_Spheroid` esperam **[latitude, longitude]** ([documentação](https://github.com/duckdb/duckdb-spatial/blob/6a4dac1c154d71e0e6f02f3ac687baf87e808e79/docs/functions.md#st_distance_sphere)). Polígonos costumam vir em longitude, latitude.
- **Buffer:** a documentação de [`ST_Buffer`](https://github.com/duckdb/duckdb-spatial/blob/6a4dac1c154d71e0e6f02f3ac687baf87e808e79/docs/functions.md#st_buffer) não descreve variante esférica. Em lon/lat, a distância fica em graus, como em `bdc_coordinates_country_inconsistent`.
- **Distância de edição:** o DuckDB não tem OSA. `damerau_levenshtein` usa o algoritmo [Lowrance-Wagner](https://github.com/duckdb/duckdb/blob/v1.4.1/extension/core_functions/scalar/string/damerau_levenshtein.cpp), sem a restrição do OSA: `ca` → `abc` custa 2, contra 3 no OSA.
- **Bytes ou caracteres:** na versão 1.4.1, `levenshtein` e `damerau_levenshtein` medem **bytes**; uma letra acentuada conta como duas ou mais. A versão em desenvolvimento [já mede caracteres](https://github.com/duckdb/duckdb/blob/382c1e360c87b578bb69818a2ca601891de15ef9/extension/core_functions/scalar/string/damerau_levenshtein.cpp). Transliterar antes evita a diferença.
- **gnparser e versão do Go:** o `go.mod` atual do gnparser [exige Go 1.27.3](https://github.com/gnames/gnparser/blob/8626356b5bfca6a342b28d851beb4188d55c6b5e/go.mod), e o projeto declara 1.25.0. A [v1.11.0](https://github.com/gnames/gnparser/blob/v1.11.0/go.mod) exige 1.23.2.
- **Licença:** os dois pacotes são GPL. Traduzir o código deles para Go ou SQL pode criar obra derivada; implementar a partir da regra descrita é outra situação. Isto não é parecer jurídico, e vale também para copiar as tabelas de referência.

## Fontes

- Ribeiro et al. 2022, *bdc: A toolkit for standardizing, integrating and cleaning biodiversity data*, [doi 10.1111/2041-210X.13868](https://doi.org/10.1111/2041-210X.13868). Tabela 1 e seções 2.3 a 2.6.
- Zizka et al. 2019, *CoordinateCleaner*, [doi 10.1111/2041-210X.13152](https://doi.org/10.1111/2041-210X.13152). Citado pelo pacote; o texto não foi lido **[não verificado]**.
- Código e documentação dos repositórios, nos commits indicados.
