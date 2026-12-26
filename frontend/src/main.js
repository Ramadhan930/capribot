import { SubmitReason, GetMood, RecordAndTranscribe } from '../wailsjs/go/main/App.js'

// Ganti ke 'id' kalau mau respons Bahasa Indonesia.
const LANG = 'en'

const form = document.getElementById('form')
const taskEl = document.getElementById('task')
const reasonEl = document.getElementById('reason')
const responseEl = document.getElementById('response')
const moodEl = document.getElementById('mood')
const micBtn = document.getElementById('mic')

GetMood().then((m) => (moodEl.textContent = m))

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
    micBtn.textContent = '🎤 Speak (5s)'
  }
})

form.addEventListener('submit', async (e) => {
  e.preventDefault()
  responseEl.textContent = 'Thinking...'
  try {
    const r = await SubmitReason(taskEl.value, reasonEl.value, LANG)
    responseEl.textContent = r.response
    moodEl.textContent = r.mood
    reasonEl.value = ''
  } catch (err) {
    responseEl.textContent = 'Error: ' + err
  }
})
