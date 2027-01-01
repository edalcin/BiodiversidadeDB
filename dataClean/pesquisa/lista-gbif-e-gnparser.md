---
type: Research
title: "Lista de nomes do GBIF e gnparser"
description: "Que arquivo do GBIF reconhece nomes fora dos catálogos nacionais, quantos registros ele cobre, e o que o gnparser acrescenta às expressões regulares."
tags: [pesquisa, taxonomia, gbif, catalogue-of-life, gnparser, duckdb]
---

# Lista de nomes do GBIF e gnparser

Pesquisa do ticket [#160](https://github.com/edalcin/BiodiversidadeDB/issues/160), feita em 2027-01-01. Descreve o que existe e o que foi medido. **Não decide o que o projeto adota.** O que foi adotado, com medições feitas depois, está em [Decisões sobre o nome reconhecido](../decisoes-nome-reconhecido.md).

## Resumo

- **A taxonomia do GBIF mudou em 2026.** O padrão do GBIF.org agora é o Catalogue of Life eXtended Release (COL XR). O GBIF Backbone parou em 2023-08-28 e [não será mais atualizado][blog].
- **Há arquivo do COL XR para baixar sem login**, em CC BY 4.0. O mais novo é o COL26, de 2026-12-18: 151 a 156 MB compactado, 8.503.881 linhas.
- **O COL26 reconhece 840.507 dos 1.065.244 registros** com nome de espécie ou infraespécie fora dos catálogos (78,9%). Sobram 224.737. O Backbone de 2023 reconhece quase o mesmo: 843.845.
- **Nomes só de gênero ou acima:** 125.687 registros não estão nos catálogos nem no COL26. Parte não é nome (`Brasil`, `Várias`), e parte é nome legítimo, como `Ichneumoninae`.
- **gnparser:** a versão atual, v1.15.3, exige Go 1.27.3, como indicado antes. A mais recente que compila com Go 1.25 é a **v1.15.0**, que pede Go 1.25.1.
- **No gabarito da tabela `taxon`, as duas abordagens empatam:** 99,82% para as expressões regulares e 99,81% para o gnparser. Na RAW, o gnparser sozinho falha em família antes do nome, maiúsculas e inicial minúscula. Ele ganha em nomes como `Chryso-Hypnum` e na detecção de fórmulas de híbrido.

## Cuidados que mudam o desenho das regras

1. **`Incertae sedis` existe no COL XR**, com nível `unranked`. Na RAW são 14.144 registros. Uma busca simples os daria como reconhecidos.
2. **O COL põe o subgênero no nome.** `Artibeus jamaicensis` está como `Artibeus (Artibeus) jamaicensis`. São 335.468 nomes de espécie ou abaixo nesse formato. Sem retirar o parêntese, o nome parece ausente.
3. **Um epíteto solto pode coincidir com um gênero.** `carbo` é reconhecido como `Carbo`. São 13.184 registros com inicial minúscula nessa situação.
4. **O reino das bactérias mudou de nome.** No COL, `kingdom` traz `Bacillati` ou `Pseudomonadati`, não `Bacteria`.
5. **O COL reconhece muitas grafias próximas das nacionais**, o que impede a correção da [regra T9](../processo.md#quando-a-grafia-é-corrigida). Ver [Efeito sobre a T9](#efeito-sobre-a-t9).
6. **O conteúdo do arquivo varia com a mesma URL.** Ver [Como baixar](#como-baixar).

## Parte 1. Lista do GBIF

### Situação hoje

- O GBIF associa cada ocorrência às duas taxonomias. O COL XR é a [principal][tech], e o Backbone fica por compatibilidade.
- **Na API, o padrão ainda é o Backbone.** Para usar o COL XR é preciso informar `checklistKey=7ddf754f-d193-4cc9-b351-99906754a03b` ([documentação][tech]).
- O GBIF não usa a edição mais nova. O [índice de nomes][meta], criado em 2026-11-19, é o COL26.10 XR, de 2026-10-16.
- O COL XR sai [todo mês, com uma edição anual][clb]. O COL26 é a edição anual de 2026.
- O COL XR parte do Base Release, revisado por especialistas, e acrescenta nomes de outras listas [por programa][clb]. Ele tem mais nomes e menos revisão.

### Arquivos candidatos

Tamanhos de requisições HEAD, todas com resposta 200. "MB" é 10⁶ bytes. Nenhum pediu login.

| Arquivo | Versão e data | Formato | Tamanho | Linhas | URL por versão |
|---|---|---|---:|---:|---|
| [COL26 XR, simples][c26d] | 2026, 2026-12-18 | DwC-A (TSV) | 156,0 MB | 8.503.881 | sim, pela chave 317069 |
| [COL26 XR, com classificação][c26c] | 2026, 2026-12-18 | TSV com termos DwC | 151,0 MB (2,38 GB aberto) | 8.503.881 | só o endereço da exportação |
| [COL26 XR, simples][c26p] | 2026, 2026-12-18 | ColDP | 155,2 MB | não carregado | sim, 317069 |
| [COL26 XR, estendido][c26e] | 2026, 2026-12-18 | DwC-A | 697,2 MB | não baixado | sim, 317069 |
| [COL26.10 XR][c10], usado pelo GBIF | 2026-10-16 | ColDP com classificação | 137,2 MB (1,54 GB aberto) | 8.504.545 | sim, 316691 |
| [COL26 Base][base], sem os acréscimos do XR | 2026-12-04 | ColDP | 97,3 MB | 5.470.051 (a) | sim, 317052 |
| [Backbone, simples][bbs] | 2023-08-28 | TSV sem cabeçalho | 488,6 MB | 7.746.724 | sim, pela data |
| [Backbone, completo][bbz] | 2023-08-28 | DwC-A | 971,5 MB | não baixado | sim, pela data |

(a) Número declarado pelo ChecklistBank.

**Licença:** CC BY 4.0 nos dois, segundo o registro do GBIF ([COL XR][regcol], [Backbone][regbb]).

**Como citar:**

- COL26 XR: Bánki, O., Roskov, Y., Hernández Robles, D. R. et al. (2026). *Catalogue of Life* (Version 2026). Catalogue of Life Foundation, Amsterdam. <https://doi.org/10.48580/dh22g>. A lista completa de autores está nos [metadados][clb].
- Backbone: GBIF Secretariat (2023). *GBIF Backbone Taxonomy*. Checklist dataset. <https://doi.org/10.48580/d477p>.

### Como baixar

- O endereço `https://api.checklistbank.org/dataset/<chave>/export.zip?format=DWCA&extended=false` redireciona para uma exportação **já existente**. Se não houver nenhuma, responde 404 ([código][exp]).
- Criar uma exportação exige conta no ChecklistBank ([código][exp]).
- O parâmetro `classification` não existe nesse endereço. Por isso, a mesma URL pode trazer arquivos com colunas diferentes: o ColDP do COL26 veio com 6 colunas, e o do COL26.10, com 23.
- **Edições mensais antigas são retiradas.** A de março de 2025 (308651) consta como [apagada em 2026-08-20][old], embora o arquivo ainda responda. Não encontrei garantia de prazo. Guardar cópia própria com soma de verificação evita a dependência.
- O md5 do DwC-A do COL26 baixado é `e39bed877053ff6087243fcb49e83215`, igual ao informado pelo ChecklistBank.
- As pastas de `download.checklistbank.org` e `download.catalogueoflife.org` respondem 403 a acesso automático. Não insisti.

### Campos para a T10

| Campo | COL26 simples | COL26 com classificação | Backbone simples |
|---|---|---|---|
| Nome sem autoria | `scientificName` (b) | `scientificName` (b) | `canonical_name` |
| Autoria | `scientificNameAuthorship` | `scientificNameAuthorship` | `authorship`, `bracket_authorship` |
| Nível | `taxonRank` | `taxonRank` | `rank` |
| Situação | `taxonomicStatus` | `taxonomicStatus` | `status` |
| Nome aceito | `acceptedNameUsageID` | `acceptedNameUsageID` | `parent_key`, nos sinônimos |
| Reino | subir por `parentNameUsageID` | `kingdom` | `kingdom_key` |
| Família | subir por `parentNameUsageID` | `family` | `family_key` |

(b) Traz marcador de nível (`var.`, `subsp.`), sinal `×` e subgênero. Precisa ser normalizado antes da comparação.

- No arquivo simples, subir a árvore no DuckDB levou 2,2 s. Reino e família saíram iguais aos do arquivo com classificação nas 8.503.881 linhas.
- **Situações no COL26:** `accepted`, `provisionally accepted`, `synonym`, `ambiguous synonym` e `misapplied`. No Backbone há também `doubtful`.
- **Códigos que não são nomes:** 2.167.931 linhas do COL26 são `unranked`, quase todas códigos de DNA, como `BOLD:AEK8033`. Podem ser descartadas.
- **Homônimos:** 7.882 gêneros do COL26 aparecem em mais de um reino, como `Oenanthe`, ave e planta. Entre espécies são 653.

### Carga no DuckDB

| Arquivo | Descompactar | Carregar | Banco |
|---|---:|---:|---:|
| COL26 simples, todas as colunas | 1,0 s | 5,6 s | 325 MB |
| COL26 com classificação, 10 colunas | 2,9 s | 67,9 s | 463 MB |
| Backbone simples, 11 colunas | direto do `.gz` | 70,8 s | 389 MB |

Os dois tempos maiores são de três cargas em paralelo. Só os nomes, com nível, situação, reino, família, grupo e identificador e sem os `unranked`, ocupam **69,9 MB** em Parquet, com 6.335.950 linhas.

### O que o COL26 reconhece

Comparação exata, em minúsculas e sem acento, autoria, subgênero, `×` nem marcador de nível. Nomes com `cf.`, `aff.`, `gr.` ou `?` ficam de fora, porque a T5 os limita ao gênero. `Incertae sedis` também foi excluído.

| Situação do nome fora dos catálogos | Registros | Nomes distintos |
|---|---:|---:|
| Espécie reconhecida | 799.955 | 126.918 |
| Infraespécie reconhecida | 27.222 | 5.927 |
| Infraespécie em que só a espécie é reconhecida | 13.330 | 2.396 |
| **Não reconhecido** | **224.737** | **56.671** |
| Total | 1.065.244 | 191.912 |

- Dos não reconhecidos, 190.551 registros são do Brasil.
- O total difere dos 1.084.797 da [medição da RAW](./medicao-da-raw.md#correspondência-com-as-tabelas-taxon). Aqui saíram os nomes incertos e `Incertae sedis`, e a limpeza de maiúsculas e minúsculas traz outros nomes.

| Só gênero ou nível acima | Registros | Nomes distintos |
|---|---:|---:|
| Nos catálogos nacionais | 2.781.368 | 20.728 |
| Só no COL26 | 181.776 | 9.162 |
| **Em nenhum dos dois** | **125.687** | **6.046** |

Os 125.687 se dividem assim:

| Tipo | Registros | Exemplos |
|---|---:|---|
| Só o epíteto, em minúscula | 57.200 | `paraensis`, `axillaris` |
| Outros: erro de grafia, nome comum, texto | 43.703 | `Brasil` (7.598), `Algae`, `Fungo`, `Várias`, `Hemisiella` |
| Está em `higherClassification` da tabela `taxon` | 10.023 | `Ichneumoninae` |
| Subfamília, tribo e afins | 8.917 | `Alticinae`, `Zygopinae` |
| Parece família, com grafia errada | 4.822 | `Mordelidae`, `Anonnaceae` |
| Vem só do campo `genus` | 1.022 | `Simararouba` |

**Não reconhecidos frequentes**

- Terminação de gênero gramatical diferente: `Liophis cobellus` (1.810), `Uranoscodon superciliosum` (621), `Peperomia macrostachya` (571), `Euchroma gigantea` (311).
- Erro de digitação: `Setomyces orchidae` (759), `Erytholamprus poecilogyrus schotti` (527), `Thuja crientalis` (1).
- Grafia diferente no COL: `Melanoxylon brauna` (691) está lá como `braunia`. O Backbone tem `brauna`.

**Reconhecidos que merecem cuidado**

| Caso | Registros | Exemplo |
|---|---:|---|
| Reino diferente do informado | 15.695 | `Rimelia cetrata`: `Plantae` na RAW, `Fungi` no COL |
| ↳ `Plantae` na RAW e `Fungi` no COL | 12.529 | |
| Só como `ambiguous synonym` | 10.399 | |
| Gênero com homônimo em outro reino | 6.800 | |
| Espécie com homônimo em outro reino | 407 | |
| Só como `misapplied` | 183 | |

Os reinos diferentes são, na maioria, classificação antiga de fungos, cromistas e cianobactérias, não troca de nome.

### Backbone ou COL, e troca de versão

| Comparação | Registros |
|---|---:|
| Reconhecidos pelos dois | 812.973 |
| Só pelo Backbone de 2023 | 30.872 |
| Só pelo COL26 | 27.534 |
| Por nenhum | 193.865 |

Entre o COL26.10 e o COL26, dois meses depois, 423 registros mudam de situação: 248 passam a ser reconhecidos e 175 deixam de ser.

### Efeito sobre a T9

Há 138.680 registros com uma só candidata nacional parecida (similaridade ≥ 0,9). Em 47.580 deles (34%), o COL26 reconhece o nome original, e a T9 não corrige.

| Nome na RAW | Nome nacional | Registros |
|---|---|---:|
| `Leposternon microcephalum` | `microcephalus` | 1.163 |
| `Microlicia parviflora` | `parvifolia` | 739 |
| `Handroanthus impetiginosum` | `impetiginosus` | 307 |

Em 8.113 registros, só a terminação muda: são variantes do mesmo nome que ficariam como "fora do catálogo nacional". Em `Microlicia`, o reconhecimento evita uma troca de espécie.

### Alternativa por API

[`/v2/species/match`][tech] devolve nome, nível, situação, classificação e o tipo de correspondência: `EXACT`, `VARIANT`, `HIGHERRANK` ou `NONE`.

- **Limite:** não há taxa fixa. O GBIF pode responder 429 conforme a carga, e diz que a busca de nomes [suporta consultas rápidas][rate].
- **Velocidade medida:** cerca de 9 consultas por segundo, com 6 simultâneas. Os 191.912 nomes levariam perto de 6 horas (extrapolação).
- **Versão:** o serviço usa a edição que o GBIF escolher. Não achei parâmetro para fixá-la.
- **Uso local:** há [imagens Docker versionadas][tech] do mesmo serviço. Não testei.
- **Conferência:** de 150 nomes reconhecidos aqui, a API deu `EXACT` no nível de espécie ou abaixo em 149. De 300 não reconhecidos, em nenhum.
- **`VARIANT` não é `EXACT`.** A API aproximou 153 desses 300, como `Uranoscodon superciliosum` → `superciliosus`. Aceitar `VARIANT` como "reconhecido" mudaria a T9 e a T10.

## Parte 2. gnparser

### Ficha

| Item | Resultado |
|---|---|
| Licença | [MIT][gnl] |
| Versão atual | [v1.15.3][gnr], de 2026-12-03 |
| Uso como biblioteca | sim, [documentado][gnread] |
| CGO | não usa. A ligação com C foi [removida na v1.15.0][gnc]. Compilei com `CGO_ENABLED=0` |
| Citação | [DOI no Zenodo][gnz] |

| Versões | Go mínimo no `go.mod` |
|---|---|
| [v1.15.3][m153] | 1.27.3 |
| v1.15.1 e [v1.15.2][m152] | 1.26.0 |
| v1.11.9 a [v1.15.0][m150] | 1.25.1 |
| v1.11.5 a [v1.11.8][m118] | 1.24.1 |

- **Com Go 1.25.1 fixado**, v1.15.1 e v1.15.3 recusam a instalação. A v1.15.0 funciona e muda a linha `go` do projeto de 1.25.0 para 1.25.1. A v1.11.8 não muda essa linha.
- A máquina tem Go 1.26.2, que atende à v1.15.2. O Go 1.25 já [não recebe correções][gorel]: as versões mantidas são 1.26 e 1.27.
- **A v1.15.0 e a v1.15.3 dão o mesmo nome** em todos os textos testados, exceto 2 dos 608.174 da RAW.

### Custo no projeto

Medido numa cópia do projeto em `G:\temp`, com a v1.15.0:

- **Binário:** de 52,78 MB para 54,31 MB (+1,53 MB).
- **Módulos no `go.mod`:** 11 novos, um direto e dez indiretos. Cinco são do mesmo autor (`gnfmt`, `gnlib`, `gnuuid`, `organizer`, `tribool`); os demais são `json-iterator/go`, `modern-go/concurrent`, `modern-go/reflect2`, `x/net` e `x/text`.
- **`go.sum`:** de 78 para 138 linhas.
- **Velocidade:** 43.689 nomes por segundo com um processo e 219.405 com oito (Ryzen 9 9950X3D). Os 608.174 nomes distintos da RAW levam 2,8 s. A expressão regular no DuckDB levou 1,3 s.

Como é código Go, o gnparser não roda dentro do SQL: os nomes distintos sairiam do DuckDB e voltariam como tabela.

### Acerto no gabarito

Gabarito: 314.188 nomes de `taxon`, comparando `canonicalName` com o nome extraído de `scientificName`. A expressão regular é a da prévia de 2026-12-31.

| Medida | Expressão regular | gnparser v1.15.0 |
|---|---:|---:|
| Nome igual ao gabarito | 313.634 (99,82%) | 313.588 (99,81%) |
| Igual, sem contar `×` e a grafia `ü`/`ue` | 313.825 (99,88%) | 313.870 (99,90%) |
| ↳ Flora | 151.487 de 151.728 | 151.532 de 151.728 |
| ↳ Fauna | 162.338 de 162.460 | 162.338 de 162.460 |
| ↳ Só formas | 566 de 749 | 621 de 749 |
| Autoria igual a `scientificNameAuthorship` | 310.961 (98,97%) | 310.583 (98,85%) |

- **Erros da expressão regular:** não conhece `form.`, para em `Schult.f. var.` e toma partículas por epíteto: `Pseudovermilia fuscostriata ten Hove` vira três palavras. Os dois primeiros se corrigem na própria expressão.
- **Diferenças do gnparser:** troca `ü` por `ue` (`Lühea` → `Luehea`), inclui a forma quando há variedade e forma, e não lê `(Incertae sedis)` no meio do nome.
- **Autoria:** em nomes como `Vriesea carinata Wawra var. carinata`, a fonte guarda a autoria da espécie, e os dois devolvem vazio.

### Acerto na RAW

Não há gabarito na RAW. "Na referência" quer dizer que o nome extraído existe nos catálogos ou no COL26. É um indício, não prova. São 608.174 textos distintos: em 578.501 (95,1%) as abordagens concordam.

| Categoria | Textos | Diferem | Só a expressão regular na referência | Só o gnparser na referência |
|---|---:|---:|---:|---:|
| Com autoria | 260.752 | 3.010 | 583 | 217 |
| `var.` | 21.419 | 354 | 112 | 20 |
| `ssp.` ou `subsp.` | 5.192 | 128 | 66 | 3 |
| `f.` ou `forma` | 1.430 | 75 | 48 | 2 |
| Híbrido (`×` ou `x`) | 803 | 231 | 49 | 14 |
| `cf.` | 26.430 | 3.376 | 1.429 | 72 |
| `aff.` | 7.100 | 6.937 | 111 | 177 |
| `gr.` ou `grupo` | 377 | 312 | 61 | 11 |
| `?` | 569 | 236 | 7 | 92 |
| Codificação corrompida | 115 | 3 | 0 | 1 |
| Família antes do nome | 9.122 | 8.944 | 1.873 | 583 |
| Tudo em maiúsculas | 179 | 179 | 155 | 0 |
| Inicial minúscula | 4.402 | 4.402 | 1.975 | 0 |
| Uma só palavra | 21.493 | 16 | 2 | 1 |
| `sp.` ou `spp.` | 16.332 | 618 | 77 | 24 |
| Texto de ausência | 21 | 21 | 0 | 0 |

As categorias se sobrepõem. Quando as duas respostas estão na referência, a diferença costuma ser de nível: em `aff.`, o gnparser devolve só o gênero, e a expressão regular, a espécie citada.

| Texto na RAW | Expressão regular | gnparser |
|---|---|---|
| `Pipridae Chiroxiphia caudata` | `chiroxiphia caudata` | `Pipridae`, resto não lido |
| `POACEAE` | `poaceae` | não lê |
| `carbo` | `carbo` | não lê |
| `Rhinella gr. granulosa` | `rhinella granulosa`, com marca de incerteza | `Rhinella`, resto não lido |
| `Lathyrus cf. linearifolius` | `lathyrus linearifolius`, com marca | `Lathyrus linearifolius`, com a marca `COMPARISON` |
| `Rhinella crucifer x ornata` | `rhinella crucifer ornata` (errado) | `Rhinella crucifer × Rhinella ornata`, fórmula de híbrido |
| `Chryso-Hypnum diminutivum` | não lê | `Chryso-Hypnum diminutivum` |
| `Dendrobates spec Hoogmoed, 1969` | `dendrobates spec` (errado) | `Dendrobates` |
| `Galactia neesii Infr. australis` | `galactia neesii` | `Galactia neesii australis` |
| `Nada consta` | vazio, pela lista de ausência | `Nada consta`, como espécie de qualidade 1 |
| `Indeterminada` | vazio, pela lista de ausência | `Indeterminada`, como gênero |

- **O gnparser não sabe o que não é nome.** `Nada consta` recebe a melhor nota de qualidade. A lista de ausência da T1 é necessária nos dois casos.
- **Codificação corrompida:** afeta quase sempre a autoria, e o nome sai certo em 112 dos 115 textos. Nenhuma das abordagens conserta a autoria.
- **Termos de incerteza:** dos 34.487 textos que a expressão regular marca, o gnparser não marca 4.351, sobretudo com `gr.`, `grupo` e `?`.
- **Limpar antes de usar o gnparser** aproxima os resultados: a concordância sobe de 578.501 para 590.478 textos.

**Conferência pelos campos.** Em 514.898 combinações com `genus` e `specificEpithet` preenchidos, sem termo de incerteza, os dois primeiros elementos do nome coincidem com os campos em:

| Abordagem | Combinações | % |
|---|---:|---:|
| Expressão regular | 464.224 | 90,2 |
| gnparser | 459.119 | 89,2 |
| Limpeza e depois gnparser | 463.973 | 90,1 |

A parte que falta inclui divergência real entre os campos (regra T11), não só erro de leitura.

**Efeito na T10.** Sem contar nomes incertos, trocar a expressão regular por limpeza e gnparser faz 5.190 registros passarem a ter nome na referência. Outros 20.445 deixam de ter; 14.119 deles são `Incertae sedis`.

## Limites

- **Comparação exata.** "Reconhecido" significa grafia igual após a normalização. Não mede se a identificação está certa.
- **O reconhecimento não usou reino nem família.** Os conflitos de reino foram só contados.
- **Regras T1 e T2 só em parte.** Usei a limpeza da prévia, não a versão final. Parte dos 224.737 e dos 125.687 registros pode ser corrigida ou virar vazio antes da T10. Não são a contagem final de rejeitados.
- **Nível acima de gênero:** "nos catálogos" considera as colunas de `genus` a `kingdom` da tabela `taxon`. Ela só guarda espécies e níveis abaixo.
- **T9:** a busca aproximada segue o método da medição da RAW e pode não achar nomes com erro no gênero e no epíteto.
- **Gabarito:** `canonicalName` repete os campos da fonte, com os erros dela. Os nomes de `taxon` são mais limpos que os da RAW.
- **Expressão regular ajustada a esta base.** Ela foi escrita olhando a RAW, o que a favorece na comparação.
- **Não verificado:** prazo de guarda das edições do COL no ChecklistBank; páginas do catalogueoflife.org e as notas de versão do GBIF.org, que respondem 403 a acesso automático; imagens Docker do GBIF.
- **Arquivos de trabalho:** `G:\temp\lista-gbif-gnparser`, com os zips, os scripts e os bancos.

[blog]: https://data-blog.gbif.org/post/catalogue-of-life-taxonomic-backbone/
[tech]: https://techdocs.gbif.org/en/data-processing/taxonomy-interpretation
[rate]: https://techdocs.gbif.org/en/openapi/
[meta]: https://api.gbif.org/v2/species/match/metadata?checklistKey=7ddf754f-d193-4cc9-b351-99906754a03b
[clb]: https://api.checklistbank.org/dataset/317069
[c26d]: https://api.checklistbank.org/dataset/317069/export.zip?extended=false&format=DWCA
[c26c]: https://download.checklistbank.org/job/9b/9b06b0ba-9b47-4e3e-b13c-10312f7a9cc4.zip
[c26p]: https://api.checklistbank.org/dataset/317069/export.zip?extended=false&format=ColDP
[c26e]: https://api.checklistbank.org/dataset/317069/export.zip?extended=true&format=DWCA
[c10]: https://api.checklistbank.org/dataset/316691/export.zip?extended=false&format=ColDP
[base]: https://api.checklistbank.org/dataset/317052/export.zip?extended=false&format=ColDP
[bbs]: https://hosted-datasets.gbif.org/datasets/backbone/2023-08-28/simple.txt.gz
[bbz]: https://hosted-datasets.gbif.org/datasets/backbone/2023-08-28/backbone.zip
[regcol]: https://api.gbif.org/v1/dataset/7ddf754f-d193-4cc9-b351-99906754a03b
[regbb]: https://api.gbif.org/v1/dataset/d7dddbf4-2cf0-4f39-9b2a-bb099caae36c
[exp]: https://github.com/CatalogueOfLife/backend/blob/master/webservice/src/main/java/life/catalogue/resources/dataset/DatasetExportResource.java
[old]: https://api.checklistbank.org/dataset/308651
[gnl]: https://github.com/gnames/gnparser/blob/v1.15.3/LICENSE
[gnr]: https://github.com/gnames/gnparser/releases/tag/v1.15.3
[gnread]: https://github.com/gnames/gnparser/blob/v1.15.3/README.md#use-as-a-library-in-go
[gnc]: https://github.com/gnames/gnparser/blob/v1.15.3/CHANGELOG.md
[gnz]: https://doi.org/10.5281/zenodo.18248840
[m153]: https://github.com/gnames/gnparser/blob/v1.15.3/go.mod
[m152]: https://github.com/gnames/gnparser/blob/v1.15.2/go.mod
[m150]: https://github.com/gnames/gnparser/blob/v1.15.0/go.mod
[m118]: https://github.com/gnames/gnparser/blob/v1.11.8/go.mod
[gorel]: https://go.dev/doc/devel/release
