---
type: Reference
title: Banco de dados
description: Tabelas, chaves, cuidados e consultas prontas para o biodiversidade.duckdb.
tags: [duckdb, sql, darwin-core]
---

# Banco de dados

`biodiversidade.duckdb` é gerado pela carga e não é versionado. As colunas têm os nomes dos termos Darwin Core. O esquema completo está em [`schema.go`](../internal/duckstore/schema.go).

## Tabelas

```mermaid
erDiagram
    taxon ||--o{ taxon_distribution : taxonID
    taxon ||--o{ taxon_vernacular_name : taxonID
    taxon ||--o{ taxon_species_profile : taxonID
    taxon ||--o{ taxon_reference : taxonID
    taxon ||--o{ taxon_types_and_specimen : taxonID
    taxon ||--o{ taxon_resource_relationship : taxonID
    taxon {
        varchar taxonID PK
        varchar scientificName
        varchar canonicalName
        varchar taxonomicStatus
        varchar acceptedNameUsageID
        varchar datasetID
    }
    occurrence {
        varchar occurrenceID PK
        varchar scientificName
        timestamp eventDate
        double decimalLatitude
        double decimalLongitude
        varchar datasetID
    }
    ingest_runs {
        varchar id PK
        varchar source
        varchar status
        varchar dwcaTitle
        bigint recordsRead
    }
```

### Colunas que o projeto acrescenta

| Coluna | Tabela | Conteúdo |
|---|---|---|
| `canonicalName` | `taxon` | Nome sem autoria, como `Paubrasilia echinata` |
| `flatScientificName` | `taxon` | Nome completo em minúsculas, só com letras ASCII e dígitos |
| `hasSuspectCoordinates` | `occurrence` | Verdadeiro se a latitude ou a longitude é impossível |
| `ingestRunId`, `ingestedAt` | as duas | Carga que gravou o registro |

`datasetID` é a `tag` da fonte em `ipt_sources.csv`. Nas coleções estrangeiras, começa por `gbif:`.

## Cuidados

- **`occurrence` não tem chave para `taxon`.** O `taxonID` de uma ocorrência é o publicado pela coleção. Para cruzar, use o nome, como nos exemplos.
- **Um nome pode aparecer mais de uma vez em `taxon`.** Há homônimos e sinônimos com o mesmo `canonicalName`. Filtre por `taxonomicStatus` e `taxonRank`, e confira contagens que dependam do cruzamento.
- **Endemismo e domínios existem só para a Flora e Funga.** No arquivo da Fauna, `endemism` e `phytogeographicDomains` ficam vazios.
- **`country` e `stateProvince` seguem a grafia de cada coleção.** `Brasil`, `Brazil` e `BRASIL` convivem.
- **Datas só com ano viram 1º de janeiro.** Datas erradas na origem também permanecem: na carga de demonstração, a mais antiga é do ano 1010.
- **O mesmo espécime pode aparecer duas vezes**, se a coleção o publica em dois IPTs com identificadores diferentes.

## Consultas

Abra o banco com a [CLI do DuckDB](https://duckdb.org/docs/installation/):

```bash
duckdb -readonly biodiversidade.duckdb
```

Durante uma carga, o arquivo fica reservado para o programa. Consulte depois que ela terminar.

### Ficha de uma espécie

```sql
SELECT taxonID, scientificName, endemism,
       phytogeographicDomains AS dominios,
       list_sort(d.occurrence) AS estados
FROM taxon t
JOIN taxon_distribution d USING (taxonID)
WHERE canonicalName = 'Paubrasilia echinata';
```

### Nome aceito de um sinônimo

```sql
SELECT s.scientificName AS sinonimo, a.scientificName AS aceito
FROM taxon s
JOIN taxon a ON a.taxonID = s.acceptedNameUsageID
WHERE s.canonicalName = 'Caesalpinia echinata';
```

### Espécies endêmicas por estado (Flora e Funga)

```sql
SELECT uf, count(DISTINCT t.taxonID) AS especies
FROM taxon t
JOIN taxon_distribution d USING (taxonID), unnest(d.occurrence) AS u(uf)
WHERE d.endemism = 'Endemica'
  AND t.taxonRank = 'species' AND t.taxonomicStatus = 'accepted'
GROUP BY uf ORDER BY especies DESC;
```

### Registros por década

```sql
SELECT year(eventDate) // 10 * 10 AS decada, count(*) AS registros
FROM occurrence
WHERE year(eventDate) BETWEEN 1800 AND 2029
GROUP BY decada ORDER BY decada;
```

### Exportar registros com coordenadas

```sql
COPY (
  SELECT occurrenceID, scientificName, eventDate,
         decimalLatitude, decimalLongitude, datasetName
  FROM occurrence
  WHERE genus = 'Paubrasilia'
    AND decimalLatitude IS NOT NULL AND decimalLongitude IS NOT NULL
    AND NOT hasSuspectCoordinates
) TO 'paubrasilia.csv' (HEADER);
```

### Última carga de cada fonte

```sql
SELECT source, status, finishedAt, recordsRead, errorMessage
FROM ingest_runs
QUALIFY row_number() OVER (PARTITION BY source ORDER BY startedAt DESC) = 1
ORDER BY finishedAt DESC;
```
