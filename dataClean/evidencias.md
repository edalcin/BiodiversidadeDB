---
type: Reference
title: "Verificação de evidências das bases taxonômicas"
description: "Especificação da etapa que confere se as ocorrências comprovam o que a Flora e Funga do Brasil e o Catálogo Taxonômico da Fauna do Brasil declaram para cada espécie: regras, exemplos, dados gerados, página e comando."
tags: [verificacao-de-evidencias, especificacao, flora, fauna, uf, bioma, relatorio]
status: stable
---

# Verificação de evidências das bases taxonômicas

Especificação aprovada pelo responsável em 2027-01-02. Nada foi implementado. Reúne as decisões do [mapa da verificação](https://github.com/edalcin/BiodiversidadeDB/issues/168), tomadas em 2027-01-02. Os motivos e as alternativas recusadas ficam nos documentos de decisão, ligados em cada seção. Os termos estão no [glossário](./CONTEXT.md).

## O que é

A Flora e Funga do Brasil e o Catálogo Taxonômico da Fauna do Brasil declaram, para cada espécie, onde ela ocorre e como ela é. Esta etapa procura, nas coletas da base limpa, a **evidência** de cada declaração. Responde a duas perguntas:

1. **O que o catálogo declara tem coleta que o comprove?** Se não tem, é uma **inconsistência**.
2. **Há coleta onde o catálogo não declara a espécie?** Se há, é uma **ocorrência fora do declarado**.

Nenhuma das duas quer dizer que o catálogo esteja errado. A falta de coleta publicada não prova ausência, e uma coleta pode ser de planta cultivada ou ter a identificação errada. A etapa mostra os fatos, e quem mantém o catálogo avalia.

```mermaid
flowchart TD
    subgraph E["Entrada"]
        L[("Base limpa")]
        R[("Base de rejeitados")]
        T[("Flora e Fauna,<br/>copiadas da RAW")]
    end
    E --> P1["1. Liga cada ocorrência<br/>a uma espécie"]
    P1 --> P2["2. Separa evidência<br/>de indício"]
    P2 --> P3["3. Define a UF e o<br/>bioma de cada coleta"]
    P3 --> P4["4. Compara com<br/>o declarado"]
    P4 --> B[("Base da verificação")]
    B --> W["Página por espécie"]
```

## 1. Ligar a ocorrência à espécie

[Decisão](./decisoes-ligacao.md). A unidade é a **espécie com nome aceito, na Flora, ou válido, na Fauna**, com as suas infraespécies reunidas. A ligação usa o `acceptedNameUsageID` que a rotina Taxonomy preencheu. Não há um segundo método de comparar nomes.

| O registro traz | Serve como |
| --- | --- |
| Nome aceito ou válido da espécie ou de uma infraespécie dela, ou um sinônimo que leva a um só nome | Evidência |
| Nome menos preciso que o declarado: só a espécie, ou outra infraespécie, quando quem declara é a infraespécie | Evidência, com a marca "infraespécie não confirmada" |
| Nome ambíguo, com todos os táxons possíveis na mesma espécie | Evidência, com a mesma marca |
| Nome ambíguo entre espécies diferentes | Indício em cada uma |
| `cf.`, `aff.`, `gr.` ou `?` | Indício |
| Espécie conhecida só pela identificação da coleta (P8) | Indício |
| Só gênero, fórmula de híbrido ou nome sem correspondência | Nada |

Casos especiais:

- A infraespécie cuja espécie não tem nome aceito nem válido é avaliada sozinha: 87 na Flora e 19 na Fauna.
- Sinônimos e nomes sem situação não são avaliados.
- Cada declaração guarda o táxon que a fez.

## 2. Evidência ou indício

[Decisão](./decisoes-evidencia.md). **Uma coleta da base limpa basta.** Não há graus: a declaração tem evidência ou não tem. Não se exige data nem nível de qualidade.

| Situação | Serve como |
| --- | --- |
| Coleta da base limpa | Evidência |
| Cultivada ou de cativeiro, em espécie exótica | Evidência |
| Cultivada ou de cativeiro, nas demais espécies | Indício |
| Registro rejeitado | Indício, com o motivo da rejeição |
| Testemunho citado pela Flora, sem ocorrência na UF | Indício, com coletor, número e herbário |

- **Contagem:** duplicatas de herbário e cópias da mesma amostra são uma só coleta.
- **Cultivo:** vem das palavras da etiqueta. Se uma duplicata diz que é cultivada, a coleta inteira conta como cultivada.
- **Espécie exótica:** origem `Exótica` na Flora ou `introduced` na Fauna. As outras, inclusive sem origem, seguem a regra da nativa.
- **Indício:** só aparece quando a declaração não tem evidência.

**Marcas da evidência.** Não mudam o resultado e podem aparecer juntas: "infraespécie não confirmada", "uma só coleta", "só cultivado", "sem ano", "bioma deduzido do município" e "bioma deduzido da UF".

## 3. A UF e o bioma de cada coleta

[Decisão](./decisoes-uf-bioma.md).

**UF.** Vale o campo `stateProvince` da base limpa, mesmo que o ponto caia na UF vizinha. A exceção é o estado desmembrado: `Goiás` com ponto em Tocantins e `Mato Grosso` com ponto em Mato Grosso do Sul contam na UF atual. Sem UF na base limpa, a coleta não conta para nenhuma.

**Bioma.** Vale o mapa do IBGE de 2019, nesta ordem:

| A ocorrência tem | Bioma |
| --- | --- |
| Coordenada | O do ponto. A até 0,1 grau do bioma declarado, comprova o declarado |
| Município, sem coordenada | O do município, se ele fica inteiro em um só bioma. Leva a marca |
| Só a UF | O da UF, se ela fica inteira em um só bioma (AC, AM, AP, CE, DF, ES, RJ, RR e SC). Leva a marca |

Os seis domínios fitogeográficos da Flora equivalem, um a um, aos seis biomas do IBGE. A carga da Fauna não traz bioma.

## 4. Comparar com o declarado

### O que é conferido

[Decisão](./decisoes-atributos.md). Só os atributos verificáveis geram inconsistência.

| Atributo | Classe | O que o relatório mostra |
| --- | --- | --- |
| UF | Verificável | Evidência ou inconsistência |
| Bioma (Flora) | Verificável | Evidência ou inconsistência |
| Presença no Brasil, quando não há UF declarada | Verificável | Evidência ou inconsistência |
| Forma de vida, hábitat e vegetação | Em parte | Coletas com texto compatível na etiqueta, e trechos |
| Endemismo (Flora) | Em parte | Coletas em outro país, a conferir |
| Testemunhos citados (Flora) | Em parte | Localizado ou não, e com que nome |
| Origem, outros países e nomes populares | Não verificável | "Não conferido", com o motivo |

Em um atributo verificável em parte, a falta de achado não diz nada e nunca é apontada como problema.

### O que está fora do declarado

[Decisão](./decisoes-fora-do-declarado.md). Vale para UF e bioma.

- **Sem mínimo:** uma coleta basta para o caso aparecer. O resumo destaca os de três ou mais.
- **O que conta:** só o que valeria como evidência. O cultivado de espécie não exótica fica em número separado. Identificação duvidosa e registro rejeitado não entram.
- **Fatos ao lado:** coletas, conjuntos de dados, identificadores, ano mais recente e, para a UF, se é vizinha de uma declarada.
- **Sem causa provável:** um aviso lembra que a etiqueta pode omitir o cultivo.

**Distribuição não declarada.** A espécie sem nenhuma UF declarada vai para um grupo próprio, com as UFs em que há coletas, como subsídio para preencher. O mesmo vale para o bioma, em separado.

### Três casos que as decisões não detalhavam

São deduções, feitas ao redigir esta especificação e aprovadas com ela.

| Caso | Regra | Alcance |
| --- | --- | --- |
| A espécie e a sua infraespécie têm **origens diferentes** | Na declaração, vale a origem do táxon que a fez. Fora do declarado, vale a da espécie ou, sem ela, a da infraespécie | 34 espécies, como `Capsicum annuum`. Afeta 2 declarações de UF |
| Só a **infraespécie é endêmica** | A coleta em outro país só aparece "a conferir" se for dessa infraespécie. Uma coleta da espécie não contraria o endemismo da variedade | 393 espécies da Flora, como `Aechmea nudicaulis` |
| A espécie **declara o Brasil, mas nenhuma UF**, e só tem coleta cultivada | Vale a regra geral do cultivo: se não é exótica, é só indício | 5 espécies da Flora |

## Exemplos resolvidos

Dados reais, da [prévia da base limpa](../docs/proximosPassos.md#prévia-da-base-limpa). Os números vão mudar com a limpeza definitiva.

### *Paubrasilia echinata*: tudo comprovado, e muito fora do declarado

A Flora declara a espécie nativa e endêmica, em 8 UFs, do Rio Grande do Norte ao Rio de Janeiro, e no bioma Mata Atlântica.

| Lugar | Declarado | Coletas | Cultivadas | Resultado |
| --- | --- | ---: | ---: | --- |
| Pernambuco | sim | 78 | 2 | Com evidência |
| Mata Atlântica | sim | 860 | 109 | Com evidência |
| São Paulo | não | 118 | 5 | Fora do declarado, vizinha de UF declarada |
| Mato Grosso | não | 1 | 1 | Fora do declarado, "uma só coleta" |
| Rondônia | não | 0 | 1 | Fora do declarado, só cultivada: fim da lista |

Como a espécie é nativa, a coleta cultivada não entra na conta principal. As 118 de São Paulo provavelmente incluem árvores plantadas cuja etiqueta não avisa, e por isso o relatório não atribui causa. Há também 4 coletas no México, a conferir por causa do endemismo.

### *Chloroluma gonocarpa*: possível lacuna na distribuição

A Flora declara só Ceará, Rondônia e o bioma Amazônia. Os três têm evidência. Fora do declarado há 20 UFs. O Paraná vem primeiro, com 605 coletas de 82 conjuntos de dados, e na Mata Atlântica são 1.111. As coletas na Argentina, no Paraguai e em outros três países não são "a conferir", porque a espécie é declarada não endêmica.

### *Jabiru mycteria*: evidência parcial

O Catálogo da Fauna declara o tuiuiú em 14 UFs, e 6 têm evidência.

| UF | Declarada | Coletas | Resultado |
| --- | --- | ---: | --- |
| Pará | sim | 6 | Com evidência. A mais recente é de 1946 |
| Santa Catarina | sim | 1 | Com evidência, "uma só coleta", de 1911 |
| Espírito Santo | sim | 0 | Inconsistência, com indício: 1 coleta rejeitada por `coordenada_muito_frequente` |
| São Paulo | sim | 0 | Inconsistência, sem nenhum registro |
| Maranhão | não | 1 | Fora do declarado, "uma só coleta", "sem ano", vizinha de UF declarada |

A carga não traz o bioma da Fauna, então ele não é avaliado. A forma de vida, `VIDA_LIVRE_INDIVIDUAL`, aparece como "não conferida", porque não há palavra de busca confiável.

### *Minuca panema*: nenhuma coleta

O chama-maré é declarado em 10 UFs e não tem nenhum registro, nem rejeitado. São 10 inconsistências sem indício. O relatório não permite saber se falta coleta, se ela existe em uma coleção que não publica ou se o nome usado é outro.

## Os dados gerados

[Decisão](./decisoes-dados-evidencias.md). O resultado fica em `biodiversidade.evidence.duckdb`, em `CLEAN_DIR`, substituído inteiro a cada execução.

```mermaid
erDiagram
    species ||--o{ declaration : "declara"
    species ||--o{ outside_declaration : "foi coletada fora"
    species ||--o{ species_occurrence : "tem"
    species ||--o{ voucher : "cita"
    cleaning_run ||--o{ reference_data : "dados usados"
    declaration {
        situacao evidencia_inconsistencia_achado_ou_nao_conferido
        taxon quem_declarou
        marcas lista
        indicios lista
        contagens coletas_conjuntos_identificadores_ano
    }
    species_occurrence {
        papel evidencia_ou_indicio
        lugar uf_e_bioma
        occurrenceID chave_para_a_base_limpa_ou_rejeitados
    }
```

- **Ocorrências:** todas as ligadas a uma espécie, cerca de 10,7 milhões, só com a chave, a coleta, o lugar e o papel. Os outros campos vêm da base limpa ou da de rejeitados, por `occurrenceID`.
- **Versões:** SHA-256 da RAW, versão do programa, data da consolidação e `dwcaVersion` da Flora e da Fauna.
- **Rodadas:** de cada uma fica um resumo compacto, com a situação de cada declaração e de cada caso fora do declarado.

**Conferências antes de substituir.** Se uma falha, a base e a página anteriores ficam como estavam.

- Toda declaração de espécie avaliada aparece uma vez em `declaration`.
- Toda declaração verificável está com evidência ou inconsistente, nunca as duas nem nenhuma.
- Nenhum lugar está ao mesmo tempo em `declaration` e em `outside_declaration` para a mesma espécie.
- As contagens das duas tabelas conferem com `species_occurrence`.

## A página

[Decisão](./decisoes-relatorio-evidencias.md). Fica em `evidencias/`, no servidor web, e é pública.

- **Lista lateral:** filtro por nome, família e grupo. Espécie sem família aparece com a ordem ou a classe. Abre pelas espécies com mais coletas em uma UF não declarada. As outras ordens são mais UFs sem evidência; sem UF declarada, com coletas; e todas, por nome.
- **Ficha:** números principais, mapa dos estados pela situação, biomas, etiquetas e testemunhos, e atributos não conferidos. O clique em um lugar mostra os fatos, as marcas e até dez exemplares, de coletas e, quando possível, de conjuntos de dados diferentes.
- **Aviso fixo:** a verificação é automática e não foi conferida por especialista.
- **Rodada:** versões usadas e quanto cada total mudou desde a anterior.

## O comando

[Decisão](./decisoes-dados-evidencias.md#3-comando). `dataclean evidencias` é opcional e roda depois de `consolidar`. Grava a base e publica a página.

| Ponto | Comportamento |
| --- | --- |
| Alvo | Não tem. Verifica sempre todas as espécies |
| `-dry-run` | Processa tudo e mostra os totais, sem gravar nem publicar |
| Requisitos | Base limpa e de rejeitados da mesma consolidação, mapa de biomas e lista de palavras. Se falta algo, código 6 |
| Mudança grande nos totais | Publica e avisa. Não há parada |
| Consolidação nova | `consolidar` avisa, ao terminar, que a verificação ficou desatualizada |

Como nas [regras da limpeza](./processo.md#casos-de-teste), cada regra precisa de um caso de teste que ela atinge e um parecido que ela não atinge. Os quatro exemplos acima servem de casos reais.

## Tamanho esperado

Medido na prévia. São ordens de grandeza.

| | Flora | Fauna |
| --- | ---: | ---: |
| Declarações de UF com evidência | 85% | 30% |
| Declarações de bioma com evidência | 89% | sem dado |
| UFs fora do declarado (pares espécie × UF) | 84.458 | 29.230 |
| ↳ com três ou mais coletas | 25.368 | 12.115 |
| Espécies sem nenhuma UF declarada | 6.586 | 40.607 |

As porcentagens não descontam os [cultivados](./decisoes-evidencia.md#3-cultivados-e-cativeiro), que tiram a evidência de cerca de 280 declarações de UF.

## Antes de implementar

- **Limpeza:** a verificação depende das bases geradas por `consolidar`, que ainda não foi implementado.
- **Flora:** forma de vida, hábitat e vegetação só ficam certos no banco depois de uma [nova carga](../docs/proximosPassos.md#verificação-de-evidências-das-bases-taxonômicas).
- **Mapa de biomas:** falta verificar a licença para incluí-lo no manifesto.
- **Lista de palavras:** as de cultivo, forma de vida, hábitat e vegetação precisam da revisão do responsável.

## Fora desta especificação

- Como as equipes da Flora e da Fauna recebem e aproveitam o relatório.
- Como explicar a baixa cobertura da Fauna.
- Como mostrar, caso a caso, o que mudou entre duas rodadas.
- Evidência de fora da base, como literatura e observações, e a correção dos catálogos.
