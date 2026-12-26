import { SubmitReason, GetMood } from '../wailsjs/go/main/App.js'

// Ganti ke 'id' kalau mau respons Bahasa Indonesia.
const LANG = 'en'

const form = document.getElementById('form')
const taskEl = document.getElementById('task')
const reasonEl = document.getElementById('reason')
const responseEl = document.getElementById('response')
const moodEl = document.getElementById('mood')

GetMood().then((m) => (moodEl.textContent = m))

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