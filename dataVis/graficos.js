// Peças comuns das páginas de dataVis. Sem dependências.
// Textos vindos do banco entram sempre por textContent, nunca por innerHTML.
const fmt = new Intl.NumberFormat('pt-BR')
const fmtCurto = new Intl.NumberFormat('pt-BR', { notation: 'compact', maximumFractionDigits: 1 })
const numero = (n) => fmt.format(n)
const curto = (n) => fmtCurto.format(n)

// Uma parte pequena nunca vira "0%", nem uma quase completa vira "100%".
function porcento(parte, total) {
  const p = (100 * parte) / total
  if (p > 0 && p < 1) return '<1%'
  if (p < 100 && p >= 99.5) return '>99%'
  return `${Math.round(p)}%`
}

function el(nome, atributos = {}, ...filhos) {
  const no = document.createElement(nome)
  return montar(no, atributos, filhos)
}
function svg(nome, atributos = {}, ...filhos) {
  const no = document.createElementNS('http://www.w3.org/2000/svg', nome)
  return montar(no, atributos, filhos)
}
function montar(no, atributos, filhos) {
  for (const [chave, valor] of Object.entries(atributos)) {
    // O estilo vai pela propriedade: funciona também com CSP restrita.
    if (chave === 'style') no.style.cssText = valor
    else no.setAttribute(chave, valor)
  }
  no.append(...filhos)
  return no
}

/* Dica: mesma informação no ponteiro e no foco do teclado. */
const dica = document.getElementById('dica')

function mostrarDica(x, y, titulo, linhas) {
  dica.replaceChildren(
    el('p', {}, titulo),
    ...linhas.map(({ valor, nome, cor }) =>
      el('div', {}, ...(cor ? [el('i', { style: `background:${cor}` })] : []), el('strong', {}, valor), nome ?? '')
    )
  )
  dica.hidden = false
  const { width, height } = dica.getBoundingClientRect()
  const esquerda = x + 14 + width > innerWidth ? x - width - 14 : x + 14
  const topo = y + 14 + height > innerHeight ? y - height - 14 : y + 14
  dica.style.transform = `translate(${Math.max(4, esquerda)}px, ${Math.max(4, topo)}px)`
}
const esconderDica = () => { dica.hidden = true }

function comDica(no, titulo, linhas) {
  no.setAttribute('tabindex', '0')
  no.setAttribute('aria-label', `${titulo}: ${linhas.map((l) => [l.valor, l.nome].filter(Boolean).join(' ')).join('; ')}`)
  no.addEventListener('pointermove', (e) => mostrarDica(e.clientX, e.clientY, titulo, linhas))
  no.addEventListener('pointerleave', esconderDica)
  no.addEventListener('focus', () => {
    if (!no.matches(':focus-visible')) return
    const r = no.getBoundingClientRect()
    mostrarDica(r.left + r.width / 2, r.top + r.height / 2, titulo, linhas)
  })
  no.addEventListener('blur', esconderDica)
  return no
}

function legenda(series) {
  return el('ul', { class: 'legenda' }, ...series.map((s) => el('li', {}, el('i', { style: `background:${s.cor}` }), s.nome)))
}

function tabela(cabecalhos, linhas) {
  return el('details', {},
    el('summary', {}, 'Ver tabela'),
    el('div', { class: 'rolagem' },
      el('table', {},
        el('thead', {}, el('tr', {}, ...cabecalhos.map((c) => el('th', { scope: 'col' }, c)))),
        el('tbody', {}, ...linhas.map(([nome, ...valores]) =>
          el('tr', {}, el('th', { scope: 'row' }, nome), ...valores.map((v) => el('td', {}, typeof v === 'number' ? numero(v) : v)))
        ))
      )
    )
  )
}

/* linhas: [{ nome, detalhe?, valor, cor }]. O valor fica escrito em cada barra. */
function barras(linhas) {
  const maior = Math.max(...linhas.map((l) => l.valor))
  return el('ul', { class: 'barras' }, ...linhas.map((l) =>
    el('li', {},
      el('span', { class: 'nome' }, l.nome, ...(l.detalhe ? [el('small', {}, l.detalhe)] : [])),
      el('span', { class: 'trilho' },
        el('span', { class: 'barra', style: `width:${(100 * l.valor) / maior}%;background:${l.cor}` }),
        el('span', { class: 'valor' }, numero(l.valor))
      )
    )
  ))
}

/* Barras de 0 a 100%, com o trilho inteiro à mostra. linhas: [{ nome, detalhe?, valor, total }] */
function barrasParte(linhas, cor) {
  return el('ul', { class: 'barras parte' }, ...linhas.map((l) =>
    comDica(el('li', {},
      el('span', { class: 'nome' }, l.nome, ...(l.detalhe ? [el('small', {}, l.detalhe)] : [])),
      el('span', { class: 'trilho' },
        el('span', { class: 'faixa' }, el('span', { class: 'barra', style: `display:block;width:${(100 * l.valor) / l.total}%;background:${cor}` })),
        el('span', { class: 'valor' }, porcento(l.valor, l.total))
      )
    ), l.nome, [{ valor: numero(l.valor), nome: `de ${numero(l.total)}` }])
  ))
}

/* partes: [{ nome, valor, cor, tinta }], com tinta = cor do texto sobre a barra. O rótulo só entra no segmento em que cabe.
   escala: parte da largura disponível que a barra inteira ocupa. */
function segmentos(partes, escala = 1) {
  const total = partes.reduce((soma, p) => soma + p.valor, 0)
  return el('div', { class: 'segmentos' }, ...partes.filter((p) => p.valor > 0).map((p) => {
    const cabe = (escala * p.valor) / total >= 0.12
    return comDica(
      el('span', { role: 'img', class: cabe ? '' : 'estreito', style: `flex:${p.valor / total} 1 0;background:${p.cor};color:${p.tinta}` }, cabe ? porcento(p.valor, total) : ''),
      p.nome, [{ valor: numero(p.valor), nome: `(${porcento(p.valor, total)})`, cor: p.cor }]
    )
  }))
}

/* Refaz o desenho quando a largura muda, para o texto do SVG não encolher. */
function aoRedimensionar(alvo, desenhar) {
  let largura = 0
  new ResizeObserver(([{ contentRect }]) => {
    const nova = Math.round(contentRect.width)
    if (nova === largura || nova === 0) return
    largura = nova
    requestAnimationFrame(() => desenhar(nova))
  }).observe(alvo)
}

// Passo "redondo" (1, 2 ou 5 vezes uma potência de 10) para cerca de n divisões.
function passoRedondo(maximo, n) {
  const bruto = maximo / n
  const potencia = 10 ** Math.floor(Math.log10(bruto))
  return potencia * [1, 2, 5, 10].find((m) => m * potencia >= bruto)
}

/* linhas: [{ rotulo, titulo, valores: { serie: n } }]; series: [{ chave, nome, cor }] */
function colunasEmpilhadas(alvo, linhas, series) {
  const desenho = el('div')
  alvo.append(legenda(series), desenho)
  aoRedimensionar(desenho, (largura) => {
    const altura = 320, topo = 24, pe = 26, esq = 52
    const totais = linhas.map((l) => series.reduce((s, x) => s + l.valores[x.chave], 0))
    const passo = passoRedondo(Math.max(...totais), 5)
    const teto = Math.ceil(Math.max(...totais) / passo) * passo
    const y = (v) => altura - pe - (v / teto) * (altura - topo - pe)
    const banda = (largura - esq) / linhas.length
    const barra = Math.min(24, banda * 0.7)
    const pulo = Math.ceil(44 / banda)
    const maior = totais.indexOf(Math.max(...totais))
    const raiz = svg('svg', { viewBox: `0 0 ${largura} ${altura}`, role: 'group' })

    for (let v = 0; v <= teto; v += passo) {
      raiz.append(
        svg('line', { x1: esq, x2: largura, y1: y(v), y2: y(v), class: v ? 'grade-y' : 'base' }),
        svg('text', { x: esq - 8, y: y(v) + 4, 'text-anchor': 'end' }, curto(v))
      )
    }
    linhas.forEach((l, i) => {
      const centro = esq + banda * (i + 0.5)
      const x = centro - barra / 2
      const visiveis = series.filter((s) => l.valores[s.chave] > 0)
      let base = 0
      visiveis.forEach((s, j) => {
        const cima = y(base + l.valores[s.chave])
        // 2px de respiro entre segmentos; segmentos finos demais dispensam.
        const alt = y(base) - cima
        const vao = j > 0 && alt > 3 ? 2 : 0
        const h = alt - vao
        const r = j === visiveis.length - 1 ? Math.min(4, h, barra / 2) : 0
        raiz.append(svg('path', {
          d: `M${x},${cima + h}V${cima + r}q0,${-r} ${r},${-r}h${barra - 2 * r}q${r},0 ${r},${r}V${cima + h}z`,
          style: `fill:${s.cor}`
        }))
        base += l.valores[s.chave]
      })
      if (i % pulo === 0) raiz.append(svg('text', { x: centro, y: altura - 8, 'text-anchor': 'middle' }, l.rotulo))
      if (i === maior) raiz.append(svg('text', { x: centro, y: y(base) - 8, 'text-anchor': 'middle' }, curto(base)))
      raiz.append(comDica(
        svg('rect', { class: 'alvo', role: 'img', x: esq + banda * i, y: topo, width: banda, height: altura - topo - pe }),
        l.titulo,
        [{ valor: numero(totais[i]), nome: 'no total' }, ...series.map((s) => ({ valor: numero(l.valores[s.chave]), nome: s.nome, cor: s.cor }))]
      ))
    })
    desenho.replaceChildren(raiz)
  })
}
