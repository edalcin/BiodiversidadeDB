---
type: Reference
title: Dados geográficos de referência
description: Fontes oficiais para os testes espaciais das ocorrências e teste da extensão spatial do DuckDB no Windows.
tags: [pesquisa, espaço, ibge, duckdb, spatial]
---

# Dados geográficos de referência

Pesquisa do ticket [#140](https://github.com/edalcin/BiodiversidadeDB/issues/140), feita em 2026-12-30. Descreve o que existe; não escolhe o que o projeto vai adotar.

## Resumo

- Há fonte oficial do IBGE para limites, sedes municipais, áreas urbanizadas e Sistema Costeiro-Marinho. Os arquivos usam SIRGAS 2000 geográfico (EPSG:4674).
- Não encontrei arquivo oficial de centroides. O IBGE 2025 usou os centroides dos polígonos da BC250. Para instituições, as fontes são internacionais.
- A extensão `spatial` instala, carrega e funciona com `go-duckdb/v2 v2.4.3` (DuckDB 1.4.1) no Windows.
- Quatro cuidados mudam o desenho das regras:
  1. `ST_Distance_Sphere` espera latitude antes de longitude. Com a ordem usual, 556 m viram 405 m, sem erro.
  2. O polígono do Sistema Costeiro-Marinho 2024 é inválido e precisa de `ST_MakeValid`.
  3. O polígono do Brasil exclui baías: um ponto na Baía de Guanabara fica fora.
  4. O cruzamento direto de pontos com UFs é lento: 200 mil pontos levaram de 25 a 36 s.

## Fontes

Tamanhos e datas vêm de requisições HEAD, todas com resposta 200. "MB" é 10⁶ bytes.

| Tema | Arquivo | Versão | Formato | Tamanho | Registros | Licença |
|---|---|---|---|---|---|---|
| Municípios | [BR_Municipios_2025.zip][mun] | 2025 | Shapefile | 237,1 MB | 5.573 | CC BY 4.0 (a) |
| UFs | [BR_UF_2025.zip][uf] | 2025 | Shapefile | 14,8 MB | 27 | CC BY 4.0 (a) |
| Brasil | [BR_Pais_2025.zip][pais] | 2025 | Shapefile | 6,7 MB | 1 | CC BY 4.0 (a) |
| BC250: limites e sedes | [bc250_gpkg_2026-03-03.zip][bcg] | 2025 | GeoPackage | 864,0 MB (1,49 GB aberto) | 71 camadas | não confirmada (b) |
| BC250: limites e sedes | [bc_250_shapefiles_2026_03_03.zip][bcs] | 2025 | Shapefile | 797,6 MB | 71 camadas | não confirmada (b) |
| Localidades, com sedes | [Localidades_Brasil_shp.zip][loc] | Censo 2022 | Shapefile (há [GeoPackage][locg]) | 4,5 MB | 96.163 | não confirmada |
| Áreas urbanizadas | [AreasUrbanizadas2022_Brasil.zip][au] | 2022 | Shapefile | 54,5 MB | 190.172 | não confirmada |
| Áreas urbanizadas | [AreasUrbanizadas_2019_Brasil_Revisado.zip][au19] | 2019 revisada | Shapefile | 42,4 MB | 126.236 | não confirmada |
| Sistema Costeiro-Marinho | [SistCostMar_AmAz_2024.zip][scm] | 2024 | Shapefile | 2,6 MB | 1 | não confirmada |
| Instituições | [API do GRSciColl][grs] | contínua | JSON | 367 no Brasil | 225 com coordenada | não confirmada |
| Instituições | [institutions.rda][inst] | CoordinateCleaner 3.0.1 | R (`.rda`) | 0,28 MB | 12.170 no mundo | divergente (c) |

- (a) A [nota metodológica 01/2025][mmd] diz que a malha e seus derivados têm licença "compatível com Creative Commons BY 4.0", com crédito ao IBGE. O documento lido se intitula "2024". O LEIA-ME do arquivo 2025 remete a uma nota da versão vigente, que não localizei com texto de 2025.
- (b) O [termo de uso da BC250 2019][termo] exige crédito e proíbe comercializar os dados sem autorização por escrito. A [pasta técnica da versão 2025][bct] só tem a documentação, sem termo de uso.
- (c) O [artigo do pacote][ccart] declara CC BY para a base; o [DESCRIPTION][ccdesc] do pacote declara GPL-3.

O `.prj` de cada zip em Shapefile do IBGE na tabela declara `GCS_SIRGAS_2000`. No da BC250, com várias camadas, li o de uma delas; a [documentação][bcdoc] confirma o SIRGAS 2000.

### Limites: malha municipal e BC250

- A malha tem 5.573 códigos: 5.569 municípios, Distrito Federal, Fernando de Noronha e duas áreas operacionais, Lagoa dos Patos e Lagoa Mirim ([nota][mmd]). Essas duas não são municípios.
- A escala é 1:250.000. O IBGE descreve os limites como aproximados e sem valor de demarcação oficial ([nota][mmd]).
- São Pedro e São Paulo, Atol das Rocas e o mar territorial não estão na malha ([nota][mmd]).
- A linha de costa é operacional e pode simplificar baías e estuários. A nota diz que ela "não deve ser utilizada para qualquer finalidade econômica ou ambiental" ([nota][mmd]).
- Os limites da BC250 2025 seguem a malha de 2024 ([documentação][bcdoc]). As UFs têm 633.086 vértices na BC250 e 1.234.217 na malha 2025 (medido).

### Sedes municipais

- A camada `lml_cidade_p` existe na BC250 2025, com os campos `nome`, `geocodigo` e `geometriaa`.
- Tem 5.584 pontos: 5.571 com código municipal, sem repetição, e 13 capitais estrangeiras sem código, que precisam ser filtradas (medido).
- Dá para extrair só essa camada do zip por requisições HTTP parciais, sem baixar os 798 MB (testado). O `.dbf` tem 1,3 MB e o `.shp`, 0,2 MB.
- As Localidades do Censo 2022 também trazem as sedes, em registros com categoria "Cidade" e subcategoria "Sede Municipal". Só conferi o primeiro registro.

### Centroides

- O IBGE 2025 usou os centroides dos polígonos da BC250 para municípios, UFs e Brasil, mais duas coordenadas "tipicamente usadas" para o centro do país. O trecho lido não informa quais são (*Avaliação dos Dados sobre a Biodiversidade Brasileira 2025*, teste 3.9).
- `ST_Centroid` funcionou nas UFs e no Brasil. Para o Brasil da malha 2025: longitude -53,0703, latitude -10,7807, calculado em graus. O valor muda com a projeção e a versão da malha.
- O [countryref][cref] do CoordinateCleaner traz centroides de países e províncias, compilados do CIA World Factbook, World Borders e GEOLocate.

### Áreas urbanizadas

- Campos: `Densidade`, `Tipo`, `Comparacao`, `DataImagem`, `Area_ha`, `Area_km2` e `fid`. O tipo "Vazio intraurbano" está presente (lido no `.dbf`).
- O IBGE 2025 excluiu vazios intraurbanos e loteamentos vazios (teste 3.10). O campo `Tipo` permite a mesma exclusão, pelo menos para os vazios intraurbanos.
- A edição 2022 saiu em agosto de 2026, depois da avaliação de 2025.

### Sistema Costeiro-Marinho

- A versão 2024 levou o limite leste até a Amazônia Azul. Os biomas e a parte continental não mudaram ([leia-me do IBGE][scmleia]; [nota metodológica 01/2024][scmnota]).
- A área declarada no arquivo é 6.801.323,61 km².
- Há um arquivo mais novo, [Biomas e Sistema Costeiro-Marinho 2025][bio25] (13,7 MB). Apesar do nome, ele só contém os seis biomas. O vetor de 2024 continua sendo o mais recente do Sistema Costeiro-Marinho [na pasta do IBGE][biodir].
- No teste, pontos em mar aberto a sudeste, em Fernando de Noronha e em Trindade ficaram dentro; Brasília ficou fora.

### Instituições de biodiversidade

- GRSciColl: 367 instituições no Brasil, 344 ativas. Só 225 das 367 têm coordenada ([API][grs]). Não encontrei a licença do registro.
- CoordinateCleaner: compilada em 2017, com quase 9.700 instituições georreferenciadas e foco declarado em países de língua inglesa e alfabeto latino ([artigo][ccart]). Não contei as brasileiras.
- [OccurrenceCleaner][occ]: pacote criado em outubro de 2026 que revisou essa lista e separa pontos confirmados de não confirmados. É recente e pouco testado; o código é MIT, mas cada fonte tem licença própria.

## SIRGAS 2000 e WGS84

- `ST_Transform` de EPSG:4674 para EPSG:4326 devolveu a mesma coordenada. Para limiares de 500 m ou 1 km, a conversão não altera o resultado.
- SAD69 (EPSG:4618) é diferente: o mesmo ponto se deslocou 0,00042° em longitude e 0,00050° em latitude, cerca de 70 m. Importa para ocorrências com `geodeticDatum` antigo.

## Teste da extensão `spatial`

Módulo Go separado, `go-duckdb/v2 v2.4.3`, CGO ativo, GCC 16.1.0, Go 1.26.2, banco em memória.

| Verificação | Resultado |
|---|---|
| Versão e plataforma | DuckDB 1.4.1, `windows_amd64_mingw` |
| `INSTALL spatial` | funcionou em 15,8 s; [37,6 MB baixados][ext], 128 MB em disco |
| `LOAD spatial` | funcionou em 0,2 a 0,3 s; extensão `a6a607f` |
| `ST_Read` | GeoJSON, Shapefile e Shapefile dentro do zip, com `/vsizip/` |
| `ST_Contains` | ponto dentro: verdadeiro; coordenada trocada: falso; UF do Rio de Janeiro identificada |
| Ponto na borda | `ST_Contains` falso, `ST_Intersects` verdadeiro |

O driver GPKG aparece em `st_drivers()`, mas não li um GeoPackage real.

- `INSTALL` precisa de internet na primeira vez. O diretório pode ser fixado com `SET extension_directory`. `LOAD` é necessário em cada execução, porque a extensão [não carrega sozinha][ddov].
- O projeto `go-duckdb` [mudou para `duckdb/duckdb-go`][godk] a partir da v2.5.0. O binário para `windows_amd64_mingw` também existe para DuckDB 1.4.4 e 1.5.0 (HEAD 200).

### Cuidados medidos

**Ordem dos eixos.** Os arquivos e `ST_Point(longitude, latitude)` usam X = longitude. As funções `ST_Distance_Sphere`, `ST_Distance_Spheroid`, `ST_DWithin_Spheroid` e `ST_Area_Spheroid` esperam [latitude, longitude][ddfn]. Para 0,005° de latitude perto do Rio de Janeiro:

| Chamada | Distância |
|---|---|
| `ST_Distance_Sphere`, longitude e latitude | 405,3 m (errado) |
| `ST_Distance_Sphere`, latitude e longitude | 556,0 m |
| `ST_Distance_Spheroid`, latitude e longitude | 553,7 m |

**Geometria inválida.** `ST_IsValid` deu falso no polígono do Sistema Costeiro-Marinho 2024. `ST_MakeValid` corrigiu sem mudar a área. As UFs e o Brasil da BC250 são válidos.

**Estuários e baías.** Um ponto na Baía de Guanabara (-43,15; -22,80) fica fora do Brasil na malha 2025 e na BC250. Noronha, Trindade e Lagoa dos Patos ficam dentro na malha 2025.

**Desempenho.** 200 mil pontos aleatórios contra 27 UFs, com 32 threads configuradas, usando o operador `SPATIAL_JOIN`:

| Polígonos | Tempo |
|---|---|
| Malha 2025 | 35,8 s |
| BC250 2025 | 24,7 s |

Em proporção direta, 15,4 milhões de pontos levariam de 32 a 46 minutos. É uma extrapolação, não uma medida: a tabela pequena aproveita mal o paralelismo. Testar coordenadas distintas em vez de registros reduziria o trabalho. Não medi o cruzamento com municípios.

## Não verificado

- Licença da BC250 2025, das áreas urbanizadas, do Sistema Costeiro-Marinho, das localidades e do GRSciColl. As páginas do portal do IBGE, o catálogo de metadados e os termos do GBIF responderam 403 ao acesso automático.
- O [Google Earth Engine][gee] descreve a malha 2025 como dado público aberto, com atribuição ao IBGE. É fonte secundária.
- Se o IBGE 2025 usou a mesma versão da BC250 em todos os testes. O relatório cita "BC250 (IBGE, 2019)" para o limite terrestre.

[mun]: https://geoftp.ibge.gov.br/organizacao_do_territorio/malhas_territoriais/malhas_municipais/municipio_2025/Brasil/BR_Municipios_2025.zip
[uf]: https://geoftp.ibge.gov.br/organizacao_do_territorio/malhas_territoriais/malhas_municipais/municipio_2025/Brasil/BR_UF_2025.zip
[pais]: https://geoftp.ibge.gov.br/organizacao_do_territorio/malhas_territoriais/malhas_municipais/municipio_2025/Brasil/BR_Pais_2025.zip
[bcg]: https://geoftp.ibge.gov.br/cartas_e_mapas/bases_cartograficas_continuas/bc250/versao2025/geopackage/bc250_gpkg_2026-03-03.zip
[bcs]: https://geoftp.ibge.gov.br/cartas_e_mapas/bases_cartograficas_continuas/bc250/versao2025/shapefiles/bc_250_shapefiles_2026_03_03.zip
[bct]: https://geoftp.ibge.gov.br/cartas_e_mapas/bases_cartograficas_continuas/bc250/versao2025/informacoes_tecnicas/
[bcdoc]: https://geoftp.ibge.gov.br/cartas_e_mapas/bases_cartograficas_continuas/bc250/versao2025/informacoes_tecnicas/documentacao_tecnica__bc250_2025_12_04.pdf
[termo]: https://geoftp.ibge.gov.br/cartas_e_mapas/bases_cartograficas_continuas/bc250/versao2019/informacoes_tecnicas/BC250_termo_uso_2019.pdf
[loc]: https://geoftp.ibge.gov.br/organizacao_do_territorio/estrutura_territorial/localidades/Localidades_do_Brasil/2022/Localidades_Brasil_shp.zip
[locg]: https://geoftp.ibge.gov.br/organizacao_do_territorio/estrutura_territorial/localidades/Localidades_do_Brasil/2022/Localidades_Brasil_gpkg.zip
[au]: https://geoftp.ibge.gov.br/organizacao_do_territorio/tipologias_do_territorio/areas_urbanizadas_do_brasil/2022/Shapefile/AreasUrbanizadas2022_Brasil.zip
[au19]: https://geoftp.ibge.gov.br/organizacao_do_territorio/tipologias_do_territorio/areas_urbanizadas_do_brasil/2022/Shapefile/AreasUrbanizadas_2019_Brasil_Revisado.zip
[scm]: https://geoftp.ibge.gov.br/informacoes_ambientais/estudos_ambientais/biomas/vetores/SistCostMar_AmAz_2024.zip
[bio25]: https://geoftp.ibge.gov.br/informacoes_ambientais/estudos_ambientais/biomas/vetores/2025_Biomas-e-Sistema-Costeiro-Marinho-do-Brasil-1-250000_shp.zip
[biodir]: https://geoftp.ibge.gov.br/informacoes_ambientais/estudos_ambientais/biomas/vetores/
[scmleia]: https://geoftp.ibge.gov.br/informacoes_ambientais/estudos_ambientais/biomas/mapas/SistCostMar_AmAz_2024_15M_leia_me.txt
[scmnota]: https://biblioteca.ibge.gov.br/visualizacao/livros/liv102106.pdf
[mmd]: https://biblioteca.ibge.gov.br/visualizacao/livros/liv102169.pdf
[grs]: https://api.gbif.org/v1/grscicoll/institution?country=BR
[inst]: https://raw.githubusercontent.com/ropensci/CoordinateCleaner/master/data/institutions.rda
[cref]: https://github.com/ropensci/CoordinateCleaner/blob/master/man/countryref.Rd
[ccart]: https://rdrr.io/github/ropensci/CoordinateCleaner/f/articles/The_institutions_database.Rmd
[ccdesc]: https://github.com/ropensci/CoordinateCleaner/blob/master/DESCRIPTION
[occ]: https://github.com/gcol33/OccurrenceCleaner
[ext]: http://extensions.duckdb.org/v1.4.1/windows_amd64_mingw/spatial.duckdb_extension.gz
[ddov]: https://duckdb.org/docs/1.5/core_extensions/spatial/overview
[ddfn]: https://duckdb.org/docs/1.4/core_extensions/spatial/functions
[godk]: https://github.com/marcboeker/go-duckdb
[gee]: https://developers.google.com/earth-engine/datasets/catalog/IBGE_MUNICIPIOS_V2025
