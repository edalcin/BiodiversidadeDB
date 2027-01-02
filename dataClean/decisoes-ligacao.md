---
type: Reference
title: "Decisões sobre a ligação entre ocorrência e espécie"
description: "Quando uma ocorrência conta para uma espécie da Flora ou da Fauna na verificação de evidências: evidência, alternativas recusadas, motivo e consequências."
tags: [verificacao-de-evidencias, taxonomia, flora, fauna, decisoes]
status: stable
---

# Decisões sobre a ligação entre ocorrência e espécie

A verificação de evidências confere se as ocorrências comprovam o que a Flora e Funga do Brasil e o Catálogo Taxonômico da Fauna do Brasil declaram para cada espécie. Este documento define **quais táxons são avaliados** e **quando uma ocorrência conta para uma espécie**. As decisões foram tomadas pelo responsável em 2027-01-02, no ticket [Definir como a ocorrência é ligada à espécie](https://github.com/edalcin/BiodiversidadeDB/issues/171), do [mapa da verificação](https://github.com/edalcin/BiodiversidadeDB/issues/168).

Ser ligada à espécie não basta: o que a ocorrência precisa ter para valer como evidência está em [Decisões sobre o que vale como evidência](./decisoes-evidencia.md).

## A regra

A ligação usa o resultado da [rotina Taxonomy](./processo.md#regras-da-rotina-taxonomy), em `acceptedNameUsageID`. Não há um segundo método de comparar nomes.

```mermaid
flowchart TD
    A(["Ocorrência tratada<br/>pela rotina Taxonomy"]) --> I{"Identificação incerta?<br/>cf., aff., gr. ou ?"}
    I -->|Sim| IND["Indício"]
    I -->|Não| U{"O nome leva a um só<br/>nome aceito ou válido?"}
    U -->|Sim| D{"Quem declara é uma<br/>infraespécie, e o registro<br/>não é dela?"}
    D -->|Não| C["Comprova"]
    D -->|Sim| CM["Comprova, com a marca<br/>infraespécie não confirmada"]
    U -->|"Leva a vários"| M{"Todos são da<br/>mesma espécie?"}
    M -->|Sim| CM
    M -->|Não| IND
    U -->|"Não leva a nenhum"| P{"A identificação da coleta<br/>traz uma espécie?"}
    P -->|Sim| IND
    P -->|Não| N["Não é ligada"]
```

| Situação da ocorrência | Efeito na declaração da espécie |
| --- | --- |
| Nome aceito ou válido, ou sinônimo de um só deles | Comprova |
| Infraespécie da espécie, com nome aceito ou válido | Comprova a declaração feita pela espécie |
| Só até espécie, ou de outra infraespécie, quando quem declara é a infraespécie | Comprova, com a marca "infraespécie não confirmada" |
| Nome ambíguo, com todos os táxons possíveis na mesma espécie | Comprova, com a mesma marca |
| Nome ambíguo entre espécies diferentes | Indício em cada uma |
| `cf.`, `aff.`, `gr.` ou `?` | Indício |
| Espécie vinda só da identificação da coleta (P8) | Indício |
| Sem nome aceito ou válido utilizável, só gênero ou fórmula de híbrido | Não é ligada, salvo pela identificação da coleta |

O **indício** não comprova: a declaração continua sem evidência, e o relatório mostra o registro ao lado, como material a conferir.

**Táxons avaliados:** as espécies com [nome aceito ou válido](./CONTEXT.md), isto é, aceito na Flora ou válido na Fauna, cada uma com as suas infraespécies reunidas, e as infraespécies cuja espécie não tem nome aceito nem válido. As infraespécies seguem o mesmo critério. Sinônimos servem só para ligar a ocorrência ao nome aceito ou válido. Os 3.692 nomes sem `taxonomicStatus`, todos da Flora, não declaram distribuição e ficam de fora.

## Como ler

- As contagens dos catálogos vêm da carga de 2026-12-29. As de ocorrências vêm da [prévia da base limpa](../docs/proximosPassos.md#prévia-da-base-limpa), com regras e listas provisórias. São ordens de grandeza.
- "Declaração" é um par táxon × UF. Nesta medição, conta como prova qualquer registro da base limpa na UF.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. Unidade avaliada

**Evidência.** Têm nome aceito ou válido 189.694 espécies e 11.336 infraespécies. A distribuição muitas vezes está só na infraespécie:

| | Fauna | Flora |
| --- | ---: | ---: |
| Espécies com infraespécie de nome aceito ou válido | 3.443 | 2.472 |
| ↳ sem nenhuma UF na própria espécie | 3.389 | 494 |
| ↳ com UF declarada só pela infraespécie | 2.277 | 1.155 |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** espécie, com as infraespécies reunidas | 0,84 |
| Cada táxon em separado | 0,16 |
| Só a espécie, sem as infraespécies | 0,00 |

**Motivo.** O relatório é por espécie. Olhar só a espécie deixaria 3.389 espécies da Fauna sem UF a conferir.

**Consequências.** Cada declaração guarda o táxon que a fez. A ligação à espécie sobe toda a cadeia de `parentNameUsageID`, porque há forma abaixo de variedade e variedade abaixo de subespécie.

## 2. Registro menos preciso que a declaração

**Pergunta.** A infraespécie declara uma UF, mas os registros de lá só chegam à espécie ou são de outra infraespécie. A declaração está comprovada?

**Evidência.** Nas 31.423 declarações de infraespécies:

| Registro na UF declarada | Fauna | Flora | Total |
| --- | ---: | ---: | ---: |
| Da própria infraespécie | 3.920 | 8.208 | 12.128 |
| Só identificado até espécie | 5.252 | 3.455 | 8.707 |
| Só de outra infraespécie | 226 | 72 | 298 |
| Nenhum | 8.071 | 2.219 | 10.290 |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** comprova a espécie, com marca | 0,87 |
| Comprova sem distinção | 0,00 |
| Não comprova | 0,13 |

**Motivo.** Todo registro da infraespécie é da espécie, mas o contrário não diz qual é a infraespécie. Recusar a prova criaria 9.005 inconsistências em UFs onde a espécie tem registro.

## 3. Identificação incerta

**Evidência.** São 104.451 registros. Das 200.415 declarações sem prova, 341 têm na UF um registro incerto que cita a espécie: 229 na Flora e 112 na Fauna.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** não comprova, mas aparece como indício | 0,99 |
| Não comprova nem aparece | 0,01 |
| `cf.` comprova, com marca; `aff.` e `gr.`, não | 0,00 |

**Motivo.** A regra T5 já diz que essa identificação vale só até gênero. O indício aponta um espécime a reexaminar.

## 4. Nome ambíguo

**Evidência.** Depois da regra T7, 29.286 registros continuam ambíguos:

| Situação | Registros | Exemplo |
| --- | ---: | --- |
| Todos os nomes aceitos ou válidos são da mesma espécie | 4.223 | `Senna multijuga lindleyana`, subespécie e variedade |
| Nomes aceitos ou válidos de espécies diferentes | 2.047 | `Maytenus ilicifolia` |
| Sem nome aceito ou válido utilizável | 23.016 | `Adenocalymma comosum`, sem situação |

Só 7 nomes estão nos dois catálogos: o homônimo entre planta e animal quase não pesa.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** comprova se todos são da mesma espécie; senão, é indício | 0,99 |
| Nunca comprova | 0,01 |
| Comprova todas as espécies possíveis | 0,00 |

**Motivo.** Segue as decisões 2 e 3: o que é certo na espécie comprova, e o que é duvidoso vira indício. Comprovar todas usaria um espécime como prova de duas espécies.

## Deduções das regras acima

Não foram perguntas separadas. Foram apresentadas no resumo final e aprovadas pelo responsável.

| Caso | Tratamento |
| --- | --- |
| Nome sem autoria | Segue a mesma regra. Só importa se continuar ambíguo |
| Identificação da coleta, da regra P8 | Indício, porque o nome publicado não muda. Resolveria 58 declarações, todas da Flora |
| Infraespécie com nome aceito ou válido cuja espécie não tem um: 87 na Flora e 19 na Fauna | Cada uma é avaliada como unidade própria |
