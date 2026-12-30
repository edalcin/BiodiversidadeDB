// Carregado no <head>, para a página não piscar no tema errado.
(() => {
  const raiz = document.documentElement
  const ler = () => {
    try { return localStorage.getItem('tema') } catch { return null }
  }
  raiz.dataset.theme = ler() ?? (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light')

  addEventListener('DOMContentLoaded', () => {
    const botao = document.getElementById('tema')
    const rotular = () => { botao.textContent = raiz.dataset.theme === 'dark' ? 'Tema claro' : 'Tema escuro' }
    botao.addEventListener('click', () => {
      raiz.dataset.theme = raiz.dataset.theme === 'dark' ? 'light' : 'dark'
      try { localStorage.setItem('tema', raiz.dataset.theme) } catch { /* sem armazenamento: vale só nesta visita */ }
      rotular()
    })
    rotular()
  })
})()
