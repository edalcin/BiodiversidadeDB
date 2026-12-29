---
type: ADR
title: "Coleções estrangeiras via download do GBIF"
description: "Como entram as coletas do Brasil guardadas em coleções de outros países."
tags: [adr, fontes]
status: stable
---

# Coleções estrangeiras via download do GBIF

Coletas feitas no Brasil e guardadas em herbários e coleções zoológicas de outros países entram por um download de ocorrências do GBIF, e não pelo `ipt_sources.csv`: o arquivo de cada instituição traz a coleção do mundo inteiro, e só o GBIF permite filtrar antes de baixar. Isso substitui o material repatriado que vinha do REFLORA.

**Filtro.** `COUNTRY = BR`, `BASIS_OF_RECORD = PRESERVED_SPECIMEN`, `PUBLISHING_COUNTRY` diferente de `BR`. Ficam de fora dois datasets de sequências genéticas (INSDC), que se declaram `PRESERVED_SPECIMEN` sem ser coleção. Em 2026-12-29 eram cerca de 3,3 milhões de registros.

**Execução.** O GBIF monta o arquivo de forma assíncrona. O pedido é feito no início da execução e o resultado é ingerido por último. Um download idêntico do mesmo usuário com menos de 7 dias é reaproveitado, e um download já ingerido é pulado. Falha no GBIF não afeta as fontes IPT nem os dados estrangeiros já gravados. Sem `GBIF_USER` e `GBIF_PWD`, a etapa não roda.

**Identidade.** `datasetID` é `gbif:<datasetKey>` e `datasetName` é o título do dataset, de modo que a coleção de origem fica em cada registro. O delete-not-seen atua sobre todo o prefixo `gbif:`. O `occurrenceID` do publicador é mantido se for global (URI, URN ou UUID); caso contrário, usa-se `https://www.gbif.org/occurrence/<gbifID>`, porque números locais de instituições diferentes se sobrescreveriam. `country` é gravado como `Brasil`, já que o arquivo do GBIF só traz `countryCode`.

**Taxonomia.** O `scientificName` é o interpretado pelo GBIF, não o original da etiqueta.

**Citação.** O DOI do download fica em `ingest_runs.dwcaTitle` e no relatório final. Deve ser citado por quem usar os dados.
