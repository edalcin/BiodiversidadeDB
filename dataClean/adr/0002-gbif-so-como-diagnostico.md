---
type: ADR
title: "GBIF só como diagnóstico dos nomes"
description: "Por que os catálogos nacionais definem o nome aceito e o GBIF só decide o destino dos nomes que eles não têm."
tags: [adr, limpeza, taxonomia]
status: stable
---

# GBIF só como diagnóstico dos nomes

A Flora e Funga do Brasil e o Catálogo Taxonômico da Fauna do Brasil são a única autoridade para o nome aceito. A lista de nomes do GBIF é consultada apenas para os nomes que eles não têm. Se o GBIF reconhece o nome, o registro fica na base limpa, marcado como fora do catálogo nacional. Se não reconhece, e a grafia não pôde ser corrigida, o nome é suspeito e o registro é rejeitado. O GBIF nunca altera um valor do registro.

**Alternativas recusadas.** Usar só os catálogos nacionais dispensaria uma referência externa, mas não separaria um nome legítimo ausente deles, como o antigo `Bufo marinus`, de um texto sem sentido. Dar ao GBIF o mesmo peso resolveria mais nomes, mas misturaria duas opiniões taxonômicas em `acceptedNameUsage`. O IBGE 2025 também valida o nome pela referência nacional e usa o GBIF à parte.

**Consequências.** O projeto passa a depender de uma lista do GBIF, que precisa ser baixada e ter a versão registrada em cada rodada: trocar a versão pode mudar quais registros são rejeitados. Uma espécie recém-descrita, ausente das duas listas, vai para a curadoria mesmo estando certa.

**Atualização de 2027-01-01.** A lista é o Catalogue of Life (COL XR), que o GBIF passou a usar no lugar do Backbone. Ela também pode impedir a correção de uma grafia, mas nunca a justifica: o valor corrigido vem sempre do catálogo nacional ([decisões](../decisoes-nome-reconhecido.md)).
