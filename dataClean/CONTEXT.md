---
type: Glossary
title: "Glossário da limpeza pós-ingestão"
description: "Termos da limpeza e qualificação das ocorrências, e os sinônimos a evitar."
---

# Limpeza e qualificação das ocorrências

Processo posterior à ingestão, que testa, corrige e classifica as ocorrências já harmonizadas. Os termos gerais do projeto estão no [glossário principal](../CONTEXT.md).

## Language

**Base RAW**:
A base gerada pela ingestão, já harmonizada e nunca alterada pela limpeza.
_Avoid_: "dados brutos", porque a Harmonização já aconteceu.

**Rotina de limpeza**:
Cada um dos três processos independentes, Taxonomy, Space e Time, que testam e corrigem uma dimensão das ocorrências da Base RAW.
_Avoid_: "etapa", porque não há ordem entre elas.

**Consolidação**:
O processo que junta os resultados das três Rotinas de limpeza, aplica os testes que cruzam dimensões e separa a Base limpa da Base de rejeitados.
_Avoid_: "quarta rotina".

**Registro incompleto**:
Ocorrência em que falta informação, como coordenada ou data, sem que haja erro. Fica na Base limpa, com marcação do que falta.
_Avoid_: "registro inválido".

**Registro rejeitado**:
Ocorrência com um valor presente errado ou suspeito que nenhuma rotina conseguiu corrigir. Vai para a curadoria de especialistas.
_Avoid_: "registro excluído": nada é apagado.

**Base limpa**:
A base final com todas as ocorrências que não foram rejeitadas, inclusive as incompletas.

**Base de rejeitados**:
A base final com os Registros rejeitados e os motivos de cada rejeição.
