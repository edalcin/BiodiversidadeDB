---
type: Research
title: "Ferramentas que geram o PDF e as páginas a partir de Markdown"
description: "Comparação testada de Pandoc com Typst, LaTeX, Chrome, Paged.js e WeasyPrint, e do Quarto, para gerar o PDF anual e as páginas a partir de um Markdown público: recursos, acessibilidade, desempenho com milhares de páginas e legibilidade no GitHub."
tags: [pdf, markdown, pandoc, typst, quarto, latex, chrome, weasyprint, mermaid, acessibilidade, publicacao]
status: stable
---

# Ferramentas que geram o PDF e as páginas a partir de Markdown

Pesquisa da [issue 185](https://github.com/edalcin/BiodiversidadeDB/issues/185), do [mapa da edição 2026](https://github.com/edalcin/BiodiversidadeDB/issues/182). Compara e recomenda. **A decisão é do responsável, em outro ticket.**

## Resposta

**Recomendação: Pandoc com Typst para o PDF, e Pandoc para as páginas HTML, a partir do mesmo Markdown.**

- **Qualidade:** foi a única opção testada que entregou, juntos, capa, sumário com páginas, cabeçalho por capítulo, notas no rodapé da página, hifenização, paisagem, diagramas vetoriais corretos e PDF aprovado em PDF/UA-1 e PDF/A-2a pelo veraPDF.
- **Instalação:** o Pandoc já existe na máquina. Falta um executável do Typst, sem instalador.
- **Markdown limpo:** com uma convenção simples e um filtro do Pandoc, o arquivo não mostra sintaxe estranha no GitHub e gera o mesmo PDF.
- **Limite:** um PDF de cerca de 1.100 páginas de tabela usou 4,3 GB de memória. Com 25.000 fichas em um só arquivo, o teste foi interrompido ao passar de 24 GB. Anexos grandes precisam ser divididos em volumes. Dez volumes, com 10.940 páginas, saíram em 4 minutos e 14 segundos.
- **Alternativa para volume extremo:** o LaTeX gerou 18.729 páginas em um só arquivo, com menos de 1 GB no compilador, mas sem marcação de acessibilidade no motor testado.

O relatório por espécie completo não cabe bem em PDF com nenhuma ferramenta. Veja [o que fazer com os anexos](#o-que-fazer-com-os-anexos-grandes).

## Como foi testado

"Testado" quer dizer: executado em 2027-01-02, no Windows 11, em uma máquina com 64 GB de memória, com estas versões.

| Ferramenta | Versão | Como foi obtida |
| --- | --- | --- |
| Pandoc | 3.10.2 | Já instalado |
| [Typst](https://github.com/typst/typst/releases/tag/v0.15.1) | 0.15.1 | Zip portátil |
| [Quarto](https://github.com/quarto-dev/quarto-cli/releases/tag/v1.11.10) | 1.11.10, com Typst 0.15.1 e Pandoc 3.10 próprios | Zip portátil |
| Chrome | 159.0.8154.113 | Já instalado |
| Paged.js (`pagedjs-cli`) | 0.4.3 | npm, em pasta temporária |
| [WeasyPrint](https://github.com/Kozea/WeasyPrint/releases/tag/v70.0) | 70.0 | Zip portátil |
| [Tectonic](https://github.com/tectonic-typesetting/tectonic/releases), motor LaTeX em um executável | 0.17.0 | Zip portátil |
| mermaid-cli | 12.2.0 | npm, com o Chrome do sistema |
| veraPDF, validador de PDF/A e PDF/UA | 1.30.4 | [Instalador oficial](https://software.verapdf.org/releases/), em pasta temporária |

**Amostra.** O texto inteiro de [`evidencias.md`](../../dataClean/evidencias.md) e as primeiras 450 linhas do corpo de [`processo.md`](../../dataClean/processo.md), com 12 diagramas Mermaid. Foram acrescentados capa, um gráfico SVG, uma tabela de 12 colunas, nota, duas citações e a lista de referências no [estilo ABNT do repositório CSL](https://github.com/citation-style-language/styles/blob/master/associacao-brasileira-de-normas-tecnicas.csl). As páginas de cada PDF foram convertidas em imagem e conferidas a olho, sobretudo as dez primeiras.

**Ajustes próprios.** O Pandoc usou o mesmo filtro Lua em todos os motores, com larguras de coluna e diagramas. O Typst e o HTML receberam um modelo ou CSS próprios, de 33 e 11 linhas. O Quarto foi testado com a aparência padrão, e o LaTeX também. A comparação de beleza, portanto, não é igual para todos. A de recursos é.

## Comparação

"Sim" e "não" são resultados do teste, salvo indicação.

| Critério | Pandoc + Typst | Quarto (Typst) | Pandoc + Chrome | Pandoc + Paged.js | Pandoc + WeasyPrint | Pandoc + LaTeX (Tectonic) |
| --- | --- | --- | --- | --- | --- | --- |
| Capa de página inteira | Sim | Exige modelo próprio | Sim | Sim | Sim | Exige modelo próprio |
| Sumário com páginas | Sim | Sim | **Não** | Não, com o CSS testado | Sim | Sim |
| Listas de figuras e de tabelas | Sim | Não testado | Não testado | Não testado | Não testado | Não testado |
| Cabeçalho com o capítulo | Sim | Exige modelo próprio | **Não**, só texto fixo | Sim | Sim | Exige modelo próprio |
| Numeração de figuras e tabelas | Sim | Sim | Pelo filtro | Pelo filtro | Pelo filtro | Sim |
| Nota no pé da página | Sim | Sim | **Não**, vai para o fim | Sim | Sim | Sim |
| Referências ABNT | Sim | Sim | Sim | Sim | Sim | Sim |
| SVG vetorial | Sim | Sim | Sim | Sim | Sim | Precisa ser convertido em PDF |
| Mermaid | Sim, vetorial | PNG, e pelo menos dois diagramas saíram cortados | Sim, vetorial | Sim, vetorial | Vetorial, com cores de borda erradas | Sim, vetorial |
| Cabeçalho de tabela repetido | Sim | Sim | Sim | **Não** | Sim | Sim |
| Tabela larga em paisagem | Sim | Sim | Sim | **Cortada** | Sim | Exige modelo próprio |
| Linhas hifenizadas na amostra | 52 | 118, em coluna mais estreita | 1, sem hifenização visível | 1, sem hifenização visível | 39 | 10 |
| PDF marcado | Sim | Sim | Sim | Sim | Só com opção | Não |
| PDF/UA-1 no veraPDF | **Passou** | Não concluído | **Reprovado** | Não testado | Passou, com opção | Não se aplica |
| PDF/A no veraPDF | **Passou, 2a e 2b** | Não testado | **Reprovado, 2b** | Não testado | Passou, 3a | Não testado |
| Instalação | Um executável | 475 MB descompactados | Nenhuma | 548 MB de npm, somado ao mermaid-cli | 63 MB | Um executável, que baixa pacotes |

### Notas sobre cada opção

**Pandoc + Typst.**

- O Typst [marca o PDF por padrão](https://typst.app/docs/reference/pdf/) e, no modo PDF/UA-1, faz verificações extras, como a falta de texto alternativo. A documentação avisa que parte das regras não pode ser conferida por programa.
- O comando `--pdf-standard a-2a,ua-1` gerou um só arquivo aprovado nos dois padrões.
- Uma ligação interna para uma seção inexistente interrompe a compilação. Isso serve de conferência. No teste, o filtro trocou essas ligações por texto simples, porque a amostra era um trecho.
- O Typst avisa "image contains foreign object" quando o SVG do Mermaid traz texto em HTML, e no teste o diagrama saiu **sem nenhum texto**. A solução testada foi gerar o diagrama com `htmlLabels: false`. Uma ou outra quebra de linha dentro das caixas fica pior.

**Quarto.**

- Usa o [próprio executável do Typst](https://quarto.org/docs/output-formats/typst.html) e o próprio Pandoc. Acrescenta projeto, site e [referências cruzadas](https://quarto.org/docs/authoring/cross-references.html) prontas.
- Um bloco `mermaid` comum virou **código-fonte no PDF**. Para virar figura, precisa ser escrito como [`{mermaid}`](https://quarto.org/docs/authoring/diagrams.html), e o GitHub não desenha esse formato.
- Os diagramas saem em [PNG por padrão](https://quarto.org/docs/authoring/diagrams.html). Com `mermaid-format: svg`, a compilação falhou com "failed to parse SVG".
- A tabela de 12 colunas ficou ilegível sem o filtro de larguras. Com o nosso filtro Lua, o Quarto também funciona, mas então pouco acrescenta ao Pandoc.
- A data `2027` apareceu na capa como `2026-12-31`.
- O PDF/UA-1 falhou por falta de texto alternativo no gráfico, porque a amostra o guardava no título da imagem. Não foi refeito com a sintaxe do Quarto.

**Pandoc + Chrome.**

- O Chrome aceita [conteúdo nas margens da página desde a versão 131](https://developer.chrome.com/blog/print-margins). O mesmo texto lista `target-counter` e `string-set`, necessários ao sumário com páginas e ao cabeçalho por capítulo, como possibilidades futuras. O teste confirmou que os dois continuam sem efeito na versão 159.
- A hifenização não apareceu com um perfil limpo do navegador.
- Uma tabela única de 50.000 linhas terminou **sem gerar o PDF e sem mensagem de erro**, com código de saída 0 e pico de 17 GB. O resultado se repetiu em duas execuções.

**Pandoc + Paged.js.**

- Falhou com âncoras que começam por número, como `#1-ligar-a-ocorrência-à-espécie`, comuns nos documentos do projeto. Só rodou depois de trocá-las.
- Não repetiu o cabeçalho das tabelas e cortou a página em paisagem.
- O sumário ficou sem números porque o CSS usava `leader()`. Sem essa função, o resultado pode ser outro. Não foi testado.

**Pandoc + WeasyPrint.**

- É a melhor opção baseada em HTML. Aceita [sumário com páginas, cabeçalho por capítulo, notas e hifenização](https://doc.courtbouillon.org/weasyprint/stable/api_reference.html).
- A documentação diz que os arquivos PDF/A e PDF/UA [não têm validade garantida](https://doc.courtbouillon.org/weasyprint/stable/api_reference.html), e a do Pandoc chama o recurso de [experimental](https://pandoc.org/MANUAL.html#accessible-pdfs-and-pdf-archiving-standards). A amostra passou nos dois.
- O texto extraído do PDF teve letras acentuadas repetidas, como "verificaçaã o", com a fonte Cambria. Isso prejudica busca, cópia e leitura por programa. Não foi testado com outra fonte.
- Foi muito mais lento que o Typst.

**Pandoc + LaTeX.**

- É a opção mais madura e a que menos gastou memória.
- A marcação de acessibilidade pelo Pandoc exige [LuaLaTeX no TeX Live 2025 ou mais novo](https://pandoc.org/MANUAL.html#accessible-pdfs-and-pdf-archiving-standards). O Tectonic usa o motor XeTeX e gerou PDF sem marcação. A distribuição completa não foi instalada, como pedido, e esse caminho não foi testado.
- A marcação de tabelas longas ainda tem falhas abertas no projeto do LaTeX, como a [legenda marcada como célula](https://github.com/latex3/tagging-project/issues/1764). A [situação dos pacotes](https://latex3.github.io/tagging-project/tagging-status/full) traz o `longtable` como compatível, mas com mais testes a fazer.
- Cada ajuste visual exige conhecer pacotes do LaTeX.

## Documentos grandes

Cada ficha de teste tem título, uma frase e uma tabela de 14 linhas. Os dados são fictícios. O número de páginas varia porque margem e espaço mudam com a ferramenta: compare páginas, não só segundos. A memória é o pico somado do processo e dos filhos.

| Motor | 250 fichas | 2.500 fichas | 25.000 fichas |
| --- | --- | --- | --- |
| Pandoc, de Markdown para Typst | 1,0 s; 0,09 GB | 9,4 s; 0,7 GB | 93 s; 7,6 GB |
| **Typst** | 1,1 s; 0,4 GB; 113 p. | 10,9 s; 4,3 GB; 1.094 p. | **Interrompido aos 65 s, com 26 GB** |
| **Typst, em 10 volumes**, com PDF/A e PDF/UA | | | 254 s no total, com o Pandoc; 10.940 p. |
| LaTeX (Tectonic) | 2,2 s; 0,3 GB; 190 p. | 10,9 s; 0,4 GB; 1.874 p. | 97 s; 0,8 GB; 18.729 p. |
| Chrome | 1,7 s; 0,8 GB; 127 p. | 16,1 s; 5,9 GB; 1.252 p. | Não testado |
| Paged.js | 14,0 s; 1,2 GB; 127 p. | 204 s; 7,2 GB; 1.252 p. | Não testado |
| WeasyPrint | 15,5 s; 0,7 GB; 120 p. | 179 s; 6,3 GB; 1.179 p. | Não testado |
| Quarto, processo inteiro | 8,9 s; 0,6 GB; 144 p. | 127 s; 5,3 GB; 1.429 p. | Não testado |

- **Limite do teste:** o programa de medição interrompe qualquer processo que passe de 24 GB ou de 5 minutos.
- **Os "não testados"** ficaram de fora porque o tempo ou a memória de 2.500 fichas já indicavam que passariam do limite.
- **LaTeX com 25.000 fichas:** some os 92 s e 5,3 GB do Pandoc, que converte o Markdown antes.
- **Tabela única de 50.000 linhas:** o Typst gerou 1.167 páginas em 14,3 s, com 5,3 GB. O Chrome falhou.
- **Desligar a marcação no Typst não resolve a memória:** com 2.500 fichas, caiu só de 4,3 para 3,8 GB.

### Tamanho do arquivo

O Typst e o Chrome gravam a marcação de acessibilidade sem compressão. Regravar o arquivo com compressão de objetos resolve. O teste usou a biblioteca `pikepdf`, que se baseia no qpdf.

| Arquivo | Original | Comprimido |
| --- | ---: | ---: |
| Typst, 1.094 páginas, com marcação | 67,9 MB | 10,4 MB |
| Typst, 1.094 páginas, sem marcação | 5,2 MB | não medido |
| Chrome, 1.252 páginas | 71,5 MB | 12,0 MB |
| WeasyPrint, 1.179 páginas | 12,1 MB | não medido |
| LaTeX, 1.874 páginas, sem marcação | 2,2 MB | não medido |

Depois da compressão, o arquivo de 113 páginas continuou aprovado em PDF/UA-1 e PDF/A-2a. Nos dez volumes, um foi conferido em PDF/UA-1 e outro em PDF/A-2a, e os dois passaram. A compressão importa porque o GitHub [avisa acima de 50 MiB e recusa arquivos acima de 100 MiB](https://docs.github.com/en/repositories/working-with-files/managing-large-files/about-large-files-on-github). Os arquivos anexados a uma versão publicada (*release*) têm limites próprios, maiores.

### O que fazer com os anexos grandes

Estimativa a partir do teste com fichas de 14 linhas. O tamanho real depende do conteúdo de cada ficha.

| Opção para 189.800 espécies | Resultado estimado |
| --- | --- |
| Volumes de 2.500 fichas, em Typst | 76 volumes, cerca de 83.000 páginas, 790 MB e 32 minutos |
| Um PDF por espécie | 0,16 s e 100 KB cada, medidos com uma ficha: cerca de 8,5 horas e 19 GB |

Os dois são viáveis na máquina, mas um PDF de 83.000 páginas não serve a um leitor. Também passam do razoável para o [limite de 1 GB do GitHub Pages](https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits), se publicados lá. Sugestão para a decisão:

1. **PDF principal:** análise, regras, processos e um resumo das espécies e das coleções, com destaque para os casos mais importantes.
2. **Volumes separados:** coleções e, se o responsável quiser, espécies por grupo. Cada volume tem o seu Markdown, a sua capa e o seu sumário.
3. **Detalhe por espécie:** página com busca e arquivo de dados para baixar.

O Markdown de 2.500 fichas tem 2,5 MB. O GitHub só garante tentar mostrar formatados os arquivos [com menos de cerca de 2 MB](https://docs.github.com/en/repositories/creating-and-managing-repositories/repository-limits). Volumes menores, de até 1.500 fichas, respeitam esse valor.

## O mesmo Markdown no GitHub

A conversão do GitHub foi conferida pela sua API pública de Markdown, não em um arquivo publicado.

| Sintaxe | O que aparece no GitHub |
| --- | --- |
| Notas `[^1]`, tabelas, bloco `mermaid`, `<div class="paisagem">` | Certo. A `div` fica invisível |
| `{#fig-evidencia}` depois da imagem (Pandoc e Quarto) | Texto solto na tela, e a ligação para a figura não funciona |
| `: Legenda {#tbl-larga}` (Pandoc e Quarto) | Texto solto na tela |
| `::: {.landscape}` (Quarto) | Texto solto na tela |
| `@fig-evidencia` (Quarto) | Texto solto, sem ligação |
| `[@ribeiro2022]` (Pandoc e Quarto) | Texto solto. Em um dos modos da API, virou ligação para o **perfil de um usuário** com esse nome |
| Bloco `{mermaid}` (Quarto) | Código, sem o desenho |

### Convenção sem sintaxe própria

Foi testada uma convenção que só usa Markdown do GitHub e um pouco de HTML invisível. Um filtro de 24 linhas a transforma em figura, tabela e citação reais.

```markdown
A [Figura 1](#fig-evidencia) resume o resultado [(Ribeiro et al., 2022)](#ref-ribeiro2022).

<a id="fig-evidencia"></a>

![Barras: Flora 85%, Fauna 30%](grafico.svg)

**Figura 1.** Declarações com evidência, por catálogo
```

- **No GitHub:** nenhuma sintaxe sobrou na tela, e as âncoras existem.
- **No PDF:** o texto saiu igual ao da versão com a sintaxe do Pandoc, e o arquivo passou em PDF/UA-1 e PDF/A-2a. O Typst refaz a numeração e as referências cruzadas.
- **Nas páginas:** o mesmo arquivo gerou o HTML com figura, tabela, legendas e citações numeradas ou ligadas.
- **Texto alternativo dos diagramas:** o Mermaid aceita `accTitle` e `accDescr`, que não aparecem no desenho e ficam nos metadados do SVG (testado). O filtro usa o primeiro como legenda e o segundo como texto alternativo.

Os números escritos no Markdown precisam ser mantidos por quem gera o arquivo. Como um programa vai gerá-lo, isso é simples.

## Cuidados, qualquer que seja a escolha

- **Largura das colunas.** Quando uma linha da tabela passa da largura de coluna do texto, o Pandoc divide o espaço [pela quantidade de traços](https://pandoc.org/MANUAL.html#extension-pipe_tables) da linha de separação. Com `| --- | --- |`, todas as colunas ficam iguais. O filtro testado calcula a largura pelo conteúdo.
- **Diagramas altos.** O caminho do nome, de `processo.md`, cabe em uma página, mas com letra pequena demais para ler. Ele precisa ser dividido ou simplificado para o PDF.
- **Números nos títulos.** `evidencias.md` já numera algumas seções à mão. Com a numeração automática, aparece "2.2 1. Ligar a ocorrência à espécie".
- **Ligações relativas.** O filtro trocou `./decisoes-x.md` pelo endereço no GitHub. Sem isso, a ligação não funciona no PDF.
- **Fontes.** O Typst traz a Libertinus Serif embutida. A Arial do teste vem do Windows. Para o resultado não mudar de máquina, as fontes devem ser livres e acompanhar o projeto.
- **Mermaid.** O mermaid-cli precisou de Node e Chrome, e levou cerca de 1 segundo por diagrama. Os SVG podem ser guardados e refeitos só quando o texto muda.

## Licença e maturidade

| Projeto | Licença | Situação em 2027-01-02 |
| --- | --- | --- |
| [Pandoc](https://github.com/jgm/pandoc) | [GPL-2.0 ou posterior](https://github.com/jgm/pandoc/blob/main/COPYRIGHT) | Versão 3.15, de dezembro de 2026 |
| [Typst](https://github.com/typst/typst) | Apache-2.0 | Versão 0.15.1, de julho de 2026. Ainda antes da 1.0: uma versão nova pode exigir ajuste no modelo |
| [Quarto](https://github.com/quarto-dev/quarto-cli) | [MIT](https://github.com/quarto-dev/quarto-cli/blob/main/COPYING.md) | Versão 1.11.10, de dezembro de 2026 |
| [WeasyPrint](https://github.com/Kozea/WeasyPrint) | BSD-3-Clause | Versão 70.0, de setembro de 2026 |
| [Paged.js](https://github.com/pagedjs/pagedjs) | MIT | Repositório ativo |
| [Tectonic](https://github.com/tectonic-typesetting/tectonic) | [MIT](https://github.com/tectonic-typesetting/tectonic/blob/master/LICENSE), com partes sob outras licenças livres | Versão 0.17.0, de julho de 2026 |
| [Estilo ABNT](https://github.com/citation-style-language/styles/blob/master/associacao-brasileira-de-normas-tecnicas.csl) | CC BY-SA 3.0 | Atualizado em dezembro de 2026 |

A licença da ferramenta não alcança o relatório gerado, mas o estilo ABNT, se for copiado para o repositório, leva o crédito e a licença dele.

## Por que Typst, e não as outras

1. **Contra o Quarto:** por baixo é o mesmo Pandoc com Typst. O que ele acrescenta exige sintaxe que o GitHub mostra como texto solto, e ele pesa 475 MB. Valeria a pena se o site precisasse de navegação e busca prontas.
2. **Contra o Chrome:** falta sumário com páginas, cabeçalho por capítulo e nota no pé da página, básicos em uma publicação como a do IBGE, e o PDF foi reprovado em acessibilidade.
3. **Contra o WeasyPrint:** faz quase tudo, mas foi cerca de 16 vezes mais lento, errou cores dos diagramas e corrompeu a extração de letras acentuadas no teste. É a melhor segunda opção se o responsável preferir um só CSS para páginas e PDF.
4. **Contra o LaTeX:** é imbatível em volume, mas a acessibilidade exige uma instalação grande e ainda tem falhas abertas em tabelas longas.

**O risco principal** é a versão do Typst. A proteção é fixar a versão e guardar o SHA-256, como o projeto já prevê para os [dados de referência](../../dataClean/decisoes-dados-de-referencia.md).

**Custo estimado de manutenção:** o teste inteiro usou cinco arquivos pequenos para o caminho recomendado e a página, com 128 linhas: três filtros Lua, um modelo Typst e um programa para os diagramas. São descartáveis e não estão no repositório.

## O que não foi testado

- LuaLaTeX com marcação de acessibilidade, por exigir distribuição completa.
- PDF/UA-1 no Quarto com texto alternativo na sintaxe dele.
- Leitura por um leitor de tela. A aprovação do veraPDF não garante boa leitura.
- Mapas com muitos pontos ou polígonos em SVG, que podem pesar mais que as tabelas.
- Os relatórios reais por espécie e por coleção, que ainda não existem.
- As páginas publicadas no GitHub Pages.
