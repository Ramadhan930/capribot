import { Talk, GetMood, RecordAndTranscribe, ConnectCalendar, LogLine } from '../wailsjs/go/main/App.js'
import { EventsOn } from '../wailsjs/runtime/runtime.js'
import { setMood, say, startIdle, glitch, setListening, setExpression, walkToMood } from './pet.js'
import { addChat, initMenu, loadHistory } from './chat.js'
import { openPanel } from './panel.js'
import { errText } from './util.js'

const askBox = document.getElementById('ask-box')
const askInput = document.getElementById('ask-input')
const micBtn = document.getElementById('mic')

const PH_DEFAULT = 'Talk to Capri...'
const PH_REASON = 'Why? Type or speak your reason...'
let awaitingReason = false

function setAwaiting(on) {
  awaitingReason = on
  askInput.placeholder = on ? PH_REASON : PH_DEFAULT
}

// Balasan dari latar belakang: balon, chat, dan dicatat ke riwayat.
function reply(text, ms = 10000) {
  say(text, ms)
  addChat('capri', text)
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
  addChat('capri', q)
  LogLine('capri', q).catch(() => {})
  openPanel()
  askInput.focus()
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

EventsOn('auth_lost', (x) => {
  reply(x.message, 15000)
  glitch(800)
})

askBox.addEventListener('submit', async (e) => {
  e.preventDefault()
  const text = askInput.value.trim()
  if (!text) return
  askInput.value = ''
  addChat('you', text)
  askInput.disabled = true
  try {
    const v = await Talk(text)
    if (v.action) addChat('sys', v.action)
    addChat('capri', v.reply)
    say(v.reply, v.awaitingReason ? 0 : 10000)
    if (v.intent === 'apology') {
      walkToMood(v.mood)
    } else {
      setExpression(v.expression, 5000)
    }
    setAwaiting(v.awaitingReason)
  } catch (err) {
    addChat('sys', errText(err))
    glitch(600)
  } finally {
    askInput.disabled = false
    askInput.focus()
  }
})

micBtn.addEventListener('click', async () => {
  micBtn.disabled = true
  micBtn.textContent = 'Listening...'
  setListening(true)
  try {
    const text = await RecordAndTranscribe(5)
    askInput.value = askInput.value ? askInput.value + ' ' + text : text
  } catch (err) {
    addChat('sys', errText(err))
    glitch(600)
  } finally {
    setListening(false)
    micBtn.disabled = false
    micBtn.textContent = 'Speak (5s)'
  }
})

async function connect() {
  addChat('sys', 'Open the URL printed in the WSL terminal in your Windows browser.')
  try {
    addChat('sys', await ConnectCalendar())
  } catch (err) {
    addChat('sys', errText(err))
  }
}

refreshMood()
startIdle()
initMenu({ onConnect: connect })
loadHistory()

// Pengingat ulang saat user belum menjawab. Berhenti saat user mengirim pesan.
EventsOn('nag', (n) => {
  setExpression('annoyed', 4000)
  reply(n.message, 8000)
})
