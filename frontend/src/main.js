import { Talk, GetMood, RecordAndTranscribe, LogLine, IsWindows } from '../wailsjs/go/main/App.js'
import { EventsOn, WindowSetSize } from '../wailsjs/runtime/runtime.js'
import micropon from './assets/sprites/micropon.png'
import { setMood, say, startIdle, glitch, setExpression, walkToMood } from './pet.js'
import { initViews } from './views.js'
import { initSettings } from './settings.js'
import { errText } from './util.js'

// Ukuran jendela portrait seperti mockup. Tidak ada tombol ukuran lagi.
const WINDOW = { w: 340, h: 480 }

const composer = document.getElementById('composer')
const input = document.getElementById('ask-input')
const micBtn = document.getElementById('mic')
const micIcon = document.getElementById('mic-icon')

const PH_DEFAULT = 'Write the question here...'
const PH_REASON = 'Why? Type or speak your reason...'
let awaitingReason = false

micIcon.src = micropon

function setAwaiting(on) {
  awaitingReason = on
  input.placeholder = on ? PH_REASON : PH_DEFAULT
}

// Balasan dari latar belakang (pengingat, check-in): balon bicara dan dicatat ke riwayat.
// Balasan dari Talk sudah dicatat oleh Go, jadi tidak dicatat lagi di sini.
function reply(text, ms = 10000) {
  say(text, ms)
  LogLine('capri', text).catch(() => {})
}

function refreshMood() {
  GetMood().then((m) => setMood(m, false))
}

EventsOn('mood', (m) => setMood(m.mood))

EventsOn('reminder', (r) => {
  setExpression('surprised', 3000)
  reply(`Heads up: "${r.title}" starts around ${r.start}.`)
})

EventsOn('missed', (m) => {
  setExpression('disappointed', 4000)
  setAwaiting(true)
  const q = `You missed "${m.title}" (${m.start}). Why? You have 10 minutes to answer.`
  say(q, 0)
  LogLine('capri', q).catch(() => {})
  input.focus()
})

EventsOn('expired', (x) => {
  setAwaiting(false)
  setExpression('disappointed', 4000)
  reply(`No answer for "${x.title}". Recorded as missed.`)
  refreshMood()
})

EventsOn('checkin', (c) => {
  // Jangan menimpa pertanyaan yang sedang menunggu alasanmu.
  if (awaitingReason) return
  reply(c.message, 12000)
})

// Pengingat ulang dari Go. Tidak dicatat ke riwayat agar tidak memenuhi konteks model.
EventsOn('nag', (n) => {
  setExpression('annoyed', 3000)
  say(n.message, awaitingReason ? 0 : 10000)
})

EventsOn('auth_lost', (x) => {
  reply(x.message, 15000)
  glitch(800)
})

composer.addEventListener('submit', async (e) => {
  e.preventDefault()
  const text = input.value.trim()
  if (!text) return
  input.value = ''
  input.disabled = true
  say('…', 0)
  try {
    const v = await Talk(text)
    const line = v.action ? `${v.reply}\n(${v.action})` : v.reply
    say(line, v.awaitingReason ? 0 : 10000)
    if (v.intent === 'apology') {
      walkToMood(v.mood)
    } else {
      setExpression(v.expression, 5000)
    }
    setAwaiting(v.awaitingReason)
  } catch (err) {
    say(errText(err), 8000)
    glitch(600)
  } finally {
    input.disabled = false
    input.focus()
  }
})

micBtn.addEventListener('click', async () => {
  micBtn.disabled = true
  micBtn.classList.add('listening')
  say('Listening…', 0)
  try {
    const text = await RecordAndTranscribe(5)
    input.value = input.value ? input.value + ' ' + text : text
    say('', 1)
  } catch (err) {
    say(errText(err), 6000)
    glitch(600)
  } finally {
    micBtn.classList.remove('listening')
    micBtn.disabled = false
  }
})

IsWindows().then((w) => {
  if (w) {
    micBtn.hidden = true
    document.querySelector('[data-go="connect"]').hidden = true
  }
})
WindowSetSize(WINDOW.w, WINDOW.h)
initViews()
initSettings()
refreshMood()
startIdle()
input.focus()

// Bingkai mengisi seluruh jendela. Konten (#app) dirancang di 340x480 lalu
// diskalakan dan dipusatkan di dalam bingkai, jadi garis merah selalu di tepi jendela.
const DESIGN = { w: 340, h: 480 }
const frame = document.getElementById('frame')
const app = document.getElementById('app')

function fit() {
  const cw = frame.clientWidth
  const ch = frame.clientHeight
  const s = Math.min(cw / DESIGN.w, ch / DESIGN.h)
  app.style.transform = `scale(${s})`
  app.style.left = `${(cw - DESIGN.w * s) / 2}px`
  app.style.top = `${(ch - DESIGN.h * s) / 2}px`
}

window.addEventListener('resize', fit)
fit()
