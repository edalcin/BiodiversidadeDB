---
type: Research
title: "Relatórios do IBGE de 2022 e 2025: estrutura, gráficos, métodos e comparação com o projeto"
description: "O que contêm as duas edições da Avaliação dos Dados sobre a Biodiversidade Brasileira, do IBGE, com página citada: capítulos, inventário de gráficos e mapas, dados, critérios, uso dos catálogos nacionais e limites declarados. Compara com o que este projeto já fez e especificou, e sugere capítulos para o relatório anual em PDF."
tags: [ibge, sibbr, relatorio-anual, qualidade-de-dados, visualizacao, catalogos-nacionais, gbif]
status: stable
---

# Relatórios do IBGE de 2022 e 2025

Pesquisa da issue [#184](https://github.com/edalcin/BiodiversidadeDB/issues/184), parte do mapa [#182](https://github.com/edalcin/BiodiversidadeDB/issues/182). Descreve os dois relatórios e os compara com este projeto. **Não decide o que o relatório do projeto terá.**

## Fontes e convenções

| Sigla | Documento |
| --- | --- |
| **I22** | IBGE. *Avaliação dos dados sobre a biodiversidade brasileira 2022*. Publicado em 2023. ISBN 978-85-240-4590-5 |
| **I25** | IBGE. *Avaliação dos Dados sobre a Biodiversidade Brasileira 2025*. Publicado em 2026. ISBN 978-85-240-4711-4 |

Os dois PDFs estão em [`docs/referencias/`](../referencias/).

- **As páginas citadas são as impressas no rodapé.** No PDF, some 3 em I22 e 2 em I25. Quando a página não tem número impresso, o texto diz "página N do PDF".
- **[calc]** é conta feita nesta pesquisa. **[gráf]** é valor lido em gráfico, aproximado. **[leitura]** é interpretação, não afirmação do IBGE.
- As avaliações "funciona bem" e "funciona mal" são opinião desta pesquisa.
- Os critérios, os limiares e as falhas por causa já estão comparados em [Critérios do IBGE e estrutura de Veiga et al.](../../dataClean/pesquisa/criterios-ibge-e-veiga.md). Aqui entra só o resumo.
- O IBGE usa "nome válido" para todos os grupos. Este documento usa "nome aceito" para plantas, algas e fungos e "nome válido" para animais.

## Resumo

1. **O IBGE mede a qualidade e a cobertura dos registros do SiBBr.** Não avalia os catálogos nacionais nem entrega uma base limpa.
2. **O IBGE usa os catálogos nacionais, mas de forma indireta.** O nome só conta como espécie se o SiBBr o reconhece, e a lista do SiBBr vem da Flora e Funga do Brasil e do Catálogo Taxonômico da Fauna do Brasil (I22, p. 18). Dizer que o IBGE "não cruza com as bases taxonômicas" estaria errado.
3. **Nenhuma das edições compara a distribuição declarada nos catálogos com o local das coletas.** I22 cita a distribuição do táxon como informação que poderia ajudar em casos específicos (p. 62). I25 não menciona o assunto. Essa é a diferença mais clara em relação ao projeto.
4. **Nenhuma das edições liga as amostras da mesma coleta guardadas em herbários diferentes.** As duas reconhecem que essas duplicatas existem (I22, p. 21; I25, p. 13), mas só tratam a redundância por nome, coordenada e data.
5. **O melhor de I25 é a comparação.** O IBGE refez os dados de 2022 com o método novo antes de comparar (p. 9 e 34). Sem isso, a mudança de método pareceria mudança nos dados.
6. **O projeto ainda não tem resultado definitivo.** A carga está feita. A limpeza, as duplicatas, os níveis e a verificação de evidências estão especificados, e os números existentes são de prévia ou de medição.

## 1. Estrutura

Os dois arquivos têm 81 páginas, da capa à contracapa.

### 1.1 Capítulos

| Parte | I22: páginas | I22: total | I25: páginas | I25: total |
| --- | --- | ---: | --- | ---: |
| Apresentação | 4 | 1 | 5 | 1 |
| Introdução | 5 a 13 | 9 | 6 a 8 | 3 |
| Notas técnicas (método) | 14 a 30 | 17 | 9 a 17 | 9 |
| Resultados | 31 a 60 | 30 | 18 a 61 | 44 |
| Considerações finais | 60 a 63 | 4 | 62 | 1 |
| Referências | 64 a 70 | 7 | 63 a 66 | 4 |
| Anexo ou apêndices | 71 a 72 | 2 | 67 a 72 | 6 |
| Glossário | 73 a 75 | 3 | 73 a 76 | 4 |
| Equipe técnica | 76 | 1 | 77 | 1 |

Em I22, as Considerações finais começam no meio da p. 60, que conta nas duas linhas. Elas não aparecem no sumário (página 5 do PDF). Em I25, a Equipe técnica não aparece no sumário (página 5 do PDF).

### 1.2 Divisão dos resultados

| I22 | Páginas | I25 | Páginas |
| --- | --- | --- | --- |
| Completude das informações | 31 a 40 | Evolução geral dos dados | 18 a 26 |
| Distribuição dos registros de Nível 1 | 41 a 57 | Qualidade das informações | 27 a 35 |
| Análises complementares | 58 a 60 | Complementações e atualizações | 36 a 40 |
| | | Distribuição espacial | 41 a 53 |
| | | Índice de conhecimento | 53 a 55 |
| | | Aproveitamento de dados não Nível 1 | 56 a 61 |

### 1.3 Abertura e fechamento

| Elemento | I22 | I25 |
| --- | --- | --- |
| Capa com o selo "Investigações Experimentais" | Sim | Sim |
| Créditos institucionais e folha de rosto | Páginas 2 e 3 do PDF | Páginas 2 e 3 do PDF |
| Ficha catalográfica, ISBN e aviso de caráter experimental | Página 4 do PDF | Página 4 do PDF. A Apresentação repete o aviso (p. 5) |
| Sumário com convenções numéricas | Página 5 do PDF | Página 5 do PDF |
| Lista de siglas | Página 6 do PDF | Não tem |
| Lista de gráficos, tabelas e mapas | Não tem | Não tem |
| Resumo executivo | Não tem. A contracapa resume a proposta, sem resultados | Não tem. A contracapa resume a proposta, sem resultados |
| Anexo ou apêndices | Registros por Unidade da Federação (UF) e grupo (p. 71 e 72) | 1: critérios (p. 68 a 70). 2: nomes ambíguos de municípios (p. 71). 3: mínimos de registros (p. 72) |
| Glossário e equipe | Sim | Sim |
| Contracapa com texto e código QR | Página 81 do PDF | Página 81 do PDF |

Duas mudanças de I25 facilitam a leitura: a introdução caiu de 9 para 3 páginas, e o quadro de critérios saiu do texto para o Apêndice 1. A falta de um resumo com os principais números é uma lacuna das duas edições.

## 2. Inventário visual

### 2.1 Edição de 2022

São 30 peças numeradas (3 figuras, 4 quadros, 8 gráficos, 5 tabelas e 10 cartogramas) e a tabela do Anexo.

| Peça | Página | Tipo | O que mostra | Avaliação |
| --- | ---: | --- | --- | --- |
| Figura 1 | 15 | Fluxograma | Etapas: aquisição, triagem, análise, níveis e resultados | Funciona bem: dá para entender em segundos |
| Quadro 1 | 16 | Tabela | Registros e publicadores por grupo e categoria | Funciona bem, embora denso |
| Quadro 2 | 19 e 20 | Tabela | Critérios, função do software e observações | Conteúdo útil. A leitura é ruim: texto alinhado à direita e na base da célula |
| Quadro 3 | 22 | Tabela | Definição dos Níveis 1, 2 e 3 | Funciona bem: curto e direto |
| Quadro 4 | 24 | Tabela | Métricas calculadas por célula | Funciona bem como referência |
| Gráfico 1 | 27 | Linha | Peso do registro conforme o ano, com 0,1 e 0,5 destacados | Funciona bem: explica a Equação 1 sem exigir a fórmula |
| Tabela 1 | 32 | Tabela | Informação presente por dimensão e grupo | Completa, mas exige procurar o que importa |
| Gráfico 2 | 33 | Barras horizontais | Registros fora do Nível 1 por critério, com a cor da dimensão | **Funciona muito bem**: ordenado, com rótulos legíveis. As barras menores desaparecem e não têm valor escrito |
| Gráfico 3 | 34 | Barras agrupadas | Percentual fora do Nível 1, por dimensão e grupo | Razoável: 36 barras, bom dentro do grupo, difícil entre grupos |
| Figura 2 | 36 | Venn de 4 conjuntos | Sobreposição das causas | Funciona mal para o público geral: 15 regiões, e as áreas não são proporcionais, como a nota avisa |
| Figura 3 | 37 | Linhas, 9 painéis | Média de registros e percentual no Nível 1 ao longo do tempo | Os painéis ajudam. Os dois eixos, com escalas diferentes em cada painel, dificultam a comparação |
| Gráfico 4 | 38 | Linhas, dois eixos | O mesmo, para o total | Mesmo problema: o cruzamento das linhas não quer dizer nada |
| Tabela 2 | 39 | Tabela | Registros por nível e grupo | Simples, mas com erro na linha de répteis ([seção 3.5](#35-erros-encontrados-nos-relatórios)) |
| Gráfico 5 | 39 | Barras agrupadas | Percentual por nível e grupo | Razoável. Barras empilhadas em 100% seriam mais claras |
| Gráfico 6 | 40 | Barras com dois eixos | Registros dos Níveis 1 e 2 e densidade, por UF | Funciona mal: três séries sobrepostas, dois eixos e a legenda escondida no título |
| Gráfico 7 | 42 | Barras empilhadas em 100% | Células com registros suficientes, com poucos ou sem registros, no mar e em terra | **Funciona muito bem**: mostra o vazio do mar de imediato |
| Gráfico 8 | 43 | Barras empilhadas em 100% | Células conforme critérios de cobertura cumulativos | Razoável: tons muito próximos, e a regra cumulativa só está no texto |
| Cartogramas 1 a 9 | 47 a 55 | Três mapas de células de 50 km | Número, idade e completude dos registros, um grupo por página | O formato fixo ajuda. No mapa principal, a primeira classe reúne quase todas as células com registro, e as classes mudam entre grupos |
| Cartograma 10 | 57 | Mapa de células | Índice de Conhecimento da Biodiversidade | Mostra o contraste, mas quase todo o país fica na classe mais baixa, e o valor máximo (18,77) não tem significado intuitivo |
| Tabela 3 | 58 | Tabela | Registros identificados em espécie só pelo SiBBr e com o apoio do GBIF | Funciona bem: duas colunas que respondem a uma pergunta |
| Tabela 4 | 59 | Tabela | Registros em coordenadas com mais de 1.000 ocorrências | Funciona bem |
| Tabela 5 | 60 | Tabela | Registros com data recuperável | Funciona bem, mas o cabeçalho precisa do texto para ser entendido |
| Anexo | 71 e 72 | Tabela | Registros e densidade por UF e grupo | Muito densa e com os títulos das colunas trocados ([seção 3.5](#35-erros-encontrados-nos-relatórios)) |

### 2.2 Edição de 2025

São 31 peças numeradas (4 figuras, 1 quadro, 9 gráficos, 7 tabelas e 10 cartogramas) e as tabelas dos apêndices.

| Peça | Página | Tipo | O que mostra | Avaliação |
| --- | ---: | --- | --- | --- |
| Figura 1 | 10 | Fluxograma | Todas as etapas, numeradas conforme o Apêndice 1, com as tabelas e os gráficos que cada uma gera | A numeração cruzada é uma ótima ideia. A figura funciona mal impressa: letra minúscula e dezenas de caixas em uma página |
| Quadro 1 | 11 | Tabela | Grupos e termos de busca | Funciona bem |
| Tabela 1 | 19 | Tabela | Registros, incremento e categorias de conjuntos de dados | Densa e partida em dois blocos |
| Tabela 2 | 21 | Tabela | Registros ligados entre as duas edições e registros novos | Difícil: a mesma informação continua em um segundo bloco com outras colunas |
| Gráfico 1 | 23 | Barras agrupadas | Registros antigos só agora publicados e coletas de 2023 a 2025 | A pergunta é muito boa. Como as duas partes somam 100%, uma barra empilhada bastaria |
| Gráfico 2 | 24 | Barras agrupadas, 2 painéis | Origem dos registros antigos e dos novos, por categoria | Razoável: muitas barras finas |
| Figura 2 | 26 | Linhas, 9 painéis | Evolução por tipo de conjunto de dados | **Funciona muito bem**: um eixo por painel e cores constantes. Falta avisar que as escalas diferem |
| Tabela 3 | 29 | Tabela com cor | Informação por dimensão; azul indica aumento e laranja, redução desde 2022 | **Boa ideia**: a cor leva o olho à mudança. Não informa de quanto ela foi |
| Gráfico 3 | 30 | Barras verticais | Registros fora do Nível 1 por causa | Ordenado e claro, mas os rótulos na vertical são piores que as barras horizontais de I22 |
| Gráfico 4 | 32 | Barras agrupadas | Percentual por dimensão e grupo | Igual ao de I22, com "Total". Essa coluna usa outra base de cálculo ([detalhe](../../dataClean/pesquisa/criterios-ibge-e-veiga.md#25-inconsistências-encontradas-nos-relatórios)) |
| Figura 3 | 33 | Venn de 4 conjuntos | Sobreposição das causas | Mesmo problema de I22 |
| Gráfico 5 | 34 | Barras em pares | Percentual no Nível 1 por grupo, em 2022 e 2025 | **Funciona muito bem**: cinza para antes, azul para agora, uma só mensagem |
| Gráfico 6 | 35 | Barras empilhadas | Registros totais e de Nível 1 por ano | Funciona mal: o Nível 1 parece empilhado sobre o "Total", do qual já faz parte ([seção 3.5](#35-erros-encontrados-nos-relatórios)) |
| Tabela 4 | 37 | Tabela | Campos preenchidos ou alterados desde 2022 | Densa, mas traz as bases de cálculo que faltam no Gráfico 7 |
| Tabela 5 | 38 | Tabela | Registros que entraram e saíram do Nível 1 | Funciona bem |
| Gráfico 7 | 38 | Barras agrupadas, 2 painéis | Percentual de complementação e de atualização | Pode enganar: a maior barra, de 86,75% em aves, corresponde a só 83 registros sem informação (Tabela 4, p. 37) |
| Figura 4 | 40 | Dois Venn de 3 conjuntos | Causas de entrada e de saída do Nível 1 | Funciona bem: com três conjuntos, o Venn ainda é legível |
| Cartogramas 1 a 9 | 42 a 50 | Mapa de mudança, diagrama de fluxo e dois mapas menores | Mudança de classe de cada célula entre 2022 e 2025, idade e completude | **A melhor solução visual das duas edições**, com ressalva: é preciso estudar a legenda, e a largura dos fluxos segue a raiz quadrada, o que só o texto do método avisa (p. 16) |
| Cartograma 10 | 55 | Dois mapas | Índice na grade de 50 km e nas Regiões Naturais | **Funciona muito bem**: escala fixa de 0 a 1, com dez classes iguais. Os dois recortes contam histórias diferentes, e o texto explica por quê (p. 54) |
| Gráfico 8 | 57 | Barras empilhadas horizontais | Registros por UF, com o ganho de usar município ou UF em texto | Boa estrutura. A legenda com 15 cores é excessiva |
| Gráfico 9 | 59 | Mapa de calor | Aumento de municípios com registros, por grupo e UF | Funciona bem: o número está na célula, e a falta de aumento fica em branco |
| Tabela 6 | 60 | Tabela | Registros em Unidades de Conservação | Funciona bem |
| Tabela 7 | 61 | Tabela | Registros fora do Nível 1 com informação única | **Funciona muito bem**: simples e com uma mensagem nova |
| Apêndice 1 | 68 a 70 | Tabela | Critérios numerados de 1.1 a 7.6 | **Boa referência**: numeração estável, citada no texto e no fluxograma |
| Apêndices 2 e 3 | 71 e 72 | Tabelas | Municípios ambíguos e mínimos de registros | Cumprem o papel de consulta |

### 2.3 O que vale como referência

| Ideia do IBGE | Onde | Por que aproveitar |
| --- | --- | --- |
| Barras ordenadas por causa, com a cor da dimensão | I22, p. 33 | Serve para mostrar motivos de rejeição e o que falta em cada registro |
| Antes em cinza, agora em cor | I25, p. 34 | Serve para comparar anos |
| Mapa de mudança com diagrama de fluxo | I25, p. 42 a 50 | Mostra a transição, e não dois mapas para o leitor comparar |
| Índice com escala fixa, em dois recortes | I25, p. 55 | Permite comparar lugares e anos |
| Painéis pequenos por grupo, com cores constantes | I25, p. 26 | Evita nove linhas em um só gráfico |
| Vazios como parte da barra | I22, p. 42 | Mostra a falta de dados tanto quanto os dados |
| Cor só na célula que mudou | I25, p. 29 | Torna legível uma tabela grande |
| Critério numerado, ligado ao fluxograma e ao apêndice | I25, p. 10 e 68 a 70 | Combina com as regras T, S, D, C, I, P e X do projeto |
| Registro incompleto com informação única | I25, p. 61 | Evita tratar registro incompleto como inútil |

**O que evitar:** dois eixos no mesmo gráfico (I22, p. 37, 38 e 40), Venn de quatro conjuntos (I22, p. 36; I25, p. 33), percentual alto sobre base muito pequena (I25, p. 38), parte empilhada sobre o total (I25, p. 35) e fluxograma completo em uma página (I25, p. 10).

## 3. Dados e métodos

### 3.1 Dados

| | I22 | I25 |
| --- | --- | --- |
| Fonte das ocorrências | Só o SiBBr (p. 15) | Só o SiBBr (p. 11) |
| Data de referência | 30/12/2022; plantas vasculares e fungos, 02/01/2023 (p. 15) | 30/12/2025 (p. 11) |
| Registros obtidos | 22.688.065, ou 95,9% da plataforma (p. 16) | 37.545.375 (p. 19) |
| Depois da triagem | 22.022.631 (p. 31) | 36.765.459 (p. 20) |
| Conjuntos de dados | 430 (p. 16) | 844 (p. 18) |
| Ciência cidadã | 45,3% (p. 16) | 49,83% (p. 19) |
| Coleções | 48,1% (p. 16) | 28,41% (p. 19) |
| Projetos | 1,7% (p. 16) | 7,10% (p. 19) |
| Repatriados (amostras brasileiras em instituições estrangeiras) | Sem categoria própria | 13,48% (p. 11 e 19) |
| Outros | 4,9% (p. 16) | 1,18% (p. 19) |

- **Grupos:** os mesmos nove nas duas edições: anfíbios, artrópodes, aves, fungos, mamíferos, moluscos, peixes ósseos, plantas vasculares e répteis (I22, p. 15; I25, p. 11). Algas, briófitas e outros animais ficam fora.
- **Aves dominam o total:** 10.794.720 registros em I22 (p. 16) e 19.011.519 em I25 (p. 19), cerca de metade em cada edição [calc]. Todo percentual "total" reflete principalmente as aves.
- **Filtros da triagem:** registro de presença, natureza do registro aceita (observação humana, observação por máquina, espécime preservado, espécime vivo e amostra de material) e ocorrência no Brasil. Anfíbios, fungos e plantas só contam em terra (I22, p. 19 e 20; I25, p. 68). I25 exclui também grupos incompatíveis com o conjunto de dados, como mamíferos em herbários (p. 12).

### 3.2 Testes e níveis

| Dimensão | Exigência do Nível 1 | Página |
| --- | --- | --- |
| Nome | Espécie ou categoria abaixo, reconhecida pela lista do SiBBr, sem sinal de incerteza | I25, p. 68 e 69 |
| Local | Coordenada que passa em todos os testes, com ao menos 2 casas decimais. I25 acrescenta incerteza de até 1.110 m e exclui coordenadas excessivamente frequentes em locais improváveis | I22, p. 19 e 20; I25, p. 69 |
| Data | Mês e ano válidos. I25 desconsidera dia e mês em 1º de janeiro | I22, p. 20; I25, p. 69 e 70 |
| Redundância | Um registro por combinação de nome, coordenada e data. I22 usa mês e ano; I25 usa a data completa e coordenada com 3 casas | I22, p. 20 e 21; I25, p. 13 e 70 |

- **Níveis 2 e 3:** só existem em I22. O Nível 2 exige gênero, UF e ano; o Nível 3 reúne o resto (p. 21 e 22). I25 trabalha só com "Nível 1" e "não Nível 1".
- **Resultado:** o Nível 1 teve 6.173.357 registros em I22 (p. 39) e 12.527.042 em I25, ou 34,07% (p. 61).
- **Principais causas em I25:** falta de coordenada, 9,45 milhões; redundância, 8,86 milhões; falta de espécie, 7,57 milhões (p. 30).
- **Ferramentas:** pacotes `bdc` e `CoordinateCleaner`, mais código próprio, em R (I22, p. 18 e 29; I25, p. 17). Os scripts são fornecidos mediante solicitação (mesmas páginas).

O detalhe de cada teste está na [comparação de critérios](../../dataClean/pesquisa/criterios-ibge-e-veiga.md#1-critérios-do-ibge).

### 3.3 Métricas de cobertura

Calculadas só com o Nível 1, em células de 50 × 50 km. I22 usa também 25 × 25 km (p. 29). I25 acrescenta municípios, UFs e Regiões Naturais (p. 14 a 17).

| Métrica | Definição | Página |
| --- | --- | --- |
| Número de registros | Contagem por célula | I22, p. 24; I25, p. 15 e 70 |
| Completude amostral | Espécies observadas divididas pelas estimadas (estimador Chao2), só com um mínimo de registros | I22, p. 24; I25, p. 16 e 70 |
| Idade | Terceiro quartil da idade dos registros | I22, p. 24; I25, p. 70 |
| Cobertura sazonal e anual | Distribuição pelos meses e pelos últimos 20 anos | I22, p. 24; I25, p. 70 |
| Índice de Conhecimento da Biodiversidade | I22: quantidade ponderada pela idade (p. 27 e 28). I25: média de categorias de 0 a 6, levada à escala de 0 a 1 (p. 16 e 17) | Ao lado |

As métricas são públicas na Infraestrutura Nacional de Dados Espaciais (I22, p. 29; I25, p. 17). I25 publica também tabelas no SIDRA por UF e município (p. 17).

### 3.4 Catálogos nacionais e lista do GBIF

Este ponto precisa de cuidado no texto do projeto.

| Uso | I22 | I25 |
| --- | --- | --- |
| **Catálogos nacionais** | O SiBBr usa uma lista de nomes própria, baseada na versão de **2019** da Flora e Funga do Brasil e do Catálogo Taxonômico da Fauna do Brasil. O IBGE usa o nome já processado pelo SiBBr (p. 18) | O nome precisa ser válido na lista de referência do SiBBr (critério 2.1, p. 68). O texto a associa aos "catálogos oficiais do Brasil" (p. 12). **A versão da lista não é informada** |
| **Efeito no resultado** | Define se o registro está identificado em espécie, condição do Nível 1 (p. 19 e 22) | O mesmo (p. 12 e 68) |
| **Módulo de nomes do `bdc`** | O IBGE diz que **não** o usou na classificação, porque o SiBBr já tem uma lista brasileira (p. 18) | Cita só `bdc_clean_names`, para achar incerteza (p. 69) |
| **Lista do GBIF** | Análise complementar: nomes que o SiBBr não levou a espécie foram buscados na lista do GBIF de 2022. Não muda os níveis (p. 29 e 58) | Análise 6.2: separa o nome que só o GBIF reconhece do texto que não é nome de espécie (p. 12 e 70) |
| **O que a lista do GBIF mostrou** | Registros em espécie iriam de 76,0% para 85,9%; em fungos, de 28,3% para 54,4% (p. 58) | Pouco mais de 3 milhões de registros têm espécie reconhecida só pelo GBIF (p. 31) |
| **Explicação do IBGE** | Possivelmente espécies exóticas, menos representadas nos catálogos (p. 58) | Limites na padronização e no reconhecimento de nomes; recomenda atualizar e revisar os catálogos de forma contínua (p. 31) |
| **Distribuição declarada nos catálogos** | Não usa. Cita hábitat e distribuição do táxon como informação que pode ser adotada em casos específicos (p. 62) | Não menciona |

Em resumo: o IBGE **usa os catálogos para reconhecer nomes**, por meio do SiBBr, e mede quanto eles deixam de reconhecer. Não relata nenhuma conferência do **conteúdo** dos catálogos, como UF, bioma ou endemismo.

Uma formulação segura para o relatório do projeto: *"O IBGE avalia os registros disponíveis no SiBBr, com nomes reconhecidos por uma lista baseada nos catálogos nacionais. As duas edições não relatam comparação entre a distribuição declarada nesses catálogos e as coletas."*

### 3.5 Erros encontrados nos relatórios

Os primeiros são achados desta pesquisa. Os demais já estavam na [lista anterior](../../dataClean/pesquisa/criterios-ibge-e-veiga.md#25-inconsistências-encontradas-nos-relatórios), que não é repetida aqui por inteiro.

| Onde | Problema |
| --- | --- |
| I22, p. 71, Anexo | Os títulos de quatro colunas não correspondem aos dados. A soma do Nível 1 em "Mamíferos" é 4.542.588, perto do total de aves (4.566.092, p. 39). "Artrópodes" soma 12.690, perto de fungos (12.726); "Aves" soma 30.412, perto de mamíferos (31.529); e "Fungos" soma 104.099, perto de artrópodes (108.900) **[calc]**. Não use essa tabela sem corrigir os títulos |
| I22, p. 47 a 57, Cartogramas 1 a 10 | As siglas MS e MT estão trocadas no mapa principal |
| I25, p. 35, Gráfico 6 | A barra de Nível 1 parece somada à barra "Total". Em 2023, a parte clara chega a 2,8 milhões, e a barra inteira, a 4,2 milhões [gráf]. A Figura 2 (p. 26) indica, para aves no mesmo ano, cerca de 2,5 milhões [gráf], compatível com um total de 2,8 milhões. **[leitura]** |
| I25, p. 20 e 21 | O texto troca os percentuais de ligação entre edições de moluscos e mamíferos. A Tabela 2 traz 95,20% para mamíferos e 97,15% para moluscos |
| I25, p. 60 | O texto diz que 23,27% dos registros estão em Unidades de Conservação; a Tabela 6 diz 23,81% |
| I25, p. 31 | O texto cita a Tabela 1 para a identificação de fungos; o dado está na Tabela 3 (p. 29) |
| I22, p. 39, Tabela 2 | A linha de répteis repete no Nível 3 o total do grupo (já registrado) |

## 4. Como 2025 se compara com 2022

1. **Reanálise.** Os dados de 2022 passaram pelos mesmos procedimentos de 2025, já aprimorados (I25, p. 9). Com isso, o Nível 1 foi de 31,50% para 34,07% (p. 34). Pelos números da edição original, 2022 teria 28,03% [calc, de I22, p. 31 e 39]: parte da diferença viria só do método.
2. **Ligação dos registros.** O IBGE comparou `recordID` e `catalogNumber` e ligou 89,73% dos registros de 2022 a um de 2025 (p. 13 e 21).
3. **Registro novo ou antigo.** Coletas posteriores a 2022 são novas. As demais sem ligação são *presumidas* novas. Os novos somam 13,32% a mais que o aumento real, e o IBGE declara a superestimativa (p. 21).
4. **Mudanças dentro do mesmo registro.** O relatório separa campo vazio que foi preenchido de campo alterado (p. 14 e 37). Para o nome, só conta mudança no texto original, não na lista de nomes (p. 14). Para a data, tolera um dia de diferença (p. 14).
5. **Entrada e saída do Nível 1.** Entraram 174.234 registros e saíram 144.866 (p. 38). O IBGE avisa que sair nem sempre é piorar: declarar a incerteza da coordenada melhora o dado e pode tirá-lo do Nível 1 (p. 37).
6. **Limiares.** O mínimo de registros por célula foi definido com os dados de 2025 e aplicado aos de 2022 (p. 16).
7. **Mudanças de nome e de fórmula.** "Completude e integridade" passou a "qualidade" (p. 12, nota 2), e o índice foi reformulado (p. 16). **Os índices das duas edições não podem ser comparados diretamente.**

## 5. Limites que o IBGE declara

| Limite | Página |
| --- | --- |
| As duas edições são investigação experimental, ainda não estatística oficial | I22, página 4 do PDF; I25, página 4 do PDF e p. 5 |
| O diagnóstico não é exaustivo, e erros de identificação podem passar despercebidos | I22, p. 62 |
| A escolha dos limiares pode afetar a interpretação | I22, p. 62 |
| Só 32% das coleções estavam publicadas no SiBBr | I22, p. 62 |
| A incerteza da coordenada raramente é informada | I22, p. 59 |
| Identificações de ciência cidadã variam em precisão e confiabilidade | I22, p. 61 |
| Há concentração em certos grupos e regiões, com vazios no Norte e no mar | I22, p. 61; I25, p. 53 e 62 |
| Falta um identificador persistente por ocorrência, o que limita o acompanhamento e a reprodução | I25, p. 13, 20 e 62 |
| A data de publicação é presumida para parte dos registros | I25, p. 21 |
| O índice por Região Natural não considera a distribuição interna e pede cautela | I25, p. 54 |
| A mudança de limites das Unidades de Conservação não foi considerada | I25, p. 15 |
| Os testes não servem para excluir dados, e sim para apontar lacunas | I25, p. 33 |

## 6. Comparação com este projeto

### 6.1 Situação do projeto em 2027-01-02

| Situação | O que inclui | Onde |
| --- | --- | --- |
| **Feito** | Carga de 15.438.723 ocorrências, das quais 3.288.328 de coleções estrangeiras, e de 314.188 táxons dos catálogos; versão de cada conjunto de dados registrada; medição dos problemas da base original | [Próximos passos](../proximosPassos.md#primeira-carga-completa), [medição](../../dataClean/pesquisa/medicao-da-raw.md) |
| **Só especificado** | Limpeza com 84 regras, ligação das duplicatas de herbário, níveis de qualidade, relatórios de rodada, para curadores e para os catálogos, e verificação de evidências | [Processo](../../dataClean/processo.md), [evidências](../../dataClean/evidencias.md) |
| **Só em prévia ou medição** | Base limpa de 13.885.506 registros e 1.553.217 rejeitados, feita com código descartável; percentuais de evidência | [Prévia](../proximosPassos.md#prévia-da-base-limpa), [tamanho esperado](../../dataClean/evidencias.md#tamanho-esperado) |

Os números da prévia não servem para publicação. Na tabela a seguir, "especificado" quer dizer que **o programa ainda não faz**.

### 6.2 Diferenças e semelhanças

Na coluna "IBGE", cada linha usa uma de três situações: **faz**, **diz que não faz** ou **não menciona**.

| Tema | IBGE | Projeto | Situação do projeto |
| --- | --- | --- | --- |
| Fonte das ocorrências | **Faz:** só SiBBr, que inclui dados repatriados (I25, p. 11 e 19) | IPTs brasileiros e, por download do GBIF, coleções estrangeiras ([README](../../README.md#de-onde-vêm-os-dados)) | Feito |
| Tipo de registro | **Faz:** inclui observações; ciência cidadã é 49,83% (I25, p. 19 e 68) | Só conjuntos formados principalmente por espécimes preservados ([README](../../README.md#de-onde-vêm-os-dados)) | Feito |
| Grupos | **Faz:** nove grupos (I25, p. 11) | Todos os que as coleções publicam, incluindo algas e briófitas | Feito |
| Catálogos nacionais para reconhecer nomes | **Faz**, pela lista do SiBBr; versão de 2019 em I22 (p. 18), não informada em I25 | Lê as tabelas dos dois catálogos e registra a versão ([próximos passos](../proximosPassos.md#versão-e-metadados-dos-arquivos)). O uso nos nomes segue as [regras de Taxonomy](../../dataClean/processo.md#regras-da-rotina-taxonomy) | Carga feita; uso especificado |
| Segunda lista de nomes | **Faz:** GBIF, só como diagnóstico (I22, p. 29; I25, p. 12) | Catalogue of Life, que decide se o nome fora do catálogo é mantido ou [rejeitado](../../dataClean/processo.md#quando-o-col-reconhece-um-nome) | Especificado |
| Distribuição declarada comparada com as coletas | **Não menciona** como análise. I22 cita a possibilidade de usar a distribuição (p. 62) | [Verificação de evidências](../../dataClean/evidencias.md) por UF, bioma e presença no Brasil | Especificado; há medição |
| Duplicatas da mesma coleta em vários herbários | Cita as duplicatas como causa de redundância (I22, p. 21; I25, p. 13). **Não menciona** um método para ligá-las | [`gatheringID`](../../dataClean/processo.md#coletas-numeradas-e-duplicatas-de-herbário) por coletor, número e data, com troca de informação entre as amostras | Especificado; há medição |
| Redundância | **Faz:** mantém um registro no Nível 1 (I25, p. 13 e 70) | Mesma combinação de campos, mas só [marca](../../dataClean/processo.md#regras-da-consolidação), sem baixar o nível | Especificado |
| Testes de coordenada e data | **Faz** (I25, p. 68 a 70) | Parte das [regras de Space](../../dataClean/processo.md#catálogo-de-regras-de-space) e de [Time](../../dataClean/processo.md#catálogo-de-regras-de-time) vem do IBGE, com a fonte citada | Especificado |
| Correção de valores | **Faz** para coordenada trocada: 44.463 registros em I22 (p. 34). Também deduz UF e município por texto (I25, p. 14, 15 e 68). Nome e data só foram recuperados em análises complementares, sem efeito nos níveis (I22, p. 29, 58 e 60) | Corrige nome, local e data só com evidência, e [guarda o valor original](../../dataClean/processo.md#quando-a-rotina-altera-um-valor) | Especificado |
| Destino do registro com erro | **Diz que não** pretende excluir dados pelos testes (I25, p. 33). A triagem, antes deles, retirou 2,08% (p. 20) | Vai para uma [base de rejeitados](../../dataClean/processo.md#o-destino-de-cada-registro), com o motivo. Incompleto não é errado e fica na base limpa | Especificado; há prévia |
| Níveis de qualidade | **Faz:** três em I22 (p. 22), só o Nível 1 em I25 (p. 12) | [Três níveis](../../dataClean/processo.md#níveis-de-qualidade) para nome, local, data e geral, inspirados nas duas edições | Especificado |
| Entrega dos registros tratados | **Não menciona** base de registros para download. Publica métricas (I25, p. 17) | [Base limpa e base de rejeitados](../../dataClean/processo.md#as-bases-geradas) em DuckDB | Especificado |
| Código | **Diz** que fornece mediante solicitação (I25, p. 17) | Público no repositório. O programa da limpeza ainda não existe | Carga feita |
| Retorno a quem publica | Recomenda curadoria e padronização (I25, p. 39 e 62). **Não menciona** relatório por coleção | [Relatório para cada curador](../../dataClean/processo.md#o-relatório-para-o-curador) brasileiro | Especificado |
| Retorno aos catálogos | Recomenda revisão contínua (I25, p. 31). **Não menciona** lista de casos | [Relatório para cada catálogo](../../dataClean/processo.md#o-relatório-para-o-catálogo) | Especificado |
| Comparação no tempo | **Faz:** reanálise, ligação dos registros e transições (I25, p. 9, 13 e 34 a 40) | [Relatório de rodada](../../dataClean/processo.md#o-relatório-de-rodada) compara totais e regras; não prevê reanálise do ano anterior nem transição por registro | Especificado em parte |
| Validação das regras | **Não menciona** conferência manual dos testes principais. I22 usou amostra só na análise de datas (p. 60) | [Casos de teste e amostra](../../dataClean/processo.md#como-as-regras-são-validadas) conferida pelo responsável | Especificado |

"Não menciona" não prova que o IBGE não faça. Significa que as duas edições não relatam.

### 6.3 O que o IBGE faz e o projeto não faz

| Análise do IBGE | Página | Observação |
| --- | --- | --- |
| Completude amostral por célula | I25, p. 16 e 42 a 50 | Exige cuidado com coleções: as duplicatas precisam ser descontadas antes |
| Idade e cobertura sazonal e anual | I25, p. 16 e 70 | Só depende de data e local já tratados |
| Índice de Conhecimento da Biodiversidade | I25, p. 16, 17 e 55 | Depende das métricas acima |
| Grade estatística e Regiões Naturais | I25, p. 14, 15 e 55 | O projeto prevê só UF e bioma na verificação de evidências |
| Unidades de Conservação | I25, p. 15 e 60 | Não há regra nem dado de referência no projeto |
| Município por texto livre e por limites históricos | I25, p. 14 e 15 | O projeto só preenche município pelo ponto confiável ([S6](../../dataClean/processo.md#catálogo-de-regras-de-space)) |
| Informação única em registro incompleto | I25, p. 13 e 61 | O projeto marca o que falta, mas não mede o valor do que existe |
| Registro antigo recém-publicado contra coleta nova | I25, p. 23 | Exige guardar a carga do ano anterior |
| Reanálise do ano anterior com o método novo | I25, p. 9 e 34 | Idem |
| Cobertura no mar, separada da terra | I22, p. 42 e 43 | |
| Observações e ciência cidadã | I25, p. 19 | Fora por escolha do projeto |

### 6.4 Cuidados ao comparar números

- **O Nível 1 do IBGE e o `qualityLevel = 1` do projeto não são iguais.** Para aproximar, é preciso contar só o registro principal de cada grupo redundante. Ainda assim, fontes, catálogos e regras diferem ([detalhe](../../dataClean/processo.md#comparar-com-o-nível-1-do-ibge)).
- **Não compare totais.** Metade da base do IBGE é de ciência cidadã, ausente do projeto. A comparação mais justa é com a categoria "Coleção" somada a "Repatriados", mas o Nível 1 por categoria não foi encontrado nos relatórios.
- **O projeto tem duas medições de evidência.** A [primeira](../../dataClean/pesquisa/medicao-das-evidencias.md) deu 31% para UF na Fauna e 81% para bioma na Flora, só com pontos no caso do bioma. Com as [regras decididas](../../dataClean/decisoes-uf-bioma.md#cobertura-com-as-regras-juntas), os valores são 30% e 89%. A UF na Flora é 85% nas duas. [Próximos passos](../proximosPassos.md#verificação-de-evidências-das-bases-taxonômicas) ainda cita a primeira. Nenhuma delas é resultado definitivo.

## 7. Sugestão de capítulos para o relatório anual

É só um ponto de partida. A decisão é do responsável, em outro ticket. Os números devem vir do programa definitivo.

| Parte | Conteúdo | Referência no IBGE |
| --- | --- | --- |
| Abertura | Capa, créditos, como citar, versão dos dados e sumário | Páginas 1 a 5 do PDF, nas duas edições |
| **Resumo em duas páginas** | De 5 a 7 números e as mensagens principais | O IBGE não tem; é uma lacuna a evitar |
| 1. Por que este relatório | Perguntas, público e diferença em relação ao IBGE | I25, p. 6 a 8: introdução curta |
| 2. De onde vêm os dados | Coleções, catálogos, versões, data e o que ficou fora | I25, p. 11 e 19 |
| 3. Como os dados foram tratados | Resumo do processo em uma página, com diagrama simples | I22, p. 15: fluxograma simples |
| 4. O que as coleções guardam | Grupos, lugares, épocas e coleções brasileiras e estrangeiras | I25, p. 26 |
| 5. Qualidade dos registros | Destino, motivos de rejeição, o que falta e níveis | I22, p. 33; I25, p. 29 e 34 |
| 6. Uma coleta, vários herbários | Duplicatas ligadas e o que umas completaram nas outras | Não há equivalente |
| 7. O que as coletas comprovam dos catálogos | Evidência por UF e bioma, ocorrência fora do declarado e espécies sem coleta | Não há equivalente |
| 8. Onde faltam dados | Vazios por lugar, época e grupo | I22, p. 42; I25, p. 42 a 50 e 55 |
| 9. O que mudou desde o ano anterior | A partir da segunda edição, com reanálise do ano anterior | I25, p. 9, 34 e 38 |
| 10. Limites e próximos passos | O que os dados não permitem afirmar | I22, p. 62; I25, p. 62 |
| Anexo A | Todas as regras de limpeza, numeradas | I25, p. 68 a 70 |
| Anexo B | Processos de limpeza e verificação, com diagramas | I25, p. 10 |
| Anexo C | Tabelas por UF, grupo e coleção | I22, p. 71 e 72 |
| Anexo D | Fontes, licenças, versões e citação dos conjuntos de dados | I22, p. 16, e I25, p. 12: lista para download |
| Fechamento | Glossário, referências e equipe | I25, p. 63 a 66 e 73 a 77 |

Três escolhas dão identidade própria ao relatório: os capítulos 6 e 7, sem equivalente no IBGE; o resumo no início; e o método inteiro em anexo, com o texto principal voltado aos resultados.

Para que a segunda edição possa ser comparada com a primeira, a primeira precisa guardar a base original, a versão das regras e a das referências.

## 8. O que ficou incerto

- **Versão da lista de nomes do SiBBr em 2025.** I25 não informa. Só o SiBBr ou o IBGE podem confirmar.
- **Gráfico 6 de I25.** A leitura de que o Nível 1 foi empilhado sobre o total vem da imagem. O IBGE não publica os valores.
- **"Não menciona".** Vale para os dois PDFs. Tabelas, scripts e arquivos para download não foram consultados.
- **Valores lidos em gráfico** são aproximados.
