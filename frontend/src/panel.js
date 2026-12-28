// Membuka dan menutup panel chat, mengatur ukuran jendela, dan menyembunyikan teks chat.
import { WindowSetSize } from '../wailsjs/runtime/runtime.js'

const panel = document.getElementById('panel')
const sizeBtn = document.getElementById('size-btn')
const dashboard = document.getElementById('dashboard')

const SIZES = { S: { w: 260, h: 300 }, M: { w: 440, h: 640 }, L: { w: 580, h: 900 } }
const PANEL_CYCLE = ['M', 'L']

let open = false
let size = 'S'
let preferred = 'M' // ukuran panel yang terakhir dipilih user

function applySize(key) {
  size = key
  const s = SIZES[key]
  WindowSetSize(s.w, s.h)
  sizeBtn.textContent = `Size ${key}`
}

export function isPanelOpen() {
  return open
}

export function openPanel() {
  if (open) return
  open = true
  document.body.classList.add('panel-open')
  document.body.classList.remove('chat-hidden')
  panel.classList.remove('hidden')
  applySize(preferred)
}

export function closePanel() {
  if (!open) return
  open = false
  document.body.classList.remove('panel-open', 'chat-hidden')
  panel.classList.add('hidden')
  dashboard.classList.add('hidden')
  applySize('S')
}

// Klik wajah: panel tertutup dibuka. Panel terbuka hanya menyembunyikan atau menampilkan teks chat.
export function togglePanel() {
  if (!open) {
    openPanel()
    return
  }
  document.body.classList.toggle('chat-hidden')
}

sizeBtn.addEventListener('click', () => {
  if (!open) return
  const next = PANEL_CYCLE[(PANEL_CYCLE.indexOf(size) + 1) % PANEL_CYCLE.length]
  preferred = next
  applySize(next)
})

document.getElementById('panel-close').addEventListener('click', closePanel)
document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') closePanel()
})
