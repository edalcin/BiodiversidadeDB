(() => {
  const alvo = (id) => document.getElementById(id)
  const dados = window.RESUMO
  if (!dados) {
    alvo('conteudo').replaceChildren(el('p', { class: 'aviso' }, 'Dados não encontrados. Na raiz do projeto, rode: go run ./dataVis'))
    return
  }

  // Texto legível sobre cada cor, nos dois temas.
  const ESCURA = '#0b0b0b'
  const SOBRE = 'var(--sobre)'
  const GRUPOS = {
    animais: { chave: 'animais', nome: 'Animais', cor: 'var(--animais)', tinta: ESCURA },
    plantas: { chave: 'plantas', nome: 'Plantas e algas', cor: 'var(--plantas)', tinta: SOBRE },
    fungos: { chave: 'fungos', nome: 'Fungos', cor: 'var(--fungos)', tinta: SOBRE },
    outros: { chave: 'outros', nome: 'Outros ou não informado', cor: 'var(--outros)', tinta: ESCURA }
  }
  const TOTAL = 'var(--total)'
  const CLASSES = {
    Insecta: 'insetos', Magnoliopsida: 'dicotiledôneas e afins', Liliopsida: 'monocotiledôneas', Arachnida: 'aranhas, ácaros e afins',
    Actinopterygii: 'peixes de nadadeiras raiadas', Gastropoda: 'caracóis e lesmas', Agaricomycetes: 'cogumelos e orelhas-de-pau',
    Malacostraca: 'camarões, caranguejos e afins', Aves: 'aves', Polychaeta: 'vermes poliquetas', Chromadorea: 'nematoides',
    Polypodiopsida: 'samambaias', Dothideomycetes: 'fungos ascomicetos', Bacillariophyceae: 'diatomáceas',
    Amphibia: 'sapos, salamandras e cecílias', Reptilia: 'répteis', Mammalia: 'mamíferos'
  }
  const data = (iso) => iso.split('-').reverse().join('/')
  const soma = (linhas, f) => linhas.reduce((s, l) => s + f(l), 0)

  const [geral] = dados.geral
  const [comp] = dados.completude
  const total = geral.registros

  /* Abertura */
  alvo('carga').textContent = `Carga de ${data(geral.carga)}`
  alvo('total-registros').textContent = numero(total)
  alvo('numeros').append(...[
    [geral.especies, 'espécies aceitas nos catálogos'],
    [geral.nomes, 'nomes científicos, com sinônimos e táxons abaixo de espécie'],
    [geral.conjuntos, `conjuntos de dados com registros, ${numero(geral.conjuntos_estrangeiros)} deles estrangeiros`],
    [comp.coordenada, `registros com coordenadas utilizáveis, ${porcento(comp.coordenada, total)} do total`]
  ].map(([n, texto]) => el('div', {}, el('dt', {}, texto), el('dd', {}, numero(n)))))

  /* Mapa: células de meio grau, classes por potência de 10 */
  const FAIXAS = ['1 a 9', '10 a 99', '100 a 999', '1.000 a 9.999', '10.000 ou mais']
  const faixa = (n) => Math.min(4, Math.floor(Math.log10(n) + 1e-9))
  const coord = (v, pos, neg) => `${numero(Math.abs(v))}°${v < 0 ? neg : pos}`
  const lugar = (c) => `${coord(c.lat + 0.25, 'N', 'S')}, ${coord(c.lon + 0.25, 'L', 'O')}`
  const noMapa = soma(dados.celulas, (c) => c.n)
  alvo('nota-mapa').textContent = `${numero(noMapa)} registros feitos no Brasil e com coordenadas, por quadrado de meio grau (cerca de 55 km). Pontos fora do território podem ser coletas marinhas ou coordenadas erradas.`
  {
    const L = 8, X0 = -74.5, Y0 = 6
    const raiz = svg('svg', {
      viewBox: `0 0 ${46.5 * 2 * L} ${40 * 2 * L}`, role: 'img',
      'aria-label': 'Mapa de densidade de registros no Brasil. Os quadrados com mais registros estão na tabela abaixo.'
    })
    for (const c of dados.celulas) {
      const r = svg('rect', { x: (c.lon - X0) * 2 * L, y: (Y0 - c.lat - 0.5) * 2 * L, width: L - 0.75, height: L - 0.75, style: `fill:var(--m${faixa(c.n) + 1})` })
      r.celula = c
      raiz.append(r)
    }
    let marcada = null
    const marcar = (r) => {
      if (r === marcada) return
      marcada?.classList.remove('marcada')
      marcada = r
      r?.classList.add('marcada')
    }
    raiz.addEventListener('pointermove', (e) => {
      const r = e.target.celula ? e.target : null
      marcar(r)
      if (r) mostrarDica(e.clientX, e.clientY, `Centro em ${lugar(r.celula)}`, [{ valor: numero(r.celula.n), nome: r.celula.n === 1 ? 'registro' : 'registros' }])
      else esconderDica()
    })
    raiz.addEventListener('pointerleave', () => { marcar(null); esconderDica() })
    const tab = tabela(['Centro do quadrado', 'Registros'], dados.celulas.slice(0, 50).map((c) => [lugar(c), c.n]))
    tab.firstChild.textContent = 'Ver tabela dos 50 quadrados com mais registros'
    alvo('mapa').append(legenda(FAIXAS.map((nome, i) => ({ nome, cor: `var(--m${i + 1})` }))), raiz, tab)
  }

  /* Táxons */
  alvo('intro-taxons').textContent = `Os nomes vêm de dois catálogos oficiais: ${dados.catalogos.map((c) => `${c.titulo} (versão ${c.versao}, de ${data(c.publicado)})`).join(' e ')}.`

  alvo('especies-grupo').append(barras(dados.nomes.map((n) => ({ ...GRUPOS[n.grupo], valor: n.especies }))))

  {
    const series = [
      { chave: 'especies', nome: 'Espécie aceita', cor: 'var(--par-a)', tinta: '#ffffff' },
      { chave: 'infra', nome: 'Subespécie, variedade ou forma aceita', cor: 'var(--par-b)', tinta: ESCURA },
      { chave: 'sinonimos', nome: 'Sinônimo', cor: 'var(--outros)', tinta: ESCURA },
      { chave: 'sem_situacao', nome: 'Sem situação informada', cor: 'var(--eixo)', tinta: ESCURA }
    ]
    alvo('situacao').append(
      legenda(series),
      ...dados.nomes.map((n) => el('div', { class: 'linha-seg' },
        el('p', {}, `${GRUPOS[n.grupo].nome}: ${numero(soma(series, (s) => n[s.chave]))} nomes`),
        segmentos(series.map((s) => ({ ...s, valor: n[s.chave] })))
      )),
      tabela(['Grupo', ...series.map((s) => s.nome)], dados.nomes.map((n) => [GRUPOS[n.grupo].nome, ...series.map((s) => n[s.chave])]))
    )
  }

  const gruposDe = (linhas) => legenda(['animais', 'plantas', 'fungos'].filter((g) => linhas.some((l) => l.grupo === g)).map((g) => GRUPOS[g]))
  alvo('classes').append(
    gruposDe(dados.classes),
    barras(dados.classes.map((c) => ({ nome: c.classe, detalhe: CLASSES[c.classe], valor: c.especies, cor: GRUPOS[c.grupo].cor })))
  )

  {
    const [e] = dados.endemismo
    alvo('nota-dominios').textContent = `Das ${numero(e.nativas)} espécies aceitas e nativas, ${numero(e.endemicas)} (${porcento(e.endemicas, e.nativas)}) só existem no Brasil. Uma espécie pode ocorrer em mais de um domínio.`
    const series = [
      { nome: 'Endêmicas do Brasil', cor: 'var(--plantas)', tinta: SOBRE },
      { nome: 'Demais nativas', cor: 'var(--outros)', tinta: ESCURA }
    ]
    const maior = Math.max(...dados.dominios.map((d) => d.especies))
    alvo('dominios').append(
      legenda(series),
      ...dados.dominios.map((d) => {
        const barra = segmentos([{ ...series[0], valor: d.endemicas }, { ...series[1], valor: d.especies - d.endemicas }], d.especies / maior)
        barra.style.width = `${(100 * d.especies) / maior}%`
        return el('div', { class: 'linha-seg' }, el('p', {}, `${d.dominio}: ${numero(d.especies)} espécies`), barra)
      }),
      tabela(['Domínio', 'Espécies nativas', 'Endêmicas do Brasil'], dados.dominios.map((d) => [d.dominio, d.especies, d.endemicas]))
    )
  }

  /* Estados */
  {
    const colunas = [
      { chave: 'nome', nome: 'Estado' },
      GRUPOS.animais, GRUPOS.plantas, GRUPOS.fungos,
      { chave: 'registros', nome: 'Registros de coleta', cor: TOTAL }
    ]
    const maximos = Object.fromEntries(colunas.slice(1).map((c) => [c.chave, Math.max(...dados.estados.map((e) => e[c.chave]))]))
    const corpo = el('tbody')
    const cabecalhos = colunas.map((c) => {
      const botao = el('button', { type: 'button' }, c.nome)
      botao.addEventListener('click', () => ordenar(c.chave))
      return el('th', { scope: 'col' }, botao)
    })
    function ordenar(chave) {
      const porNome = (a, b) => a.nome.localeCompare(b.nome, 'pt-BR')
      const linhas = [...dados.estados].sort((a, b) => (chave === 'nome' ? 0 : b[chave] - a[chave]) || porNome(a, b))
      cabecalhos.forEach((th, i) => {
        const ativa = colunas[i].chave === chave
        if (ativa) th.setAttribute('aria-sort', chave === 'nome' ? 'ascending' : 'descending')
        else th.removeAttribute('aria-sort')
        th.firstChild.textContent = colunas[i].nome + (ativa ? (chave === 'nome' ? ' ↑' : ' ↓') : '')
      })
      corpo.replaceChildren(...linhas.map((e) => el('tr', {},
        el('th', { scope: 'row' }, e.nome),
        ...colunas.slice(1).map((c) => el('td', {}, el('div', { class: 'celula' },
          el('span', {}, numero(e[c.chave])),
          el('i', { style: `width:${(100 * e[c.chave]) / maximos[c.chave]}%;background:${c.cor}` })
        )))
      )))
    }
    ordenar('registros')
    alvo('tabela-estados').append(el('table', {}, el('thead', {}, el('tr', {}, ...cabecalhos)), corpo))
    alvo('nota-estados').textContent = `O estado foi reconhecido em ${porcento(comp.estado, comp.no_brasil)} dos ${numero(comp.no_brasil)} registros feitos no Brasil. Os demais não informam o estado ou usam uma grafia não reconhecida.`
  }

  /* Ocorrências */
  {
    const porGrupo = Object.fromEntries(dados.grupos.map((g) => [g.grupo, g.registros]))
    const nacionais = total - geral.registros_estrangeiros
    alvo('intro-ocorrencias').textContent = 'Quase todos os registros são de espécimes preservados: exsicatas de herbário, animais em coleções zoológicas e afins.'

    const series = Object.values(GRUPOS)
    const nas = soma(dados.decadas, (d) => soma(series, (s) => d[s.chave]))
    const ultima = dados.decadas.at(-1).decada
    alvo('nota-decadas').textContent = `${numero(nas)} registros com ano entre 1800 e hoje. A década de ${ultima} está incompleta. Ficam de fora os registros sem ano ou com ano improvável.`
    colunasEmpilhadas(alvo('decadas'), dados.decadas.map((d) => ({ rotulo: String(d.decada), titulo: `Década de ${d.decada}`, valores: d })), series)
    alvo('decadas').append(tabela(['Década', ...series.map((s) => s.nome)], dados.decadas.map((d) => [String(d.decada), ...series.map((s) => d[s.chave])])))

    alvo('nota-grupos').textContent = 'Segundo o reino que a coleção informou. "Outros" inclui protistas, bactérias e reinos preenchidos com erro.'
    const partesGrupo = series.map((s) => ({ ...s, valor: porGrupo[s.chave] ?? 0 })).sort((a, b) => b.valor - a.valor)
    const partesOrigem = [
      { nome: 'Coleções brasileiras', valor: nacionais, cor: 'var(--par-a)', tinta: '#ffffff' },
      { nome: 'Coleções estrangeiras', valor: geral.registros_estrangeiros, cor: 'var(--par-b)', tinta: ESCURA }
    ]
    for (const [id, partes] of [['grupos', partesGrupo], ['origem', partesOrigem]]) {
      alvo(id).append(segmentos(partes), legenda(partes), tabela(['', 'Registros'], partes.map((p) => [p.nome, p.valor])))
    }

    const titulo = (s) => s[0] + s.slice(1).toLowerCase()
    alvo('familias').append(
      gruposDe(dados.familias),
      barras(dados.familias.map((f) => ({ nome: titulo(f.familia), valor: f.registros, cor: GRUPOS[f.grupo].cor })))
    )
    alvo('colecoes').append(
      legenda([partesOrigem[0], partesOrigem[1]]),
      barras(dados.colecoes.map((c) => ({ nome: c.titulo, valor: c.registros, cor: partesOrigem[c.estrangeira ? 1 : 0].cor })))
    )
  }

  /* Preenchimento */
  alvo('completude').append(barrasParte([
    { nome: 'Nome científico', valor: comp.nome },
    { nome: 'Ano da coleta', valor: comp.ano },
    { nome: 'Identificação até espécie', detalhe: 'com epíteto específico', valor: comp.epiteto },
    { nome: 'Município', valor: comp.municipio },
    { nome: 'Quem identificou', valor: comp.determinador },
    { nome: 'Coordenadas utilizáveis', detalhe: 'fora as impossíveis e as 0, 0', valor: comp.coordenada },
    { nome: 'Imagem ou outra mídia', valor: comp.midia }
  ].map((l) => ({ ...l, total })).sort((a, b) => b.valor - a.valor), TOTAL))
})()
