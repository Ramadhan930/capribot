import { SubmitReason, GetMood, RecordAndTranscribe, ConnectCalendar } from '../wailsjs/go/main/App.js'
import { EventsOn } from '../wailsjs/runtime/runtime.js'

// Ganti ke 'id' kalau mau respons Bahasa Indonesia.
const LANG = 'en'

const form = document.getElementById('form')
const taskEl = document.getElementById('task')
const reasonEl = document.getElementById('reason')
const responseEl = document.getElementById('response')
const moodEl = document.getElementById('mood')
const micBtn = document.getElementById('mic')
const connectBtn = document.getElementById('connect')

// Kunci pertanyaan dari pengingat yang belum dijawab. Kosong kalau user mengetik sendiri.
let pendingKey = ''

function refreshMood() {
  GetMood().then((m) => (moodEl.textContent = m))
}
refreshMood()

EventsOn('reminder', (r) => {
  responseEl.textContent = `Heads up: "${r.title}" starts around ${r.start}.`
})

EventsOn('missed', (m) => {
  pendingKey = m.key
  taskEl.value = m.title
  reasonEl.value = ''
  responseEl.textContent = `You missed "${m.title}" (${m.start}). Why? You have 10 minutes to answer.`
  reasonEl.focus()
})

EventsOn('expired', (x) => {
  if (pendingKey === x.key) pendingKey = ''
  responseEl.textContent = `No answer for "${x.title}". Recorded as missed.`
  refreshMood()
})

EventsOn('checkin', (c) => {
  // Jangan menimpa pertanyaan yang sedang menunggu jawabanmu.
  if (pendingKey) return
  responseEl.textContent = c.message
})

EventsOn('auth_lost', (x) => {
  responseEl.textContent = x.message
})

connectBtn.addEventListener('click', async () => {
  connectBtn.disabled = true
  connectBtn.textContent = 'Waiting for Google...'
  responseEl.textContent = 'Open the URL printed in the WSL terminal in your Windows browser.'
  try {
    const msg = await ConnectCalendar()
    responseEl.textContent = msg
  } catch (err) {
    responseEl.textContent = 'Error: ' + err
  } finally {
    connectBtn.disabled = false
    connectBtn.textContent = 'Connect Calendar'
  }
})

micBtn.addEventListener('click', async () => {
  micBtn.disabled = true
  micBtn.textContent = 'Listening...'
  try {
    const text = await RecordAndTranscribe(5)
    reasonEl.value = reasonEl.value ? reasonEl.value + ' ' + text : text
  } catch (err) {
    responseEl.textContent = 'Error: ' + err
  } finally {
    micBtn.disabled = false
    micBtn.textContent = 'Speak (5s)'
  }
})

form.addEventListener('submit', async (e) => {
  e.preventDefault()
  responseEl.textContent = 'Thinking...'
  try {
    const r = await SubmitReason(pendingKey, taskEl.value, reasonEl.value, LANG)
    responseEl.textContent = r.response
    moodEl.textContent = r.mood
    pendingKey = ''
    reasonEl.value = ''
  } catch (err) {
    responseEl.textContent = 'Error: ' + err
  }
})