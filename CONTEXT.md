---
type: Glossary
title: "Glossário do Biodiversidade.Online"
description: "Termos do domínio e os sinônimos a evitar."
---

# Biodiversidade.Online — Base DuckDB de Espécies e Ocorrências

Ferramenta de linha de comando que baixa dados de fauna, flora e ocorrências publicados por fontes IPT em Darwin Core Archive, harmoniza esses dados e os grava em um único arquivo DuckDB, com nomes de atributo no padrão Darwin Core.

## Language

**Fonte IPT**:
Um repositório publicado via IPT (Integrated Publishing Toolkit) que expõe um Darwin Core Archive baixável por HTTP. Cada fonte tem uma `tag` (identificador estável) e um `tipo` (`taxa` ou `ocorrencias`).
_Avoid_: "dataset" ou "repositório" isolado sem deixar claro que é uma fonte IPT.

**Inventário do IPT**:
A lista de recursos publicados por um IPT, obtida do endpoint `inventory/v2/dataset?type=dwca` daquele host. Usada para descobrir e atualizar as linhas de `ipt_sources.csv` (uma por recurso `core=OCCURRENCE` formado principalmente por `PRESERVED_SPECIMEN`), nunca para preencher campos que a API não fornece (`kingdom`, `repositorio` continuam curados à mão).
_Avoid_: "catálogo" isolado sem indicar que é por host IPT, não um catálogo global. O catálogo global é o registro do GBIF, que complementa os inventários e preenche a coluna `url_gbif`.

**Coleção estrangeira**:
Herbário ou coleção zoológica de instituição de fora do Brasil com espécimes coletados no país. Vem de um download filtrado do GBIF, não de uma Fonte IPT; seus registros têm `datasetID` com prefixo `gbif:`.
_Avoid_: "repatriado" (termo do REFLORA e dos extratos do SiBBr, que não são mais fontes).

**Harmonização**:
O processo de normalizar um registro bruto de uma Fonte IPT para o vocabulário, os tipos e a estrutura do Darwin Core antes da gravação no banco — inclui coerção de tipos, tradução PT→EN de valores canônicos, filtragem de táxons não-folha, e descarte de campos fora do padrão DwC.
_Avoid_: "limpeza" sozinho (é mais amplo que limpeza: também envolve tradução e enriquecimento).

**Execução (Ingest Run)**:
Uma passada completa do script sobre uma Fonte IPT, registrada na tabela `ingest_runs` com contadores, status e metadados do pacote DwC-A (para permitir pular execuções cuja versão não mudou).
_Avoid_: "job", "task" isolados sem indicar que é uma execução de ingestão auditada.

**Versão do DwC-A**:
A versão que o IPT dá a cada publicação de um recurso, como `1.72`, gravada como texto em `dwcaVersion`. Em `dataset`, é a dos dados que estão no banco; em `ingest_runs`, a de cada execução.
_Avoid_: confundir com `dateStamp`, a data de criação dos metadados.

**Taxon / Occurrence (núcleo)**:
As duas classes centrais do Darwin Core que este projeto persiste como tabelas próprias (`taxon`, `occurrence`), com colunas fixas correspondendo aos termos DwC — não um passthrough livre de qualquer campo que a fonte trouxer. O `taxonID` leva um prefixo de origem: `P` (Flora) ou `A` (Fauna).

**Tabela de extensão**:
Tabela DuckDB que espelha uma extensão DwC-A do núcleo `taxon` (ex.: `taxon_vernacular_name`, `taxon_distribution`), ligada por `taxonID`, contendo valores já harmonizados — não uma cópia crua do arquivo de extensão.

**Edição**:
O conjunto de páginas, PDF e dados publicado uma vez por ano, identificado pelo último ano dos dados que analisa: a edição 2026 analisa os dados até 2026.
_Avoid_: "versão" (é a do DwC-A, da base ou do programa) e "rodada" (é a da limpeza).

**Relatório da edição**:
Um dos temas de uma Edição, com a sua pergunta e o seu Resumo executivo. É uma página no site e um capítulo no PDF, com o mesmo texto.
_Avoid_: "relatório" isolado quando puder ser confundido com o relatório de rodada, o do curador ou o do catálogo.

**Resumo executivo**:
Página de formato fixo que abre um Relatório da edição, escrita para quem decide e não é da área. A Edição tem também o seu, de duas páginas.
