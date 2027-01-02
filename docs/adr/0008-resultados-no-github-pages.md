---
type: ADR
title: "Resultados publicados pelo GitHub Pages deste repositório"
description: "Onde e com que ferramentas saem as páginas e o PDF de cada edição anual, sem servidor web."
tags: [adr, publicacao, edicao-anual]
status: stable
---

# Resultados publicados pelo GitHub Pages deste repositório

Decidido pelo responsável em 2027-01-02. **Ainda não implementado, e o GitHub Pages não está ativado.**

O projeto passa a publicar uma edição por ano, com páginas e um PDF, e o repositório deve mostrar os resultados sozinho, sem servidor web. As páginas ficam na pasta `docs/` do `main`, servida pelo GitHub Pages, com uma pasta por ano. O PDF e o pacote completo de dados ficam em uma Release por edição.

## Como funciona

```mermaid
flowchart LR
  B[(Bases do programa<br/>definitivo)] --> M[Markdown público<br/>e gráficos SVG]
  B --> D[Dados por espécie]
  M -->|Pandoc + Typst| P[PDF da edição]
  M -->|Pandoc| L[Páginas de leitura]
  D --> E[Páginas de exploração<br/>HTML + JS]
  L <--> E
```

- **PDF:** Pandoc com Typst, a partir de Markdown público e legível no GitHub, sem sintaxe própria da ferramenta. Anexos muito grandes saem em volumes, porque a memória do Typst cresce com o número de páginas.
- **Páginas de leitura:** relatórios e resumos executivos, gerados pelo Pandoc do mesmo Markdown, para que página e PDF não divirjam.
- **Páginas de exploração:** painel, lista e ficha de espécie, em HTML e JavaScript puros, sem etapa de build.

```
docs/
├── index.html          entrada do site: o projeto, as edições e a mais recente
├── comum/              estilo, fontes e scripts do site
├── 2026/
│   ├── index.html      entrada da edição
│   ├── relatorio.md    Markdown público que gera o PDF e as páginas
│   ├── figuras/        gráficos, mapas e diagramas em SVG
│   ├── especies/       lista, fichas e os seus dados
│   └── versoes.json    versões dos dados, das regras e das ferramentas
└── (documentação técnica)
referencias/            PDFs do IBGE e de outros autores, fora do site
```

O Markdown pode se dividir em mais de um arquivo.

## Consequências

- **As fichas por espécie só entram no git com os números definitivos.** Cada versão soma cerca de 140 MB permanentes ao histórico. Uma edição só é republicada por erro que justifique.
- **O Pages publica tudo o que há em `docs/`, a cada push no `main`.** Protótipos nunca entram ali. Os PDFs de terceiros saíram para `referencias/`, para não serem servidos pelo site do projeto.
- **Cada edição publicada guarda a sua cópia do estilo e dos scripts.** Uma mudança em `comum/` não altera as antigas.
- **O site pode ter até 1 GB, o que dá cerca de 6 edições** (estimativa). O endereço das fichas fica em uma configuração de cada edição. Perto de 800 MB, as novas edições põem as fichas em um repositório de dados próprio, e as antigas podem sair do site, com cópia fora do GitHub. Tirar uma edição de `docs/` não diminui o histórico do git.
- **O endereço do site muda se o repositório mudar de nome**, salvo com domínio próprio.
- **As fichas não podem ser lidas das Releases:** o navegador bloqueia. As Releases servem para baixar.

## Alternativas recusadas

| Alternativa | Motivo |
|---|---|
| Fichas em um repositório próprio por edição, desde já | Não tem limite de edições, mas divide o resultado entre repositórios. Fica para quando o site encher |
| Branch só para o site | Exige abandonar a regra de um só branch |
| Publicação por workflow do Actions | Exige abandonar a regra de não usar workflows |
| Só Markdown no GitHub | Não tem busca, mapas interativos nem ficha de espécie |
| LaTeX (Tectonic) | O PDF testado saiu sem marcação de acessibilidade |
| PDF pelo Chrome | Sem sumário com páginas, sem notas no pé da página e reprovado nas normas de acessibilidade e de arquivamento |
| Quarto | Cortou diagramas, e a sintaxe dele aparece como texto solto no GitHub |
| Páginas escritas à parte do Markdown, ou com gerador de sites | Texto e números em dois lugares, ou mais uma dependência |
| `docs/` só para o site | Obrigaria a mover toda a documentação técnica, sem ganho para o leitor |

Medições e fontes: [onde publicar](https://github.com/edalcin/BiodiversidadeDB/blob/research/publicacao-no-repositorio/docs/pesquisa/publicacao-no-repositorio.md) e [ferramentas](https://github.com/edalcin/BiodiversidadeDB/blob/research/markdown-para-pdf/docs/pesquisa/markdown-para-pdf.md).
