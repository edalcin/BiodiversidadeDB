---
type: Reference
title: "Decisões sobre UF e bioma"
description: "Como se decide que uma ocorrência está na UF ou no bioma declarado pela Flora ou pela Fauna: evidência, alternativas recusadas, motivo e consequências."
tags: [verificacao-de-evidencias, uf, bioma, ibge, flora, fauna, decisoes]
status: stable
---

# Decisões sobre UF e bioma

Este documento define **em que UF e em que bioma está cada ocorrência**, para comparar com o que a Flora e Funga do Brasil e o Catálogo Taxonômico da Fauna do Brasil declaram. As decisões foram tomadas pelo responsável em 2027-01-02, no ticket [Definir as regras de UF e bioma](https://github.com/edalcin/BiodiversidadeDB/issues/175), do [mapa da verificação](https://github.com/edalcin/BiodiversidadeDB/issues/168).

As regras partem da base limpa, com o local já tratado pela [rotina Space](./processo.md#regras-da-rotina-space). O que serve de prova está em [Decisões sobre o que vale como evidência](./decisoes-evidencia.md).

## A regra da UF

Vale a UF do campo `stateProvince`, depois da limpeza, mesmo que o ponto caia na UF vizinha. Há uma exceção: no estado desmembrado, vale a UF atual em que o ponto cai. São os casos de `Goiás` com ponto em Tocantins e de `Mato Grosso` com ponto em Mato Grosso do Sul.

Se a limpeza não preencheu a UF vazia, porque o ponto não era [confiável](./processo.md#o-país-a-uf-e-o-município), a ocorrência não comprova nenhuma UF.

## A regra do bioma

```mermaid
flowchart TD
    A(["Ocorrência da base limpa"]) --> P{"Tem coordenada?"}
    P -->|Sim| T{"O ponto está no bioma,<br/>ou a até 0,1 grau dele?"}
    T -->|Sim| E["Comprova o bioma"]
    T -->|Não| N["Não comprova"]
    P -->|Não| M{"Tem município?"}
    M -->|Sim| M1{"O município fica inteiro<br/>em um só bioma?"}
    M1 -->|Sim| EM["Comprova, com a marca<br/>bioma deduzido do município"]
    M1 -->|Não| N
    M -->|Não| U{"A UF fica inteira<br/>em um só bioma?"}
    U -->|Sim| EU["Comprova, com a marca<br/>bioma deduzido da UF"]
    U -->|Não| N
```

- **Mapa:** biomas do IBGE de 2019, na escala 1:250.000. É o único usado.
- **Correspondência:** os seis domínios fitogeográficos da Flora equivalem, um a um, aos seis biomas do IBGE.
- **Margem:** um ponto a até 0,1 grau de dois biomas comprova os dois. Pelo mesmo motivo, um ponto a até 0,1 grau do bioma declarado não conta como fora do declarado.
- **UFs inteiras em um só bioma:** AC, AM, AP, CE, DF, ES, RJ, RR e SC.
- **Marcas:** só aparecem quando a declaração não tem prova por ponto.

## Como ler

- As contagens usam a [prévia da base limpa](../docs/proximosPassos.md#prévia-da-base-limpa) e o método da [medição das evidências](./pesquisa/medicao-das-evidencias.md). São ordens de grandeza.
- O teste de "inteiro em um só bioma" ignorou uma faixa de cerca de 0,01 grau junto ao limite do município, para não contar pequenas diferenças entre as malhas.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. Campo ou ponto, para a UF

**Evidência.** Entre os registros ligados a espécies, 52.028 têm UF diferente no campo e no ponto. São pontos perto da divisa, porque os outros a limpeza já rejeitou, ou estados desmembrados: 6.397 de `Goiás` em Tocantins e 2.062 de `Mato Grosso` em Mato Grosso do Sul. Só 575 declarações dependem desses registros.

| Declarações comprovadas | Flora | Fauna |
| --- | ---: | ---: |
| Prioridade ao campo | 160.735 | 75.084 |
| Prioridade ao ponto | 160.800 | 75.151 |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** o campo limpo, salvo estado desmembrado | 0,42 |
| O ponto tem prioridade | 0,57 |
| Nenhuma das duas | 0,01 |

**Motivo.** O responsável divergiu do `judge`, que teve pouca confiança (0,35). Perto da divisa, uma pequena imprecisão do ponto basta para trocar a UF. No desmembramento, a etiqueta pode trazer o nome antigo do estado, e os catálogos usam os atuais.

## 2. Mapa de biomas e tolerância

**Evidência.** Os artigos da Flora citam o mapa de 2004, na escala 1:5.000.000 ([pesquisa](https://github.com/edalcin/BiodiversidadeDB/blob/research/atributos-taxonomicos/dataClean/pesquisa/atributos-das-bases-taxonomicas.md)). Das 62.358 declarações, usando só os pontos:

| Regra | Comprovadas |
| --- | ---: |
| 2004, sem margem | 49.910 |
| 2019, sem margem | 50.521 |
| Qualquer um dos dois, sem margem | 50.830 |
| 2019, com margem de 0,1 grau | 51.346 |

Dos 771.528 pontos distintos em algum bioma, 71.045 (9%) ficam a até 0,1 grau de dois.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** 2019, com margem de 0,1 grau | 0,79 |
| Os dois mapas, sem margem | 0,05 |
| 2019, sem margem | 0,02 |
| 2004, sem margem | 0,14 |

**Motivo.** O domínio é dado pelo especialista, não pela sobreposição com um mapa. Um só mapa, mais detalhado e com a margem que já vale para a UF, comprova mais do que os dois juntos. Em uma consulta anterior, só sobre o mapa e sem a opção da margem, o `judge` preferiu usar os dois (0,78).

## 3. Ocorrência sem coordenada

**Evidência.** São 4,28 milhões de registros da Flora, dos quais 3,0 milhões informam o município. Dos 5.571 municípios, 4.717 ficam inteiros em um só bioma. Em 2,5 milhões de registros com ponto e município, o bioma do município inteiro coincide com o do ponto em 99,0%.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** usa o município inteiro em um só bioma, com marca | 0,85 |
| Só é indício | 0,04 |
| Não conta | 0,01 |
| Usa o bioma com pelo menos 90% do município | 0,10 |

**Motivo.** Se o município está todo em um bioma, a coleta também está, sem estimativa. Aceitar 90% da área acrescentaria só 215 declarações, e o acerto nos municípios que entrariam é de 91%.

**Dedução.** O mesmo vale para a UF inteira em um só bioma, quando não há município. Não foi uma pergunta separada: foi apresentada no resumo final e aprovada pelo responsável.

## Cobertura com as regras juntas

| Declarações com evidência | Total | Comprovadas |
| --- | ---: | ---: |
| UF, Flora | 189.054 | 160.652 (85%) |
| UF, Fauna | 246.169 | 74.306 (30%) |
| Bioma, Flora | 62.358 | 55.626 (89%) |

No bioma, 51.346 são comprovadas por ponto, 3.457 só pelo município e 823 só pela UF. A conta não aplica a regra dos [cultivados](./decisoes-evidencia.md#3-cultivados-e-cativeiro).

## O que ainda falta

- **Mapa de biomas no [manifesto](./processo.md#os-dados-de-referência):** é um dado de referência novo. A licença dele ainda não foi verificada.
