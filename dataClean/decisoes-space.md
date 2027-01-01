---
type: Reference
title: "Decisões da rotina Space"
description: "Cada decisão sobre as regras de local e coordenada, com a evidência, as alternativas recusadas, o motivo e as consequências."
tags: [limpeza, espaço, coordenadas, decisoes]
status: stable
---

# Decisões da rotina Space

Este documento explica **por que** as regras são assim. As regras em si, com os diagramas, estão em [Regras da rotina Space](./processo.md#regras-da-rotina-space). As decisões foram tomadas pelo responsável em 2026-12-30, no ticket [Definir as regras da rotina Space](https://github.com/edalcin/BiodiversidadeDB/issues/145).

## Como ler

- As contagens vêm da [medição da base RAW](./pesquisa/medicao-da-raw.md), com 15.438.723 ocorrências. Elas mostram o tamanho do problema, não o número de registros que cada regra vai alterar ou rejeitar, que ainda não foi medido.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

As regras já fixadas para todo o processo estão em [O destino de cada registro](./processo.md#o-destino-de-cada-registro) e [Quando a rotina altera um valor](./processo.md#quando-a-rotina-altera-um-valor).

## 1. País estrangeiro com ponto no Brasil

**Evidência.** São 1.361 dos 515.041 registros com país estrangeiro.

| Opção | `judge` |
| --- | ---: |
| O país declarado vale | 0,01 |
| **Adotada:** a UF e a distância da fronteira desempatam | 0,99 |
| O ponto vale | 0,00 |

**Motivo.** O país só muda com evidência independente, que aqui é a UF. A margem de 0,1 grau é a do IBGE e do bdc.

**Consequências.** Sem UF brasileira que contenha o ponto, e longe da fronteira, o registro é rejeitado por conflito, não como fora de escopo. Regra S2.

## 2. País ausente ou não reconhecido

**Evidência.** 208.335 registros não têm país nem código. Em 96.811 o texto não é reconhecido, e 8.132 desses trazem nome de município.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** a UF e o ponto determinam o país | 0,99 |
| Só a UF determina o país | 0,01 |
| Rejeitar todos | 0,00 |

**Motivo.** O ponto dentro do Brasil determina o país sem estimativa, e falta de informação não rejeita.

**Consequências.** A base limpa terá registros sem prova de coleta no Brasil, identificáveis pela marcação. Regras S1 e S3.

## 3. UF ausente ou não reconhecida

**Evidência.** No Brasil, 1.398.246 registros não têm UF e 118.557 têm UF não reconhecida. Desses, 323.237 têm ponto em uma UF, mas parte são pontos típicos do centro do país.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** lista revisada e ponto confiável | 1,00 |
| Lista revisada e qualquer ponto | 0,00 |
| Só a lista revisada | 0,00 |

**Motivo.** Um ponto genérico atribuiria Mato Grosso a coletas de qualquer lugar, e um ponto na divisa pode cair do lado errado.

**Consequências.** A lista de grafias de UF precisa ser revisada pelo responsável. Regras S1 e S5.

## 4. Município ausente ou não reconhecido

**Evidência.** 6.570.451 registros do Brasil não têm município. Em 525.325, o nome não está na lista do IBGE para a UF, como `Planaltina` no DF.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** padronizar, preencher e marcar | 0,87 |
| Padronizar, preencher e rejeitar | 0,01 |
| Padronizar e marcar, sem preencher | 0,12 |

**Motivo.** Distritos e possíveis nomes antigos de município são informação legítima. O IBGE não exige município.

**Consequências.** A distância mínima do limite é de 1.110 m, valor próprio: 0,1 grau excluiria boa parte dos municípios pequenos. Regras S1 e S6.

## 5. Coordenada zero ou inválida

**Evidência.** 60.934 registros em 0,0 (71% de `mzusp_ornitologia_01`), 26.846 fora do intervalo, 15.459 pela metade, 1.432 com um só zero e 512 com latitude igual à longitude, em sinal igual ou trocado.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** 0,0 declara ausência; as inválidas rejeitam | 0,62 |
| Todas rejeitam | 0,37 |
| Todas viram vazio | 0,01 |

**Motivo.** O 0,0 é o valor típico de campo vazio gravado como zero. O responsável acrescentou que muitos registros válidos são anteriores à popularização do GPS e nunca foram georreferenciados. Já um valor como `-18731.0` traz informação corrompida, que um curador pode recuperar.

**Consequências.** Diverge do bdc, do CoordinateCleaner e do IBGE, que tratam 0,0 como coordenada inválida. Um só zero não basta para rejeitar, porque a linha do Equador cruza o Brasil. Regras S7 e S9.

## 6. Coordenada dos campos `verbatim*`

**Evidência.** 230.115 registros: 123.957 em graus decimais válidos, 33.703 em graus e minutos e cerca de 72 mil em formatos não examinados.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** só formatos claros, conferidos com o local | 0,98 |
| Todos os formatos, supondo sul e oeste | 0,00 |
| Não preencher | 0,02 |

**Motivo.** Converter um formato claro não é estimar. Supor o hemisfério é, e parte do Brasil fica ao norte do Equador.

**Consequências.** Os outros formatos, como UTM, ficam só marcados. Regra S8.

## 7. Ponto fora do município declarado

**Evidência.** 535.221 registros na UF certa, dos quais 242.405 a mais de 0,1 grau do município.

| Opção | `judge` |
| --- | ---: |
| Rejeitar acima da margem | 0,01 |
| **Adotada:** só marcar acima da margem | 0,07 |
| Não comparar | 0,92 |

**Motivo.** Contraria o `judge`. Não comparar segue o IBGE 2025, mas esconderia uma divergência que o ticket [Distribuir os testes](https://github.com/edalcin/BiodiversidadeDB/issues/143) já tinha incluído em Space. Rejeitar puniria coletas antigas em municípios depois desmembrados.

**Consequências.** É uma exceção à regra de que valor suspeito rejeita. Regra S12.

## 8. Ponto fora do Brasil ou da UF

**Evidência.** Antes das correções, 81.591 registros declarados no Brasil têm ponto a mais de 0,1 grau do país, e 98.810, a mais de 0,1 grau da UF.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** rejeitar acima de 0,1 grau, com duas exceções na UF | 0,89 |
| Rejeitar sem exceções | 0,05 |
| Na UF, só marcar | 0,06 |

**Motivo.** UF errada indica erro grande. As exceções protegem coletas marinhas, que podem estar longe da costa, e espécimes antigos de UFs desmembradas.

**Consequências.** Space não lê a data, então `Goiás` com ponto em Tocantins passa, com marcação, também em registros recentes. Regra S11.

## 9. Coordenada imprecisa

**Evidência.** 588.181 registros com menos de 2 casas decimais em um dos eixos, 100.320 em grau inteiro e 369.119 com incerteza declarada acima de 1.110 m.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** só marcar | 0,99 |
| Rejeitar o grau inteiro | 0,01 |
| Rejeitar todas | 0,00 |

**Motivo.** Imprecisão não é erro, e rejeitar puniria quem declara a incerteza. A contagem de casas é inflada: `-15.50` perde o zero final.

**Consequências.** Três marcações separadas deixam cada usuário filtrar conforme o estudo. Regra S13.

## 10. Pontos de referência

**Evidência.** 364.541 registros a até 500 m da sede municipal, 44.576 a até 1 km do centroide do município, 612 do centroide da UF e cerca de 36 mil no centro do Brasil.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** marcar, e esvaziar só o centro do Brasil | 0,42 |
| Marcar todos | 0,31 |
| Marcar os de município e rejeitar os de UF e do Brasil | 0,26 |
| Rejeitar todos | 0,01 |

**Motivo.** A sede informa o município com erro razoável. O centro do Brasil só diz "Brasil": se ficasse, um registro da `Bahia` com esse ponto seria rejeitado por divergência de UF, embora o resto esteja certo.

**Consequências.** Uma coleta real naquele trecho de Mato Grosso perde o ponto se não declarar o município. O original fica na RAW e no rastro. A lista de pontos típicos precisa de revisão. Regras S14 e S15.

## 11. Coordenada muito frequente e sede de instituição

**Evidência.** 759.143 registros têm coordenada entre as 1% mais frequentes e em local improvável, e 8.318 ficam a até 100 m de uma instituição. O IBGE adotou o primeiro teste em 2025 e retirou o segundo.

| Opção | `judge` |
| --- | ---: |
| Marcar os dois | 0,31 |
| Marcar a frequente e rejeitar a instituição | 0,09 |
| **Adotada:** rejeitar os dois | 0,60 |

**Motivo.** O responsável manteve a regra geral de que valor suspeito não corrigido rejeita. O agente havia recomendado só marcar, pelo volume e pelas coletas legítimas que repetem a coordenada.

**Consequências.**

- Prevalece sobre a decisão 10: a mesma sede municipal é marcada com poucos registros e rejeitada com muitos.
- Inventários, parques urbanos, jardins botânicos e campi podem ter coletas reais rejeitadas, inclusive de ciência cidadã.
- É a regra de Space que atinge mais registros entre as que rejeitam por suspeita. O volume pesa no ticket [Definir a base de rejeitados para curadoria](https://github.com/edalcin/BiodiversidadeDB/issues/150).
- Em 2027-01-01, depois da prévia, a S16 foi mantida, mas é a primeira a ter a [amostra conferida](./decisoes-validacao.md#8-s16-coordenada-muito-frequente), com uma alternativa já definida.

Regras S16 e S17.

## 12. Datum

**Evidência.** 16.331 registros declaram SAD69, que desloca o ponto cerca de 70 m. Em 8.589.487 não há datum.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** converter o datum antigo declarado | 0,98 |
| Converter só dentro dos testes | 0,01 |
| Não converter | 0,01 |

**Motivo.** A base limpa fica com um só datum, e a conversão é determinada pelo próprio registro. Os 70 m pesam no teste de instituição, que usa 100 m.

**Consequências.** Todo registro convertido gera rastro. Regra S18.

## 13. Dados de referência

| Opção | `judge` |
| --- | ---: |
| **Adotada:** malha municipal do IBGE 2025, com as sedes da BC250 | 0,98 |
| BC250 2025 completa | 0,02 |

**Motivo.** A malha é mais recente, tem licença confirmada (CC BY 4.0) e foi usada na medição, então as contagens valem.

**Consequências.** Diverge do IBGE, que usou a BC250. Pontos em baías ficam fora do polígono do Brasil nas duas bases; a margem de 0,1 grau cobre os próximos da costa.

## 14. Ponto no mar fora do Brasil, sem país nem UF

Decisão de 2027-01-01, no ticket [Definir o destino do ponto no mar fora do Brasil, sem país nem UF](https://github.com/edalcin/BiodiversidadeDB/issues/165).

**Evidência.** São 1.545 registros em 435 pontos, medidos na prévia da base limpa, com a lista de países ainda provisória.

| Distância do Brasil e do mar brasileiro | Registros |
| --- | ---: |
| Até 0,1 grau | 2 |
| De 0,1 a 20 graus | 324 |
| Mais de 20 graus | 1.219 |

A maioria das localidades é da Antártica, como `Baía do Almirantado, Ilha Rei George` (466 registros). Há também Uruguai, Caribe e dorsais do Atlântico. Em 203 registros (87 pontos), exatamente uma troca de sinal ou de eixo leva o ponto ao Brasil. Em 149 deles a troca é de eixo, como em fungos coletados em Brasília.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** fora de escopo, salvo se uma única troca leva ao Brasil | 0,89 |
| Todos fora de escopo | 0,06 |
| Todos rejeitados por suspeita | 0,03 |
| Manter na base limpa, com marca | 0,02 |

**Motivo.** O que está fora de escopo não gera caso para a curadoria. Sem a exceção, coletas brasileiras com os eixos trocados sumiriam sem revisão. Se todos fossem suspeitos, a curadoria receberia centenas de coletas da Antártica que estão corretas.

**Consequências.** A troca fica só como sugestão, porque a S10 exige a UF declarada. Com mais de uma troca possível (7 registros), vale fora de escopo. Os 2 pontos a até 0,1 grau contam como Brasil, pela margem da S11. Parte dos registros traz o país no texto, como `Península Antártica`: quando a lista o reconhecer, vale a S2. Regras S3 e S10.

## Deduções das regras acima

Não foram perguntas separadas. Foram apresentadas no resumo final e aprovadas pelo responsável.

| Caso | Tratamento | De onde vem |
| --- | --- | --- |
| Sinal ou eixo trocado, sem UF ou com mais de uma troca possível (1.326 e 481 registros) | Rejeita, com a sugestão | Política de correção |
| Ponto que preenche UF ou município | Exige 2 casas decimais e incerteza declarada de até 1.110 m | Decisões 3, 4 e 9 |
| Código e nome de país diferentes (149 registros) | Vale o nome | Política de correção |
| Limite da coordenada frequente | Recalculado a cada rodada, com as coordenadas já corrigidas | Decisão 11 |
| Ciência cidadã | Sem isenção | Decisões 10 e 11 |

## O que ainda falta

- **Medir** quantos registros cada regra altera e rejeita.
- **Montar as listas** de grafias de país, UF e município e de pontos típicos do centro do Brasil, para revisão. Como são feitas: [Decisões sobre as listas](./decisoes-listas.md).
- **Confirmar as licenças** da BC250, do Sistema Costeiro-Marinho, das Áreas Urbanizadas e do GRSciColl. Onde os dados ficam já foi decidido: [Decisões sobre os dados de referência](./decisoes-dados-de-referencia.md).

## Fontes

- Ribeiro, B. R. et al. (2022). bdc: A toolkit for standardizing, integrating and cleaning biodiversity data. *Methods in Ecology and Evolution*, 13, 1421–1428. <https://doi.org/10.1111/2041-210X.13868>. Detalhe das funções, e das do CoordinateCleaner, em [Testes do bdc e do CoordinateCleaner](./pesquisa/testes-bdc-coordinatecleaner.md#space).
- IBGE (2025). *Avaliação dos dados sobre a biodiversidade brasileira 2025*. Critérios em [Critérios do IBGE e estrutura de Veiga 2017](./pesquisa/criterios-ibge-e-veiga.md).
