// Menu hamburger dan layar. Connect tampil di bawah wajah; Dashboard dan History menggantikannya.
import { GetDashboard, GetChatHistory, ConnectCalendar } from '../wailsjs/go/main/App.js'
import { Quit } from '../wailsjs/runtime/runtime.js'
import { errText } from './util.js'
import { forceExpression } from './pet.js'
import { loadSettings } from './settings.js'

const menu = document.getElementById('menu')
const menuBtn = document.getElementById('menu-btn')
const connectBtn = document.getElementById('connect-btn')
const connectStatus = document.getElementById('connect-status')
const dashBody = document.getElementById('dash-body')
const historyLog = document.getElementById('history-log')

function row(label, value) {
  const p = document.createElement('p')
  const a = document.createElement('span')
  a.textContent = label
  const b = document.createElement('span')
  b.textContent = String(value)
  p.append(a, b)
  return p
}

function sub(text) {
  const p = document.createElement('p')
  p.className = 'sub'
  p.textContent = text
  return p
}

// name: home, connect, dashboard, atau history.
// home dan connect sama-sama menampilkan wajah; connect menambah bagiannya di bawah wajah.
export function show(name) {
  for (const el of document.querySelectorAll('[data-view]')) {
    const id = el.dataset.view
    const visible = id === 'home' ? (name === 'home' || name === 'connect') : id === name
    el.classList.toggle('hidden', !visible)
  }
  // Layar Connect polos seperti mockup: tanpa ikon menu dan tanpa kotak tanya.
  document.body.classList.toggle('connect-mode', name === 'connect')
  forceExpression(name === 'connect' ? 'annoyed' : null)
  closeMenu()
}

// Layar non-wajah yang sedang tampil, atau 'home' jika tidak ada.
export function currentLayer() {
  const shown = [...document.querySelectorAll('[data-view]')]
    .find((el) => el.dataset.view !== 'home' && !el.classList.contains('hidden'))
  return shown ? shown.dataset.view : 'home'
}

function openMenu() {
  menu.classList.remove('hidden')
  menuBtn.setAttribute('aria-expanded', 'true')
}

function closeMenu() {
  menu.classList.add('hidden')
  menuBtn.setAttribute('aria-expanded', 'false')
}

async function loadDashboard() {
  dashBody.replaceChildren(sub('Loading...'))
  try {
    const d = await GetDashboard()
    dashBody.replaceChildren(
      row('Mood', d.mood),
      row('Streak', `${d.streak} (best ${d.best})`),
      row('Missed, last 7 days', d.missedWeek),
      row('Requests left today', `chat ${d.chatLeft} · judge ${d.judgeLeft}`),
      sub('Recent tasks'),
    )
    if (!d.recent || d.recent.length === 0) {
      dashBody.appendChild(sub('No tasks yet.'))
    }
    for (const t of d.recent || []) {
      dashBody.appendChild(row(t.title, t.status))
    }
  } catch (err) {
    dashBody.replaceChildren(sub('Could not load: ' + errText(err)))
  }
}

async function loadHistory() {
  historyLog.replaceChildren()
  try {
    const lines = await GetChatHistory()
    if (!lines || lines.length === 0) {
      historyLog.appendChild(sub('No conversation yet.'))
    }
    for (const l of lines || []) {
      const div = document.createElement('div')
      div.className = `msg ${l.role === 'user' ? 'you' : 'capri'}`
      div.textContent = l.text
      historyLog.appendChild(div)
    }
    historyLog.scrollTop = historyLog.scrollHeight
  } catch (err) {
    historyLog.appendChild(sub('Could not load: ' + errText(err)))
  }
}

async function connect() {
  connectBtn.disabled = true
  connectStatus.textContent = 'Open the URL printed in the WSL terminal in your browser.'
  try {
    connectStatus.textContent = await ConnectCalendar()
  } catch (err) {
    connectStatus.textContent = 'Error: ' + errText(err)
  } finally {
    connectBtn.disabled = false
  }
}

// Memasang semua navigasi. Dipanggil sekali dari main.js.
export function initViews() {
  show('home')

  menuBtn.addEventListener('click', () => {
    if (menu.classList.contains('hidden')) openMenu()
    else closeMenu()
  })
  document.getElementById('menu-close').addEventListener('click', closeMenu)

  for (const btn of menu.querySelectorAll('[data-go]')) {
    btn.addEventListener('click', () => {
      const target = btn.dataset.go
      if (target === 'dashboard') {
        show('dashboard')
        loadDashboard()
      } else if (target === 'history') {
        show('history')
        loadHistory()
      } else if (target === 'settings') {
        show('settings')
        loadSettings()
      } else if (target === 'connect') {
        show('connect')
      }
    })
  }

  document.getElementById('quit-btn').addEventListener('click', () => Quit())
  connectBtn.addEventListener('click', connect)

  for (const btn of document.querySelectorAll('[data-back]')) {
    btn.addEventListener('click', () => show('home'))
  }

  document.addEventListener('keydown', (e) => {
    if (e.key !== 'Escape') return
    if (!menu.classList.contains('hidden')) closeMenu()
    else if (currentLayer() !== 'home') show('home')
  })
}
