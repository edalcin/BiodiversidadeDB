package main

// resumoViews normalizes, only for display, values that the database keeps as
// each collection published them. Nothing is written to the database.
var resumoViews = []string{
	`CREATE TEMP TABLE uf_nome AS
	SELECT sigla, nome, unnest([
		chave, lower(sigla), chave || lower(sigla), chave || 'state',
		'estadode' || chave, 'estadodo' || chave, 'estadoda' || chave
	]) AS variante
	FROM (
		SELECT *, lower(regexp_replace(strip_accents(nome), '[^A-Za-z]', '', 'g')) AS chave
		FROM (VALUES
			('AC','Acre'), ('AL','Alagoas'), ('AP','Amapá'), ('AM','Amazonas'), ('BA','Bahia'),
			('CE','Ceará'), ('DF','Distrito Federal'), ('ES','Espírito Santo'), ('GO','Goiás'),
			('MA','Maranhão'), ('MT','Mato Grosso'), ('MS','Mato Grosso do Sul'), ('MG','Minas Gerais'),
			('PA','Pará'), ('PB','Paraíba'), ('PR','Paraná'), ('PE','Pernambuco'), ('PI','Piauí'),
			('RJ','Rio de Janeiro'), ('RN','Rio Grande do Norte'), ('RS','Rio Grande do Sul'),
			('RO','Rondônia'), ('RR','Roraima'), ('SC','Santa Catarina'), ('SP','São Paulo'),
			('SE','Sergipe'), ('TO','Tocantins')
		) AS v(sigla, nome)
	)`,

	// year fills in for the records whose eventDate could not be parsed.
	// (0, 0) is a placeholder for missing coordinates, not a place.
	`CREATE TEMP VIEW registro AS
	SELECT *,
		CASE
			WHEN kingdom IN ('Animalia', 'Animallia', 'Animmalia', 'Animal', 'Metazoa') THEN 'animais'
			WHEN kingdom = 'Plantae' THEN 'plantas'
			WHEN kingdom = 'Fungi' THEN 'fungos'
			ELSE 'outros'
		END AS grupo,
		coalesce(year("eventDate"), "year") AS ano,
		coalesce("decimalLatitude" IS NOT NULL AND "decimalLongitude" IS NOT NULL
			AND NOT coalesce("hasSuspectCoordinates", false)
			AND NOT ("decimalLatitude" = 0 AND "decimalLongitude" = 0), false) AS coordenada_util,
		coalesce("countryCode" IN ('BR', 'BRA')
			OR regexp_replace(lower(country), '[^a-z]', '', 'g') SIMILAR TO '(bra[sz]il.*|.*republicofbrazil)', false) AS no_brasil,
		lower(regexp_replace(strip_accents("stateProvince"), '[^A-Za-z]', '', 'g')) AS estado_chave
	FROM occurrence`,

	`CREATE TEMP VIEW especie AS
	SELECT *, CASE kingdom WHEN 'Animalia' THEN 'animais' WHEN 'Plantae' THEN 'plantas' WHEN 'Fungi' THEN 'fungos' END AS grupo
	FROM taxon
	WHERE "taxonRank" = 'species' AND "taxonomicStatus" = 'accepted'`,
}

// resumoQueries maps each key of window.RESUMO to its query.
var resumoQueries = map[string]string{
	"geral": `SELECT
		(SELECT strftime(max("finishedAt"), '%Y-%m-%d') FROM ingest_runs) AS carga,
		(SELECT count(*) FROM taxon) AS nomes,
		(SELECT count(*) FROM especie) AS especies,
		(SELECT count(*) FROM occurrence) AS registros,
		(SELECT count(DISTINCT "datasetID") FROM occurrence) AS conjuntos,
		(SELECT count(DISTINCT "datasetID") FROM occurrence WHERE "datasetID" LIKE 'gbif:%') AS conjuntos_estrangeiros,
		(SELECT count(*) FROM occurrence WHERE "datasetID" LIKE 'gbif:%') AS registros_estrangeiros`,

	"catalogos": `SELECT d.title AS titulo, d."dwcaVersion" AS versao, d."pubDate" AS publicado
		FROM dataset d WHERE d."datasetID" IN (SELECT DISTINCT "datasetID" FROM taxon) ORDER BY titulo`,

	"nomes": `SELECT
			CASE kingdom WHEN 'Animalia' THEN 'animais' WHEN 'Plantae' THEN 'plantas' WHEN 'Fungi' THEN 'fungos' ELSE 'outros' END AS grupo,
			count(*) FILTER ("taxonomicStatus" = 'accepted' AND "taxonRank" = 'species') AS especies,
			count(*) FILTER ("taxonomicStatus" = 'accepted' AND "taxonRank" <> 'species') AS infra,
			count(*) FILTER ("taxonomicStatus" = 'synonym') AS sinonimos,
			count(*) FILTER ("taxonomicStatus" IS NULL OR "taxonomicStatus" NOT IN ('accepted', 'synonym')) AS sem_situacao
		FROM taxon GROUP BY 1 ORDER BY count(*) DESC`,

	"classes": `SELECT "class" AS classe, grupo, count(*) AS especies
		FROM especie WHERE "class" IS NOT NULL
		GROUP BY ALL ORDER BY especies DESC, classe LIMIT 15`,

	"endemismo": `SELECT
			count(*) AS nativas,
			count(*) FILTER (d.endemism = 'Endemica') AS endemicas,
			count(*) FILTER (d.endemism = 'Não endemica') AS nao_endemicas
		FROM especie JOIN taxon_distribution d USING ("taxonID")
		WHERE grupo = 'plantas' AND d.origin = 'Nativa'`,

	"dominios": `SELECT dominio, count(DISTINCT "taxonID") AS especies,
			count(DISTINCT "taxonID") FILTER (endemism = 'Endemica') AS endemicas
		FROM (
			SELECT "taxonID", d.endemism, unnest(d."phytogeographicDomains") AS dominio
			FROM especie JOIN taxon_distribution d USING ("taxonID")
			WHERE grupo = 'plantas' AND d.origin = 'Nativa'
		) GROUP BY 1 ORDER BY especies DESC`,

	"estados": `WITH especies AS (
			SELECT right(uf, 2) AS sigla,
				count(DISTINCT "taxonID") FILTER (grupo = 'animais') AS animais,
				count(DISTINCT "taxonID") FILTER (grupo = 'plantas') AS plantas,
				count(DISTINCT "taxonID") FILTER (grupo = 'fungos') AS fungos
			FROM (SELECT "taxonID", grupo, unnest(d.occurrence) AS uf
				FROM especie JOIN taxon_distribution d USING ("taxonID"))
			GROUP BY 1
		), registros AS (
			SELECT u.sigla, count(*) AS registros
			FROM registro r JOIN uf_nome u ON u.variante = r.estado_chave
			WHERE r.no_brasil GROUP BY 1
		)
		SELECT n.sigla, n.nome, coalesce(animais, 0) AS animais, coalesce(plantas, 0) AS plantas,
			coalesce(fungos, 0) AS fungos, coalesce(registros, 0) AS registros
		FROM (SELECT DISTINCT sigla, nome FROM uf_nome) n
		LEFT JOIN especies USING (sigla) LEFT JOIN registros USING (sigla)
		ORDER BY registros DESC`,

	"grupos": `SELECT grupo, count(*) AS registros FROM registro GROUP BY 1 ORDER BY registros DESC`,

	"decadas": `SELECT (ano // 10 * 10)::INTEGER AS decada,
			count(*) FILTER (grupo = 'animais') AS animais,
			count(*) FILTER (grupo = 'plantas') AS plantas,
			count(*) FILTER (grupo = 'fungos') AS fungos,
			count(*) FILTER (grupo = 'outros') AS outros
		FROM registro WHERE ano BETWEEN 1800 AND year(current_date)
		GROUP BY 1 ORDER BY 1`,

	// Half-degree cells, identified by their south-west corner.
	"celulas": `SELECT floor("decimalLatitude" * 2) / 2 AS lat, floor("decimalLongitude" * 2) / 2 AS lon, count(*) AS n
		FROM registro
		WHERE no_brasil AND coordenada_util AND "decimalLatitude" >= -34 AND "decimalLatitude" < 6
			AND "decimalLongitude" >= -74.5 AND "decimalLongitude" < -28
		GROUP BY ALL ORDER BY n DESC, lat, lon`,

	// The nomenclature codes allow two names for some plant families.
	"familias": `SELECT CASE nome
				WHEN 'LEGUMINOSAE' THEN 'FABACEAE' WHEN 'COMPOSITAE' THEN 'ASTERACEAE'
				WHEN 'GRAMINEAE' THEN 'POACEAE' WHEN 'PALMAE' THEN 'ARECACEAE'
				WHEN 'LABIATAE' THEN 'LAMIACEAE' WHEN 'GUTTIFERAE' THEN 'CLUSIACEAE'
				WHEN 'CRUCIFERAE' THEN 'BRASSICACEAE' WHEN 'UMBELLIFERAE' THEN 'APIACEAE'
				ELSE nome END AS familia,
			grupo, count(*) AS registros
		FROM (SELECT upper(trim(strip_accents(family))) AS nome, grupo FROM registro WHERE grupo <> 'outros')
		WHERE nome SIMILAR TO '[A-Z]+(ACEAE|IDAE|AE)'
		GROUP BY ALL ORDER BY registros DESC, familia LIMIT 15`,

	"colecoes": `SELECT coalesce(d.title, o."datasetID") AS titulo, o."datasetID" LIKE 'gbif:%' AS estrangeira, count(*) AS registros
		FROM occurrence o LEFT JOIN dataset d USING ("datasetID")
		GROUP BY ALL ORDER BY registros DESC, titulo LIMIT 15`,

	"completude": `SELECT
			count(*) FILTER (ano BETWEEN 1500 AND year(current_date)) AS ano,
			count(*) FILTER (coordenada_util) AS coordenada,
			count(*) FILTER (no_brasil) AS no_brasil,
			count(*) FILTER (no_brasil AND estado_chave IN (SELECT variante FROM uf_nome)) AS estado,
			count("scientificName") AS nome,
			count(nullif("specificEpithet", '')) AS epiteto,
			count(nullif(municipality, '')) AS municipio,
			count(nullif("identifiedBy", '')) AS determinador,
			count(nullif("associatedMedia", '')) AS midia
		FROM registro`,
}
