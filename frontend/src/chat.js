import { GetDashboard, GetChatHistory } from '../wailsjs/go/main/App.js'
import { Quit } from '../wailsjs/runtime/runtime.js'
import { glitch } from './pet.js'
import { openPanel, togglePanel } from './panel.js'
import { errText } from './util.js'

const MAX_MESSAGES = 200

const chatLog = document.getElementById('chat-log')
const dashboard = document.getElementById('dashboard')
const ctx = document.getElementById('ctx')

// role: "you" (user), "capri", atau "sys" (status tindakan dan error).
export function addChat(role, text) {
  const div = document.createElement('div')
  div.className = `msg ${role}`
  div.textContent = text
  chatLog.appendChild(div)
  while (chatLog.children.length > MAX_MESSAGES) {
    chatLog.firstChild.remove()
  }
  chatLog.scrollTop = chatLog.scrollHeight
}

// Memuat riwayat dari Go saat aplikasi dibuka, supaya chat tidak kosong.
export async function loadHistory() {
  try {
    const lines = await GetChatHistory()
    for (const l of lines) {
      addChat(l.role === 'user' ? 'you' : 'capri', l.text)
    }
  } catch (err) {
    addChat('sys', 'Riwayat tidak bisa dimuat: ' + errText(err))
  }
}

function para(text, bold = false) {
  const p = document.createElement('p')
  p.textContent = text
  if (bold) p.style.fontWeight = 'bold'
  return p
}

function renderDashboard(d) {
  dashboard.replaceChildren()
  dashboard.appendChild(para(`Mood: ${d.mood}`))
  dashboard.appendChild(para(`Streak: ${d.streak} (best ${d.best})`))
  dashboard.appendChild(para(`Missed in the last 7 days: ${d.missedWeek}`))
  dashboard.appendChild(para('Recent tasks', true))
  if (d.recent.length === 0) {
    dashboard.appendChild(para('No tasks yet.'))
  }
  for (const t of d.recent) {
    dashboard.appendChild(para(`${t.title} - ${t.status}`))
  }
}

async function toggleDashboard() {
  if (!dashboard.classList.contains('hidden')) {
    dashboard.classList.add('hidden')
    return
  }
  try {
    renderDashboard(await GetDashboard())
    dashboard.classList.remove('hidden')
  } catch (err) {
    addChat('sys', 'Dashboard error: ' + errText(err))
    glitch(600)
  }
}

function openMenu(x, y) {
  ctx.style.left = `${Math.min(x, window.innerWidth - 180)}px`
  ctx.style.top = `${Math.min(y, window.innerHeight - 170)}px`
  ctx.classList.remove('hidden')
}

function closeMenu() {
  ctx.classList.add('hidden')
}

// Menu klik kanan. onConnect dikirim dari main.js agar chat.js tidak tahu soal Google.
export function initMenu({ onConnect }) {
  document.addEventListener('contextmenu', (e) => {
    e.preventDefault()
    openMenu(e.clientX, e.clientY)
  })
  document.addEventListener('click', (e) => {
    if (!ctx.contains(e.target)) closeMenu()
  })

  document.getElementById('ctx-open').addEventListener('click', () => {
    closeMenu()
    togglePanel()
  })
  document.getElementById('ctx-dashboard').addEventListener('click', async () => {
    closeMenu()
    openPanel()
    await toggleDashboard()
  })
  document.getElementById('ctx-connect').addEventListener('click', () => {
    closeMenu()
    onConnect()
  })
  document.getElementById('ctx-quit').addEventListener('click', () => {
    closeMenu()
    Quit()
  })
}
