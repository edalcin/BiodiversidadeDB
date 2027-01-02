---
type: Research
title: "Evidências nas ocorrências para os atributos declarados"
description: "Quantas declarações de UF, bioma, hábitat, forma de vida e vegetação da Flora e da Fauna têm ao menos uma ocorrência que as comprove, e quantos testemunhos citados pela Flora estão na base."
tags: [verificacao-de-evidencias, medicao, flora, fauna, distribuicao, bioma, testemunho, duckdb]
---

# Evidências nas ocorrências para os atributos declarados

Medição do ticket [#172](https://github.com/edalcin/BiodiversidadeDB/issues/172), do mapa [#168](https://github.com/edalcin/BiodiversidadeDB/issues/168), feita em 2027-01-02. **Não decide regras**: isso cabe a [o que vale como evidência](https://github.com/edalcin/BiodiversidadeDB/issues/173), [quais atributos são verificáveis](https://github.com/edalcin/BiodiversidadeDB/issues/174) e [UF e bioma](https://github.com/edalcin/BiodiversidadeDB/issues/175).

## O que mais importa para as decisões

1. **UF: 85% das declarações da Flora têm ocorrência, contra 31% na Fauna.**
2. **Na Fauna, o que mais falta é registro da espécie, não da UF.** 57% das espécies com UF declarada não têm nenhuma ocorrência ligada. Entre as que têm, a cobertura sobe para 50%.
3. **Exigir coordenada custa caro.** A cobertura cairia para 71% na Flora e 17% na Fauna.
4. **Bioma: 81% das declarações da Flora têm um ponto no bioma.** O mapa de 2004 e o de 2019 dão quase o mesmo total.
5. **Muita prova é única.** 13% das declarações de UF comprovadas na Flora, e 27% na Fauna, dependem de uma só coleta.
6. **Forma de vida, hábitat e vegetação aparecem nas etiquetas da Flora, mas o texto é prova desigual.** `Liana` e `Epífita` separam bem as espécies. `Terrícola`, não.
7. **Na Fauna, o texto quase não ajuda:** 10% das declarações de hábitat testadas.
8. **78% dos testemunhos citados pela Flora foram achados na base.** Eles acrescentam pouco à cobertura: só 4.256 das 28.122 declarações de UF sem ocorrência têm testemunho citado naquela UF.
9. **Limpar os dados quase não muda a cobertura:** a diferença entre a RAW e a base limpa é de cerca de um ponto.

## Como foi medido

- **Ligação:** a [regra decidida](../decisoes-ligacao.md). A unidade é a espécie com nome aceito ou válido, com as infraespécies reunidas. Cada declaração é um par espécie × valor. Indícios não contam.
- **Base limpa:** os 13.885.506 registros da [prévia](../../docs/proximosPassos.md#prévia-da-base-limpa), com regras e listas provisórias. **RAW:** todos os 15.438.723 registros, com a UF e a coordenada anteriores às correções da prévia.
- **Limite da RAW:** os nomes são os já tratados pela prévia nos dois casos. A comparação mostra o efeito da rejeição e das correções de local, não o do tratamento dos nomes.
- **Atributos da Flora:** a cópia corrigida das tabelas de táxon ([#169](https://github.com/edalcin/BiodiversidadeDB/issues/169)). O banco atual ainda não os separa.
- **Amostra e coleta:** cópias da mesma amostra contam uma vez. Em "uma só coleta", as duplicatas de herbário também contam uma vez.
- **Bases abertas só para leitura.** Os scripts estão em `G:\temp\evidencias`, fora do repositório.

## UF

| | Flora | Fauna |
| --- | ---: | ---: |
| Espécies com UF declarada | 51.501 | 91.106 |
| Declarações espécie × UF | 189.054 | 246.169 |
| **Com ocorrência, base limpa** | **160.932 (85%)** | **75.233 (31%)** |
| ↳ pelo campo de UF | 160.625 (85%) | 74.266 (30%) |
| ↳ pela coordenada | 133.470 (71%) | 42.894 (17%) |
| ↳ de uma só coleta | 20.303 | 20.349 |
| Com ocorrência, RAW | 162.399 (86%) | 77.776 (32%) |

A UF do campo e a do ponto diferem em 69.387 dos 5.641.687 registros que têm as duas (1,2%).

**Por espécie:**

| | Flora | Fauna |
| --- | ---: | ---: |
| Todas as UFs comprovadas | 35.405 | 14.898 |
| Só algumas | 9.008 | 16.871 |
| Nenhuma | 7.088 | 59.337 |
| ↳ sem nenhuma ocorrência ligada | 5.051 | 51.590 |

Das 170.936 declarações da Fauna sem prova, 94.229 (55%) são de espécies sem nenhuma ocorrência. Na Flora, são 8.986 de 28.122 (32%).

**Por grupo**, nas classes com mais de 2.500 declarações:

| Flora | Cobertura | Fauna | Cobertura |
| --- | ---: | --- | ---: |
| Magnoliopsida | 94% | Actinopterygii | 69% |
| Polypodiopsida | 94% | Reptilia | 65% |
| Liliopsida | 91% | Aves | 61% |
| Bryopsida | 84% | Mammalia | 59% |
| Jungermanniopsida | 78% | Malacostraca | 38% |
| Agaricomycetes | 69% | Gastropoda | 38% |
| Bacillariophyceae | 15% | Arachnida | 27% |
| | | **Insecta** (58% das declarações) | 23% |
| | | Copepoda | 13% |
| | | Chromadorea | 4% |
| | | Eurotatoria | 3% |

Por UF, a Flora vai de 76% (RN) a 91% (MG), e a Fauna, de 15% (SE) a 39% (PA).

**Declarações feitas por infraespécies:** na Flora, 8.236 de 13.937 têm registro da própria infraespécie, e 3.507 só da espécie ou de outra infraespécie. Na Fauna, são 4.060 e 5.567 de 17.469. Os números diferem um pouco dos da [decisão](../decisoes-ligacao.md#2-registro-menos-preciso-que-a-declaração), que só usou o campo de UF.

## Bioma

Só a Flora tem domínio fitogeográfico no banco. São 62.358 declarações, de 41.949 espécies.

| Domínio | Declarações | Mapa de 2004 | Mapa de 2019 | Em qualquer um |
| --- | ---: | ---: | ---: | ---: |
| Mata Atlântica | 21.681 | 17.291 | 17.534 | 17.598 |
| Amazônia | 14.782 | 11.912 | 12.125 | 12.143 |
| Cerrado | 14.276 | 11.580 | 11.664 | 11.797 |
| Caatinga | 6.440 | 5.325 | 5.376 | 5.410 |
| Pampa | 3.293 | 2.474 | 2.492 | 2.530 |
| Pantanal | 1.886 | 1.328 | 1.330 | 1.352 |
| **Total** | **62.358** | **49.910 (80%)** | **50.521 (81%)** | **50.830 (82%)** |

- Na RAW: 50.731 com o mapa de 2004 e 51.350 com o de 2019.
- Com o mapa de 2019, 4.300 declarações dependem de uma só amostra.
- Só um dos mapas comprova 1.229 declarações: 309 só o de 2004 e 920 só o de 2019.
- Das 11.837 sem ponto no bioma de 2019, 4.917 são de espécies com registro, mas sem ponto em nenhum bioma; 4.771, de espécies com ponto só em outros biomas; e 2.149, de espécies sem registro.
- Não foi aplicada tolerância de distância ao limite do bioma.

## Ocorrência fora do declarado

O outro sentido do relatório, para espécies com ao menos uma declaração do atributo:

| | Pares espécie × lugar | Com uma só amostra | Com três ou mais |
| --- | ---: | ---: | ---: |
| UF, Flora | 86.240 | 39.728 | 31.136 |
| UF, Fauna | 30.649 | 12.803 | 12.684 |
| Bioma de 2019, Flora | 25.430 | 8.795 | 12.714 |

## Forma de vida, hábitat e vegetação

Procurei palavras, como `liana`, `trepadeira` e `cipó`, em `habitat`, `occurrenceRemarks`, `eventRemarks`, `fieldNotes` e `dynamicProperties`. Têm algum texto nesses campos 4,8 milhões de registros da Flora e 617 mil da Fauna, na base limpa.

| Atributo | Declarações | Testadas | Com texto compatível | De uma só amostra |
| --- | ---: | ---: | ---: | ---: |
| Flora, forma de vida | 60.379 | 57.116 | 37.495 (66%) | 4.457 |
| Flora, hábitat | 51.694 | 47.573 | 30.237 (64%) | 4.535 |
| Flora, vegetação | 82.222 | 80.558 | 48.786 (61%) | 8.070 |
| Fauna, hábitat | 96.658 | 96.493 | 9.212 (10%) | 2.718 |
| Fauna, parasitas | 6.699 | 6.699 | 356 (5%) | 241 |

As porcentagens são sobre as testadas. As demais declarações têm valores sem palavra de busca razoável, como `Desconhecida` e `Tufo`. Na Fauna, 96.697 das 103.396 declarações de forma de vida não foram testadas: `VIDA_LIVRE_INDIVIDUAL`, a mais comum, não aparece em etiqueta.

### A palavra prova o atributo?

Comparei as espécies que declaram o valor com as que têm o atributo preenchido, mas não declaram esse valor. Só entraram espécies com 5 a 50 textos. Quanto maior a distância entre as colunas, melhor a palavra separa.

| Valor | Espécies que declaram | Espécies que não declaram |
| --- | ---: | ---: |
| Epífita | 91% | 4% |
| Liana/volúvel/trepadeira | 92% | 7% |
| Palmeira | 88% | 2% |
| Árvore | 92% | 22% |
| Arbusto | 89% | 29% |
| Erva | 85% | 36% |
| Rupícola | 81% | 26% |
| **Terrícola** | 65% | 44% |
| Campo rupestre | 69% | 6% |
| Floresta de Terra Firme | 66% | 6% |
| Restinga | 57% | 5% |
| Cerrado (lato sensu) | 70% | 16% |
| Área Antrópica | 64% | 22% |
| Floresta Ombrófila | 47% | 14% |
| Fauna: `MARINHO` | 79% | 6% |
| Fauna: `CAVERNICOLA` | 63% | 1% |
| Fauna: `AGUA_DOCE` | 64% | 14% |
| Fauna: `TERRESTRE` | 32% | 16% |
| Fauna: `ARBOREO` | 6% | 2% |
| Fauna: `FOSSORIAL` | 5% | 1% |

- A palavra pode descrever o entorno, e não a planta: `solo arenoso` contou para `Terrícola`.
- Há enganos de sentido: `floresta ombrófila mista` contou também para `Floresta Ombrófila`, e `savana estépica`, da Caatinga, para `Savana Amazônica`.
- A coluna da direita não é só erro: a espécie pode ter o atributo sem que o catálogo o declare.
- A lista de palavras é minha, feita para esta medição. Outra lista daria outros números.

## Testemunhos citados pela Flora

Dos 371.524 testemunhos, 322.790 são de espécies avaliadas. Os outros 48.734 são de táxons não avaliados.

| | Testemunhos |
| --- | ---: |
| Avaliados | 322.790 |
| **Achados, com a mesma espécie** | **250.494 (78%)** |
| ↳ pelo código de barras | 99.014 |
| ↳ pelo nome do coletor e número | 236.395 |
| ↳ na base limpa | 243.841 |
| Achados só com outra espécie do gênero, pelo código | 2.649 |
| Sem código nem número para procurar | 24.438 |
| Com código ou número, mas não achados | 45.209 |

- **Tipos:** 53.724 de 68.976 achados, a mesma proporção.
- **Espécies:** 33.778 das 42.860 com testemunho têm ao menos um achado.
- **Controle do acaso:** com o número do coletor somado de 1, 1,9% dos testemunhos ainda casam. Parte disso é real, porque números vizinhos podem ser da mesma espécie.
- **Código de barras sozinho engana.** Em 29.409 pares, ele levava a uma planta de outro gênero. Por isso só contei quando a espécie é a mesma.

**Testemunho e UF:** 63.755 declarações (34%) têm testemunho citado na UF, e em 48.575 ele foi achado. Das 28.122 declarações sem ocorrência na UF, 4.256 têm testemunho citado ali; em 592 destas, o espécime está na base, mas com outra UF ou sem UF.

## O que não foi medido

- **Endemismo e origem:** não há teste de presença para eles. A [pesquisa dos atributos](https://github.com/edalcin/BiodiversidadeDB/blob/research/atributos-taxonomicos/dataClean/pesquisa/atributos-das-bases-taxonomicas.md) conclui que nenhuma ocorrência no Brasil comprova endemismo.
- **Bioma, endemismo e vegetação da Fauna:** não estão no banco.
- **Por que faltam registros da Fauna:** não separei coleção não publicada de nome que não casou.
- **Precisão do texto:** só li algumas dezenas de trechos. Não há amostra conferida por especialista.
