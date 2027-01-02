---
type: Specification
title: "Edição anual dos relatórios"
description: "Conteúdo da edição anual: leitores, relatórios, estrutura do PDF, resumo executivo, capítulo do gatheringID e história do projeto."
tags: [edicao-anual, relatorios, pdf, publicacao, gatheringid]
status: draft
---

# Edição anual dos relatórios

O projeto publica uma edição por ano, com páginas e um PDF. A primeira, a edição 2026, analisa os dados até 2026. Onde e com que ferramentas está na [ADR 0008](./adr/0008-resultados-no-github-pages.md). Este documento diz **o que** ela contém e recebe as decisões do [mapa da edição 2026](https://github.com/edalcin/BiodiversidadeDB/issues/182). Os termos estão no [glossário](../CONTEXT.md).

**Situação em 2027-01-02:** conteúdo e estrutura decididos pelo responsável. [Falta decidir](#o-que-falta-decidir) autoria, comparação com o IBGE, formato dos anexos e comparativo entre anos. Nada foi implementado.

**Números:** só os do programa definitivo são publicados. Os da prévia servem apenas para protótipos.

## Para quem

O texto é escrito em camadas. Cada leitor para na que lhe serve.

| Camada | Leitor | Linguagem |
| --- | --- | --- |
| Resumo executivo | Quem decide e não é da área: gestores, agências de fomento | Sem termos técnicos, ou com o termo explicado na hora |
| Capítulos | Pesquisadores, curadores, equipes da Flora e Funga e do Catálogo da Fauna | Técnica, com cada termo explicado no primeiro uso |
| Anexos | Quem quer conferir ou repetir o trabalho | Completa |

## Os relatórios

Cada relatório é, ao mesmo tempo, uma página do site e um capítulo do PDF, feitos do mesmo Markdown.

| Relatório | Pergunta | Base |
| --- | --- | --- |
| O acervo | O que as coleções guardam, por grupo, lugar, época e coleção? | Base limpa e base de rejeitados |
| A qualidade dos registros | O que está certo, o que falta e o que foi rejeitado, e por quê? | [Processo de limpeza](../dataClean/processo.md) |
| Uma coleta, vários herbários | Quantas amostras são da mesma coleta, e o que umas completam nas outras? | [Coletas numeradas](../dataClean/processo.md#coletas-numeradas-e-duplicatas-de-herbário) |
| As evidências dos catálogos | Que declarações da Flora e da Fauna têm material em coleção que as comprove? | [Verificação de evidências](../dataClean/evidencias.md) |
| Onde faltam coletas | Em que lugares, épocas e grupos há poucas coletas ou nenhuma? | Base limpa, com as duplicatas reunidas |

**Onde faltam coletas** ainda não tem regra escrita. A primeira versão é simples: contagens por UF, bioma, município, década e grupo. O texto avisa que falta de coleta publicada não prova que ninguém coletou ali, porque o material pode existir e não estar digitalizado.

**Ficam para outras edições:** completude amostral, índice de conhecimento e Unidades de Conservação, que o IBGE analisa. Exigem métodos e dados de referência que o projeto não tem.

## Estrutura do PDF

| Parte | Conteúdo |
| --- | --- |
| Abertura | Capa, créditos, como citar, sumário, listas de figuras e de tabelas, siglas |
| **Resumo executivo da edição** | Duas páginas, com as evidências primeiro |
| 1. Introdução | Por que este relatório, o projeto e a sua história, e as diferenças em relação ao IBGE |
| 2. Dados e método em resumo | Fontes, versões, o que ficou fora e o processo em um diagrama |
| 3. O acervo | |
| 4. A qualidade dos registros | |
| 5. Uma coleta, vários herbários | [Conteúdo](#capítulo-5-uma-coleta-vários-herbários) |
| 6. As evidências dos catálogos | |
| 7. Onde faltam coletas | |
| 8. O que mudou desde a edição anterior | A partir da edição 2027 |
| 9. Limites e próximos passos | O que os dados não permitem afirmar |
| Fechamento | Referências, glossário e equipe |
| **Anexo A** | Todas as regras de limpeza, inclusive as das coletas numeradas |
| **Anexo B** | Os processos de limpeza e de verificação, com os diagramas |
| **Anexo C** | Relatórios por espécie |
| **Anexo D** | Relatórios por coleção, para os curadores |
| **Anexo E** | Fontes, versões, licenças e citação dos conjuntos de dados |

A estrutura segue a dos relatórios do IBGE, com três mudanças: resumo executivo no início, método curto antes dos resultados e método completo em anexo. As evidências, que são o resultado mais original, ficam no capítulo 6 porque dependem de conceitos dos capítulos anteriores: registro limpo, rejeitado e coleta com várias amostras.

## Resumo executivo

Os capítulos 3 a 7 abrem com um resumo de **uma página**, sempre com as mesmas partes, em todas as edições:

1. **A pergunta**, em uma frase
2. **Por que importa**
3. **De três a cinco números**
4. **Um gráfico**
5. **O que foi encontrado**
6. **Para que serve**, e para quem
7. **O que não se pode concluir**

O **resumo da edição** ocupa duas páginas: os números principais, uma mensagem por relatório e os cuidados gerais.

## Capítulo 5: uma coleta, vários herbários

Requisito do responsável: descrever a reunião das coletas pelo `gatheringID`, com o processo, as regras e um relatório estatístico do que foi alcançado.

O capítulo explica e mostra os resultados. As regras completas vão para o Anexo A, e o processo, para o Anexo B: [C1 a C10](../dataClean/processo.md#catálogo-de-regras-das-coletas-numeradas), para reconhecer a coleta; [I1 a I6](../dataClean/processo.md#o-identificador-da-coleta), para o identificador; e [P1 a P10](../dataClean/processo.md#o-que-as-duplicatas-completam-e-corrigem), para o que as amostras completam entre si.

| Parte | Conteúdo |
| --- | --- |
| Resumo executivo | O formato fixo |
| O problema | Por que a mesma coleta aparece várias vezes, com diagrama |
| Um caso real | [Forzza 2843](../dataClean/processo.md#caso-de-teste-forzza-2843): oito amostras, de sete herbários, viram `forzza:2843:2004-03-02` |
| Como a coleta é reconhecida | As três chaves, as divergências aceitas e os níveis de confiança, em um fluxograma |
| O identificador | Como o `gatheringID` é formado. Ele não afirma que as amostras são do mesmo indivíduo e vale só na versão da base em que foi gerado |
| O que uma amostra completa na outra | Data, local, coordenada e espécie, com o valor original guardado |
| Relatório estatístico | Tabela a seguir |
| Limites | Homônimos, coletas sem número e coletor mal publicado |

**Relatório estatístico:**

| Tema | O que mostra |
| --- | --- |
| Alcance | Registros com `gatheringID`, sem ele e fora do alcance da regra, que só vale para material de herbário |
| Coletas | Quantas são, quantas têm amostras em dois ou mais herbários e quantas amostras tem cada uma |
| Redução | De quantos registros para quantas coletas, por grupo, UF e década |
| Confiança | Ligações de nível alto, médio e baixo, e a chave que as fez |
| Ganho | Valores preenchidos e corrigidos, por campo, e registros salvos da rejeição |
| Divergências | Coletas com nomes, datas ou locais diferentes entre as amostras |
| Rede de herbários | Quais compartilham mais coletas entre si |
| Casos não ligados | Ambíguos e homônimos prováveis |

Cópias da mesma exsicata, publicadas em dois conjuntos de dados, contam como uma amostra (regra C2) e aparecem à parte.

**Efeito nos outros capítulos:** evidências e lacunas contam coletas, e não registros.

## O projeto e a sua história

Uma página na introdução do PDF, com texto curto e linha do tempo. No site, a página "O projeto" traz a mesma história e vale para todas as edições.

| Ano | Marco |
| --- | --- |
| 2022 | Começa como um conversor dos dados da Flora e Funga para JSON |
| 2023 | Passa a reunir também a Fauna e as ocorrências das coleções |
| 2025 | Torna-se uma base integrada, com painel e o ChatBB, para perguntas em linguagem natural |
| 2026 | É refeito como um programa simples, com os dados em um arquivo local |
| 2026 | Ganha as coleções estrangeiras, e começa a especificação da limpeza |
| 2027 | Especifica a verificação de evidências e prepara a primeira edição anual |

As datas vêm da [pesquisa sobre a história do projeto](./divulgacao/202622gtRepositorios/pesquisa/historico.md) e dos [próximos passos](./proximosPassos.md). O texto cita a participação de Henrique Pinheiro, creditado como autor no [README](../README.md#autores-e-licença).

## DOI

**Decidido pelo responsável em 2027-01-02:** depois de finalizar e publicar os relatórios da edição 2026, ele cria uma Release no GitHub, e o Zenodo gera o DOI.

O repositório já está ligado ao Zenodo. O [registro da versão 7.0](https://doi.org/10.5281/zenodo.25767002), consultado em 2027-01-02, mostra o que precisa ser resolvido antes dessa Release, no [ticket de autoria e DOI](https://github.com/edalcin/BiodiversidadeDB/issues/186):

- **Arquivos:** o registro guarda só o código do repositório compactado. Falta confirmar se arquivos anexados à Release, como o PDF e o pacote de dados, entram no registro. Se não entrarem, o PDF precisa estar também no repositório ou ser enviado ao Zenodo à parte.
- **Autores:** o registro traz Henrique Pinheiro em primeiro lugar e Eduardo Dalcin em segundo. O repositório não tem `CITATION.cff` nem `.zenodo.json`, que permitem definir autores, título e licença.

## Alternativas recusadas

| Decisão | Recusada | Motivo |
| --- | --- | --- |
| Leitor | Só especialistas, ou só público geral | Fechado para quem decide, ou raso para quem é da área |
| Relatórios | Só os quatro já especificados | Mostrar onde faltam coletas é útil para quem financia e planeja expedições, e usa dados já tratados |
| Relatórios | Tudo o que o IBGE analisa | Atrasaria a primeira edição |
| Estrutura | Método completo antes dos resultados, como no IBGE | O leitor demora a chegar aos resultados |
| Estrutura | Evidências no primeiro capítulo | Usa conceitos ainda não explicados |
| Resumo executivo | Texto livre, ou só números | Dificulta comparar relatórios e anos, e não previne a leitura errada |
| História | Um capítulo, ou só um parágrafo | O pedido é uma explicação breve, mas completa |

## O que falta decidir

- [Autoria, licença, forma de citar e o que entra no registro do DOI](https://github.com/edalcin/BiodiversidadeDB/issues/186)
- [Como explicar as diferenças em relação ao IBGE](https://github.com/edalcin/BiodiversidadeDB/issues/189)
- [O que entra nos anexos por espécie, por coleção e de regras](https://github.com/edalcin/BiodiversidadeDB/issues/190)
- [O comparativo entre anos](https://github.com/edalcin/BiodiversidadeDB/issues/191)
