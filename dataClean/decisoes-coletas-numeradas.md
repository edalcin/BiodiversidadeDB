---
type: Reference
title: "Decisões sobre as coletas numeradas"
description: "Como os registros de uma mesma coleta numerada são reconhecidos: evidência, alternativas recusadas, motivo e consequências de cada decisão."
tags: [limpeza, duplicatas, herbario, consolidacao, decisoes]
status: stable
---

# Decisões sobre as coletas numeradas

Este documento explica **por que** as regras são assim. As regras em si, com o diagrama, estão em [Coletas numeradas e duplicatas de herbário](./processo.md#coletas-numeradas-e-duplicatas-de-herbário). As decisões foram tomadas pelo responsável em 2026-12-31, no ticket [Definir como reconhecer uma coleta numerada](https://github.com/edalcin/BiodiversidadeDB/issues/155).

## Como ler

- As contagens vêm da [medição das coletas numeradas](./pesquisa/medicao-das-coletas-numeradas.md), feita com os valores da RAW, ou de consultas durante a decisão, sobre a mesma base de trabalho. Na consolidação, as três rotinas já terão tratado datas, UF e nomes, e os totais vão mudar.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. A quais registros se aplica

**Evidência.** A medição cobriu 10.462.472 registros de material de herbário. Outros 487.194, de `Animalia`, têm `recordNumber`, mas não foram analisados.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** material de herbário, pelo critério da medição | 1,00 |
| Só `Plantae` e `Fungi` | 0,00 |
| Todos os grupos, inclusive animais | 0,00 |

**Motivo.** É o único conjunto com evidência medida. Em zoologia, o número costuma identificar o indivíduo ou o lote.

**Consequências.** Os demais registros recebem a marca "não se aplica", diferente de "sem duplicata encontrada". Regra C1.

## 2. A mesma exsicata publicada duas vezes

**Evidência.** Pelo menos 647.382 registros têm o mesmo herbário, o mesmo tombo ou código de barras e o mesmo sobrenome do coletor em conjuntos diferentes, como `hub` e `ub_herbario`.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** ligar e contar como uma amostra | 1,00 |
| Escolher uma e tirar a outra do grupo | 0,00 |
| Tratar como duplicatas comuns | 0,00 |

**Motivo.** Contar as cópias como evidências independentes faria um erro copiado parecer confirmado. As cópias também se completam: K000976359 está só no gênero em uma e traz a espécie na outra.

**Consequências.** As cópias são reconhecidas antes das coletas. As cópias ficam na base limpa, marcadas e com uma principal ([decisão](./decisoes-consolidacao.md#2-cópias-da-mesma-exsicata)). Regra C2.

## 3. Como comparar o coletor

**Evidência.** Com sobrenome, número e data, 2,4% dos grupos têm iniciais diferentes. Exigir a mesma inicial perde cerca de 105 mil registros agrupados, e ela também erra: `Aparecida da Silva, M` e `Silva, M.A.` são a mesma pessoa.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** sobrenome da primeira pessoa, com a inicial como alerta | 0,98 |
| Sobrenome e inicial obrigatórios | 0,02 |
| Dicionário de coletores do ParseGBIF | 0,00 |

**Motivo.** O sobrenome reúne as grafias comuns. O dicionário tem 6,2 milhões de linhas e não foi testado nos nossos dados.

**Consequências.** Um erro de digitação no sobrenome, ou a ordem invertida dos coletores, deixa a amostra fora do grupo. Regra C3.

**Relação futura.** O responsável vai retomar o projeto [coletoresFlora](https://github.com/edalcin/coletoresFlora), que reúne as grafias do nome de um mesmo coletor, para tentar melhorar esta identificação. É só uma anotação: nada está integrado, e esta especificação não depende dele.

## 4. Como comparar o número

| Opção | Registros em grupos | `judge` |
| --- | ---: | ---: |
| **Adotada:** sem as letras iniciais, com as finais | 4.105.436 | 1,00 |
| Com todas as letras | 4.007.466 | 0,00 |
| Só os algarismos | 4.121.373 | 0,00 |

**Motivo.** `PSACF1580` e `1580` são o mesmo número. `123a` e `123b` foram separados pelo coletor. A divergência entre as opções quase não muda.

**Consequências.** Sem `recordNumber`, usa-se `fieldNumber` ou o número escrito junto do primeiro coletor. Regra C4.

## 5. As chaves

| Opção | Registros em grupos | Grupos com sobrenomes diferentes | `judge` |
| --- | ---: | ---: | ---: |
| Só sobrenome, número e data completa | 4.105.436 | 0 | 0,00 |
| **Adotada:** a anterior, mais família e município, mais espécie e ano | 4.674.777 | 0 | 0,98 |
| As anteriores, mais as outras duas do plantR | 4.784.390 | 61.822 | 0,02 |

**Motivo.** Aceita data ausente, parcial ou errada sem misturar sobrenomes. Reúne as 7 amostras com número de Forzza 2843.

**Consequências.** 67.921 registros estão em grupos que dependem de ligação indireta. Regra C5.

## 6. O que separa registros

**Evidência.** Entre os 1.398.205 grupos por sobrenome, número e data, 91,9% não têm divergência. Só a família diverge em 50.286, só a UF em 28.228 e só a inicial em 28.643. A inicial e também a família ou a UF divergem em 4.393; a família e a UF, com a mesma inicial, em 1.753.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** duas divergências juntas separam | 0,99 |
| Qualquer divergência separa | 0,00 |
| Nenhuma separa, só marca | 0,01 |

**Motivo.** Uma divergência isolada costuma vir de classificação, divisão de estados ou grafia. Duas juntas indicam homônimo, como `L. N. Silva` e `R. R. Silva`, número 72, no mesmo dia, na Bahia e em Mato Grosso do Sul.

**Consequências.** Campo vazio não é divergência. Se dois registros incompatíveis forem unidos por um terceiro, o grupo é dividido, e o terceiro fica sem coleta, com a marca "ambíguo". Regras C6 e C7.

## 7. Registros sem número

**Evidência.** São 1.548.885 com coletor e sem número. O teste escondeu o número de registros que o têm e verificou se as outras evidências levavam à coleta certa.

| Opção | Acerto | Ligados a uma só coleta | `judge` |
| --- | ---: | ---: | ---: |
| **Adotada:** coletor, data completa e espécie | 95,7% | 110.755 | 0,93 |
| Também o município | 95,6% | 61.148 | 0,06 |
| Não ligar | – | 0 | 0,01 |

**Motivo.** Exigir o município perde quase metade sem ganhar segurança.

**Consequências.** O acerto real deve ser menor, porque um registro `s.n.` pode ser de uma coleta nunca numerada. Por isso a confiança é baixa. Regra C8.

## 8. Coletor ausente ou não confiável

**Evidência.** O `inpa_herbario` publica o mesmo nome em 249.919 registros. `Biodiversidade` aparece como sobrenome em 3.207 grupos. No INPA, número, data e família levam a uma coleta com um só sobrenome em 105.145 registros. Com o dia trocado de propósito, só 1.007 encontram par.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** contar como ausente e ligar por número, data e família | 0,99 |
| Contar como ausente e não ligar | 0,01 |
| Usar o coletor como publicado | 0,00 |

**Motivo.** A coincidência por acaso é rara, e o nome publicado criaria coletas falsas.

**Consequências.** Os nomes que contam como ausentes ficam em lista por conjunto, revisada pelo responsável. `recordedBy` não muda. Regra C9.

## 9. Datas incompatíveis

**Evidência.** Grupos por sobrenome, número, família e município, em dois ou mais conjuntos:

| Datas no grupo | Grupos | Inicial diferente |
| --- | ---: | ---: |
| Iguais ou ausentes | 1.158.532 | 1,6% |
| Até 7 dias | 11.669 | 3,5% |
| Mesmo ano, mais de 7 dias | 30.629 | 2,8% |
| Anos diferentes | 28.455 | 8,7% |

| Opção | `judge` |
| --- | ---: |
| **Adotada:** conta como mais um sinal de divergência | 0,95 |
| Anos diferentes sempre separam | 0,01 |
| Só marca, nunca separa | 0,04 |

**Motivo.** Com anos diferentes, a inicial diverge cerca de cinco vezes mais. Mas em mais de 90% desses grupos ela não diverge, o que sugere erro de data. Separar sempre tiraria CEPEC de Forzza 2843.

**Consequências.** Nessa chave, 3.761 grupos têm data e inicial divergentes e seriam divididos. A correção da data está nas [decisões sobre a propagação](./decisoes-propagacao.md#6-corrigir-um-valor-já-preenchido). Regra C6.

## 10. Nível de confiança

| Opção | `judge` |
| --- | ---: |
| **Adotada:** três níveis por registro, com o motivo | 0,99 |
| Nota de 0 a 1, pela proporção de chaves que coincidem | 0,01 |
| Um nível para a coleta inteira | 0,00 |

**Motivo.** A nota do plantR trata campo ausente como divergente. Um nível único deixaria uma amostra ruim rebaixar todas as boas.

**Consequências.** O nível decide quem dá e quem recebe valores ([decisão](./decisoes-propagacao.md#1-quem-dá-e-quem-recebe)). Regra C10.

## Deduções das regras acima

Não foram perguntas separadas. Foram apresentadas no resumo final e aprovadas pelo responsável.

| Caso | Tratamento | De onde vem |
| --- | --- | --- |
| Duas amostras do mesmo herbário e do mesmo conjunto | Podem ser duplicatas: há 150.651 coletas assim | Medição |
| Tombo vazio | Nunca indica cópia da mesma exsicata | Defeito conhecido do plantR |
| 1º de janeiro | Já chega só com o ano e não conta como data completa | Regra D10 de Time |
| Registros sem número | Não formam coletas entre si | Definição de coleta numerada |
| Rejeição | Nenhuma regra daqui rejeita registros nem altera `recordedBy`, `recordNumber` ou `occurrenceID` | Regra geral do processo |

## O que ainda falta

- **Medir** as regras juntas, com os valores já tratados pelas rotinas: grupos divididos, ambíguos e registros por nível de confiança.
- **Montar as listas:** coletores não confiáveis por conjunto, textos que declaram ausência de coletor ou de número e nomes antigos de família. Como são feitas: [Decisões sobre as listas](./decisoes-listas.md).

## Fontes

- [Métodos de reconhecimento de duplicatas de herbário](./pesquisa/duplicatas-de-herbario.md): plantR (Lima et al. 2023), ParseGBIF (Melo et al. 2024), GBIF e Nicolson et al. 2018.
- [Coletas numeradas na base RAW](./pesquisa/medicao-das-coletas-numeradas.md).
