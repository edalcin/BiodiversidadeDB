---
type: Guide
title: Páginas de visualização
description: Painéis e estatísticas sobre o biodiversidade.duckdb, e como atualizá-los ou criar outros.
tags: [visualizacao, duckdb, html]
---

# Páginas de visualização

| Página | Conteúdo |
|---|---|
| [`resumo.html`](https://web.dalc.in/BiodiversidadeDB/resumo.html) | Táxons por grupo, situação, classe, domínio e estado; ocorrências por lugar, década, grupo, família e coleção; preenchimento dos registros |

As páginas ficam no servidor web, em `S:\appsdata\web.dalc.in\BiodiversidadeDB` (`/mnt/user/Storage/appsdata/web.dalc.in/BiodiversidadeDB` no UNRAID), e são públicas. Este repositório guarda só o programa que gera os dados. As páginas também abrem direto do disco, com dois cliques.

## Atualizar os dados

Depois de cada carga, na raiz do projeto:

```bash
go run ./dataVis
```

O programa abre o banco (`DB_PATH`) só para leitura, faz as consultas e grava `dados/resumo.js` na pasta indicada por `WEB_DIR`, definida no `.env`. Para gravar em outro lugar, use `-out`. Leva menos de um minuto. O banco não pode estar em uso por uma carga.

O Cloudflare guarda os arquivos `.js` e `.css` por até 4 horas. Para ver a mudança antes disso, limpe o cache no painel do Cloudflare.

## Arquivos

Neste repositório:

| Arquivo | Papel |
|---|---|
| `main.go` | Executa as consultas e grava os dados |
| `resumo.go` | Consultas da página de resumo |

No servidor web:

| Arquivo | Papel |
|---|---|
| `dados/resumo.js` | Dados agregados, gerados; não editar |
| `resumo.html`, `resumo.js` | A página |
| `comum.css`, `tema.js`, `graficos.js` | Estilo, tema claro e escuro e gráficos, para todas as páginas |

Os dados são um script, e não um JSON, porque o navegador bloqueia a leitura de JSON em páginas abertas direto do disco.

## Regras usadas no resumo

Valem só para a página. O banco guarda o que cada coleção publicou.

- **Espécie aceita:** `taxonRank` igual a `species` e `taxonomicStatus` igual a `accepted`.
- **Grupo:** vem de `kingdom`. Grafias erradas de Animalia, como `Animallia`, contam como animais. O que não é animal, planta ou fungo fica em "Outros ou não informado".
- **Ano:** o de `eventDate`; sem ele, o de `year`.
- **Coordenada utilizável:** latitude e longitude presentes, não marcadas em `hasSuspectCoordinates` e diferentes de 0, 0.
- **Estado:** reconhecido pelo nome ou pela sigla, sem acentos, só em registros feitos no Brasil.
- **Família:** sem diferença de maiúsculas ou acentos, e com nomes alternativos somados (Leguminosae e Fabaceae, por exemplo).
