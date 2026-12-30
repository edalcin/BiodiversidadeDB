---
type: ADR
title: "Rastro das alterações em dois níveis"
description: "Por que correções são registradas por ocorrência e padronizações só em resumo."
tags: [adr, limpeza, rastreabilidade]
status: stable
---

# Rastro das alterações em dois níveis

Correções e preenchimentos geram uma linha por campo alterado em cada ocorrência, com valor original, valor novo, tipo, regra e evidência. Padronizações geram só um resumo: uma linha por troca de valor, com a regra e a contagem de registros. A fronteira é mecânica: se o mesmo valor original sempre vira o mesmo valor novo, sem depender do resto do registro, é padronização, mesmo que o original seja um erro de escrita, como `Animallia`.

**Alternativa recusada.** Registrar tudo por ocorrência, com uma coluna de tipo. Daria um só mecanismo e o histórico completo sem a RAW, ao custo de milhões de linhas de trocas repetidas: `POACEAE` para `Poaceae` e casos iguais somam 2,6 milhões, e `Brazil` para `Brasil`, 1,1 milhão. O autor preferiu o registro enxuto.

**Consequências.** Sem a RAW correspondente, não é possível saber qual ocorrência tinha a grafia original nem desfazer uma padronização. O relatório da rodada conta as padronizações também por conjunto de dados, para que o erro possa ser informado à coleção.
