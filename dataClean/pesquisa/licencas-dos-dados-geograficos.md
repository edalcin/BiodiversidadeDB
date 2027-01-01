---
type: Reference
title: Licenças dos dados geográficos de referência
description: Licença, versão, endereço, tamanho e crédito de cada fonte geográfica da rotina Space, com a evidência e o grau de certeza.
tags: [pesquisa, espaço, licença, ibge, grscicoll, natural-earth]
---

# Licenças dos dados geográficos de referência

Pesquisa do ticket [#161](https://github.com/edalcin/BiodiversidadeDB/issues/161), feita em 2027-01-01. Completa [Dados geográficos de referência](./dados-geograficos-de-referencia.md). Descreve o que existe; **não decide onde guardar os dados**. É leitura de documentos públicos, não parecer jurídico.

## Resumo

- **Confirmadas pelo dono, para o produto:** Natural Earth (domínio público) e a malha municipal do IBGE (CC BY 4.0, já conhecida).
- **Sem licença declarada:** BC250 2025, Sistema Costeiro-Marinho 2024, Áreas Urbanizadas 2022 e Localidades 2022. Os metadados oficiais dos três primeiros existem e não trazem licença.
- **Há uma regra geral a favor do uso dos dados do IBGE.** O [Decreto 8.777/2016, art. 4º][dec], diz que os dados disponibilizados pelo Poder Executivo federal "são de livre utilização pelos Poderes Públicos e pela sociedade". Aplicá-la a esses arquivos é inferência desta pesquisa, não declaração do IBGE sobre eles.
- **O termo da BC250 2019 identifica a versão 2019.** Não achei termo para 2021, 2023 ou 2025, nem texto que o revogue.
- **GRSciColl é o caso mais fraco.** O site diz que os dados são "freely available", sem licença. Das 225 instituições com coordenada, 217 têm como fonte principal o Index Herbariorum, de terceiro, cuja licença também não encontrei.

## Tabela por fonte

"MB" é 10⁶ bytes. Os tamanhos de arquivo vêm de requisições HEAD com resposta 200; os das partes, do índice interno de cada zip ou de medição própria.

| Fonte | Versão | Arquivo inteiro | Parte usada | Licença | Situação | Pode redistribuir? |
|---|---|---|---|---|---|---|
| [BC250][bc], sedes | 2025, arquivo de 2026-03-03 | 797,6 MB | `lml_cidade_p`: 0,18 MB compactada, 1,55 MB aberta | não encontrada | regra geral, por inferência | provavelmente sim, com crédito; há o precedente restritivo de 2019 |
| [Sistema Costeiro-Marinho][scm] | 2024, de 2024-08-27 | 2,55 MB | tudo (1 polígono) | não encontrada | regra geral, por inferência | provavelmente sim, com crédito |
| [Áreas Urbanizadas][au] | 2022, de 2026-08-17 | 54,5 MB (279 MB aberto) | quase tudo: só os vazios intraurbanos saem | não encontrada | regra geral, por inferência | provavelmente sim, com crédito |
| [GRSciColl][grs] | contínua, sem versão | 0,92 MB em JSON (367 instituições) | 225 instituições: 0,04 MB com chave, sigla, nome e coordenada | não encontrada | não confirmada | sem base suficiente para afirmar |
| [Natural Earth][neterms] | 5.1.1 nos zips 1:10m | [países][nepais] 4,9 MB; [estados][neest] 14,9 MB; [terra][neterra] 3,3 MB | depende da camada | domínio público | **confirmada** | sim |
| [Malha municipal][malha] | 2025 | 237,1 MB | limites | CC BY 4.0 | confirmada antes; o texto lido é o da malha 2024 | sim, com crédito |
| [Localidades][loc], alternativa | Censo 2022, de 2025-11-19 | 4,5 MB | sedes: 0,10 MB compactada em CSV | não encontrada | regra geral, por inferência | provavelmente sim, com crédito |

### Crédito sugerido

Só a BC250 2019, a malha e o Natural Earth têm orientação de crédito do dono. Os demais textos são sugestão desta pesquisa.

| Fonte | Texto |
|---|---|
| BC250 | Fonte: IBGE/DGC. Base Cartográfica Contínua do Brasil, escala 1:250.000 – BC250: versão 2025. Camada `lml_cidade_p`, filtrada. |
| Sistema Costeiro-Marinho | Fonte: IBGE. Sistema Costeiro-Marinho do Brasil 2024, compatível com a escala 1:250.000. Limites marítimos: Marinha do Brasil. |
| Áreas Urbanizadas | Fonte: IBGE. Áreas Urbanizadas do Brasil 2022. Publicado em 2026. |
| GRSciColl | Global Registry of Scientific Collections (GRSciColl), GBIF, com dados do Index Herbariorum (NYBG). Consulta em AAAA-MM-DD. `https://scientific-collections.gbif.org` |
| Natural Earth | Made with Natural Earth. (opcional) |
| Malha municipal | Fonte: IBGE. Malha Municipal Digital 2025. CC BY 4.0. |
| Localidades | Fonte: IBGE. Censo Demográfico 2022: Localidades do Brasil. |

Se o dado for filtrado, simplificado ou convertido, convém dizer isso junto do crédito. A CC BY 4.0 exige [indicar as mudanças][ccby].

## Regra geral para os dados do IBGE

### O que os textos dizem

- **Livre utilização.** [Decreto 8.777/2016][dec], art. 4º, com a redação do [Decreto 9.903/2019][dec9903]: "Os dados disponibilizados pelo Poder Executivo federal e as informações de transparência ativa são de livre utilização pelos Poderes Públicos e pela sociedade."
- **Quem está incluído.** O art. 1º fala em "administração pública federal direta, autárquica e fundacional". O IBGE é fundação.
- **Dado aberto.** O art. 2º, III, define dados abertos como os de licença que permite livre utilização, "limitando-se a creditar a autoria ou a fonte".
- **Direito de terceiro.** O art. 4º, § 2º, obriga o governo a indicar quando o direito autoral é de terceiro e em que condições ele autorizou o uso.
- **Continua valendo.** O [Decreto 13.201, de 2026-12-09][dec13201], altera os arts. 3º e 5º do Decreto 8.777 e não mexe no art. 4º.
- **Base de dados e dado.** Pela [Lei 9.610/1998][lda], art. 7º, § 2º, a proteção da base de dados "não abarca os dados ou materiais em si mesmos".
- **O plano do próprio IBGE.** O [Plano de Dados Abertos 2024-2025][pda] prevê publicar a BC250 2023 em SHP no dados.gov.br. Seu glossário define licença aberta como a que exige, no máximo, crédito e compartilhamento pela mesma licença. Ele não atribui licença à BC250. Também lista "Áreas Urbanizadas - Geral", em JSON, ODS e XML, e não o shapefile.
- **Portal de Dados Abertos.** A [Resolução CGINDA 2/2017][cginda] autoriza qualquer uso dos dados do portal, inclusive lucrativo, com citação da fonte, salvo termo adicional ou licença específica. Só serve para conjuntos publicados no portal, o que não consegui conferir.

### O que é inferência

A leitura conjunta favorece a redistribuição com crédito, mas tem três pontos fracos:

1. O decreto não é uma licença nomeada, como a CC BY. **Não se deve escrever "CC BY 4.0" nesses arquivos.**
2. O § 1º do art. 4º, que autoriza o uso gratuito de bases protegidas, cita as que têm a **União** como titular. O termo de 2019 diz que os dados "pertencem ao IBGE", que tem personalidade própria. Sobra o texto mais amplo do caput.
3. O decreto fala em "livre utilização" e não menciona redistribuição.

Uma resposta escrita do IBGE resolveria os três.

## BC250 2025

- **Licença do produto: não encontrada.** Procurei na [documentação técnica de 2025][bcdoc], na [cópia da biblioteca][bclib], na [pasta técnica][bct], nos nomes dos 355 arquivos do zip e nos metadados da INDE da [base][mdbc] e da [camada Cidade][mdcid].
- **O que os metadados dizem.** O campo de restrições só trata da escala: recomenda a "utilização para fins de análise espacial em nível macro". O crédito é "Fundação Instituto Brasileiro de Geografia e Estatística (IBGE) / Diretoria de Geociências (DGC) / Coordenação de Cartografia (CCAR)".
- **O serviço de mapas do IBGE** declara [`AccessConstraints: NONE` e `Fees: NONE`][wms]. É o valor do servidor inteiro, provavelmente o padrão do programa. Não vale como licença.

### O termo de 2019

O [termo da versão 2019][termo] diz:

- uso "somente no apoio a projetos de trabalho";
- "É vedada a locação ou comercialização parcial ou integral do produto", salvo "autorização expressa por escrito do IBGE";
- o direito de uso pode ser transferido, desde que o termo vá junto e o novo usuário concorde;
- trabalhos derivados devem dar crédito ao IBGE.

**Alcance.** O termo vale para o "produto identificado ao final", que é a "versão 2019". As pastas técnicas de [2021][t21], [2023][t23] e 2025 só têm a documentação, que não fala em licença. Não achei texto que revogue ou estenda o termo. A conclusão de que ele não alcança a versão 2025 é inferência.

### Compatibilidade com a GPL-3

| Cenário | Efeito |
|---|---|
| Vale só a regra geral do decreto | Sem conflito aparente: pede no máximo crédito |
| O termo de 2019 alcançasse a versão 2025 | Conflito, se o dado fosse licenciado sob a GPL-3, que permite uso comercial |
| Dado em arquivo separado, com aviso próprio | A GPL admite [agregados][agg] com partes de licença incompatível. O limite entre agregado e obra única é questão jurídica. A restrição comercial continuaria valendo para o dado |
| Dado em CC BY 4.0, como a malha | [Compatível com todas as versões da GPL][fsf], segundo a FSF |

Em qualquer cenário, a licença do repositório não muda a licença do dado. O aviso separado evita essa confusão.

## Sistema Costeiro-Marinho 2024

- **Licença do produto: não encontrada.** Procurei no [metadado da INDE][mdscm], na [nota metodológica 01/2024][scmnota], no [leia-me][scmleia] e no zip. O arquivo `.qmd` do zip é um formulário de metadados do QGIS, com os campos descritivos vazios.
- **Dado de terceiro.** O metadado informa que "A parte marítima utiliza os limites provenientes do site oficial da Marinha do Brasil". Não há indicação de restrição da Marinha, que o § 2º do art. 4º obrigaria a informar se o direito fosse de terceiro. Ela também é órgão do Executivo federal.

## Áreas Urbanizadas 2022

- **Licença do produto: não encontrada.** Procurei no [metadado da INDE][mdau], de 2026-08-18, na [pasta do produto][audir] e no zip, que não traz leia-me. As [notas técnicas de 2019][au19n] também não falam em licença.
- **Não li as notas técnicas de 2022.** O metadado as cita, mas não localizei o PDF fora do portal bloqueado. É o lugar mais provável de uma licença.
- **Dado de terceiro.** O mapeamento interpretou imagens dos satélites Planet e usou a camada Buildings do Programa Brasil MAIS. O shapefile traz polígonos desenhados pelo IBGE, não as imagens. Não verifiquei se o contrato das imagens limita os derivados.

**O que a parte usada representa** (medido no `.dbf` e no `.shx`):

| Tipo | Polígonos | Geometria aberta |
|---|---:|---:|
| Área urbanizada | 154.198 | 64,6 MB |
| Loteamento vazio | 17.820 | 4,5 MB |
| Outros equipamentos urbanos | 17.304 | 3,5 MB |
| Vazio intraurbano | 850 | 0,7 MB |

Tirar os vazios intraurbanos quase não muda o tamanho. O `.shp` tem 48,9 MB compactado e 73,4 MB aberto. O GitHub [avisa acima de 50 MiB e bloqueia acima de 100 MiB][ghsize] por arquivo; o `.dbf` aberto, com 204 MB, não caberia.

## GRSciColl

- **Licença: não encontrada.** A página da [API][grsapi] diz: "All data is freely available through our APIs". Isso trata de acesso, não de redistribuição.
- **Onde procurei:** [sobre][grsabout], [perguntas frequentes][grsfaq], [como fazer][grshow], a resposta da API, o repositório [`gbif/hp-grscicoll`][grsrepo], que não tem licença, e os issues do GBIF no GitHub.
- **Cuidado com falsos positivos.** As licenças CC dos conjuntos de ocorrências do GBIF são dadas por quem publica cada conjunto. As que aparecem no site do GRSciColl são das fotos. O [`gbif/registry`][registry] é Apache 2.0, mas isso cobre o programa.

**Origem dos dados das 367 instituições brasileiras** (campo `masterSource` da [API][grs]):

| Fonte principal | Todas | Com coordenada |
|---|---:|---:|
| Index Herbariorum (`IH`) | 219 | 217 |
| Curadoria do próprio GRSciColl | 144 | 6 |
| Registro do GBIF | 4 | 2 |

- O GBIF [sincroniza com o Index Herbariorum toda semana][grsabout]. A licença relevante, portanto, é em grande parte a do New York Botanical Garden (NYBG).
- O [repositório da API do Index Herbariorum][ihapi] e sua wiki não declaram licença. O site do NYBG respondeu 403.
- O decreto brasileiro não se aplica: nem o GBIF nem o NYBG são órgãos do Executivo federal.
- Das 225 com coordenada, 210 estão ativas.
- A resposta inteira da API traz pessoas de contato, emails e telefones. A parte mínima (chave, sigla, nome e coordenada) evita republicar dados pessoais.
- Nome e coordenada são fatos, e a proteção de bases de dados varia por país. Isso reduz o risco, mas não substitui a licença.

## Natural Earth

- **Domínio público, declarado pelos autores.** [Termos de uso][neterms]: "All versions of Natural Earth raster + vector map data found on this website are in the public domain." O texto permite modificar, distribuir e usar comercialmente. O [`LICENSE.md`][nelic] do repositório repete isso.
- **Crédito dispensado:** "No permission is needed to use Natural Earth. Crediting the authors is unnecessary."
- **Versão.** O `VERSION.txt` dos três zips testados diz 5.1.1, de 2022-05-13. O GitHub tem a versão [v5.1.2][nerel], do mesmo dia.
- **Camada usada.** A [medição da base RAW](./medicao-da-raw.md) cita "Natural Earth 1:10m", sem dizer a camada. A [tabela de referência de Space](../processo.md#dados-de-referência-de-space) não inclui a fonte.

## Alternativa para as sedes: Localidades do Censo 2022

- **Licença do produto: não encontrada.** Não há menção na [publicação do IBGE][locpub], no zip nem entre os títulos da INDE, onde não achei metadado deste produto. Está na mesma situação da BC250, com uma vantagem: **não encontrei termo restritivo em nenhuma edição**.
- **A CC BY 4.0 da malha não a alcança.** A nota cobre a malha "e todos produtos e informações dela derivados". As localidades vêm de mapeamento próprio do Censo.

Comparação medida entre os dois arquivos:

| | BC250 2025 | Localidades 2022 |
|---|---|---|
| Pontos de sede | 5.571 com código, mais 13 capitais estrangeiras a filtrar | 5.596 registros "Cidade", em 5.570 municípios |
| Cuidado | filtrar os sem código | as 26 capitais estaduais aparecem duas vezes |
| Fernando de Noronha | incluído | em categoria própria, fora de "Cidade" |
| Download | 797,6 MB, ou só a camada por requisição parcial | 4,5 MB |
| Sedes em CSV | 0,24 MB (0,11 MB compactado) | 0,23 MB (0,10 MB compactado) |

**Trocar a fonte mudaria resultados.** Nos 5.570 municípios comuns, a distância entre os dois pontos tem mediana de 298 m. Ela passa de 500 m em 1.551 municípios (28%), de 1 km em 505 e de 5 km em 28. A regra S14 usa raio de 500 m. Não investiguei qual fonte está mais próxima da sede real.

## Não verificado

- **Licença dos quatro produtos do IBGE e do GRSciColl.** "Não encontrada" não quer dizer que não exista. As páginas que mais provavelmente a trariam estão bloqueadas.
- **Bloqueios, sem tentativa de contorno:**

| Site | Resposta |
|---|---|
| Portal do IBGE (`www.ibge.gov.br`), nas páginas testadas de dados abertos, termos de uso e BC250 | 403 |
| Catálogos `metadadosgeo.ibge.gov.br` e `metadados.geo.ibge.gov.br` | 403; usei as cópias oficiais da INDE |
| Catálogo da biblioteca do IBGE | 403; os PDFs abriram |
| Termos do GBIF (`www.gbif.org/terms`) | 403 |
| Site do Index Herbariorum (`sweetgum.nybg.org`) | 403 |
| API do dados.gov.br | 401, exige credencial |
| Planalto | sem resposta; usei os textos da Câmara e do Senado |

- **Licença geral do portal do IBGE.** Uma busca apontou páginas do gov.br com CC BY-ND 3.0 no rodapé. Não abri essas páginas, e o aviso parece ser do gov.br, não dos dados do IBGE.
- **Nota metodológica da malha 2025.** A [nota lida][mmd] descreve a malha de 2024. O `LEIA-ME.txt` do zip de 2025 remete à "versão vigente", no portal bloqueado.
- **Plano de Dados Abertos 2026-2027.** Tentei um endereço provável, que deu 403. Não sei se o plano existe.

**Quem pode confirmar:** o IBGE, para os quatro produtos (`ibge@ibge.gov.br`, contato dos metadados); o GBIF, para o GRSciColl (`scientific-collections@gbif.org`); e o NYBG, para o Index Herbariorum. Os dois últimos contatos devem ser conferidos nos sites. Nenhum foi consultado.

[bc]: https://geoftp.ibge.gov.br/cartas_e_mapas/bases_cartograficas_continuas/bc250/versao2025/shapefiles/bc_250_shapefiles_2026_03_03.zip
[bct]: https://geoftp.ibge.gov.br/cartas_e_mapas/bases_cartograficas_continuas/bc250/versao2025/informacoes_tecnicas/
[bcdoc]: https://geoftp.ibge.gov.br/cartas_e_mapas/bases_cartograficas_continuas/bc250/versao2025/informacoes_tecnicas/documentacao_tecnica__bc250_2025_12_04.pdf
[bclib]: https://biblioteca.ibge.gov.br/visualizacao/livros/liv102241.pdf
[t21]: https://geoftp.ibge.gov.br/cartas_e_mapas/bases_cartograficas_continuas/bc250/versao2021/informacoes_tecnicas/
[t23]: https://geoftp.ibge.gov.br/cartas_e_mapas/bases_cartograficas_continuas/bc250/versao2023/informacoes_tecnicas/
[termo]: https://geoftp.ibge.gov.br/cartas_e_mapas/bases_cartograficas_continuas/bc250/versao2019/informacoes_tecnicas/BC250_termo_uso_2019.pdf
[mdbc]: https://metadados.inde.gov.br/geonetwork/srv/por/csw?service=CSW&version=2.0.2&request=GetRecordById&elementSetName=full&outputSchema=csw:IsoRecord&id=e56c1a26-60b0-40f5-ab84-2011f6d7cb33
[mdcid]: https://metadados.inde.gov.br/geonetwork/srv/por/csw?service=CSW&version=2.0.2&request=GetRecordById&elementSetName=full&outputSchema=csw:IsoRecord&id=d383050b-3109-4f65-8b96-367536c15ba7
[mdscm]: https://metadados.inde.gov.br/geonetwork/srv/por/csw?service=CSW&version=2.0.2&request=GetRecordById&elementSetName=full&outputSchema=csw:IsoRecord&id=27009392-82d4-44d3-8a05-0f930f6586ae
[mdau]: https://metadados.inde.gov.br/geonetwork/srv/por/csw?service=CSW&version=2.0.2&request=GetRecordById&elementSetName=full&outputSchema=csw:IsoRecord&id=c2570b42-57d9-44cf-9b25-981498e742d1
[wms]: https://geoservicos.ibge.gov.br/geoserver/wms?service=WMS&version=1.3.0&request=GetCapabilities
[scm]: https://geoftp.ibge.gov.br/informacoes_ambientais/estudos_ambientais/biomas/vetores/SistCostMar_AmAz_2024.zip
[scmnota]: https://biblioteca.ibge.gov.br/visualizacao/livros/liv102106.pdf
[scmleia]: https://geoftp.ibge.gov.br/informacoes_ambientais/estudos_ambientais/biomas/mapas/SistCostMar_AmAz_2024_15M_leia_me.txt
[au]: https://geoftp.ibge.gov.br/organizacao_do_territorio/tipologias_do_territorio/areas_urbanizadas_do_brasil/2022/Shapefile/AreasUrbanizadas2022_Brasil.zip
[audir]: https://geoftp.ibge.gov.br/organizacao_do_territorio/tipologias_do_territorio/areas_urbanizadas_do_brasil/2022/
[au19n]: https://biblioteca.ibge.gov.br/visualizacao/livros/liv101973_notas_tecnicas.pdf
[malha]: https://geoftp.ibge.gov.br/organizacao_do_territorio/malhas_territoriais/malhas_municipais/municipio_2025/Brasil/BR_Municipios_2025.zip
[mmd]: https://biblioteca.ibge.gov.br/visualizacao/livros/liv102169.pdf
[loc]: https://geoftp.ibge.gov.br/organizacao_do_territorio/estrutura_territorial/localidades/Localidades_do_Brasil/2022/Localidades_Brasil_shp.zip
[locpub]: https://biblioteca.ibge.gov.br/visualizacao/livros/liv102238.pdf
[dec]: https://www2.camara.leg.br/legin/fed/decret/2016/decreto-8777-11-maio-2016-783082-normaatualizada-pe.html
[dec9903]: https://www2.camara.leg.br/legin/fed/decret/2019/decreto-9903-8-julho-2019-788792-publicacaooriginal-158693-pe.html
[dec13201]: https://legis.senado.leg.br/norma/44602609/publicacao/44606699
[lda]: https://www2.camara.leg.br/legin/fed/lei/1998/lei-9610-19-fevereiro-1998-365399-normaatualizada-pl.html
[pda]: https://www.ibge.gov.br/np_download/novoportal/documentos_institucionais/Plano_de_Dados_Abertos_IBGE_2024_2025.pdf
[cginda]: https://www.gov.br/governodigital/pt-br/legislacao/resolucaocginda22432017pdf.pdf
[grs]: https://api.gbif.org/v1/grscicoll/institution?country=BR&limit=500
[grsapi]: https://github.com/gbif/hp-grscicoll/blob/HEAD/en/api.md
[grsabout]: https://scientific-collections.gbif.org/about
[grsfaq]: https://scientific-collections.gbif.org/faq
[grshow]: https://scientific-collections.gbif.org/how-to
[grsrepo]: https://github.com/gbif/hp-grscicoll
[registry]: https://github.com/gbif/registry
[ihapi]: https://github.com/nybgvh/IH-API
[neterms]: https://www.naturalearthdata.com/about/terms-of-use/
[nelic]: https://github.com/nvkelso/natural-earth-vector/blob/master/LICENSE.md
[nerel]: https://github.com/nvkelso/natural-earth-vector/releases/tag/v5.1.2
[nepais]: https://naciscdn.org/naturalearth/10m/cultural/ne_10m_admin_0_countries.zip
[neest]: https://naciscdn.org/naturalearth/10m/cultural/ne_10m_admin_1_states_provinces.zip
[neterra]: https://naciscdn.org/naturalearth/10m/physical/ne_10m_land.zip
[ccby]: https://creativecommons.org/licenses/by/4.0/deed.pt-br
[fsf]: https://www.gnu.org/licenses/license-list.en.html#ccby
[agg]: https://www.gnu.org/licenses/gpl-faq.en.html#MereAggregation
[ghsize]: https://docs.github.com/en/repositories/working-with-files/managing-large-files/about-large-files-on-github
