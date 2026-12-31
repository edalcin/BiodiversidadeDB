---
type: Research
title: "Métodos de reconhecimento de duplicatas de herbário"
description: "Como plantR, GBIF, BeeBDC, ParseGBIF e Nicolson et al. 2018 reconhecem duplicatas e propagam dados entre elas: campos, limiares, conflitos, licença e limitações."
tags: [qualidade-de-dados, duplicatas, herbario, plantr, gbif, beebdc, parsegbif, ocorrencias]
---

# Métodos de reconhecimento de duplicatas de herbário

Pesquisa da [issue 153](https://github.com/edalcin/BiodiversidadeDB/issues/153). Descreve o que os métodos fazem. **Não decide quais regras o projeto adota**: isso cabe a [como reconhecer uma coleta numerada](https://github.com/edalcin/BiodiversidadeDB/issues/155) e a [o que propagar](https://github.com/edalcin/BiodiversidadeDB/issues/157).

O ticket pedia três métodos: plantR, GBIF e Dorey et al. 2023 (BeeBDC). Dois outros surgiram na leitura e tratam mais diretamente do problema: **ParseGBIF** e **Nicolson et al. 2018**.

## Como ler

- As regras vêm da leitura do código nos commits abaixo e dos artigos. Os pacotes R **não foram executados**, por não haver R no ambiente. O que é dedução do código leva **[não executado]**.
- Foram executados: o cálculo de datas do GBIF, em Java 17; consultas à API pública do GBIF, em 2026-12-31; e uma simulação das chaves do plantR em Forzza 2843.

| Método | Versão lida | Licença do código |
|---|---|---|
| plantR | 0.2.1, [`b312b7a`](https://github.com/LimaRAF/plantR/tree/b312b7acf9d225e8e154e31cf614c8a2178192ee) | GPL ≥ 3 |
| Agrupamento do GBIF | [`6d79593`](https://github.com/gbif/clustering/tree/6d79593120ff3df931dadd99955ee3ac613a4f99) | Apache 2.0 |
| BeeBDC | 1.3.6, [`26eec5c`](https://github.com/jbdorey/BeeBDC/tree/26eec5c0f92eddfe9982c6f9c6510ab6e23009fb) | GPL ≥ 3 |
| ParseGBIF | 2.3.0, [`eca8087`](https://github.com/pablopains/parseGBIF/tree/eca8087bd8760ac2fb06c445f530cf1e514ec75b) | GPL ≥ 2 |
| Nicolson et al. 2018 | [Artigo](https://arxiv.org/abs/1809.07725), sem código consultado | Não se aplica |

Este projeto usa GPL-3, compatível com as licenças acima, com o devido crédito.

## Pontos que mudam o mapa

1. **Nenhum método resolve sozinho o caso Forzza 2843.** Os que usam o número perdem a amostra do RB, que não tem número. O GBIF a encontra por espécie, coordenada e data, mas divide a coleta em dois grupos, porque exige a mesma espécie.
2. **A família serve melhor que a espécie para confirmar um grupo.** plantR, ParseGBIF e Nicolson usam a família. O GBIF e o BeeBDC exigem o mesmo nome e perdem as duplicatas identificadas de formas diferentes.
3. **Agrupar e propagar pedem confianças diferentes.** O plantR agrupa com uma evidência em quatro, mas só propaga com três em quatro.
4. **A regra de data do GBIF tem um defeito, que não deve ser copiado.** Ela liga a amostra de CEPEC, de 1992, à de NY, de 2004, como "data aproximada". Ver [o defeito](#defeito-na-data-aproximada).
5. **Só o coletor principal pode entrar na chave.** Na RAW, buscar `Forzza` em qualquer posição com o número 2843 traz também coletas de Labiak, Goldenberg e Lopes, em que Forzza é coletor secundário.
6. **Nenhum dos métodos propaga a data para corrigir um valor errado.** O plantR não propaga dados de coleta. O ParseGBIF só preenche data vazia. Usar uma duplicata para corrigir a data, como em CEPEC, seria regra nossa.

## Comparação

| | plantR | GBIF | BeeBDC | ParseGBIF | Nicolson 2018 |
|---|---|---|---|---|---|
| **Objetivo** | Duplicatas de herbário | Registros relacionados, de qualquer tipo | O mesmo registro em várias fontes | Eventos de coleta | Duplicatas de herbário |
| **Coletor** | Sobrenome do primeiro | Texto idêntico, sem diferenciar maiúsculas | Texto idêntico | Sobrenome do primeiro, com dicionário revisado | Identificador obtido por agrupamento (DBSCAN) |
| **Número** | Normalizado, mantém letras | Um entre vários identificadores | Não usado no artigo | Só os algarismos | Sem o prefixo de letras |
| **Data** | Só o ano | Dia, com tolerância | Texto idêntico | Fora da chave | Dia exato |
| **Local** | Município | Coordenada (200 m ou 2 km) e país | Coordenada idêntica | Fora da chave | Só país, para confirmar |
| **Nome** | Família ou espécie | Mesma espécie aceita | Mesmo nome | Família | Família e ordem, para confirmar |
| **Confiança** | Proporção de chaves, 0 a 1 | Lista de motivos | Não há | Chave completa ou não | Três testes, todos exigidos |
| **Mesmo conjunto de dados** | Sim | Não | Sim | Sim | Não há restrição descrita |
| **Propaga** | Nome, coordenada, localidade | Nada | Nada | Campos vazios e coordenada; escolhe o nome | Só conta o que seria propagável |

## plantR

### Reconhecimento

O plantR monta [quatro chaves](https://github.com/LimaRAF/plantR/blob/b312b7acf9d225e8e154e31cf614c8a2178192ee/R/prepDup.R#L114-L117) por registro e procura outro registro com chave igual:

1. família, sobrenome, número e município;
2. família, ano, número e município;
3. espécie, sobrenome, número e ano;
4. ano, sobrenome, número e município.

- **O número está nas quatro.** Uma chave com campo ausente é [descartada](https://github.com/LimaRAF/plantR/blob/b312b7acf9d225e8e154e31cf614c8a2178192ee/R/prepDup.R#L243-L256). Registro sem número fica sem chave alguma e recebe `cc`, "não pode ser verificado".
- **Ligação indireta:** se A coincide com B em uma chave e B com C em outra, os três formam [um só grupo](https://github.com/LimaRAF/plantR/blob/b312b7acf9d225e8e154e31cf614c8a2178192ee/R/getDup.R#L174-L200), por componentes conexos de um grafo. A documentação recomenda inspecionar os grupos formados só por ligação indireta.
- **Confiança:** `dup.prop` é a proporção de chaves com correspondência. Chave ausente e chave divergente [contam do mesmo modo](https://github.com/LimaRAF/plantR/blob/b312b7acf9d225e8e154e31cf614c8a2178192ee/R/getDup.R#L62-L69), contra o registro.
- **A mesma exsicata publicada duas vezes:** o identificador é o código da coleção mais o número de tombo. Grupo com um só identificador é marcado [`[virtual]`](https://github.com/LimaRAF/plantR/blob/b312b7acf9d225e8e154e31cf614c8a2178192ee/R/getDup.R#L229-L232). A marca não aparece quando o grupo também tem duplicatas físicas.

### Coletor e número

- **Coletor:** separa as pessoas por `;`, `&`, `|`, ` e `, ` y `, ` and `, ` und ` e ` et `, toma a primeira e [extrai o sobrenome](https://github.com/LimaRAF/plantR/blob/b312b7acf9d225e8e154e31cf614c8a2178192ee/R/lastName.R#L90-L311). Trata `Filho`, `Neto`, `Junior` e `Sobrinho` como parte do sobrenome. As iniciais não entram na chave: `Silva, A.` e `Silva, B.` são iguais.
- **Número:** [`colNumber`](https://github.com/LimaRAF/plantR/blob/b312b7acf9d225e8e154e31cf614c8a2178192ee/R/colNumber.R#L48-L165) remove nomes e parênteses e padroniza letras (`3467a` vira `3467-A`). `0`, vazio e texto sem algarismo viram `s.n.`. Um comentário no código registra um defeito não resolvido: `116F4` vira `1164-F`.

### Propagação

Só entram registros com [`dup.prop` ≥ 0,75](https://github.com/LimaRAF/plantR/blob/b312b7acf9d225e8e154e31cf614c8a2178192ee/R/mergeDup.R#L92-L100), isto é, três chaves em quatro. A exceção são tombos repetidos dentro do grupo. O melhor valor do grupo vai para **todos** os registros, inclusive os já preenchidos, em colunas novas com sufixo `1`.

| Informação | Como escolhe o valor |
|---|---|
| Identificação | A determinação de especialista na família. Se houver conflito entre especialistas, a [mais recente](https://github.com/LimaRAF/plantR/blob/b312b7acf9d225e8e154e31cf614c8a2178192ee/R/mergeDup.R#L367-L371); sem ano, não concorre |
| Coordenada | A que tem [melhor validação e precisão](https://github.com/LimaRAF/plantR/blob/b312b7acf9d225e8e154e31cf614c8a2178192ee/R/mergeDup.R#L425-L447): confirmada no município, antes de confirmada na UF ou no país |
| Localidade | A mais detalhada e validada |
| Coletor, número e ano | Não propaga: [previsto, mas não implementado](https://github.com/LimaRAF/plantR/blob/b312b7acf9d225e8e154e31cf614c8a2178192ee/R/mergeDup.R#L140-L143) |

**Rastro:** `ref.spec.tax`, `ref.spec.geo` e `ref.spec.loc` guardam o registro de origem de cada grupo de valores.

### Limitações

- Usa só o ano, não a data completa.
- A lista de duplicatas é incompleta quando falta campo ou a grafia varia, segundo o [próprio artigo](https://www.biorxiv.org/content/10.1101/2021.04.06.437754v1.full).
- Registros sem tombo recebem o mesmo identificador, como `US_NA`, e `rmDup(rm.all = TRUE)` descarta registros sem relação entre si ([issue 232, aberta](https://github.com/LimaRAF/plantR/issues/232)).
- Um usuário relatou falsos positivos com `dup.prop` de 0,25 ([issue 212, aberta](https://github.com/LimaRAF/plantR/issues/212)). O mantenedor corrigiu parte do problema e confirmou que alguns eram duplicatas reais.

## Agrupamento de registros do GBIF

### Reconhecimento

Funciona em [duas etapas](https://techdocs.gbif.org/en/data-processing/clustering-occurrences):

1. **Candidatos.** Só entram registros identificados [até espécie](https://github.com/gbif/clustering/blob/6d79593120ff3df931dadd99955ee3ac613a4f99/src/main/java/org/gbif/clustering/Cluster.java#L154-L156) ou abaixo. Cada registro gera [várias chaves](https://github.com/gbif/clustering/blob/6d79593120ff3df931dadd99955ee3ac613a4f99/src/main/java/org/gbif/clustering/HashUtilities.java#L40-L93), como espécie, coordenada arredondada e data, ou espécie e identificador. Chaves comuns demais são descartadas; o exemplo do repositório usa 100 registros como limite. Só compara registros de [conjuntos diferentes](https://github.com/gbif/clustering/blob/6d79593120ff3df931dadd99955ee3ac613a4f99/src/main/java/org/gbif/clustering/Cluster.java#L211-L213).
2. **Comparação aos pares.** Cada par recebe fatos, e uma [lista de combinações](https://github.com/gbif/clustering/blob/6d79593120ff3df931dadd99955ee3ac613a4f99/src/main/java/org/gbif/clustering/parsers/OccurrenceRelationships.java#L62-L141) decide se há ligação. Data ou país diferentes impedem a ligação.

As combinações mais úteis para herbário, todas com a **mesma espécie aceita**:

- coordenada a até 200 m e mesma data, mesmo sem coletor nem número;
- identificador em comum, mesma data e coordenada a até 2 km ou ausente em um dos lados;
- mesmo coletor, coordenada a até 2 km e data aproximada.

Dois tipos com o mesmo nome científico também se ligam, seja qual for a data ou o local. Há relato de que essa regra é [permissiva demais](https://github.com/gbif/pipelines/issues/984).

### Coletor e número

- **Coletor:** o texto precisa ser [idêntico](https://github.com/gbif/clustering/blob/6d79593120ff3df931dadd99955ee3ac613a4f99/src/main/java/org/gbif/clustering/parsers/OccurrenceRelationships.java#L244-L250). `R. C. Forzza` e `Forzza, R.C.` não coincidem.
- **Número:** `recordNumber` é comparado junto com `occurrenceID`, `fieldNumber` e `otherCatalogNumbers`, sem pontuação. Um número de coleta pode coincidir com outro tipo de identificador. Há uma [lista de textos ignorados](https://github.com/gbif/clustering/blob/6d79593120ff3df931dadd99955ee3ac613a4f99/src/main/java/org/gbif/clustering/parsers/OccurrenceRelationships.java#L459-L498), como `s.n.` e `s/nº`, que podemos aproveitar.

### Propagação

Nenhuma. O GBIF só publica a ligação e os motivos. Um [estudo do próprio GBIF](https://data-blog.gbif.org/post/senegalia-clustering-in-brazil/) com *Senegalia* do Brasil mostra o ganho possível: em 23% dos pares, só uma das duas amostras tinha coordenada. O autor também relata "muitos falsos positivos óbvios".

### Defeito na data aproximada

A regra deveria aceitar datas a até um dia de distância. O [código](https://github.com/gbif/clustering/blob/6d79593120ff3df931dadd99955ee3ac613a4f99/src/main/java/org/gbif/clustering/parsers/OccurrenceRelationships.java#L229-L242) usa `d1.until(d2).getDays()`, que devolve só o componente de dias do intervalo e ignora meses e anos. Executado em Java 17:

| Datas | Distância real | Distância calculada | Resultado |
|---|---|---|---|
| 2004-03-02 e 2004-03-03 | 1 dia | 1 | Aproximada, correto |
| 2004-03-02 e 2004-04-02 | 31 dias | 0 | Aproximada, errado |
| 1992-04-02 e 2004-03-02 | 4.352 dias | 0 | Aproximada, errado |
| 2004-01-01 e 2004-03-02 | 61 dias | 1 | Aproximada, errado |

O efeito aparece em produção. Em 2026-12-31, a [API do GBIF](https://api.gbif.org/v1/occurrence/1090493596/experimental/related) ligava CEPEC 101880 (1992-04-02) a NY 1018075 (2004-03-02) com o motivo `APPROXIMATE_DATE`. A ligação está certa, porque são duplicatas, mas por acaso. Em DuckDB, `date_diff('day', a, b)` não tem esse problema. Não foi encontrada issue sobre o defeito, em uma busca simples no `gbif/pipelines`.

### Limitações

- Não liga amostras identificadas com espécies diferentes nem só até gênero.
- Não liga registros do mesmo conjunto de dados ([issue 563, aberta](https://github.com/gbif/pipelines/issues/563)).
- Produz pares, não grupos com identificador.

## BeeBDC (Dorey et al. 2023)

O objetivo é outro: encontrar **o mesmo registro** repetido entre GBIF, SCAN, iDigBio e outras fontes de abelhas. Duplicata de herbário, com tombo próprio em cada coleção, não é o alvo.

- **Campos:** o [artigo](https://doi.org/10.1038/s41597-023-02626-w) compara tombo e instituição; nome com cada identificador; e coordenada, nome, data e coletor idênticos junto com o tombo. O número de coleta não é usado no artigo, embora conste do [padrão da função](https://github.com/jbdorey/BeeBDC/blob/26eec5c0f92eddfe9982c6f9c6510ab6e23009fb/R/dupeSummary.R#L195-L203).
- **Coletor:** sem tratamento.
- **Limiares:** identificadores simples demais são ignorados. É preciso ter pelo menos 2 letras e 3 algarismos, ou 5 algarismos. Aplicado ao número de coleta, esse filtro descartaria `2843`.
- **Agrupamento:** componentes conexos, como no plantR.
- **Propagação:** nenhuma. Mantém um registro por grupo e marca os demais.
- **Conflito:** o artigo dá a ordem fonte, completude e ausência de marcas. O [código](https://github.com/jbdorey/BeeBDC/blob/26eec5c0f92eddfe9982c6f9c6510ab6e23009fb/R/dupeSummary.R#L653-L667) faz três ordenações seguidas, e a última prevalece: a ordem efetiva seria a inversa **[não executado]**.
- **Resultado:** 7.568.016 registros marcados, 41% do total.

**Utilidade para nós:** a comparação por tombo e instituição serve para separar a exsicata publicada duas vezes, não para reconhecer coletas numeradas.

## ParseGBIF (Melo et al. 2024)

Feito para plantas, com coautoria do Kew. Reúne as duplicatas em "eventos de coleta" e deriva do fluxo do CNCFlora.

- **Chave:** [família, sobrenome do primeiro coletor e número](https://github.com/pablopains/parseGBIF/blob/eca8087bd8760ac2fb06c445f530cf1e514ec75b/R/generate_collection_event_key.R#L184-L206), como `MYRTACEAE_GARDNER_417`. O [artigo](https://doi.org/10.1038/s41598-024-56158-3) explica: a data seria a melhor proteção contra homônimos, mas falta em muitos registros; a família evita juntar números baixos de sobrenomes comuns.
- **Coletor:** o ponto forte é um [dicionário](https://github.com/pablopains/parseGBIF/tree/eca8087bd8760ac2fb06c445f530cf1e514ec75b/collectorDictionary) que leva cada texto de `recordedBy` a um sobrenome padronizado, com cerca de 6,2 milhões de linhas. Em Myrtaceae, 8,28% dos 155.192 textos exigiram revisão manual. Sem o dicionário, a extração padrão toma a [palavra mais longa](https://github.com/pablopains/parseGBIF/blob/eca8087bd8760ac2fb06c445f530cf1e514ec75b/R/collectors_get_name.R#L514-L525): `Rafaela C. Forzza` daria `RAFAELA` **[não executado]**.
- **Número:** só os algarismos. `123a` e `123b` viram o mesmo número, e `57-685` vira `57685`.
- **Chave incompleta:** o registro é tratado como coleta única, sem duplicatas.
- **Propagação:** escolhe um registro principal pela soma de completude e qualidade da coordenada. Os campos vazios dele são preenchidos com os das duplicatas: ano, data, UF, município, localidade, país, hábitat e notas. A coordenada vem de uma duplicata se faltar no principal.
- **Conflito de nome:** vale o nome [mais frequente](https://github.com/pablopains/parseGBIF/blob/eca8087bd8760ac2fb06c445f530cf1e514ec75b/R/select_digital_voucher.R#L550-L558) e, no empate, o primeiro em ordem alfabética. O empate é resolvido sem base taxonômica.
- **Limitações:** o sobrenome padronizado não identifica uma pessoa, segundo os autores. Sem data nem local na chave, homônimos da mesma família com o mesmo número são reunidos.

## Nicolson et al. 2018

O [artigo](https://arxiv.org/pdf/1809.07725) trata do nosso problema: propagar dados entre duplicatas de herbário, com plantas vasculares do GBIF.

1. **Elegibilidade:** número com algarismo, data completa e nome do coletor. Só 19,8 dos 63,5 milhões de registros atenderam.
2. **Coletor:** um agrupamento por DBSCAN dá um identificador a cada coletor, sejam quais forem as grafias.
3. **Grupo:** mesmo coletor, mesma data e mesmo número, sem o prefixo de letras.
4. **Confiança:** mede a variação de **país, família e ordem** dentro do grupo. Só seguem os grupos sem variação em nenhum dos três.

**Resultado:** 7.347.705 registros em grupos, dos quais 7.102.710 (97%) passaram nos três testes. Poderiam receber coordenada de uma duplicata 1.121.865 registros. Há divergência de nome em grupos que somam 2.191.179 registros.

**Limitações:** exige data completa e igual. Perde as datas parciais ou erradas. O artigo conta o que seria propagável, mas não diz como resolver conflitos.

## Teste com Forzza 2843

Amostras do [caso de teste](../processo.md#caso-de-teste-forzza-2843), com os valores da RAW.

| Amostra | plantR: chaves e efeito | GBIF, na API | ParseGBIF | Nicolson |
|---|---|---|---|---|
| RB00177367 | Nenhuma, não verificável | Grupo de *A. heloisae*, com SP | Sem número, fica isolada | Fora |
| SP 371976 | 3 de 4, propaga | Grupo de *A. heloisae*, com RB | No grupo | No grupo |
| K000976360 | 4 de 4, propaga | Grupo de *A. odorata*, só pela cópia com a espécie | No grupo | No grupo |
| K000976359 | 4 de 4, propaga | Fora | No grupo | Fora: data trocada |
| NY 1018075 | 1 de 4, só agrupa | Grupo de *A. odorata* | No grupo | No grupo |
| MBM297705 | 4 de 4, propaga | Grupo de *A. odorata* | No grupo | No grupo |
| MO 3140900 | 1 de 4, só agrupa | Fora; outra cópia está no grupo | No grupo | Fora: 1º de janeiro |
| CEPEC 101880 | 1 de 4, só agrupa | Ligada a NY pelo defeito da data | No grupo | Fora: ano errado |

- **Origem de cada coluna:** plantR, simulação das quatro chaves; GBIF, resposta da API; ParseGBIF e Nicolson, aplicação manual da regra, supondo que o coletor foi reconhecido. O BeeBDC não reúne nenhuma, porque os tombos são diferentes.
- **NY e MO** têm só uma chave em quatro porque estão sem município na RAW. O plantR pune a ausência como se fosse divergência.
- **As duas amostras de K** estão no mesmo conjunto de dados: excluir pares do mesmo conjunto, como faz o GBIF, perderia duplicatas reais.
- **Cópias no GBIF:** NY, MBM, K e CEPEC aparecem duas vezes, em conjuntos diferentes. As duas cópias de K000976359 divergem: uma está só no gênero, a outra traz *A. heloisae*.

## O que levar para as decisões

Insumos, não escolhas feitas.

Para [como reconhecer uma coleta numerada](https://github.com/edalcin/BiodiversidadeDB/issues/155):

- Usar várias chaves, com grau de confiança, em vez de uma só. É o que permite aceitar data errada ou município ausente.
- Distinguir campo **ausente** de campo **divergente**: o plantR não distingue, e isso prejudica NY e MO.
- Usar a família como confirmação, com cautela: uma família errada também separa duplicatas.
- Para registro sem número, há um precedente: mesma espécie, mesma data e coordenada a até 200 m, do GBIF. Acrescentar o coletor reduziria o risco de juntar coletas diferentes do mesmo dia e local.
- Limitar as ligações indiretas: uma única ligação errada une dois grupos inteiros.
- Avaliar o dicionário do ParseGBIF para o nome do coletor.
- Manter as letras do número (`123a`), como o plantR.
- Separar antes a exsicata publicada duas vezes, por coleção e tombo, sem agrupar tombos vazios.

Para [o que propagar](https://github.com/edalcin/BiodiversidadeDB/issues/157):

- Exigir mais confiança para propagar do que para agrupar.
- Guardar o registro de origem de cada valor, como o plantR.
- Escolher a coordenada pela validação e precisão, não pela maioria.
- Há dois precedentes para nomes divergentes: a determinação mais recente de especialista (plantR) e a mais frequente (ParseGBIF). O segundo decide empates sem base taxonômica.

Para [medir as coletas numeradas](https://github.com/edalcin/BiodiversidadeDB/issues/154): medir cada uma das quatro chaves do plantR e a chave do ParseGBIF, a variação de país, família e ordem por grupo, e quantos grupos dependem de ligação indireta.

## Fontes

- Lima et al. 2023, *plantR*, [doi 10.1111/2041-210X.13779](https://doi.org/10.1111/2041-210X.13779). Lido no [preprint de 2021](https://www.biorxiv.org/content/10.1101/2021.04.06.437754v1.full); a versão publicada não abriu.
- GBIF, [*Occurrence clustering*](https://techdocs.gbif.org/en/data-processing/clustering-occurrences), e Miller 2023, [*Exploring Related Records in the Flowering Plant Genus Senegalia in Brazil*](https://data-blog.gbif.org/post/senegalia-clustering-in-brazil/).
- Dorey et al. 2023, *BeeBDC*, [doi 10.1038/s41597-023-02626-w](https://doi.org/10.1038/s41597-023-02626-w).
- Melo et al. 2024, *ParseGBIF*, [doi 10.1038/s41598-024-56158-3](https://doi.org/10.1038/s41598-024-56158-3).
- Nicolson et al. 2018, *Specimens as Research Objects*, [doi 10.1109/eScience.2018.00028](https://doi.org/10.1109/eScience.2018.00028).
- Código dos repositórios, nos commits indicados.
