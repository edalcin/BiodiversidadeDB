---
type: ADR
title: "Atualização das fontes antes de cada ingestão, com GBIF e só PRESERVED_SPECIMEN"
description: "Como o CSV de fontes se atualiza antes de cada carga, e o que entra nele."
tags: [adr, fontes]
status: stable
---

# Atualização das fontes antes de cada ingestão, com GBIF e só PRESERVED_SPECIMEN

Substitui o [ADR 0005](0005-atualizacao-manual-de-ipt-sources.md).

Toda execução atualiza o `ipt_sources.csv` antes de ingerir. `-update-sources` faz só a atualização; `-skip-update-sources` ingere com o CSV como está; `-dry-run` mostra o plano sem gravar. A preocupação do ADR 0005 continua atendida: se o GBIF não responde, o CSV fica intacto e a ingestão segue com ele; se um IPT não responde, as linhas dele ficam intactas.

**De onde vêm as fontes de ocorrência.** Do inventário de quatro IPTs (`sibbr`, `colecoes-cientificas`, `jabot` e speciesLink) e dos datasets `OCCURRENCE` de publicadores brasileiros registrados no GBIF. O Herbário Virtual REFLORA é sempre ignorado: não entra pelo GBIF e suas linhas são retiradas do CSV. Do GBIF também ficam de fora os suplementos de revista da Pensoft e o `rb_caatinga` (recorte do `jbrj_rb`). Os extratos repatriados do SiBBr (`repatriados_brasil_*` e `tropicos_01`) também são sempre ignorados: são cópias antigas do GBIF e do Tropicos, cujos registros já vêm do download do GBIF ([ADR 0007](0007-colecoes-estrangeiras-via-download-do-gbif.md)). Linhas de IPTs sem inventário consultado permanecem no CSV, porque há coleções não publicadas no GBIF.

**O que entra.** Só recursos com núcleo `Occurrence` (sem `SAMPLING_EVENT`) em que ao menos metade dos registros é `PRESERVED_SPECIMEN`. A contagem vem do GBIF; para o que o GBIF não indexou, de uma amostra de até 5.000 registros do próprio DwC-A. O subtipo declarado no EML não é usado: `Specimen` inclui fósseis e culturas vivas, e há herbário declarado como `Observation`. O critério vale para a fonte, não para o registro: a ingestão não filtra `basisOfRecord`.

**Tag única.** A `tag` é o `datasetID` no DuckDB; duas fontes com a mesma tag apagariam os registros uma da outra no delete-not-seen. Quando dois IPTs publicam a mesma tag, fica um só, na ordem de `inventoryHosts` (JABOT antes de speciesLink). Arquivo vazio e IPT sem inventário consultado perdem para os demais.

**Coluna `url_gbif`.** URL do DwC-A registrada no GBIF para o recurso. Vazia significa que ele não foi encontrado entre os datasets considerados do GBIF. `nome`, `kingdom` e `repositorio` das linhas existentes são preservados.

**Limite.** A busca no GBIF cobre só publicadores brasileiros. Material do Brasil em coleções estrangeiras vem por outro caminho ([ADR 0007](0007-colecoes-estrangeiras-via-download-do-gbif.md)).

**Consequência.** Retirar uma fonte do CSV não apaga do DuckDB os registros já ingeridos dela.
