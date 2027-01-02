---
type: Research
title: "Onde publicar as páginas a partir do repositório"
description: "Comparação entre Markdown no GitHub, GitHub Pages (pasta, branch e Actions), edalcin.github.io, Releases e outras opções: limites oficiais, testes e quantas edições anuais cabem em cada uma."
tags: [publicacao, github-pages, releases, markdown, limites, edicoes-anuais]
status: stable
---

# Onde publicar as páginas a partir do repositório

Pesquisa da [issue 183](https://github.com/edalcin/BiodiversidadeDB/issues/183), do [mapa da edição 2026](https://github.com/edalcin/BiodiversidadeDB/issues/182). Compara as opções e recomenda uma. **Não decide**: a decisão é do responsável, em outro ticket.

## Resposta curta

- **GitHub Pages do projeto é a única opção, entre as que não exigem outro repositório, que executa JavaScript e lê as fichas compactadas.** O Markdown no GitHub serve de complemento, e as Releases servem para baixar o PDF e o pacote de dados.
- **Cabem cerca de 6 edições** com as fichas compactadas, pelo limite de 1 GB do site. Sem compactar, cabe 1.
- **As páginas não conseguem ler arquivos de Releases** por `fetch`: o GitHub não envia o cabeçalho CORS. Testado no Chrome.
- **Cada republicação das fichas compactadas pode somar mais 140 MB ao histórico do git**, para sempre. Esse é o custo que mais pesa na escolha.

## Como ler

Consultas e testes feitos em **2027-01-02**; a data vale para todos os links.

| Marca | Significado |
|---|---|
| (sem marca) | Fato, com link para a fonte oficial |
| **[testado]** | Verificado aqui, sem publicar nada; ver [Testes](#testes) |
| **[conta]** | Conta desta pesquisa sobre os números do projeto |
| **[suposição]** | Não verificado |

MB e GB são decimais. Os tamanhos dos dados são as estimativas do projeto: 710 MB de fichas por edição, ou 140 MB compactadas; lista de espécies com 9,4 MB, ou 2,6 MB em gzip; 20.837 gêneros, o maior com 4,6 MB.

## Limites oficiais

| Item | Limite | Tipo | Fonte |
|---|---|---|---|
| Site do Pages publicado | 1 GB | "não pode ser maior" | [Limites do Pages](https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits) |
| Repositório de origem do Pages | 1 GB | recomendado | [Limites do Pages](https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits) |
| Tráfego do Pages | 100 GB por mês | flexível | [Limites do Pages](https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits) |
| Builds do Pages | 10 por hora; não vale para workflow próprio | flexível | [Limites do Pages](https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits) |
| Tempo de deploy do Pages | 10 minutos | rígido | [Limites do Pages](https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits) |
| Número de arquivos do site | nenhum publicado na página de limites | | [Limites do Pages](https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits) |
| Repositório | ideal abaixo de 1 GB; abaixo de 5 GB "fortemente recomendado" | recomendado | [Arquivos grandes](https://docs.github.com/en/repositories/working-with-files/managing-large-files/about-large-files-on-github) |
| Pasta `.git` | 10 GB | recomendado | [Limites de repositório](https://docs.github.com/en/repositories/creating-and-managing-repositories/repository-limits) |
| Entradas em uma pasta | 3.000 | recomendado | [Limites de repositório](https://docs.github.com/en/repositories/creating-and-managing-repositories/repository-limits) |
| Arquivo no git | 1 MB recomendado; aviso acima de 50 MiB; bloqueio acima de 100 MiB | misto | [Limites de repositório](https://docs.github.com/en/repositories/creating-and-managing-repositories/repository-limits), [arquivos grandes](https://docs.github.com/en/repositories/working-with-files/managing-large-files/about-large-files-on-github) |
| Um push | 2 GB | rígido | [Limites de repositório](https://docs.github.com/en/repositories/creating-and-managing-repositories/repository-limits) |
| Releases | 1.000 arquivos por release, cada um abaixo de 2 GiB; sem limite de tamanho total nem de tráfego | rígido por arquivo | [Sobre releases](https://docs.github.com/en/repositories/releasing-projects-on-github/about-releases) |

Dois limites mudam o desenho previsto **[conta]**:

- 20.837 arquivos de gênero não devem ficar em uma só pasta. Divididos em 256 subpastas, dão uns 81 por pasta.
- O maior gênero (4,6 MB) passa do tamanho recomendado por arquivo, mas fica longe do bloqueio.

## Quantas edições cabem

**[conta]** Supõe 153 MB por edição: 140 MB de fichas, 2,6 MB da lista e 10 MB **[suposição]** para páginas, gráficos e relatórios por coleção. Desconta os 28 MB atuais de `docs/` no site e os 35 MB do repositório.

| Arranjo | Limite que aperta | Edições |
|---|---|---:|
| Fichas em `.json.gz` no Pages do projeto | site de 1 GB | 6 |
| O mesmo, com cada edição republicada uma vez e todos os arquivos alterados | repositório de 1 GB (recomendado) | 3 |
| Fichas em JSON sem compactar | site de 1 GB | 1 |
| Páginas sem as fichas (cerca de 13 MB por edição) | site de 1 GB | mais de 70 |
| Um repositório de dados por edição, cada um com o seu Pages | 1 GB por repositório | 1 por repositório, sem teto total |
| Fichas em um pacote por edição nas Releases | nenhum limite total | sem teto, só para baixar |

O limite de 1 GB não parece ser verificado na hora, mas não convém contar com isso. O repositório público [naptha/tessdata](https://github.com/naptha/tessdata) tem 2,05 GB na branch `gh-pages` e continua no ar. O último deploy registrado na API, de 2023-04-26, falhou 10 min 16 s depois de começar **[testado]**. O tempo coincide com o limite de 10 minutos, mas o log não foi lido. O próprio GitHub avisa que [sites acima de 1 GB tendem a estourar esse tempo](https://github.com/actions/upload-pages-artifact#readme).

### Tráfego

**[conta]** Com 100 GB por mês:

| O que o visitante baixa | Vezes por mês |
|---|---:|
| Lista de espécies (2,6 MB) | 38.000 |
| Maior gênero (4,6 MB) | 21.000 |
| Gênero médio (cerca de 7 KB) | milhões |
| Edição inteira (140 MB) | 700 |

O uso normal cabe. O pacote completo deve ir para as Releases, que não têm limite de tráfego.

### Histórico do git

O git guarda todas as versões. JSON puro gera diferenças pequenas entre versões; o gzip não, porque uma mudança altera o arquivo quase inteiro. Teste com 1.000 arquivos sintéticos de 9 fichas cada **[testado]**:

| Fichas alteradas de uma edição para outra | Crescimento com JSON puro | Crescimento com `.json.gz` |
|---:|---:|---:|
| 10% | 2% | 60% |
| 50% | 5% | 99% |
| 100% | 9% | 100% |

Os percentuais servem de ordem de grandeza: os dados são sintéticos, e as edições reais podem mudar mais. A consequência é firme: com `.json.gz`, conte 140 MB por edição **e por republicação**. Para não piorar, o gzip precisa ser reprodutível (sem data no cabeçalho e com ordem fixa), e assim o gênero que não mudou não gera versão nova.

## O que cada opção mostra

### Markdown lido no GitHub

| Recurso | Situação | Fonte |
|---|---|---|
| JavaScript, CSS e `iframe` | Não. `<script>`, `<style>` e `<iframe>` viram texto; `style` e `class` são removidos | **[testado]**; [github/markup](https://github.com/github/markup#readme) |
| Mermaid, GeoJSON e TopoJSON | Sim, em blocos de código; o mapa é interativo | [Diagramas](https://docs.github.com/en/get-started/writing-on-github/working-with-advanced-formatting/creating-diagrams) |
| SVG | Sim, como arquivo de imagem, sem script nem animação. SVG escrito dentro do Markdown é removido | [Arquivos que não são código](https://docs.github.com/en/repositories/working-with-files/using-files/working-with-non-code-files); **[testado]** |
| Tema claro e escuro | Sim, com `<picture>` e `prefers-color-scheme` | [Sintaxe](https://docs.github.com/en/get-started/writing-on-github/getting-started-with-writing-and-formatting-on-github/basic-writing-and-formatting-syntax#the-picture-element); **[testado]** |
| Matemática | Sim | [Expressões matemáticas](https://docs.github.com/en/get-started/writing-on-github/working-with-advanced-formatting/writing-mathematical-expressions) |
| HTML | Parte: `<details>`, tabelas e `align` funcionam | **[testado]** |
| Tamanho do Markdown | Em geral, abaixo de 2 MB; README cortado em 500 KiB | [Limites de texto](https://docs.github.com/en/repositories/creating-and-managing-repositories/repository-limits#text-limits), [README](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-readmes) |
| CSV, mapa em arquivo e PDF | CSV até 512 KB; GeoJSON até 10 MB; PDF é exibido, mas os links internos são ignorados | [Arquivos que não são código](https://docs.github.com/en/repositories/working-with-files/using-files/working-with-non-code-files) |
| Arquivos `.html` do repositório | Não abrem como página: o endereço bruto os entrega como `text/plain` | **[testado]** |

Serve para o relatório que gera o PDF, as regras e os métodos. Não serve para a busca de espécies nem para as páginas atuais, que dependem de JavaScript.

### GitHub Pages

- **Conteúdo:** serve [HTML, CSS e JavaScript](https://docs.github.com/en/pages/getting-started-with-github-pages/what-is-github-pages), sem [linguagem no servidor](https://docs.github.com/en/pages/getting-started-with-github-pages/creating-a-github-pages-site). As páginas atuais são desse tipo e somam 1,6 MB.
- **`.json.gz`:** funciona. O arquivo chega como `application/gzip`, sem `Content-Encoding`, e a página o abre com `DecompressionStream`, sem biblioteca. Dois arquivos `.json.gz` de sites públicos foram lidos assim no Chrome **[testado]**.
- **`.json` comum:** o servidor já o envia em gzip **[testado]**, mas o tamanho sem compactar conta no limite de 1 GB **[suposição]**.
- **CORS:** o Pages envia `Access-Control-Allow-Origin: *` **[testado]**. Sites de projetos da mesma conta também têm a mesma origem, `edalcin.github.io`.
- **Cache:** 10 minutos (`max-age=600`) **[testado]**.
- **Jekyll:** é aplicado por padrão; um arquivo vazio [`.nojekyll`](https://docs.github.com/en/pages/getting-started-with-github-pages/creating-a-github-pages-site) na raiz da origem o desliga. Nesse caso, os `.md` não viram páginas: são entregues como texto **[testado]**.
- **Mermaid:** a documentação lista a renderização em [issues, discussões, pull requests, wikis e arquivos Markdown](https://docs.github.com/en/get-started/writing-on-github/working-with-advanced-formatting/creating-diagrams), e não cita o Pages. Nas páginas, os diagramas devem entrar como SVG pronto **[conta]**.
- **Domínio próprio:** aceito, com [HTTPS](https://docs.github.com/en/pages/getting-started-with-github-pages/securing-your-github-pages-site-with-https). O endereço `github.io` passa a redirecionar para ele **[testado]**.
- **Endereço por edição:** uma pasta por ano dá `edalcin.github.io/BiodiversidadeDB/2026/`. O endereço **quebra se o repositório mudar de nome**; o GitHub [não redireciona sites de projeto e recomenda domínio próprio](https://docs.github.com/en/repositories/creating-and-managing-repositories/renaming-a-repository) nesse caso.
- **Privacidade:** o GitHub [registra o IP dos visitantes](https://docs.github.com/en/pages/getting-started-with-github-pages/what-is-github-pages#data-collection) por segurança.
- **Estatísticas:** nenhuma foi encontrada para o Pages. O [painel de tráfego](https://docs.github.com/en/repositories/viewing-activity-and-data-for-your-repository/viewing-traffic-to-a-repository) é do repositório e cobre 14 dias. Contar visitas exigiria um serviço externo.

#### De onde publicar

| Origem | Vantagem | Custo | Muda regra do projeto? |
|---|---|---|---|
| Pasta `/docs` no `main` | Um branch; páginas, Markdown e dados juntos; sem workflow no repositório | Dados no histórico do `main`; **publica tudo o que há em `docs/`**, inclusive os 25 MB de PDFs de `docs/referencias` | Não |
| Raiz `/` do `main` | Igual | Publica o repositório inteiro | Não |
| Branch próprio (`gh-pages`) | `main` leve; o branch pode ser recriado sem histórico | Mais um branch; um clone completo ainda o baixa | **Sim**: um só branch |
| Workflow do Actions | Pode montar o site com os pacotes das Releases, sem dados no git | Mais peças para manter; o limite de 1 GB do site continua | **Sim**: sem workflows |

As origens por branch aceitam só [a raiz ou `/docs`](https://docs.github.com/en/pages/getting-started-with-github-pages/configuring-a-publishing-source-for-your-github-pages-site). Mesmo sem workflow no repositório, [o GitHub usa o Actions por dentro para publicar](https://docs.github.com/en/pages/getting-started-with-github-pages/configuring-a-publishing-source-for-your-github-pages-site#troubleshooting-publishing-from-a-branch). O uso do Actions é [gratuito em repositórios públicos](https://docs.github.com/en/billing/concepts/product-billing/github-actions).

### Repositório `edalcin.github.io`

Tem os mesmos limites. Há [um por conta](https://docs.github.com/en/pages/getting-started-with-github-pages/what-is-github-pages#types-of-github-pages-sites); hoje ele não existe **[testado]**. O endereço fica mais curto, mas separa as páginas do projeto, o que contraria o objetivo, e ocupa o site pessoal do responsável. Se um dia tiver domínio próprio, [o domínio passa a valer para os sites de projeto da conta](https://docs.github.com/en/pages/configuring-a-custom-domain-for-your-github-pages-site/about-custom-domains-and-github-pages#using-a-custom-domain-across-multiple-repositories).

### GitHub Releases

- **Para baixar:** ideal para o PDF, o pacote de fichas e os dados. Não entra no histórico do git.
- **Para as páginas lerem:** não funciona. O `fetch` falhou no Chrome pelo endereço público, pelo endereço final e pela API **[testado]**.
- **PDF:** o arquivo é baixado, não aberto no navegador (`Content-Disposition: attachment`) **[testado]**. Para abrir na tela, é preciso ter também uma cópia no Pages, se ficar abaixo de 100 MiB.
- **Estabilidade:** uma release pode ser [imutável](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases), com tag e arquivos travados.
- **Estatísticas:** a API informa o [número de downloads de cada arquivo](https://docs.github.com/en/rest/releases/assets).

### Outras opções que dependem só do GitHub

| Opção | Avaliação |
|---|---|
| Um repositório de dados por edição, com Pages | Contorna o limite de 1 GB sem CORS. É a melhor saída quando o site encher, ou desde já, para manter o `main` leve |
| Ler os dados de `raw.githubusercontent.com` | Funciona no navegador, inclusive com `.gz` **[testado]**. Mas o GitHub [limita downloads sem login](https://github.blog/changelog/2025-05-08-updated-rate-limits-for-unauthenticated-requests/), e o anúncio lido não dá o número. Não deve ser a base do site |
| Git LFS | [Não funciona com o Pages](https://docs.github.com/en/repositories/working-with-files/managing-large-files/about-git-large-file-storage); a cota gratuita é de [10 GiB por mês](https://docs.github.com/en/billing/concepts/product-billing/git-lfs) |
| Wiki | [Limite flexível de 5.000 arquivos; buscadores só indexam wikis com 500 estrelas ou mais](https://docs.github.com/en/communities/documenting-your-project-with-wikis/about-wikis) |

Como complemento externo, o Zenodo pode [dar um DOI a cada edição](https://docs.github.com/en/repositories/archiving-a-github-repository/referencing-and-citing-content).

## Comparação

| Critério | Markdown no GitHub | Pages, `/docs` no `main` | Pages, branch próprio | Pages, Actions | `edalcin.github.io` | Releases |
|---|---|---|---|---|---|---|
| Gráficos e mapas interativos | Só blocos Mermaid e GeoJSON | Sim | Sim | Sim | Sim | Não |
| Busca e fichas por espécie | Não | Sim | Sim | Sim | Sim | Só para baixar |
| Edições com fichas compactadas | Não se aplica | 6 | 6 | 6 | 6 | Sem teto |
| Dados no histórico do `main` | Só o texto | Sim | Não | Não, se vierem das Releases | Não | Não |
| Endereço por ano | Pasta ou tag | `/BiodiversidadeDB/2026/` | Igual | Igual | `/2026/` | Uma tag por edição |
| Regra a mudar | Nenhuma | Nenhuma | Um só branch | Sem workflows | Nenhuma, mas exige outro repositório | Nenhuma |

## Recomendação

**GitHub Pages do projeto, publicado da pasta `/docs` do `main`, com Releases para o PDF e o pacote de dados.**

1. `docs/2026/` guarda as páginas, os gráficos e o Markdown que gera o PDF. O Markdown também se lê no próprio GitHub.
2. As fichas ficam em `.json.gz` por gênero, divididas em subpastas, com gzip reprodutível.
3. A release `edicao-2026` guarda o PDF e o pacote completo.
4. O endereço da pasta de dados fica em uma configuração de cada edição. Assim, uma edição futura pode usar outro repositório sem mudar as páginas.

**Por quê.** É a única opção que roda as páginas atuais, deixa tudo no repositório e não muda nenhuma regra. Cabem cerca de 6 edições, o que dá até por volta de 2031 para rever a escolha.

**O que se aceita.** O repositório passa de 35 MB para uns 190 MB na primeira edição, e isso não se desfaz sem reescrever o histórico. Por isso, **as fichas só devem entrar no git com os números definitivos**. Se o responsável preferir um `main` leve, a alternativa é pôr as fichas de cada edição em um repositório de dados próprio, com Pages; as páginas continuam aqui.

**Quando rever.** Quando o site passar de 800 MB, quando uma edição precisar de mais de uma republicação ou quando o deploy se aproximar de 10 minutos.

**Antes de ativar:** decidir se `docs/referencias` sai de `docs/`. Os PDFs de terceiros já são públicos no repositório, mas passariam a fazer parte do site.

## Testes

Feitos com `curl` e Chrome 159 sem janela, a partir de uma página local. Nada foi publicado.

| Teste | Resultado |
|---|---|
| `.json.gz` no Pages ([arquivo 1](https://seligman.github.io/comics/bloom_county_000.json.gz), [arquivo 2](https://hangseokemail-spec.github.io/core/criteria/engine/fixtures/px-20261218.json.gz)) | 200, `application/gzip`, CORS `*`; JSON aberto com `DecompressionStream` |
| [`.gz` de 10,9 MB no Pages](https://tessdata.projectnaptha.com/4.0.0/eng.traineddata.gz) | Descompactado em 23,5 MB; aceita leitura parcial (206) |
| [`.json` no Pages](https://pages.github.com/versions.json) | `Content-Encoding: gzip`, CORS `*`, `max-age=600` |
| [Arquivo de uma release do DuckDB](https://github.com/duckdb/duckdb/releases/tag/v1.1.3) | 302 e depois 200, sem CORS; `fetch` falha com `Failed to fetch` nos três endereços |
| CSV deste repositório e `.gz` em `raw.githubusercontent.com` | 200, CORS `*`; lidos no navegador |
| HTML em `raw.githubusercontent.com` | `text/plain`, `nosniff` |
| Markdown com `<picture>`, SVG, script, matemática e Mermaid na [API de Markdown](https://docs.github.com/en/rest/markdown/markdown) | `<picture>` mantido; SVG embutido removido; script e estilo neutralizados |
| Crescimento do git | 1.000 arquivos, 19,8 MB em JSON ou 6,5 MB em gzip, `git gc --aggressive` depois de cada edição |

## O que não foi verificado

- O tempo de deploy de um site com 20 mil arquivos e 150 MB. Só um deploy real responde; convém testar antes da edição definitiva.
- O número máximo de arquivos do Pages. O maior exemplo `.json.gz` encontrado tem 1.024 arquivos desse tipo no repositório.
- O limite de `raw.githubusercontent.com` para quem não faz login.
- O tamanho real das fichas, dos relatórios por coleção e do PDF: todos dependem do programa definitivo.
- O tamanho máximo de PDF que o GitHub exibe na tela. No teste com um PDF de 8,7 MB, a captura saiu antes do fim do carregamento.
- Safari e Firefox: o teste usou só o Chrome.
