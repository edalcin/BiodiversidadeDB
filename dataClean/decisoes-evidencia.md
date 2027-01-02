---
type: Reference
title: "Decisões sobre o que vale como evidência"
description: "Que ocorrência comprova um atributo declarado pela Flora ou pela Fauna e o que é só indício: evidência, alternativas recusadas, motivo e consequências."
tags: [verificacao-de-evidencias, ocorrencias, testemunho, flora, fauna, decisoes]
status: stable
---

# Decisões sobre o que vale como evidência

Este documento define **que ocorrência comprova** um atributo que a Flora e Funga do Brasil ou o Catálogo Taxonômico da Fauna do Brasil declara para uma espécie. As decisões foram tomadas pelo responsável em 2027-01-02, no ticket [Definir o que vale como evidência](https://github.com/edalcin/BiodiversidadeDB/issues/173), do [mapa da verificação](https://github.com/edalcin/BiodiversidadeDB/issues/168).

Antes desta regra vem a [ligação entre ocorrência e espécie](./decisoes-ligacao.md). Dois pontos são tratados à parte: o que é estar na UF ou no bioma ([UF e bioma](./decisoes-uf-bioma.md)) e o que fazer com o texto das etiquetas ([atributos verificáveis](./decisoes-atributos.md)).

## A regra

**Uma coleta da base limpa, ligada à espécie, basta.** A declaração tem evidência ou não tem: não há graus. As fragilidades aparecem como marcas, que não mudam o resultado.

```mermaid
flowchart TD
    A(["Ocorrência ligada à espécie,<br/>compatível com o atributo"]) --> L{"Está na<br/>base limpa?"}
    L -->|"Não, foi rejeitada"| I["Indício"]
    L -->|Sim| C{"É cultivada ou<br/>de cativeiro?"}
    C -->|Não| E["Evidência"]
    C -->|Sim| X{"A espécie é exótica?"}
    X -->|Sim| EM["Evidência, marcada<br/>como cultivada"]
    X -->|"Não, ou não<br/>se sabe"| I
    T(["Testemunho citado, sem<br/>ocorrência na UF"]) --> I
```

| Situação | Efeito |
| --- | --- |
| Uma coleta da base limpa | Comprova |
| Duplicatas de herbário e cópias da mesma amostra | Contam como uma só coleta |
| Registro sem ano | Comprova |
| Cultivado ou de cativeiro, em espécie exótica | Comprova |
| Cultivado ou de cativeiro, nas demais espécies | Indício |
| Duplicatas que discordam sobre o cultivo | Basta uma dizer que é cultivado, e a coleta inteira conta como cultivada |
| Registro rejeitado | Indício, com o motivo da rejeição |
| Testemunho citado pela Flora para a UF, sem ocorrência correspondente nela | Indício, com coletor, número e herbário |

**Marcas da declaração comprovada**, que podem aparecer juntas:

| Marca | Quando |
| --- | --- |
| infraespécie não confirmada | Ver a [regra da ligação](./decisoes-ligacao.md#a-regra) |
| uma só coleta | A prova vem de uma única coleta |
| só cultivado | Todas as provas são de material cultivado ou de cativeiro |
| sem ano | Nenhuma das provas tem ano |
| bioma deduzido do município, ou da UF | O bioma não tem prova por ponto. Ver a [regra do bioma](./decisoes-uf-bioma.md#a-regra-do-bioma) |

O relatório mostra também o número de coletas e o ano da mais recente. O indício só aparece quando a declaração não tem evidência.

**Espécie exótica** é a de origem `Exótica` na Flora e `introduced` na Fauna. As outras origens, como `uncertain` ou vazia, seguem a regra da nativa. Se a espécie e a infraespécie têm origens diferentes, como em 34 espécies, vale a do táxon que fez a declaração. Fora do declarado, vale a da espécie ou, sem ela, a da infraespécie ([dedução aprovada na especificação](https://github.com/edalcin/BiodiversidadeDB/issues/179)).

## Como ler

- As contagens são de declarações espécie × UF, na [prévia da base limpa](../docs/proximosPassos.md#prévia-da-base-limpa), pelo método da [medição das evidências](./pesquisa/medicao-das-evidencias.md). São ordens de grandeza.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. Quantidade e graus

**Evidência.** Coletas que sustentam cada declaração:

| Coletas | Flora | Fauna |
| --- | ---: | ---: |
| Uma | 20.303 | 20.349 |
| Duas | 14.310 | 11.036 |
| Três ou mais | 126.319 | 43.848 |
| Nenhuma | 28.122 | 170.936 |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** uma basta, sim ou não, com marcas | 0,94 |
| Graus forte e fraca | 0,06 |
| Mínimo de três coletas | 0,00 |

**Motivo.** É o que foi fixado na abertura do mapa, com o exemplo de *Paubrasilia echinata* em Pernambuco. Exigir três baixaria a cobertura de 85% para 67% na Flora e de 31% para 18% na Fauna. A marca diz qual é a fragilidade, o que um grau esconderia.

## 2. Registros rejeitados

**Evidência.** Em 1.302 declarações da Flora e 2.204 da Fauna, só há registro com aquela UF entre os rejeitados. O motivo mais comum é a coordenada muito frequente (831 e 1.404), que não afeta a UF escrita na etiqueta.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** só a base limpa comprova; o rejeitado é indício | 0,88 |
| Comprova, se o motivo não afeta o atributo | 0,12 |
| Só a base limpa, sem mostrar rejeitados | 0,00 |

**Motivo.** Uma só fonte de prova, sem perder a informação. A segunda opção recuperaria menos de 1% das declarações e exigiria uma tabela de motivos por atributo.

**Consequências.** Se a curadoria recuperar o registro, a declaração passa a ter evidência na rodada seguinte.

## 3. Cultivados e cativeiro

**Evidência.** Só o texto da etiqueta informa, com palavras como `cultivada` e `cativeiro`: 55.576 registros da Flora e 3.108 da Fauna. Declarações em que toda a prova é desse tipo:

| Origem da espécie | Flora | Fauna |
| --- | ---: | ---: |
| Nativa | 194 | 35 |
| Exótica | 431 | 1 |
| Outra ou não informada | 12 | 1 |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** comprova só para espécie exótica | 0,41 |
| Comprova sempre, com marca | 0,57 |
| Nunca comprova | 0,02 |

**Motivo.** O responsável divergiu do `judge`, que teve pouca confiança (0,35). A UF de uma nativa indica onde ela ocorre naturalmente, e uma planta de jardim não mostra isso. Na Flora, `Exótica` reúne naturalizadas e cultivadas, e o cultivo pode ser a própria presença declarada.

**Duplicatas que discordam.** Às vezes, só parte das duplicatas de uma coleta avisa o cultivo. O responsável decidiu o caso depois, no protótipo do [relatório por espécie](https://github.com/edalcin/BiodiversidadeDB/issues/177):

| Opção | `judge` |
| --- | ---: |
| **Adotada:** basta uma duplicata dizer que é cultivada | 0,70 |
| Só conta como cultivada se todas disserem | 0,29 |
| Vale a maioria das duplicatas | 0,01 |

As duplicatas vêm da mesma planta, e o silêncio de uma etiqueta não contradiz a outra. A primeira tabela desta seção é anterior a essa regra.

**Consequências.** Cerca de 280 declarações ficam sem evidência: 243 na Flora e 37 na Fauna. A busca por palavra erra às vezes, como em "à beira de área cultivada", e não vê o cultivo que a etiqueta não informa. A lista de palavras fica para a implementação.

## 4. Testemunho citado sem ocorrência na UF

**Evidência.** Das 28.122 declarações da Flora sem ocorrência, 4.256 têm testemunho citado para a UF. Em 592 delas, o espécime está na base, mas com outra UF ou sem UF. A Fauna não cita testemunhos.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** não comprova, é indício | 1,00 |
| Comprova, com a marca "testemunho não localizado" | 0,00 |
| Não comprova nem aparece | 0,00 |

**Motivo.** O testemunho é citado pelo próprio catálogo avaliado, e a evidência externa à base de ocorrências está fora do escopo do mapa. Como indício, ele diz que espécime procurar.

## 5. Nível de qualidade e data

**Evidência.**

| Declarações comprovadas | Flora | Fauna |
| --- | ---: | ---: |
| Só com registros sem ano | 1.830 (1%) | 8.181 (11%) |
| Registro mais recente anterior a 1950 | 5.708 (4%) | 7.302 (10%) |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** sem exigência, com o ano à vista | 0,98 |
| Exige ano de coleta | 0,01 |
| Exige nível geral 1 ou 2 | 0,01 |

**Motivo.** Os catálogos não dizem quando a espécie foi vista na UF. A falta de data não enfraquece a prova de que ela foi coletada ali. O ano à vista permite notar um registro antigo.
