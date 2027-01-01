---
type: Research
title: Atributos das bases taxonômicas
description: O que cada atributo declarado na Flora e Funga do Brasil e no Catálogo da Fauna significa, a relação entre domínio fitogeográfico e bioma do IBGE, e como outros projetos comparam listas com ocorrências.
tags: [pesquisa, flora, fauna, ctfb, biomas, ibge, distribuicao, evidencia]
---

# Atributos das bases taxonômicas

Pesquisa do ticket [#170](https://github.com/edalcin/BiodiversidadeDB/issues/170), do mapa [#168](https://github.com/edalcin/BiodiversidadeDB/issues/168), feita em 2027-01-01. Descreve o que existe; **não decide regras**.

Como ler: **Fato** tem fonte ou medição. **Inferência** é conclusão minha. **Não encontrado** é o que procurei sem achar. As medições usam a base RAW da carga de 2026-12-29 e só espécies com nome aceito.

## Resumo

1. **Nenhuma das bases exige material para cada UF.** A Flora pede testemunho *ou literatura*. A Fauna aceita tipo, literatura, coleção e até fotografia. Uma UF sem ocorrência pode, portanto, estar correta.
2. **Os testemunhos da Flora são espécimes citados pelo especialista.** Cobrem 33% das declarações espécie × UF.
3. **Há graus de certeza que a carga não guarda.** As fichas da Flora separam ocorrências confirmadas de possíveis. O serviço web da Fauna tem um campo de UFs incertas.
4. **O domínio da Flora é o bioma do IBGE, na versão de 2004.** O mapa atual é outro: cerca de 4% a 5% dos pontos mudam de bioma entre os dois.
5. **O domínio da Flora é dado pelo especialista; o bioma de uma coordenada, pelo polígono.** O mapa não desenha transições nem manchas isoladas, e a divergência nesses casos é esperada.
6. **O precedente mais próximo é Colli-Silva et al. (2020)**, que comparou a Flora com o GBIF por estado. Entre as espécies sem nenhum registro, 55% tinham registro sob outro nome ou grafia.

## Limite desta pesquisa

Os sites do JBRJ (`floradobrasil`, `reflora`, `fauna`, `servicos` e `ipt`) não responderam em nenhuma tentativa: a conexão expirou. Não li as páginas de ajuda, as fichas de espécie nem os arquivos originais. Usei os artigos dos próprios projetos, a cópia do GBIF e o banco local.

## 1. O que cada atributo significa

### Presença em UF

**Flora**

- Fato: no levantamento de 2009, os especialistas foram convidados a citar testemunhos **ou literatura** para indicar a distribuição nas 27 unidades e nos biomas ([Forzza et al. 2012][forzza]).
- Fato: outro artigo do projeto descreve exigência mais fraca: ao menos um testemunho **ou literatura** que ateste a ocorrência **no Brasil**, e não em cada UF ([BFG 2018][bfg18]).
- Fato: para conferir a distribuição e achar testemunhos, os especialistas usaram o speciesLink ([Forzza et al. 2012][forzza]).
- Inferência: parte das declarações nasceu de registros que também estão na nossa base. Nesses casos, a comprovação não é independente.

**Fauna**

- Fato: a inclusão de uma espécie segue "preferencialmente" três critérios: tipo com localidade no Brasil; literatura e coleções científicas; e outros registros, como fotografias e publicações não indexadas, a critério do coordenador ([Boeger et al. 2024][ctfb]).
- Fato: esse texto trata da inclusão da **espécie**. Nada diz sobre a UF.
- Não encontrado: regra da Fauna para declarar uma UF.

Os códigos como `BR-PE` são os da ISO 3166-2. Na Fauna, 88.840 das 131.694 espécies aceitas têm alguma UF; outras 1.015 têm só `BR` em `countryCode`, sem UF.

### Testemunhos da Flora

A tabela `taxon_types_and_specimen` vem da extensão Darwin Core [Types and Specimen][tipos], feita para tipos e também para "espécimes simples, não relacionados a tipos". A Fauna não tem nenhuma linha nela.

| Medida (espécies aceitas da Flora) | Valor |
|---|---|
| Linhas / espécies com ao menos uma | 307.592 / 42.396 de 58.000 |
| Linhas marcadas `typus` | 66.144 |
| Linhas com UF em `locality` | 240.585 (sempre sigla válida) |
| Linhas com `recordedBy` / com número de coleta nele | 285.580 / 273.082 |
| Linhas com `catalogNumber` | 134.215 |
| Declarações espécie × UF com testemunho na mesma UF | 61.997 de 185.813 (33%) |
| Espécies com testemunho em todas as UFs declaradas | 16.861 de 51.057 (33%) |
| Espécies sem testemunho em nenhuma UF declarada | 18.059 de 51.057 (35%) |
| Pares espécie × UF com testemunho, mas UF **não** declarada | 1.350 de 63.347 (2%) |

- Inferência: o testemunho é exemplo, não inventário. A falta dele não indica erro.
- Inferência: coletor, número e UF permitem procurar o espécime em `occurrence`. Um testemunho sem correspondente sugere coleção não publicada ou grafia divergente, não falta de prova.
- Inferência: os 1.350 pares são incoerências internas da Flora, detectáveis sem usar ocorrências.

### Graus de certeza

| Base | O que a fonte tem | O que a carga guarda |
|---|---|---|
| Flora | As fichas têm "Ocorrências confirmadas" e "Possíveis ocorrências" ([exemplo][ficha1], [exemplo][ficha2]) | Só uma lista de UFs |
| Fauna | O serviço web tem `uncertainLocationIDs`, com UFs incertas (a) | Só uma lista de UFs |

- (a) Observado no serviço em 2026-12-10, em trabalho anterior a esta pesquisa. Não pude repetir a consulta.
- Flora: vi as fichas só pelo índice de um buscador, sem abri-las. Em duas delas, *Cantinoa nanuzae* e *Gouinia cearensis*, as UFs confirmadas citadas são as que estão no banco. Inferência: a carga traz só as confirmadas.
- Fato: consultei no [GBIF][gbifapi] a distribuição de 190 espécies da Fauna e 60 da Flora. Nenhuma tinha grau de certeza. O GBIF reprocessa os dados, e isso não prova que o arquivo original não o tenha.
- Fato: o código da carga lê `locationID`, `establishmentMeans`, `endemism`, `phytogeographicDomain` e `vegetationType`. Não lê `occurrenceStatus` nem `uncertainLocationIDs` ([taxa_transform.go](../../internal/ingest/taxa_transform.go)).
- **A verificar quando o IPT voltar:** se o arquivo da Fauna traz `uncertainLocationIDs` e se alguma dessas UFs entra na nossa lista como se fosse confirmada.

Referência útil: o [vocabulário do GBIF][occstatus] define *present* como ao menos um registro bem documentado na área, e *doubtful* como presença com dúvida sobre a evidência.

### Origem

- Flora, fato: o campo nasceu com três opções: nativa, naturalizada e cultivada. Nunca houve intenção de listar todas as cultivadas ([BFG 2015][bfg15]).
- Flora, medição: a base atual traz `Nativa` (41.917), `Exótica` (3.648) e vazio (12.435).
- Inferência: `Exótica` reúne naturalizadas e cultivadas. Com ela sozinha, não dá para separar uma da outra.
- Fauna, medição: `native` (96.534), `uncertain` (4.597), `introduced` (1.783) e vazio (28.780).
- Fauna, fato: os três valores existem no [vocabulário Darwin Core][em]. *Native* é o táxon em sua área natural; *introduced*, o estabelecido por ação humana fora dela; *uncertain* (sinônimo: criptogênico), o de origem obscura.
- Fauna, fato: a documentação do `faunabr`, feita sobre a versão 1.17, lista nativa, introduzida, domesticada, criptogênica e invasora ([código][faunabr]).
- Inferência: `uncertain` fala da **origem**, não da presença na UF. As duas incertezas não devem ser confundidas: 4.570 táxons da Fauna com origem incerta têm UF declarada.
- Não encontrado: definição escrita pela própria Fauna.

### Endemismo

- Flora, fato: endêmica é a espécie conhecida só do território brasileiro ([livreto do projeto][livreto]). "Restrita" a uma UF ou bioma não é o mesmo: *Parodia buiningii* só ocorre no Rio Grande do Sul dentro do Brasil, mas também na Argentina, e por isso não é endêmica ([BFG 2015][bfg15]).
- Flora, medição: 6 espécies aceitas são `Exótica` e `Endemica` ao mesmo tempo, uma contradição interna.
- Fauna, fato: o serviço web tem o campo `endemicBrazil` (observação a), mas no banco o endemismo fica vazio. A carga procura `endemism`, nome usado só pela Flora.
- Inferência: uma ocorrência no exterior pode contradizer o endemismo, mas nenhuma quantidade de ocorrências no Brasil o comprova. A base reúne espécimes coletados no país; o teste exigiria dados de fora.

### Domínio fitogeográfico

Ver a [seção 2](#2-domínio-fitogeográfico-e-bioma-do-ibge). Na Flora, 41.723 espécies aceitas têm domínio, e 9.698 têm UF mas não domínio. Na Fauna, o serviço web tem `epicontinentalDomain`, com os seis nomes e também bacias hidrográficas, e `marineDomain` (observação a). Nada disso chega ao banco.

### Hábitat, forma de vida e tipo de vegetação

- Flora, fato: o que o arquivo chama de `habitat` é o **substrato**: terrícola, rupícola, epífita, aquática. Os artigos usam *substrate* para esse dado ([BFG 2015][bfg15], tabela 15).
- Flora, fato: a lista de vegetação foi um acordo do comitê. Os autores dizem que os tipos deveriam ser comparáveis entre biomas, mas várias formações locais ficaram separadas. Citam confusão provável entre "Campo rupestre" e vegetação sobre afloramentos, e níveis de consistência variáveis entre grupos ([BFG 2015][bfg15]).
- Flora, medição: há 24 tipos de vegetação, entre eles "Área Antrópica" (6.083 espécies). Os três atributos estão no banco, mas fundidos em `lifeForm` e com `habitat` e `vegetationType` vazios. É o ticket [#169](https://github.com/edalcin/BiodiversidadeDB/issues/169). O texto é JSON válido e recuperável em todas as 52.369 espécies aceitas com perfil.
- Fauna, medição: `habitat` mistura ambiente (`TERRESTRE`, `AGUA_DOCE`, `MARINHO`) e microambiente (`ARBOREO`, `FOSSORIAL`, `CAVERNICOLA`). `lifeForm` mistura organização (`COLONIAL`, `EUSSOCIAL`), alimentação (`HERBIVORO`, `PREDADOR`) e relação com hospedeiro (`ECTOPARASITO`).
- Fato: em Darwin Core, `habitat` descreve o lugar do **evento de coleta** ([termo][dwc]). Nas duas bases, ele descreve a espécie.
- Inferência: uma ocorrência só comprova esses atributos por texto livre da etiqueta. Na base, 742.031 de 15.438.723 ocorrências (5%) têm `habitat`.
- Não encontrado: glossário oficial dos valores em qualquer das bases.

## 2. Domínio fitogeográfico e bioma do IBGE

**São a mesma classificação, mas não o mesmo dado.**

- Fato: o termo bioma, no projeto, equivale "aos seis domínios fitogeográficos definidos pelo IBGE (2004)" ([BFG 2015][bfg15]). Os artigos de [2018][bfg18] e [2022][bfg21] repetem a referência a 2004.
- Fato: em 2012, o projeto descreveu o conceito como o de Veloso et al. (1991) e Ab'Sáber (2003), com a cobertura territorial do IBGE ([Forzza et al. 2012][forzza]).
- Não encontrado: aviso de que a Flora tenha adotado o mapa de 2019 ou o de 2025.

### Diferenças que importam com coordenadas

**Versão do mapa.** O de 2004 é uma "primeira aproximação", na escala 1:5.000.000. O de 2019 é compatível com 1:250.000, mantém o conceito e redesenha os limites ([IBGE 2019][ibge19]). Comparei os vetores [5.000 mil][v5000] e [250 mil][v250]:

| Amostra | Pontos nos seis biomas dos dois mapas | Mudaram de bioma |
|---|---|---|
| Aleatória, proporcional à área | 9.156 | 430 (4,7%) |
| Coordenadas distintas de plantas da base | 9.052 | 384 (4,2%) |

- Na amostra por área, a mudança foi maior no Cerrado (10%) e na Mata Atlântica (8%), e menor na Amazônia (0,6%). As trocas mais comuns são Cerrado com Caatinga e Cerrado com Mata Atlântica.
- O vetor de 2004 separa águas interiores e mar territorial. Das 10.000 coordenadas de plantas, 642 ficam fora dos seis biomas nele e dentro no de 2019; 347 delas caem no mar territorial de 2004 e na Mata Atlântica de 2019.
- São estimativas por amostra, não uma medida de área. Não comparei o arquivo de 2025.

**O mapa generaliza; o especialista, não necessariamente.** No mapa de 2019 ([IBGE 2019][ibge19]):

- cada bioma é contínuo, sem áreas de transição;
- manchas de vegetação de um bioma dentro de outro são incorporadas ao que as cerca. O relatório cita savanas em São Paulo, no Paraná e no sul de Minas dentro da Mata Atlântica, e florestas em Goiás dentro do Cerrado;
- áreas de contato vão para o bioma da vegetação dominante;
- ambientes costeiros são anexados ao bioma mais próximo.

Inferência: uma planta coletada numa mancha de cerrado em São Paulo pode estar declarada só para o Cerrado e cair no polígono da Mata Atlântica, sem erro de nenhum dos lados.

**Mar.** Os seis biomas são continentais. O Sistema Costeiro-Marinho é à parte e, em terra, sobrepõe-se a eles ([IBGE 2019][ibge19]). Inferência: o bioma não serve para organismos marinhos da Flora (algas) ou da Fauna.

**Coerência interna da Flora, sem ocorrências.** Das 3.244 espécies declaradas para o Pampa, 70 não têm o Rio Grande do Sul. Das 1.844 do Pantanal, 26 não têm Mato Grosso nem Mato Grosso do Sul. No mapa de 2019, esses biomas só existem nesses estados ([IBGE 2019][ibge19]).

**Nome igual, sentido diferente.** "Cerrado (lato sensu)" e "Caatinga (stricto sensu)" são tipos de vegetação na Flora. Não são os domínios Cerrado e Caatinga.

## 3. Como outros projetos comparam listas e ocorrências

### No sentido da lista para a ocorrência (o nosso)

**Colli-Silva et al. 2020** ([artigo][colli]) comparou 7.220 angiospermas endêmicas da Mata Atlântica, segundo a Flora, com espécimes do GBIF.

- Montou duas matrizes de presença por estado. Testou dois limiares: **um registro válido** ("relaxado") e **três** ("estrito").
- O índice de congruência vale -1 quando só a Flora declara o estado, 0 quando os dois concordam e +1 quando só o GBIF tem. A média ficou perto de 0 nos dois limiares.
- 244 espécies (3%) não tinham nenhum registro. Conferidas à mão: 111 sem dado digitalizado (45%), 80 com registro sob outro nome (33%) e 53 com nome grafado errado (22%), às vezes na própria Flora.
- A exigência de coordenada válida elevou as espécies sem dado para 1.573 (22%) e descartou 75% dos registros.
- A ausência foi lida como **lacuna de dados**, não como erro da lista.

**Lacunas** (CRIA e INCT Herbário Virtual) partia da Lista da Flora de 2012 e contava registros no speciesLink, em quatro classes: zero, 1 a 5, 6 a 20 e mais de 20. Em julho de 2013, 2.175 das 31.900 angiospermas não tinham registro. O uso declarado era orientar coletas, digitalização e georreferenciamento ([apresentação][lacunas], [artigo][lacunasart], do qual só li o resumo).

**Gnaphalieae no Rio de Janeiro** ([artigo][gna]) conferiu a Flora com herbários. Encontrou nove espécies não declaradas para o estado e cinco declaradas sem espécime. O resumo chama as cinco de "refutadas"; o texto diz que não foi possível comprová-las e pede validação.

**Meyer et al. 2015** ([artigo][meyer]) mediu a completude: a porcentagem das espécies esperadas, segundo mapas de especialistas, que tem registro. Para vertebrados terrestres, só 4,2% das células de 110 km chegam a 80%. A falta de registro se explica por distância das instituições, financiamento e participação no GBIF.

### No sentido da ocorrência para a lista

Estas ferramentas tomam a lista como verdade e marcam o **registro**. Nenhuma avalia UF declarada sem registro.

| Ferramenta | O que faz | Tolerância e falta de informação |
|---|---|---|
| [florabr][florabr] | Testa UF, bioma e, nas endêmicas, o Brasil, por coordenada | 20 km por padrão; sem UF na lista: "No info" |
| [faunabr][faunabr] | O mesmo para UF e país | 20 km por padrão |
| [plantR, `checkDist`][plantr] | Compara a UF em texto com a Flora ou o WCVP | "no_cannot_check" se não há estado |
| [RuHere][ruhere] | Reúne testes com Flora, Fauna, WCVP, IUCN e outros | 20 km por padrão no WCVP; espécie sem dado: vazio |

O `florabr` cruza a lista da Flora com biomas do pacote `geobr`, não com um mapa próprio dos domínios.

### Listas que guardam o grau de certeza

- [VASCAN][vascan] (Canadá): por província, separa *doubtful* (relatada, ainda não validada), *excluded* (relatada por erro), *extirpated* (eliminada, só após busca ativa) e *absent* (não relatada).
- WCVP (Kew): o [RuHere][ruhere] usa as marcas de introduzida, extinta e localização duvidosa por região, e por padrão só considera as nativas.

### O que a falta de evidência significa

Inferência, a partir do conjunto:

- Nenhuma fonte lida trata a falta de registro, sozinha, como prova de que a espécie não ocorre.
- As causas a separar, quando possível: nome que não casou, coleção não digitalizada ou não publicada, registro sem UF ou coordenada, declaração baseada em literatura, grupo pouco coletado e, por fim, erro da lista.
- O nosso resultado de 27% de cobertura na Fauna, contra 86% na Flora (mapa [#168](https://github.com/edalcin/BiodiversidadeDB/issues/168)), não mede a qualidade relativa das listas. Mede também o quanto cada grupo tem de coleção publicada.
- Não encontrei método publicado que transforme a falta de registro por estado em probabilidade de erro da lista.

## Pontos para os tickets de decisão

- [#173](https://github.com/edalcin/BiodiversidadeDB/issues/173), prova: há precedente para um e para três registros. O testemunho citado cobre um terço das declarações.
- [#174](https://github.com/edalcin/BiodiversidadeDB/issues/174), atributos: endemismo só pode ser contrariado, não comprovado. Hábitat, forma de vida e vegetação dependem de texto livre.
- [#175](https://github.com/edalcin/BiodiversidadeDB/issues/175), lugar: a Flora cita o mapa de 2004. Tolerância de 20 km é o padrão das ferramentas em R.

## Não encontrado ou não verificado

- Manual ou glossário dos campos, na Flora ou na Fauna. Pode existir nos sites do JBRJ, que não responderam.
- Significado exato de "Possíveis ocorrências" na Flora, e quem as preenche.
- Se o arquivo da Fauna no IPT traz endemismo, domínios e UFs incertas, como o serviço web.
- Versão do mapa de biomas usada hoje no sistema da Flora. Os artigos citam a de 2004.
- Texto completo do artigo do Lacunas.

[forzza]: https://repositorio.usp.br/bitstreams/e1de42a1-3767-4efa-a72f-79720f51f5a6
[bfg15]: https://www.scielo.br/j/rod/a/s8qy5ZLWZcyFxx9WGsh34PK/?lang=en
[bfg18]: https://www.alice.cnptia.embrapa.br/alice/bitstream/doc/1099131/1/BGustavoHeidenFG2018BrazilianFlora2020Innovation.pdf
[bfg21]: https://repositorio.ufmg.br/bitstream/1843/72666/2/Brazilian%20Flora%202020.pdfA.pdf
[livreto]: https://ib.usp.br/images/Site_Botanica/arquivos/2021/LIVRETO_FLORA_DO_BRASIL_2020.pdf
[ctfb]: https://www.alice.cnptia.embrapa.br/alice/bitstream/doc/1168807/1/download.pdf
[tipos]: https://rs.gbif.org/extension/gbif/1.0/typesandspecimen.xml
[ficha1]: https://floradobrasil2015.jbrj.gov.br/FB134535
[ficha2]: https://reflora.jbrj.gov.br/reflora/listaBrasil/FichaPublicaTaxonUC/FichaPublicaTaxonUC.do?id=FB110628
[gbifapi]: https://api.gbif.org/v1/species/124938335/distributions
[occstatus]: https://rs.gbif.org/vocabulary/gbif/occurrence_status.xml
[em]: http://rs.tdwg.org/dwc/doc/em/
[dwc]: https://raw.githubusercontent.com/tdwg/dwc/master/vocabulary/term_versions.csv
[ibge19]: https://biblioteca.ibge.gov.br/visualizacao/livros/liv101676.pdf
[v5000]: https://geoftp.ibge.gov.br/informacoes_ambientais/estudos_ambientais/biomas/vetores/Biomas_5000mil.zip
[v250]: https://geoftp.ibge.gov.br/informacoes_ambientais/estudos_ambientais/biomas/vetores/Biomas_250mil.zip
[colli]: https://tncvasconcelos.github.io/papers/ColliSilvaetal2020_shortfalls.pdf
[lacunas]: https://old.cria.org.br/eventos/2013/CNBot2013Dora.pdf
[lacunasart]: https://agris.fao.org/search/en/records/65de40f56eef00c2cea011d8
[gna]: https://www.ncbi.nlm.nih.gov/pmc/articles/PMC12120492/
[meyer]: https://www.ncbi.nlm.nih.gov/pmc/articles/PMC4569846/
[florabr]: https://cran.r-project.org/web/packages/florabr/index.html
[faunabr]: https://cran.r-project.org/web/packages/faunabr/index.html
[plantr]: https://github.com/LimaRAF/plantR/blob/master/R/checkDist.R
[ruhere]: https://cran.r-project.org/web/packages/RuHere/index.html
[vascan]: https://data.canadensys.net/vascan/about
