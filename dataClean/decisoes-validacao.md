---
type: Reference
title: "Decisões sobre a validação das regras"
description: "Casos de teste, amostra conferida pelo responsável, parada da rodada e pendências da prévia: evidência, alternativas recusadas, motivo e consequências."
tags: [limpeza, validacao, testes, amostra, parada, decisoes]
status: stable
---

# Decisões sobre a validação das regras

Este documento explica **por que** as regras são validadas assim. O funcionamento, com o diagrama, está em [Como as regras são validadas](./processo.md#como-as-regras-são-validadas). As decisões foram tomadas pelo responsável em 2027-01-01, no ticket [Definir como validar as regras](https://github.com/edalcin/BiodiversidadeDB/issues/166).

## Como ler

- Os números da prévia são da [aplicação das regras com código descartável](../docs/proximosPassos.md#prévia-da-base-limpa), em 2026-12-31. Nenhuma amostra foi conferida ainda.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. Métodos

**Evidência.** A prévia mostrou dois tipos de falha. Erro de código: 12 registros com latitude acima de 90° passaram pela S9. Regra talvez inadequada: a S16 funciona como escrita, mas aparece em 775.900 das 1.553.217 rejeições.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** casos de teste e amostra conferida pelo responsável | 0,98 |
| Os dois, mais comparação com o bdc | 0,02 |
| Só casos de teste | 0,00 |

**Motivo.** O caso de teste pega o erro de código; a leitura de registros reais pega a regra inadequada. O bdc usa outros limiares e outros dados de referência, então a maior parte das diferenças seria esperada.

**Consequências.** O responsável não substitui um especialista no grupo taxonômico. A validação diz se a regra faz o que se propõe, não se a identificação está certa.

## 2. Origem dos casos de teste

| Opção | `judge` |
| --- | ---: |
| **Adotada:** registros reais, com construídos nos limites | 0,99 |
| Só reais | 0,01 |
| Só construídos | 0,00 |

**Motivo.** O registro real traz defeitos que ninguém inventaria. O construído cobre limites sem exemplo garantido, como latitude 90,0 e 90,01.

**Consequências.** Cada regra tem no mínimo um caso que ela atinge e um parecido que não pode atingir. Se há limiar, há também um de cada lado dele.

## 3. Regras com amostra

**Evidência.** O catálogo tem 84 regras. Podem rejeitar 23 delas, e 12 alteram um valor por dedução sem rejeitar.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** as que rejeitam ou deduzem valor | 0,87 |
| Todas | 0,12 |
| Só as que rejeitam | 0,01 |

**Motivo.** São as regras cujo erro tira um registro bom da base limpa ou grava um valor falso. Nas demais, o erro é uma marca a mais, ou a troca é mecânica.

**Consequências.** Marcas erradas, como a de ponto discrepante (X4), só são percebidas pelos casos de teste.

## 4. Tamanho e sorteio

| Opção | `judge` |
| --- | ---: |
| **Adotada:** 10 maiores casos e 30 sorteados | 0,86 |
| 30 registros sorteados | 0,13 |
| 60 registros sorteados | 0,01 |

**Motivo.** Um só valor pode responder por milhares de registros e ocupar boa parte de um sorteio simples. Os maiores casos mostram onde o erro custa mais; os sorteados, a variedade.

**Consequências.** São até 40 conferências por regra, cerca de 1.400 no total. Nenhum erro nos 30 sorteados indica menos de 10% de casos errados entre os sorteáveis, com 95% de confiança. A conta vale para casos, não para registros.

## 5. Quando a amostra reprova a regra

| Opção | `judge` |
| --- | ---: |
| **Adotada:** 1 erro nos 10 maiores casos, ou 3 nos 30 sorteados | 0,43 |
| Qualquer erro | 0,46 |
| Sem limite fixo | 0,11 |

**Motivo.** Regras que rejeitam por suspeita, como a S16 e a S17, sempre erram algum caso. Com a exigência de nenhum erro, nunca seriam aprovadas. O limite continua rigoroso nos casos grandes.

**Consequências.** Uma regra aprovada pode ter até 2 erros conhecidos entre os sorteados. Eles ficam registrados.

## 6. Número fora do esperado durante a rodada

| Opção | `judge` |
| --- | ---: |
| **Adotada:** parar antes de substituir a base | 0,99 |
| Concluir com aviso | 0,01 |
| Só mostrar a variação | 0,00 |

**Motivo.** As bases não têm histórico, e o relatório fica público ao terminar. Com um simples aviso, a base boa já teria sido substituída.

**Consequências.** Enquanto a rodada está parada, há duas bases no disco. O aceite conclui sem processar de novo.

## 7. Faixa esperada

| Opção | `judge` |
| --- | ---: |
| **Adotada:** 25% e 1.000 registros | 0,27 |
| Limite próprio por regra | 0,65 |
| Dobro ou metade, e 1.000 registros | 0,08 |

**Motivo.** Ainda não houve rodada, então 84 limites próprios seriam palpites. Uma regra que dispare à toa pode ganhar faixa própria depois, com dados que a sustentem.

**Consequências.** A parada não percebe uma regra que já começa errada com o volume esperado. É o caso da S16: os 775.900 registros da prévia são próximos dos 759.143 medidos. Isso só a amostra mostra.

## 8. S16, coordenada muito frequente

**Evidência.** Na prévia, a S16 é o único motivo em 768.865 rejeições. Em 722.854 das 775.900, o ponto está em área urbana. Ninguém conferiu se esses registros são bons.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** manter e conferir primeiro | 0,93 |
| Só marcar | 0,05 |
| Marcar em área urbana | 0,02 |

**Motivo.** O volume mostra o impacto da regra, não se ela erra.

**Consequências.** Se a amostra reprovar a S16, a alternativa já definida é só marcar em área urbana e rejeitar apenas a até 1 km de sede ou centroide.

## 9. Forzza 2843: a data isolada como fonte

**Evidência.** K000976359 traz `2004-02-03`, com dia e mês trocados. Ela não diverge da amostra de MO, que só tem o ano 2004, e essa ligação lhe dá confiança média. Na prévia, a data dela foi corrigida, mas, como fonte contrária, ela impediu a correção de CEPEC e o preenchimento de MO.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** data isolada não é fonte nem bloqueia | 0,91 |
| Corrigir só o exemplo | 0,08 |
| Ligação por data parcial vale confiança baixa | 0,01 |

**Motivo.** É incoerente corrigir uma data e usá-la para bloquear as outras.

**Consequências.** O nível de confiança não muda: K000976359 fica com confiança média, e o exemplo foi corrigido. A exigência de dois herbários de acordo continua. Regras P1 e P7. O efeito nas outras coletas não foi medido.

## 10. Repetição da amostra

| Opção | `judge` |
| --- | ---: |
| **Adotada:** quando a regra muda ou dispara a parada | 0,97 |
| A cada carga nova | 0,03 |
| Uma vez só | 0,00 |

**Motivo.** Com a mesma regra e números dentro da faixa, uma nova conferência repetiria o resultado.

## Deduções das regras acima

Não foram perguntas separadas. Foram apresentadas no resumo final e aprovadas pelo responsável.

| Caso | Tratamento | De onde vem |
| --- | --- | --- |
| Onde ficam os casos e as respostas | CSV em `dataClean/validacao/`. Cada resposta guarda regra, `occurrenceID`, resposta, observação e data | Decisões 1 e 2 |
| Erro encontrado na amostra | Vira caso de teste | Decisões 2 e 5 |
| Regra com amostra pendente ou reprovada | Aparece assim no relatório de rodada. A base limpa só é considerada validada com todas aprovadas | Decisão 5 |
| Separação de nome e autoria | O `gnparser` lê todos os nomes distintos. O responsável confere as divergências: 10 maiores casos e 30 sorteados | Decisão 4 e [nome e autoria](./decisoes-nome-autoria.md) |
| Tempo e disco | São registrados em cada rodada, sem limite de parada | Decisão 6 |

## O que ainda falta

- **Nomes dos comandos** para gerar a amostra e aceitar os números novos: [Definir comandos, parâmetros e configuração](https://github.com/edalcin/BiodiversidadeDB/issues/167).
- **Escrever os casos e conferir as amostras**, na implementação, a começar pela S16.
