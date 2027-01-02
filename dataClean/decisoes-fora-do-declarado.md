---
type: Reference
title: "Decisões sobre a ocorrência fora do declarado"
description: "O que o relatório mostra quando há coleta em UF ou bioma que a Flora ou a Fauna não declara, e para espécies sem distribuição declarada: evidência, alternativas recusadas, motivo e consequências."
tags: [verificacao-de-evidencias, distribuicao, uf, bioma, flora, fauna, decisoes]
status: stable
---

# Decisões sobre a ocorrência fora do declarado

Este documento trata do **segundo sentido do relatório**: a espécie foi coletada em uma UF ou em um bioma que a Flora e Funga do Brasil ou o Catálogo Taxonômico da Fauna do Brasil não declara. As decisões foram tomadas pelo responsável em 2027-01-02, no ticket [Definir como tratar ocorrências fora do declarado](https://github.com/edalcin/BiodiversidadeDB/issues/176), do [mapa da verificação](https://github.com/edalcin/BiodiversidadeDB/issues/168).

Em que UF e bioma está cada ocorrência segue as [Decisões sobre UF e bioma](./decisoes-uf-bioma.md).

## A regra

```mermaid
flowchart TD
    A(["Coleta ligada à espécie,<br/>em uma UF ou um bioma"]) --> V{"Valeria como evidência?"}
    V -->|"Não, é duvidosa<br/>ou rejeitada"| X["Não entra"]
    V -->|"Não, é cultivada e a<br/>espécie não é exótica"| D1
    V -->|Sim| D1{"A espécie declara<br/>alguma UF ou bioma?"}
    D1 -->|Não| G["Grupo distribuição<br/>não declarada"]
    D1 -->|Sim| D2{"Declara este?"}
    D2 -->|Sim| E["Não é caso<br/>desta regra"]
    D2 -->|Não| F["Ocorrência fora do declarado.<br/>Cultivada conta em<br/>número separado"]
```

- **Sem mínimo:** uma coleta basta para o caso aparecer. A lista vai do maior para o menor número de coletas, e o resumo destaca os casos com três ou mais. O caso de uma só leva a marca "uma só coleta".
- **Mesma régua nos dois sentidos:** só conta a coleta que [valeria como evidência](./decisoes-evidencia.md#a-regra). Identificação duvidosa e registro rejeitado não entram.
- **Cultivados de espécie não exótica:** aparecem em número separado. O caso que só tem cultivados fica no fim da lista, com zero na conta principal.
- **Duplicatas que discordam:** basta uma dizer que o material é cultivado para a [coleta inteira contar como cultivada](./decisoes-evidencia.md#3-cultivados-e-cativeiro).
- **Sem causa provável:** o relatório mostra fatos e um aviso de que a etiqueta pode omitir o cultivo. Quem avalia é a equipe do catálogo.
- **Margem do bioma:** um ponto a até 0,1 grau do bioma declarado [não conta como fora](./decisoes-uf-bioma.md#a-regra-do-bioma).

**Fatos ao lado de cada caso:** número de coletas, de conjuntos de dados e de identificadores, ano da coleta mais recente e, para a UF, se ela é vizinha de uma declarada.

**Distribuição não declarada:** a espécie que não declara nenhuma UF vai para um grupo próprio, com as UFs em que há coletas, como subsídio para preencher. O mesmo vale para o bioma, em separado: uma espécie pode declarar UF e não declarar bioma.

## Como ler

- As contagens usam a [prévia da base limpa](../docs/proximosPassos.md#prévia-da-base-limpa), contam duplicatas de herbário uma só vez e reconhecem o cultivo por palavras da etiqueta. São ordens de grandeza.
- "Caso" é um par espécie × UF ou espécie × bioma.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. Mínimo de coletas

**Evidência.** Casos fora do declarado:

| Coletas | UF, Flora | UF, Fauna | Bioma, Flora |
| --- | ---: | ---: | ---: |
| Uma | 43.474 | 12.153 | 9.583 |
| Duas | 14.739 | 4.910 | 3.562 |
| Três ou mais | 25.368 | 12.115 | 9.348 |
| Só cultivadas | 877 | 52 | 156 |
| **Total** | **84.458** | **29.230** | **22.649** |
| Espécies | 29.329 | 13.874 | 15.455 |

Na UF, as cultivadas de espécie exótica contam nas três primeiras linhas. No bioma, a contagem usa só registros com coordenada e não distingue as exóticas. Entre os casos de UF com três ou mais coletas, cerca de 70% na Flora e 65% na Fauna são em UF vizinha de uma declarada.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** sem mínimo, ordenado pelo número de coletas | 0,98 |
| Três coletas | 0,01 |
| Duas coletas | 0,01 |

**Motivo.** Uma só coleta pode ser identificação errada ou o primeiro registro legítimo de um grupo pouco coletado. Ordenar resolve o volume sem esconder nada, e em cada espécie são poucos casos.

## 2. Cultivo e identificação duvidosa

**Evidência.** A etiqueta muitas vezes omite o cultivo. A Flora declara `Paubrasilia echinata` em 8 UFs, do Rio Grande do Norte ao Rio de Janeiro. Em São Paulo, há 123 coletas, e só 5 dizem, em pelo menos uma duplicata, que a planta é cultivada. Já `Chloroluma gonocarpa` tem 605 coletas no Paraná, de 82 conjuntos de dados, sem que a Flora declare o estado. Pela contagem, os dois casos parecem fortes.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** mesma regra da evidência, com cultivados à parte e aviso | 0,99 |
| Classificar a causa provável | 0,01 |
| Mostrar tudo junto | 0,00 |

**Motivo.** O programa não consegue distinguir uma lacuna do catálogo de um cultivo não informado. Atribuir uma causa seria afirmar o que os dados não sustentam.

## 3. Espécies sem nenhuma UF declarada

**Evidência.**

| | Flora | Fauna |
| --- | ---: | ---: |
| Espécies sem nenhuma UF declarada | 6.586 | 40.607 |
| ↳ com coleta na base limpa | 3.323 | 11.240 |
| Pares espécie × UF que as coletas indicam | 8.399 | 21.622 |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** grupo próprio, "distribuição não declarada" | 0,99 |
| Como fora do declarado | 0,00 |
| Não mostrar | 0,01 |

**Motivo.** Campo vazio não é distribuição errada. Misturadas, essas espécies esconderiam os casos em que há divergência de fato.

**Consequências.** A espécie que declara o Brasil, mas nenhuma UF, está neste grupo quanto à UF e continua com a [presença no Brasil](./decisoes-atributos.md#dedução-das-regras-acima) verificável.

## 4. Nome

| Opção | `judge` |
| --- | ---: |
| **Adotada:** ocorrência fora do declarado | 0,99 |
| Possível lacuna do catálogo | 0,00 |
| Distribuição adicional | 0,01 |

**Motivo.** O nome descreve o fato, sem sugerir a causa. "Indício" já é o registro que sugere algo que o catálogo declara.
