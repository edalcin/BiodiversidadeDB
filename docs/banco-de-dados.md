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
    dataset ||--o{ occurrence : datasetID
    dataset ||--o{ taxon : datasetID
    ingest_runs ||--o{ dataset : ingestRunId
    dataset {
        varchar datasetID PK
        varchar dwcaVersion
        varchar title
        varchar pubDate
        varchar license
        varchar citation
        varchar ingestRunId
    }
    ingest_runs {
        varchar id PK
        varchar source
        varchar status
        varchar dwcaVersion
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

### Metadados e versão de cada conjunto de dados

`dataset` tem uma linha por `datasetID`, com o que o `eml.xml` do Darwin Core Archive informa. Ela descreve a versão **que está no banco**, que pode não ser a última publicada. As ligações com `taxon`, `occurrence` e `ingest_runs` são por valor, sem chave estrangeira declarada.

| Colunas | Conteúdo |
|---|---|
| `dwcaVersion` | Versão do arquivo no IPT, como `1.72` |
| `title`, `abstract`, `keywords`, `language` | Descrição do recurso |
| `pubDate` | Data de publicação da versão |
| `organizationName`, `creators`, `contacts` | Instituição do primeiro criador e nomes das pessoas |
| `citation`, `license`, `rights` | Como citar, URL da licença e texto dos direitos |
| `geographicCoverage`, `westBoundingCoordinate` e as outras três | Área coberta; as coordenadas envolvem todas as áreas informadas |
| `taxonomicCoverage`, `temporalCoverage` | Grupos e período; o período segue a ISO 8601 (`início/fim`) |
| `maintenanceUpdateFrequency` | Frequência de atualização declarada |
| `packageId`, `alternateIdentifiers`, `dwcaUrl`, `logoUrl` | Identificadores e endereços |
| `metadataCreated` | Criação dos metadados (`dateStamp`), não da versão |
| `ingestRunId` | Carga que gravou os dados |

- **`dwcaVersion` é texto.** `1.10` vem depois de `1.9`. Para ordenar, use `string_split(dwcaVersion, '.')::INT[]`.
- **A versão vem do fim do `packageId`** (`.../v1.72`). O GBIF troca esse identificador nos datasets do seu download; neles, a versão vem da citação que o próprio GBIF gera e fica vazia quando ele não a informa.
- **E-mails, telefones e endereços** das pessoas não são gravados.
- `ingest_runs.dwcaVersion` guarda a versão de cada carga, e forma o histórico.

## Cuidados

- **`occurrence` não tem chave para `taxon`.** O `taxonID` de uma ocorrência é o publicado pela coleção. Para cruzar, use o nome, como nos exemplos.
- **Um nome pode aparecer mais de uma vez em `taxon`.** Há homônimos e sinônimos com o mesmo `canonicalName`. Filtre por `taxonomicStatus` e `taxonRank`, e confira contagens que dependam do cruzamento.
- **Endemismo, domínios e vegetação existem só para a Flora e Funga.** No arquivo da Fauna, `endemism`, `phytogeographicDomains` e `vegetationType` ficam vazios.
- **`habitat` muda de sentido entre as bases.** Na Flora, é o substrato, como `Terrícola` e `Rupícola`. Na Fauna, reúne ambiente e microambiente, como `MARINHO` e `FOSSORIAL`.
- **Táxon em `taxon_distribution` pode não ter estado.** Na Flora, a linha também existe quando só a vegetação foi informada.
- **Bancos com a Flora carregada antes de 2027-01-01 têm `lifeForm` errado.** A coluna guarda pedaços de JSON, e `habitat` e `vegetationType` ficam vazios na Flora. A correção só chega ao banco quando uma versão nova da Flora é carregada, porque a carga ignora a versão que já está nele.
- **`country` e `stateProvince` seguem a grafia de cada coleção.** `Brasil`, `Brazil` e `BRASIL` convivem.
- **Datas só com ano viram 1º de janeiro.** Datas erradas na origem também permanecem: na carga de demonstração, a mais antiga é do ano 1010.
- **`eventDate` pode estar vazio mesmo com `year` preenchido.** São 2.467.481 registros. Use `coalesce(year, year(eventDate))` para o ano da coleta. Outros problemas estão medidos em [Problemas da base RAW](../dataClean/pesquisa/medicao-da-raw.md).
- **O mesmo espécime pode aparecer duas vezes**, se a coleção o publica em dois IPTs com identificadores diferentes.
- **Uma coleta pode somar várias ocorrências.** Duplicatas enviadas a herbários diferentes têm cada uma o seu registro, com dados que podem divergir. Contar linhas não é contar coletas. O tratamento está em estudo em [Coletas numeradas](../dataClean/processo.md#coletas-numeradas-e-duplicatas-de-herbário).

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

### Nome aceito ou válido de um sinônimo

```sql
SELECT s.scientificName AS sinonimo, a.scientificName AS aceito_ou_valido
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

### Versão, licença e citação de cada fonte

```sql
SELECT datasetID, dwcaVersion, title, pubDate, license, citation
FROM dataset
ORDER BY title;
```

### Versão do arquivo de onde veio um registro

```sql
SELECT o.occurrenceID, d.title, d.dwcaVersion, d.pubDate
FROM occurrence o
JOIN dataset d USING (datasetID)
WHERE o.genus = 'Paubrasilia';
```

### Última carga de cada fonte

```sql
SELECT source, status, dwcaVersion, finishedAt, recordsRead, errorMessage
FROM ingest_runs
QUALIFY row_number() OVER (PARTITION BY source ORDER BY startedAt DESC) = 1
ORDER BY finishedAt DESC;
```
