import { ref } from 'vue'

// UI colors and card artwork are independent contracts. IDs are persisted, never labels.
export const interfaceThemes = [{ id: 'mist', name: '淡雅黑白灰' }]
export const cardElements = [
  { id: 'metal', name: '金', icon: '◇' },
  { id: 'fire', name: '火', icon: '✹' },
  { id: 'wood', name: '木', icon: '❋' },
  { id: 'water', name: '水', icon: '≋' },
]
export const cardThemes = [{ id: 'classic', name: '元素工坊', seal: '✧' }]
export const interfaceTheme = ref('mist')
export const cardTheme = ref('classic')
export function setInterfaceTheme(id) {
  if (!interfaceThemes.some((t) => t.id === id)) return
  interfaceTheme.value = id
  document.documentElement.dataset.uiTheme = id
  localStorage.setItem('interface-theme', id)
}
export function setCardTheme(id) {
  if (!cardThemes.some((t) => t.id === id)) return
  cardTheme.value = id
  document.documentElement.dataset.cardTheme = id
  localStorage.setItem('card-theme', id)
}
export function initializeThemes() {
  const ui = localStorage.getItem('interface-theme')
  const cards = localStorage.getItem('card-theme')
  setInterfaceTheme(interfaceThemes.some((t) => t.id === ui) ? ui : 'mist')
  setCardTheme(cardThemes.some((t) => t.id === cards) ? cards : 'classic')
}
