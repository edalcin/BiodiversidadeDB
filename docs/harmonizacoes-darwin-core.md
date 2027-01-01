---
type: Reference
title: "Harmonizações na importação de Darwin Core"
description: "O que muda entre o arquivo publicado e o registro gravado."
---

# Harmonizações na importação de Darwin Core

O Biodiversidade.Online integrou dois catálogos taxonômicos, Flora e Funga do Brasil e Catálogo Taxonômico da Fauna do Brasil, e coleções de ocorrência publicadas em vários IPTs. A lista reúne as regras do importador DuckDB e os casos tratados nas versões anteriores.

## Taxonomia e extensões

| Harmonização | Como chegava | O que fizemos na importação |
| --- | --- | --- |
| Vocabulário taxonômico | Os catálogos usavam `NOME_ACEITO`, `SINONIMO`, `ESPECIE` e `SUB_ESPECIE`. | O importador converte esses valores para `accepted`, `synonym`, `species` e `subspecies`. O mesmo mapeamento converte `VARIEDADE` em `variety` e `FORMA` em `form`. [Mapeamentos no código][vocabulario] |
| Nível taxonômico | Os arquivos traziam espécies, gêneros, famílias e outros níveis. | A tabela guarda espécie, subespécie, variedade e forma. A classificação superior continua disponível nos campos dos próprios táxons, como `genus` e `family`. [Filtro de níveis][niveis] |
| Nomes científicos | O nome completo incluía autoria e os epítetos vinham em colunas separadas. | `Paubrasilia` + `echinata` gera o nome canônico *Paubrasilia echinata*. O nome completo também ganha uma versão em minúsculas, só com letras ASCII e dígitos, para comparação. [Campos calculados][nomes] |
| Distribuição geográfica | Um táxon podia ter várias linhas de distribuição, códigos de país na mesma célula e detalhes em `occurrenceRemarks`. | Reunimos as linhas por táxon e removemos valores repetidos. `BR-AL`, `BR-BA`, `BR-AL` viram `[BR-AL, BR-BA]`. Também separamos os códigos de país e extraímos endemismo, domínios fitogeográficos e tipos de vegetação. [Normalização da distribuição][distribuicao] |
| Extensões taxonômicas | O ID do táxon relacionado podia vir em `relatedResourceID` ou `relatedTaxonID`. O idioma de nomes populares podia faltar, e formas de vida e habitats podiam vir em uma única célula. Na Flora, forma de vida, habitat e tipo de vegetação vêm juntos em um JSON, na coluna `lifeForm`. | Unificamos o campo do táxon relacionado, usamos `Portugues` quando o idioma está ausente e transformamos formas de vida e habitats em listas sem repetição. O JSON da Flora é separado nos três atributos, e a vegetação vai para `taxon_distribution.vegetationType`, mesmo quando o táxon não tem distribuição. [Normalização das extensões][extensoes] |

## Estrutura e ocorrências

| Harmonização | Como chegava | O que fizemos na importação |
| --- | --- | --- |
| Colunas de cada fonte | A ordem das colunas, o separador e o número de linhas de cabeçalho podiam variar entre arquivos. | O leitor usa o `meta.xml` para associar cada coluna ao termo Darwin Core. No DuckDB, campos fora do esquema da tabela são omitidos e os registros afetados são contabilizados. [Leitor do DwC-A][leitor], [esquema na ingestão][esquema] |
| Tipos e valores ausentes | Datas, coordenadas e contagens vinham como texto. Algumas fontes usavam marcadores como `\N`, `NULL` e `NA`. | Convertemos datas e números nos campos previstos. Para um intervalo de datas, usamos o início. Uma data parcial é completada com 1: `1845` vira `1845-01-01`, e `1965-11` vira `1965-11-01`. Uma data que não se converte, como `8-XI-2007`, fica vazia em `eventDate`, e o texto original vai para `verbatimEventDate`, se este estiver vazio. Os marcadores passam a ser tratados como valores ausentes. [Conversões no código][tipos] |
| Coordenadas suspeitas | Algumas ocorrências tinham latitude ou longitude numérica fora dos limites possíveis. | A ocorrência é mantida e recebe `hasSuspectCoordinates` quando a latitude fica fora de −90 a 90 ou a longitude fica fora de −180 a 180. [Sinalização na ingestão][coordenadas], [limites aplicados][limites] |
| IDs de táxon repetidos entre catálogos | Flora e Fauna numeram os táxons de forma independente e compartilham 84.468 números. | O `taxonID` ganha o prefixo `P` (Flora) ou `A` (Fauna). O prefixo também entra nos campos que apontam para outros táxons, como `acceptedNameUsageID` e `relatedTaxonID`. |
| Ocorrências sem identificador | Dezesseis coleções, 15 delas do Museu Goeldi, não publicam `occurrenceID`. | Usamos instituição, coleção e número de catálogo, como `UENF:UENFMZ:0001`. Sem instituição ou coleção, a `tag` da fonte ocupa o lugar. Sem número de catálogo, o registro é rejeitado. |
| Identificadores locais | Algumas fontes numeram os registros como `1`, `2`, `3`, e uma sobrescrevia a outra. | Um `occurrenceID` só com dígitos recebe a `tag` da fonte: `hucp_5:1`. |
| Coleções estrangeiras no GBIF | O arquivo do GBIF traz só o código do país, e os números de ocorrência de instituições diferentes podem coincidir. | `country` recebe `Brasil`. O `occurrenceID` é mantido se for global (URI, URN ou UUID); caso contrário, usamos o endereço do registro no GBIF. Regras na [ADR 0007](./adr/0007-colecoes-estrangeiras-via-download-do-gbif.md). |

## Casos dos importadores anteriores

| Harmonização | Como chegava | O que fizemos na importação |
| --- | --- | --- |
| Distribuição da fauna e da flora em campos diferentes | A fauna publicava a distribuição em `locality`, com valores separados por ponto e vírgula. A flora usava várias linhas com `locationID`. | Os dois formatos alimentavam a lista `distribution.occurrence`. O importador da fauna também deixou de acrescentar `BR-` automaticamente ao ser adaptado a um novo formato da fonte. [Importador da flora][flora], [ajuste na fauna][fauna] |
| Colisão de IDs entre catálogos | Flora e fauna podiam publicar o mesmo `taxonID` numérico, o que levava à sobrescrita de registros no MongoDB. | A chave do MongoDB passou a ter um prefixo de origem. O mesmo número virava `P12345` na flora e `A12345` na fauna. [Registro da correção][ids] A regra atual está em "Estrutura e ocorrências". |
| Herbários publicados em vários IPTs | O mesmo herbário podia aparecer no JABOT, no REFLORA e no SpeciesLink. | Para evitar duplicar a importação, a seleção do recurso seguia a ordem de prioridade JABOT → REFLORA → SpeciesLink. [Matriz de seleção de fontes][matriz] |
| Grafias de países e estados | `brazil` e `BRASIL` indicavam o mesmo país. `RJ` e `rio de janeiro` indicavam o mesmo estado. | O importador anterior gravava `Brasil` e `Rio de Janeiro` nesses casos. A versão DuckDB guarda as grafias publicadas pelas fontes. [Normalização no importador anterior][geografia], [relatório DuckDB][relatorio] |

## O que ficou por harmonizar nas ocorrências

Uma carga local de **3.464.717 ocorrências**, analisada em **17/09/2026**, tinha **955 valores distintos** em `country` e **7.729** em `stateProvince`, excluídos os nulos. Só para o Brasil, `country` trazia `Brasil`, `Brazil`, `BRASIL` e `Federative Republic of Brazil`. [Relatório de valores em `country`][paises], [relatório de valores em `stateProvince`][estados]

[vocabulario]: https://github.com/biopinda/DarwinCoreJSON/blob/4e5ecf2efcc43cdbd9bf03486075097de9d1b4fa/internal/ingest/taxa_transform.go#L268-L312
[niveis]: https://github.com/biopinda/DarwinCoreJSON/blob/4e5ecf2efcc43cdbd9bf03486075097de9d1b4fa/internal/ingest/taxa_transform.go#L8-L31
[nomes]: https://github.com/biopinda/DarwinCoreJSON/blob/4e5ecf2efcc43cdbd9bf03486075097de9d1b4fa/internal/ingest/taxa_transform.go#L314-L323
[distribuicao]: https://github.com/biopinda/DarwinCoreJSON/blob/4e5ecf2efcc43cdbd9bf03486075097de9d1b4fa/internal/ingest/taxa_transform.go#L69-L129
[extensoes]: https://github.com/biopinda/DarwinCoreJSON/blob/4e5ecf2efcc43cdbd9bf03486075097de9d1b4fa/internal/ingest/taxa_transform.go#L134-L217
[leitor]: https://github.com/biopinda/DarwinCoreJSON/blob/4e5ecf2efcc43cdbd9bf03486075097de9d1b4fa/internal/dwca/reader.go#L23-L61
[esquema]: https://github.com/biopinda/DarwinCoreJSON/blob/4e5ecf2efcc43cdbd9bf03486075097de9d1b4fa/internal/ingest/pipeline.go#L241-L246
[tipos]: https://github.com/biopinda/DarwinCoreJSON/blob/4e5ecf2efcc43cdbd9bf03486075097de9d1b4fa/internal/ingest/transform.go
[coordenadas]: https://github.com/biopinda/DarwinCoreJSON/blob/4e5ecf2efcc43cdbd9bf03486075097de9d1b4fa/internal/ingest/pipeline.go#L275-L282
[limites]: https://github.com/biopinda/DarwinCoreJSON/blob/4e5ecf2efcc43cdbd9bf03486075097de9d1b4fa/internal/ingest/pipeline.go#L362-L391
[flora]: https://github.com/biopinda/DarwinCoreJSON/blob/5d206130db9203815a1f8dec2df98d7a481000ae/src/flora.ts#L35-L44
[fauna]: https://github.com/biopinda/DarwinCoreJSON/commit/5d206130db9203815a1f8dec2df98d7a481000ae
[ids]: https://github.com/biopinda/DarwinCoreJSON/blob/7a4c3e713fcf22f4f89db23d2cfb876809faa4cb/packages/ingest/COLLISION_FIX.md#L39-L81
[matriz]: https://github.com/biopinda/DarwinCoreJSON/blob/v0.2-alpha/referencias/matrizSelecaoFontes.md#L3-L13
[geografia]: https://github.com/biopinda/DarwinCoreJSON/commit/c0974ef83a4138bd350d22380be9390aa26374cb
[relatorio]: https://github.com/biopinda/DarwinCoreJSON/blob/4e5ecf2efcc43cdbd9bf03486075097de9d1b4fa/reports/occurrence_unique_values.md
[paises]: https://github.com/biopinda/DarwinCoreJSON/blob/4e5ecf2efcc43cdbd9bf03486075097de9d1b4fa/reports/occurrence_unique_values.md#L3113
[estados]: https://github.com/biopinda/DarwinCoreJSON/blob/4e5ecf2efcc43cdbd9bf03486075097de9d1b4fa/reports/occurrence_unique_values.md#L4077
