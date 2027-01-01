---
type: Reference
title: "Decisões sobre os dados de referência"
description: "Onde ficam a lista de nomes e os dados geográficos de terceiros, como são baixados, conferidos e registrados: evidência, alternativas recusadas, motivo e consequências."
tags: [limpeza, dados-de-referencia, versao, licenca, decisoes]
status: stable
---

# Decisões sobre os dados de referência

Este documento explica **por que** os dados de referência são tratados assim. O funcionamento, com o diagrama, está em [Os dados de referência](./processo.md#os-dados-de-referência). As decisões foram tomadas pelo responsável em 2027-01-01, no ticket [Definir onde ficam os dados de referência e como são versionados](https://github.com/edalcin/BiodiversidadeDB/issues/163).

## Como ler

- Os tamanhos e as licenças vêm das pesquisas sobre a [lista do GBIF](./pesquisa/lista-gbif-e-gnparser.md) e sobre as [licenças dos dados geográficos](./pesquisa/licencas-dos-dados-geograficos.md). Nada foi medido de novo.
- O número ao lado de cada opção é a probabilidade dada pelo `judge`, um modelo de apoio à decisão. É um insumo: quem decidiu foi o responsável.
- **Adotada** marca a opção escolhida.

## 1. Onde ficam os dados

**Evidência.** São seis dados de terceiros.

| Dado | Arquivo na fonte | Parte usada | Licença |
| --- | ---: | ---: | --- |
| Lista de nomes (COL XR) | 156 MB | só os nomes, cerca de 70 MB em Parquet | CC BY 4.0 |
| Malha municipal 2025 | 237 MB | limites | CC BY 4.0 |
| Áreas Urbanizadas 2022 | 54,5 MB | quase tudo | não declarada |
| Sedes municipais (BC250 2025) | 798 MB | 0,2 MB | não declarada |
| Sistema Costeiro-Marinho 2024 | 2,6 MB | tudo | não declarada |
| Instituições (GRSciColl) | 0,9 MB | 0,04 MB | não declarada, sem base para afirmar que pode redistribuir |

O GitHub avisa acima de 50 MiB por arquivo e bloqueia acima de 100 MiB.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** pasta local, com manifesto no repositório | 1,00 |
| Misto: os três pequenos no repositório, os grandes baixados | 0,00 |
| Tudo no repositório, em versões reduzidas | 0,00 |

**Motivo.** O projeto não redistribui dado sem licença confirmada, e o git não cresce a cada versão nova.

**Consequências.** Se uma fonte sair do ar, outra pessoa não consegue repetir a rodada só com o repositório.

## 2. Quando a versão muda

**Evidência.** O COL publica edições mensais, e a edição usada decide quais nomes são reconhecidos. A mesma URL do COL pode trazer arquivos com colunas diferentes. O GRSciColl muda continuamente, sem número de versão.

| Opção | `judge` |
| --- | ---: |
| **Adotada:** versão fixada no manifesto | 0,96 |
| Fixada, com aviso de versão nova | 0,04 |
| Sempre a mais recente | 0,00 |

**Motivo.** Entre duas rodadas com o mesmo manifesto, uma diferença nunca vem dos dados de referência. O aviso exigiria consultar cada fonte de um jeito diferente, para dados que mudam poucas vezes por ano.

**Consequências.** Cabe ao responsável verificar se há versão nova. A troca é um commit no manifesto.

## 3. Se a fonte sair do ar ou mudar o arquivo

**Evidência.** A edição de março de 2025 do COL consta como apagada na fonte. Uma consulta antiga ao GRSciColl não pode ser repetida igual. Um conjunto de versões ocupa cerca de 450 MB.

| Opção | `judge` |
| --- | ---: |
| Só a pasta local | 0,06 |
| **Adotada:** pasta local e cópia privada no servidor | 0,94 |
| Só a versão atual, apagando as anteriores | 0,00 |

**Motivo.** É a única opção que sobrevive à perda do disco local.

**Consequências.** O caminho da cópia é opcional na configuração. Sem ele, vale só a pasta local. A cópia nunca fica em endereço público, porque parte dos dados não tem licença declarada.

## 4. O que dispara o download

| Opção | `judge` |
| --- | ---: |
| **Adotada:** comando separado | 0,63 |
| Automático no início de cada rotina | 0,04 |
| À mão, pelo navegador | 0,33 |

**Motivo.** O comando só é necessário na primeira vez e na troca de uma versão, e as rotinas não dependem de rede. À mão, seria preciso baixar 798 MB da BC250 para usar 0,2 MB e montar a consulta ao GRSciColl.

**Consequências.** O processo ganha um comando. O nome, os parâmetros e os caminhos estão em [Decisões sobre comandos e configuração](./decisoes-comandos.md).

## 5. Como a versão aparece nas bases e no relatório

| Opção | `judge` |
| --- | ---: |
| **Adotada:** tabela `reference_data` | 0,76 |
| Lista em uma coluna de `cleaning_run` | 0,24 |
| Só o hash do manifesto | 0,00 |

**Motivo.** As bases finais abrem sozinhas e levam licença e citação. A CC BY 4.0 exige crédito e aviso de modificação.

**Consequências.** As versões saem de `cleaning_run`, que tinha essa informação no [contrato das bases](./decisoes-bases.md), e passam para a tabela nova.

## Deduções das regras acima

Não foram perguntas separadas. Foram apresentadas na última pergunta e aprovadas pelo responsável.

| Caso | Tratamento | De onde vem |
| --- | --- | --- |
| Arquivo guardado | O original, como veio da fonte. A versão preparada para o DuckDB é gerada dele e pode ser refeita | Decisões 2 e 3 |
| BC250 | Só a camada das sedes é extraída do zip remoto. O SHA-256 é dessa parte | Decisão 4 |
| GRSciColl | Guarda só chave, sigla, nome e coordenada, sem contatos pessoais. A versão é a data da consulta. Sem nenhuma cópia, é preciso fixar uma versão nova | Decisões 2 e 3 |
| Arquivo da fonte diferente do manifesto | Tenta a cópia do servidor. Se também falhar, para com erro e mantém o que já existe na pasta | Decisão 3 |
| Troca de versão entre rodadas | O relatório destaca a mudança ao comparar as duas | Decisão 5 |
| Consolidação | Não exige o mesmo manifesto nas três rotinas, porque nenhum dos seis dados é usado por duas delas. Se ela mesma usar um dado geográfico, exige a versão usada por Space | Contrato das bases |
| Licença não declarada | O manifesto diz "não declarada", nunca "CC BY" | Pesquisa de licenças |

## O que ainda falta

- **Formato e nome do manifesto, e caminhos das pastas:** definidos em [Decisões sobre comandos e configuração](./decisoes-comandos.md).
- **Calcular o SHA-256** de cada arquivo e escrever o manifesto, na implementação.
- **Confirmar as licenças** não declaradas. Só os donos dos dados podem responder, e ninguém foi consultado. A decisão 1 não depende da resposta.
