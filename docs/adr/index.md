# Decisões de arquitetura

- [DuckDB em vez de SQLite](./0001-duckdb-sobre-sqlite.md) - Por que o banco é DuckDB, e não SQLite.
- [Script único e sequencial em vez de três binários](./0002-script-unico-sequencial.md) - Por que um só programa processa todas as fontes, uma de cada vez.
- [Esquema fixo Darwin Core em vez de passthrough](./0003-esquema-fixo-darwin-core.md) - Por que as tabelas têm colunas Darwin Core fixas.
- [Tabelas normalizadas para extensões de táxon](./0004-tabelas-normalizadas-para-extensoes.md) - Por que cada extensão de táxon tem a sua tabela.
- [Atualização de ipt_sources.csv via flag manual, isolada por host](./0005-atualizacao-manual-de-ipt-sources.md) - Substituída pela 0006. Atualização do CSV por flag manual.
- [Atualização das fontes antes de cada ingestão, com GBIF e só PRESERVED_SPECIMEN](./0006-atualizacao-de-fontes-antes-da-ingestao.md) - Como o CSV de fontes se atualiza antes de cada carga, e o que entra nele.
- [Coleções estrangeiras via download do GBIF](./0007-colecoes-estrangeiras-via-download-do-gbif.md) - Como entram as coletas do Brasil guardadas em coleções de outros países.
- [Resultados publicados pelo GitHub Pages deste repositório](./0008-resultados-no-github-pages.md) - Onde e com que ferramentas saem as páginas e o PDF de cada edição anual.
