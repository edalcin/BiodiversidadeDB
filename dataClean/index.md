---
type: Index
title: "Limpeza e qualificação das ocorrências"
description: "Índice da especificação das rotinas de limpeza pós-ingestão: processo, glossário e pesquisas."
status: draft
---

# Limpeza e qualificação das ocorrências

Especificação, ainda em andamento, das rotinas que vão testar, corrigir e classificar as ocorrências depois da carga. Nada foi implementado. As decisões ficam nos tickets do [mapa do processo](https://github.com/edalcin/BiodiversidadeDB/issues/137).

- [Processo](./processo.md) - Diagramas do fluxo e do destino de cada registro.
- [Glossário](./CONTEXT.md) - Base RAW, rotina de limpeza, registro incompleto e registro rejeitado.

## Pesquisas

- [Problemas da base RAW por dimensão](./pesquisa/medicao-da-raw.md) - Quantos registros têm cada problema, com exemplos reais.
- [Testes do bdc e do CoordinateCleaner](./pesquisa/testes-bdc-coordinatecleaner.md) - Regra, limiar e efeito de cada teste.
- [Critérios do IBGE e estrutura de Veiga 2017](./pesquisa/criterios-ibge-e-veiga.md) - O que o IBGE exige em 2022 e 2025.
- [Dados geográficos de referência](./pesquisa/dados-geograficos-de-referencia.md) - Limites, sedes municipais e a extensão `spatial`.

Os PDFs das fontes estão em [`docs/referencias/`](../docs/referencias/). Os direitos de cada um são dos seus autores e editores; a licença GPL do projeto não se aplica a eles.
