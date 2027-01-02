---
type: Index
title: "Limpeza e qualificação das ocorrências"
description: "Índice da especificação das rotinas de limpeza pós-ingestão: processo, glossário e pesquisas."
status: stable
---

# Limpeza e qualificação das ocorrências

Especificação, aprovada pelo responsável em 2027-01-01, das rotinas que vão testar, corrigir e classificar as ocorrências depois da carga. Nada foi implementado no programa. Uma prévia da base limpa, feita com código descartável, aparece no [dashboard](https://web.dalc.in/BiodiversidadeDB/); o que ela revelou está em [Próximos passos](../docs/proximosPassos.md#prévia-da-base-limpa). As decisões ficam nos tickets do [mapa do processo](https://github.com/edalcin/BiodiversidadeDB/issues/137).

**Em revisão desde 2027-01-02:** os resultados passam a sair do repositório, pelo GitHub Pages ([ADR 0008](../docs/adr/0008-resultados-no-github-pages.md)). O que estes documentos dizem sobre publicar no servidor web e sobre `WEB_DIR` vale até a decisão do [ticket 192](https://github.com/edalcin/BiodiversidadeDB/issues/192).

- [Processo](./processo.md) - Diagramas do fluxo, onde fica cada teste, o destino de cada registro, as regras das rotinas Taxonomy, Space e Time, as coletas numeradas, o seu identificador, a propagação entre duplicatas, os testes da consolidação, os níveis de qualidade, as bases geradas, a curadoria dos rejeitados, o relatório de rodada, o relatório para o curador, o relatório para o catálogo, a validação das regras e os comandos.
- [Verificação de evidências](./evidencias.md) - Especificação, aprovada pelo responsável em 2027-01-02, da etapa que confere se as ocorrências comprovam o que a Flora e a Fauna declaram: regras, exemplos resolvidos, dados gerados, página e comando.
- [Decisões da rotina Taxonomy](./decisoes-taxonomy.md) - Evidência, alternativas recusadas, motivo e consequências de cada decisão.
- [Decisões sobre o nome reconhecido](./decisoes-nome-reconhecido.md) - O mesmo, para o que conta como nome reconhecido pelo Catalogue of Life e as variantes de grafia aceitas.
- [Decisões sobre a separação entre nome e autoria](./decisoes-nome-autoria.md) - O mesmo, para a leitura do nome, a fórmula de híbrido e o destino da autoria.
- [Decisões da rotina Space](./decisoes-space.md) - O mesmo, para as regras de local e coordenada.
- [Decisões da rotina Time](./decisoes-time.md) - O mesmo, para as regras de data.
- [Decisões sobre as coletas numeradas](./decisoes-coletas-numeradas.md) - O mesmo, para o reconhecimento das duplicatas de herbário.
- [Decisões sobre o identificador da coleta numerada](./decisoes-identificador.md) - O mesmo, para o campo `gatheringID`.
- [Decisões sobre a propagação entre duplicatas](./decisoes-propagacao.md) - O mesmo, para o que uma duplicata completa ou corrige em outra.
- [Decisões sobre os testes da consolidação](./decisoes-consolidacao.md) - O mesmo, para redundância, cópias, organismo terrestre no mar e ponto discrepante.
- [Decisões sobre as bases geradas](./decisoes-bases.md) - O mesmo, para o que cada comando grava, como a RAW é identificada e o que acontece ao repetir um comando.
- [Decisões sobre os níveis de qualidade](./decisoes-niveis.md) - O mesmo, para os níveis de nome, local e data e para as marcas do que falta.
- [Decisões sobre a curadoria dos rejeitados](./decisoes-curadoria.md) - O mesmo, para os casos que os especialistas revisam.
- [Decisões sobre o relatório de rodada](./decisoes-relatorio.md) - O mesmo, para o formato, o local, o histórico e os números do relatório de cada comando.
- [Decisões sobre o relatório para o curador](./decisoes-relatorio-curador.md) - O mesmo, para o relatório opcional de cada coleção.
- [Decisões sobre o relatório para o catálogo](./decisoes-relatorio-catalogo.md) - O mesmo, para o relatório opcional que compara a Flora e Funga e o Catálogo da Fauna com o Catalogue of Life.
- [Decisões sobre as listas de equivalências](./decisoes-listas.md) - O mesmo, para como as grafias são reunidas, revisadas e usadas.
- [Decisões sobre os dados de referência](./decisoes-dados-de-referencia.md) - O mesmo, para onde ficam a lista de nomes e os dados geográficos, e como a versão é fixada e registrada.
- [Decisões sobre a validação das regras](./decisoes-validacao.md) - O mesmo, para os casos de teste, a amostra conferida pelo responsável e a parada da rodada.
- [Decisões sobre comandos e configuração](./decisoes-comandos.md) - O mesmo, para o programa, os subcomandos, os caminhos, a simulação e os códigos de saída.
- [Decisões sobre a ligação entre ocorrência e espécie](./decisoes-ligacao.md) - O mesmo, para quando uma ocorrência conta para uma espécie na [verificação de evidências](./evidencias.md).
- [Decisões sobre o que vale como evidência](./decisoes-evidencia.md) - O mesmo, para que ocorrência comprova um atributo declarado e o que é só indício.
- [Decisões sobre os atributos verificáveis](./decisoes-atributos.md) - O mesmo, para quais atributos da Flora e da Fauna as ocorrências podem comprovar e o que o relatório mostra de cada um.
- [Decisões sobre UF e bioma](./decisoes-uf-bioma.md) - O mesmo, para como se decide que uma ocorrência está na UF ou no bioma declarado.
- [Decisões sobre a ocorrência fora do declarado](./decisoes-fora-do-declarado.md) - O mesmo, para a coleta em UF ou bioma que o catálogo não declara e para espécies sem distribuição declarada.
- [Decisões sobre o relatório de evidências por espécie](./decisoes-relatorio-evidencias.md) - O mesmo, para a página em que as equipes dos catálogos veem a verificação de cada espécie.
- [Decisões sobre os dados e o comando da verificação de evidências](./decisoes-dados-evidencias.md) - O mesmo, para a base gerada, o comando `evidencias`, a publicação e as rodadas anteriores.
- [Glossário](./CONTEXT.md) - Base RAW, rotina de limpeza, coleta numerada, duplicata de herbário, registro incompleto, registro rejeitado e registro fora de escopo.
- [ADR 0001: rastro das alterações em dois níveis](./adr/0001-rastro-em-dois-niveis.md) - Correções por ocorrência, padronizações em resumo.
- [ADR 0002: GBIF só como diagnóstico dos nomes](./adr/0002-gbif-so-como-diagnostico.md) - Os catálogos nacionais definem o nome aceito ou válido.

## Pesquisas

- [Problemas da base RAW por dimensão](./pesquisa/medicao-da-raw.md) - Quantos registros têm cada problema, com exemplos reais.
- [Testes do bdc e do CoordinateCleaner](./pesquisa/testes-bdc-coordinatecleaner.md) - Regra, limiar e efeito de cada teste.
- [Critérios do IBGE e estrutura de Veiga 2017](./pesquisa/criterios-ibge-e-veiga.md) - O que o IBGE exige em 2022 e 2025.
- [Dados geográficos de referência](./pesquisa/dados-geograficos-de-referencia.md) - Limites, sedes municipais e a extensão `spatial`.
- [Licenças dos dados geográficos](./pesquisa/licencas-dos-dados-geograficos.md) - Licença, tamanho e crédito de cada fonte da rotina Space, com o grau de certeza.
- [Lista de nomes do GBIF e gnparser](./pesquisa/lista-gbif-e-gnparser.md) - Arquivos, versões e licença da lista do GBIF, quantos registros ela reconhece e o acerto do gnparser.
- [Métodos de reconhecimento de duplicatas de herbário](./pesquisa/duplicatas-de-herbario.md) - Como plantR, GBIF, BeeBDC, ParseGBIF e Nicolson 2018 agrupam as duplicatas e propagam dados.
- [Coletas numeradas na base RAW](./pesquisa/medicao-das-coletas-numeradas.md) - Quantas coletas têm duplicatas, a segurança de cada chave, homônimos, exsicatas repetidas e o que pode ser propagado.
- [Evidências nas ocorrências para os atributos declarados](./pesquisa/medicao-das-evidencias.md) - Quantas declarações da Flora e da Fauna têm ocorrência que as comprove, por UF, bioma e texto de etiqueta, e quantos testemunhos citados estão na base.

Os PDFs das fontes estão em [`referencias/`](../referencias/). São documentos de acesso livre; o crédito é dos seus autores.
