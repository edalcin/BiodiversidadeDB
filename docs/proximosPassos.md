---
type: Status Report
title: "Próximos passos"
description: "Estado atual do projeto e o que falta fazer. Ponto de partida de cada nova sessão."
tags: [status, proximos-passos, divulgacao, gt-repositorios]
status: stable
generated: { by: claude-code/fable-5-2, at: 2026-11-14T00:00:00Z }
---

# Próximos passos

Atualizado em 2027-01-02.

## Edição anual dos relatórios

**Em planejamento desde 2027-01-02**, no [mapa da edição 2026](https://github.com/edalcin/BiodiversidadeDB/issues/182). O repositório vai mostrar os resultados sozinho, sem servidor web: uma edição por ano, com páginas e um PDF, e comparativo entre os anos. A primeira é a análise dos dados até 2026.

- **Números:** só os do programa definitivo. A edição espera a implementação da limpeza e da verificação de evidências; a prévia serve apenas para protótipos, que não são publicados.
- **Decidido em 2027-01-02:** [onde e com que ferramentas publicar](./adr/0008-resultados-no-github-pages.md). GitHub Pages pela pasta `docs/`, PDF com Pandoc e Typst, páginas de leitura do mesmo Markdown. O Pages ainda não foi ativado.
- **Decidido em 2027-01-02:** [relatórios da edição e estrutura do PDF](./edicao-anual.md). Cinco relatórios, cada um com resumo executivo de uma página, e cinco anexos. O capítulo 5 explica a reunião das coletas pelo `gatheringID`, com estatísticas.
- **DOI, decidido em 2027-01-02:** com a edição 2026 finalizada e publicada, o responsável cria uma Release, e o Zenodo gera o DOI. Antes, falta definir os autores e os arquivos do registro ([detalhe](./edicao-anual.md#doi)).
- **A especificar:** as contagens do relatório de lacunas e do relatório estatístico do `gatheringID`.
- **Pesquisas prontas:** [onde publicar](https://github.com/edalcin/BiodiversidadeDB/issues/183), [relatórios do IBGE](https://github.com/edalcin/BiodiversidadeDB/issues/184) e [ferramentas](https://github.com/edalcin/BiodiversidadeDB/issues/185).
- **Falta decidir:** [autoria, licença, citação e DOI](https://github.com/edalcin/BiodiversidadeDB/issues/186); [diferenças em relação ao IBGE](https://github.com/edalcin/BiodiversidadeDB/issues/189); [anexos](https://github.com/edalcin/BiodiversidadeDB/issues/190); [comparativo entre anos](https://github.com/edalcin/BiodiversidadeDB/issues/191); e [o que muda nas decisões que dependem do servidor web](https://github.com/edalcin/BiodiversidadeDB/issues/192). Depois vêm os protótipos das [páginas](https://github.com/edalcin/BiodiversidadeDB/issues/193) e do [PDF](https://github.com/edalcin/BiodiversidadeDB/issues/194).

Até a revisão dessas decisões, as páginas atuais continuam no servidor web.

**Como continuar:** no Claude Code, `/wayfinder 182`. O próximo ticket recomendado é o dos [anexos](https://github.com/edalcin/BiodiversidadeDB/issues/190), o único que ainda bloqueia o protótipo do PDF.

**Arquivos locais a manter:** `G:\temp\pesquisa-185` (3,9 GB) tem o Typst portátil, os filtros e o modelo de teste, que servem ao protótipo do PDF. `G:\temp\prototipo-evidencias` e `G:\temp\evidencias` servem ao protótipo das páginas.

**Dois esforços em paralelo:** o mapa da edição define a apresentação. A implementação do `dataclean`, que gera os números definitivos, ainda não tem tickets.

## Limpeza e qualificação das ocorrências

**Especificação aprovada em 2027-01-01**, na pasta [`dataClean/`](../dataClean/index.md). Nada foi implementado. O [mapa do processo](https://github.com/edalcin/BiodiversidadeDB/issues/137) está fechado, com um ticket por decisão. O fluxo, o catálogo das 84 regras, o contrato das bases e as fontes estão em [`processo.md`](../dataClean/processo.md).

**Próximo esforço: implementar o programa `dataclean`.** Fica para ele: medir o efeito das regras, o tempo e o disco; montar as listas de equivalências; escrever o manifesto dos dados de referência e os casos de teste; e conferir as amostras, a começar pela S16 ([validação](../dataClean/processo.md#como-as-regras-são-validadas)).

**Licenças ainda sem confirmação:** só a malha municipal (CC BY 4.0) e o Natural Earth (domínio público) têm licença declarada. Para BC250, Sistema Costeiro-Marinho, Áreas Urbanizadas e GRSciColl, nada foi encontrado. Só o IBGE e o GBIF podem confirmar, e ninguém foi consultado. Nenhum desses dados entra no repositório ([decisão](../dataClean/decisoes-dados-de-referencia.md)), então a falta de resposta não impede a especificação.

**Acréscimo de 2026-12-30:** reconhecer as [duplicatas de herbário](../dataClean/processo.md#coletas-numeradas-e-duplicatas-de-herbário) da mesma coleta, dar a elas um identificador comum, sem alterar o `occurrenceID`, e propagar atributos entre elas. A [pesquisa de métodos](../dataClean/pesquisa/duplicatas-de-herbario.md) e a [medição na RAW](../dataClean/pesquisa/medicao-das-coletas-numeradas.md) estão prontas: 1,27 milhão de coletas têm amostras em dois ou mais herbários. As [regras de reconhecimento](../dataClean/decisoes-coletas-numeradas.md) e as de [propagação](../dataClean/decisoes-propagacao.md) foram decididas em 2026-12-31, assim como o [identificador](../dataClean/decisoes-identificador.md), que fica no campo `gatheringID`. O projeto [coletoresFlora](https://github.com/edalcin/coletoresFlora) será retomado pelo responsável para tentar melhorar a identificação do coletor; por enquanto, nada é integrado.

**Acréscimo de 2026-12-31:** um comando separado e opcional vai gerar um relatório para o curador de cada coleção brasileira, com o que deveria ser corrigido na fonte ([definição](../dataClean/processo.md#o-relatório-para-o-curador)).

**Acréscimo de 2027-01-01:** outro comando opcional vai comparar os nomes com o Catalogue of Life e gerar um relatório para a equipe da Flora e Funga e outro para a do Catálogo da Fauna ([definição](../dataClean/processo.md#o-relatório-para-o-catálogo)).

O projeto trata os dados como estão publicados, e as regras não dependem de resposta das coleções. Os problemas de publicação de cada herbário entram no [relatório de rodada](../dataClean/processo.md#o-relatório-de-rodada), definido em 2026-12-31: uma página no servidor web para os quatro comandos, com todas as rodadas guardadas para comparação. Nenhuma decisão do responsável está pendente fora dos tickets. As datas de 2 dígitos do `inpa_herbario` serão preenchidas pelo corte 00 a 14 = 20xx e 15 a 99 = 19xx ([decisão](../dataClean/decisoes-time.md#7-ano-de-2-dígitos)).

### Prévia da base limpa

Em 2026-12-31, as regras já decididas foram aplicadas à carga de 2026-12-29, com código descartável, fora do repositório. O resultado está no [dashboard](https://web.dalc.in/BiodiversidadeDB/).

| | Registros |
|---|---:|
| Base limpa | 13.885.506 |
| Rejeitados | 1.553.217 |
| **Base RAW** | **15.438.723** |

Nenhum registro se perdeu nem ficou nas duas bases, e a RAW não foi alterada. Limites: sem a lista do GBIF, 1.025.057 registros ficaram com o nome não conferido; as listas de equivalências são provisórias, e a separação entre nome e autoria é aproximada.

O que a prévia mostrou, e o que foi decidido em 2027-01-01 ([decisões](../dataClean/decisoes-validacao.md)):

- **S16, coordenada muito frequente:** aparece em 775.900 rejeições, metade do total, e é o único motivo em 768.865. Destas, 722.854 estão em área urbana. A regra foi mantida e será a primeira a ter a amostra conferida pelo responsável.
- **Caso de teste Forzza 2843:** uma data trocada de K impediu a correção das datas de CEPEC e MO. A regra mudou: data isolada não serve de fonte nem bloqueia as outras. O [exemplo](../dataClean/processo.md#caso-de-teste-forzza-2843) foi corrigido, mas a prévia não foi refeita.
- **S9, coordenada inválida:** 12 registros com latitude acima de 90° passaram, por falha da prévia. É caso de teste obrigatório na implementação.

### Depois deste processo: curadoria por especialistas

A especificação vai até a constatação e a organização dos problemas. As ações de curadoria não fazem parte dela (decisão de 2026-12-31). A base de rejeitados já sai organizada em [casos](../dataClean/processo.md#curadoria-dos-rejeitados), pronta para esse trabalho.

Falta definir, em outro esforço, como os especialistas registram as decisões e como elas voltam para a base. O que já foi conversado e o que ficou em aberto estão no [ticket fechado](https://github.com/edalcin/BiodiversidadeDB/issues/159).

## Verificação de evidências das bases taxonômicas

Última etapa de qualidade, **especificada e aprovada em 2027-01-02, ainda não implementada**: a [especificação](../dataClean/evidencias.md) reúne regras, exemplos, dados gerados, página e comando. O objetivo é conferir se cada atributo que a Flora e Funga e o Catálogo da Fauna declaram para uma espécie tem ao menos uma ocorrência que o comprove, com relatório de inconsistências por espécie. As decisões ficaram no [mapa da verificação](https://github.com/edalcin/BiodiversidadeDB/issues/168), com 11 tickets, todos fechados.

**Decidido em 2027-01-02:** [como a ocorrência é ligada à espécie](../dataClean/decisoes-ligacao.md). A unidade é a espécie com nome aceito (Flora) ou válido (Fauna), com as infraespécies reunidas. Identificação incerta e nome ambíguo entre espécies são só indício.

**Medido em 2027-01-02:** [quanto as ocorrências comprovam](../dataClean/pesquisa/medicao-das-evidencias.md). Com as regras decididas depois, são 85% das declarações de UF da Flora, 30% das da Fauna e 89% das de bioma da Flora.

**Decidido em 2027-01-02:** [o que vale como evidência](../dataClean/decisoes-evidencia.md). Uma coleta da base limpa basta. Rejeitado, cultivado de espécie não exótica e testemunho citado sem ocorrência na UF são só indício.

**Decidido em 2027-01-02:** [quais atributos são verificáveis](../dataClean/decisoes-atributos.md). UF, bioma e presença no Brasil geram inconsistência. Forma de vida, hábitat, vegetação, endemismo e testemunhos só mostram o que foi achado. Origem, outros países e nomes populares não são conferidos.

**Decidido em 2027-01-02:** [em que UF e bioma está cada ocorrência](../dataClean/decisoes-uf-bioma.md). Vale a UF do campo limpo e o mapa de biomas do IBGE de 2019, com margem de 0,1 grau. Sem coordenada, vale o município inteiro em um só bioma. **Pendente:** verificar a licença do mapa de biomas.

**Decidido em 2027-01-02:** [como mostrar a ocorrência fora do declarado](../dataClean/decisoes-fora-do-declarado.md). Aparece sem mínimo de coletas e sem causa provável. Espécies sem UF ou bioma declarado formam um grupo próprio.

**Decidido em 2027-01-02:** [o relatório de evidências por espécie](../dataClean/decisoes-relatorio-evidencias.md). Lista de espécies com filtros, aberta pelos casos fora do declarado com mais coletas, e ficha com o mapa dos estados. O protótipo está só em `G:\temp\prototipo-evidencias`.

**Decidido em 2027-01-02:** [os dados e o comando da verificação](../dataClean/decisoes-dados-evidencias.md). `dataclean evidencias`, opcional, lê a base limpa e a de rejeitados, grava `biodiversidade.evidence.duckdb` e publica a página.

**Antes de implementar:**

- implementar a limpeza, porque a verificação lê as bases geradas por `consolidar`;
- verificar a licença do mapa de biomas do IBGE de 2019, para incluí-lo no manifesto;
- revisar a lista de palavras de cultivo, forma de vida, hábitat e vegetação.

**Ainda sem decisão:** como as equipes da Flora e da Fauna recebem o relatório, como explicar a baixa cobertura da Fauna e como mostrar caso a caso o que mudou entre rodadas.

**Leitura da Flora corrigida no código em 2027-01-01, banco atual ainda não atualizado** ([ticket](https://github.com/edalcin/BiodiversidadeDB/issues/169)). A carga quebrava nas vírgulas o JSON com forma de vida, hábitat e vegetação. Os valores corretos estão em uma cópia das tabelas de táxon, em `G:\temp\perfil-flora\taxon-corrigido.duckdb`. O banco recebe a correção quando a Flora for carregada em uma versão diferente da 393.434: com a mesma versão, a carga ignora a fonte. A leitura do arquivo publicado ainda não foi testada, porque o IPT do JBRJ estava fora do ar.

A pesquisa [Levantar o que cada atributo declarado significa e como outros projetos o conferem](https://github.com/edalcin/BiodiversidadeDB/issues/170) foi iniciada na abertura do mapa.

## Páginas de visualização

**Em transição** para o GitHub Pages ([ADR 0008](./adr/0008-resultados-no-github-pages.md)). Por enquanto, as páginas ficam só no servidor web, em <https://web.dalc.in/BiodiversidadeDB/>. O repositório não guarda páginas nem geradores (decisão de 2026-12-31; a pasta `dataVis/` foi removida e segue no histórico do git).

- `index.html`: dashboard da base limpa, com dados, estatísticas e mapas. Mostra uma **prévia**, gerada em 2026-12-31 com código descartável, fora do repositório. Os números mudam na versão final.
- `resumo.html`: resumo da base original, com a carga de 2026-12-29.

Falta definir como atualizar os dados das duas páginas depois de cada carga: hoje nenhum programa versionado faz isso.

Achado ao montar o resumo: 2.467.481 registros têm `year`, mas não `eventDate`. A maior parte traz datas sem zero à esquerda, como `1977-5-11`, que a carga não converte. A página usa `year` nesses casos. Foi decidido que a rotina Time preenche `eventDate` e que a carga não muda ([decisão](../dataClean/decisoes-time.md#1-onde-tratar-as-datas-que-a-ingestão-não-converte)). Desses registros, 2.304.761 têm ano, mês e dia válidos.

## Primeira carga completa

Concluída e conferida em 2026-12-29: 15.438.723 ocorrências (3.288.328 de 1.516 coleções estrangeiras) e 314.188 táxons. Pendente:

- Quatro fontes não baixam por problema no servidor: `lapcol_refauna1` e `lablep_ec` (503), `dactylomys_lama_esalq_usp` e `geographical_distribution_phlebotomine_vectors_sp_2011` (404).
- Nove fontes publicam arquivos vazios.
- Seis fontes têm registros com `occurrenceID` igual ao de outra e ficam sem parte deles, ou sem nenhum: `mnrj_arachnidakury`, `uel_fuel_algae_01`, `mammaliaumida`, `arachnida_ordens_menores_do_museu_nacional`, `lissamphibia` e `reptiliaufmt`. Parecem coleções publicadas duas vezes; falta confirmar.
- Limites dos dados de origem: 26.830 coordenadas impossíveis (marcadas) e 609.250 registros sem `scientificName`.

## Versão e metadados dos arquivos

A tabela `dataset` guarda a versão (`dwcaVersion`) e os metadados EML de cada conjunto de dados. O banco atual foi preenchido em 2026-12-29 sem nova carga: 2.163 linhas, das quais 645 de fontes IPT, todas com versão, e 1.518 de coleções estrangeiras, 639 com versão. As demais não têm versão informada pelo GBIF.

## Apresentação ao GT Repositórios (2026-11-26)

A apresentação está implementada e publicada em <https://web.dalc.in/202622gtRepositorios/> (`VERSAO` `2026-11-15c`). Documentos e código em [`docs/divulgacao/202622gtRepositorios/`](./divulgacao/202622gtRepositorios/index.md).

**Falta:** revisão do autor (falas, frase final, números do auge) e ensaio com cronômetro.

### Como conduzir

| Tecla | Ação |
|---|---|
| `→`, `Espaço`, `PageDown`, `Enter` | Próximo passo |
| `←`, `PageUp` | Passo anterior |
| `H`, `Esc` | Abre e fecha a trilha, com o caminhante na parada atual |
| `1` a `6` | Vai para a parada |
| `T` | Tema claro ou escuro |
| `F` | Tela cheia |

A URL guarda o ponto da apresentação (`#/4/7` = parada 4, passo 8). Recarregar a página volta ao mesmo ponto. Um clique em uma placa, cartão, bloco ou pergunta abre esse item.

### Passos por tela

| Tela | Título | Tempo | Passos | Segundos por passo |
|---|---|---|---|---|
| Hub | A trilha (abertura) | 1:00 | 1 | 60 |
| 1 | A semente: DWC2JSON | 2:30 | 7 | 21 |
| 2 | Base de Dados Integrada + interface de acesso | 2:30 | 7 | 21 |
| 3 | Fontes temáticas | 2:00 | 6 | 20 |
| 4 | O mirante: ChatBB (auge da fase 1) | 5:00 | 19 | 16 |
| 5 | A virada: simplicidade e dados locais | 2:30 | 4 | 37 |
| 6 | A clareira: ingestão hoje | 3:00 | 10 | 18 |
| Fecho | Próximas estações (volta ao hub) | 1:30 | 4 | 22 |

Total: 58 passos em 20 minutos. A parada 1 tem duas interações: a trilha alarga (passos 1 a 3) e a ficha de espécie em JSON (passos 4 a 6: agregação, ocorrências na ficha, atributos temáticos). A parada 5 termina com um passo sobre a migração para desenvolvimento 100% por IA e as skills de biodiversidade. O mirante tem quatro seções: a base no auge (1 passo), como funcionava (4), o prompt (9: 7 blocos, o grafo do bloco 6 e as 3 lições) e as perguntas (5: a lista e os 4 destaques). As seções "como funcionava" (11 s por passo) e "o prompt" (13 s por passo) são as mais densas: ensaiar primeiro. A parada 1 ficou com o mesmo tempo e mais 3 passos: ensaiar também.

### Como publicar uma mudança

1. Editar em `docs/divulgacao/202622gtRepositorios/site/`. O conteúdo de tela está todo em `dados.js`. Nunca editar no web root.
2. Trocar `VERSAO` (`2026-11-15c`) em `sw.js`, `index.html`, `app.js`, `trilha.js` e `paradas.js`.
3. Rodar `node docs/divulgacao/202622gtRepositorios/verificar-dados.js`.
4. Copiar o conteúdo de `site/` para `S:/appsdata/web.dalc.in/202622gtRepositorios/`.

### Pontos que o autor deve conhecer

- **Números no auge:** contagem do dashboard de 2025-08-21: **196.314** espécies (nomes aceitos) e **8.984.456** registros de ocorrência. O README v5.0 declara "cerca de 12 milhões"; o repositório não explica a diferença. Se houver contagem melhor, trocar `auge` em `dados.js`.
- **Respostas do ChatBB:** a tela mostra só as 14 perguntas e as coleções que cada uma cruza, com o rótulo "Caminho previsto pelas regras do prompt".
- **Faixa de selos (rodapé):** mostra quais das 5 fontes a base integrava na época da tela. No hub de abertura, todos ficam apagados (decisão do roteiro, seção 4); o autor viu e aprovou em 2026-11-14.
- **Cloudflare Web Analytics:** o Cloudflare injeta `static.cloudflareinsights.com/beacon.min.js` no HTML. Na verificação, a requisição desse script falhou; causa provável: a CSP da página (`script-src 'self'`). É a única requisição externa, e ela não carrega. Para eliminar a tentativa, desligar o Web Analytics do domínio no painel do Cloudflare.
- **Service worker:** a página (HTML) vai à rede primeiro e usa o cache só sem rede. O plano pedia cache-first para tudo; com cache-first no HTML, uma publicação nova ficava presa atrás do `index.html` antigo.
- **Sem rede na reunião:** abrir a URL uma vez com rede, antes. Depois a página abre do cache.

### Pendências do autor (nenhuma bloqueia)

1. URL do repositório no fecho: está `github.com/edalcin/BiodiversidadeDB`, o mesmo do README desde 2026-12-29.
2. Rever as falas (ficam no roteiro, fora da página) e a frase final ("Integrar é o que gera informação. Hospedar não é.").
3. Ensaio com cronômetro.
4. `git push` dos commits locais. O link do `<noscript>` para o roteiro no GitHub só funciona depois do push.

## Pendências do projeto (fora da apresentação)

- **Fontes atualizadas antes de cada ingestão** (2026-12-29, [ADR 0006](./adr/0006-atualizacao-de-fontes-antes-da-ingestao.md)): o CSV passou de 785 para 649 fontes, só com coleções de `PRESERVED_SPECIMEN`, e ganhou a coluna `url_gbif`. Pendente:
  - 235 linhas saíram do CSV. O banco atual já não tem registros delas. Em outros bancos, retirar uma fonte do CSV não apaga o que já foi gravado.
  - Dois herbários saíram porque declaram outro `basisOfRecord`: RSPF (`FossilSpecimen`) e `mnrj_herbarior`, do Museu Nacional (`MaterialSample`). Parece erro de publicação; voltam sozinhos se o publicador corrigir.
  - O REFLORA passou a ser sempre ignorado. O material estrangeiro agora vem do GBIF.
- **Coleções estrangeiras via GBIF** (2026-12-29, [ADR 0007](./adr/0007-colecoes-estrangeiras-via-download-do-gbif.md)): implementado e testado com downloads públicos de até 64.590 registros. Login e pedido validados; o arquivo tem 3.292.899 registros, conferidos na primeira carga completa.
- **Gravação em massa** (2026-12-29): os lotes passam por uma tabela temporária carregada com o Appender do DuckDB, 16 a 21 vezes mais rápido que o `INSERT` anterior. Bancos criados antes desta data devem ser recriados, porque o `taxonID` passou a ter prefixo `P` (flora) ou `A` (fauna).
- **Fontes temáticas não migradas para o DuckDB:** espécies ameaçadas (CNCFlora, MMA), espécies invasoras (Instituto Hórus) e Unidades de Conservação (CNUC). Previstas para as próximas versões.
- **Ocorrências sem Harmonização de localidade:** `stateProvince` com 7.729 grafias e `country` com 955 (`reports/occurrence_unique_values.md`, 2026-09-17).
- **Seleção de herbários duplicados** (JABOT > REFLORA > speciesLink): a atualização de fontes resolve só os casos de tag igual, com JABOT antes de speciesLink. O mesmo herbário com tags diferentes ainda entra duas vezes.
