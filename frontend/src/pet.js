import { togglePanel } from './panel.js'
// Wajah Capri memakai sprite dari Figma. Tidak memanggil LLM, jadi tidak memakai kuota Groq.
import happy from './assets/sprites/happy.png'
import happyTalk from './assets/sprites/happy_talk.png'
import neutral from './assets/sprites/neutral.png'
import neutralTalk from './assets/sprites/neutral_talk.png'
import sarcasm from './assets/sprites/sarcasm.png'
import sarcasmTalk from './assets/sprites/sarcasm_talk.png'
import annoyed from './assets/sprites/annoyed.png'
import annoyedTalk from './assets/sprites/annoyed_talk.png'
import angry from './assets/sprites/angry.png'
import caring from './assets/sprites/caring.png'
import caringTalk from './assets/sprites/caring_talk.png'
import surprised from './assets/sprites/surprised.png'
import surprisedTalk from './assets/sprites/surprised_talk.png'
import disappointed from './assets/sprites/disappointed.png'
import disappointedTalk from './assets/sprites/disappointed_talk.png'
import micropon from './assets/sprites/micropon.png'
import glitchSprite from './assets/sprites/glitch.png'

const pet = document.getElementById('pet')
const face = document.getElementById('face')
const bubble = document.getElementById('bubble')

// Sprite per ekspresi.
const EXPRESSIONS = {
  happy: { base: happy, talk: happyTalk },
  neutral: { base: neutral, talk: neutralTalk },
  sarcasm: { base: sarcasm, talk: sarcasmTalk },
  annoyed: { base: annoyed, talk: annoyedTalk },
  angry: { base: angry, talk: angry },
  caring: { base: caring, talk: caringTalk },
  surprised: { base: surprised, talk: surprisedTalk },
  disappointed: { base: disappointed, talk: disappointedTalk },
}

// Mood dari state machine Go (bahasa Indonesia) dipetakan ke ekspresi dasar.
const MOOD_EXPR = {
  senang: 'happy', netral: 'neutral', sarkas: 'sarcasm',
  kesal: 'annoyed', marah: 'angry', peduli: 'caring',
}

// Urutan mood dari paling marah ke paling senang, dipakai untuk transisi bertahap.
const MOOD_LADDER = ['marah', 'kesal', 'sarkas', 'netral', 'peduli', 'senang']
const LADDER_EXPR = {
  marah: 'angry', kesal: 'annoyed', sarkas: 'sarcasm',
  netral: 'neutral', peduli: 'caring', senang: 'happy',
}

const POKE_LINES = {
  senang: ['Hehe, hi!', 'Ready when you are.'],
  netral: ['Hey.', 'Need something?'],
  sarkas: ['Poking me again? Bold.', 'Riveting. Really.'],
  kesal: ['Not now.', 'Do you mind?'],
  marah: ['Stop it.', 'I said stop.'],
  peduli: ["I'm here. Take your time.", 'Are you doing okay?'],
}

let bubbleTimer = null
let glitchTimer = null
let angryTimer = null
let expressionTimer = null
let walkTimer = null
let expression = null
let currentMood = 'netral'
let talking = false

const pick = (arr) => arr[Math.floor(Math.random() * arr.length)]

// Badge mikrofon untuk status mendengarkan.
pet.style.position = 'relative'
const micBadge = document.createElement('img')
micBadge.src = micropon
micBadge.alt = ''
micBadge.style.cssText = 'position:absolute; top:4px; right:4px; width:40px; display:none; pointer-events:none;'
pet.appendChild(micBadge)

// Memilih sprite: ekspresi sementara lebih dulu, lalu mood. Tidak menimpa glitch yang sedang tampil.
function render() {
  if (pet.classList.contains('glitch-fx')) return
  const key = expression || MOOD_EXPR[currentMood] || 'neutral'
  const set = EXPRESSIONS[key] || EXPRESSIONS.neutral
  face.src = talking ? set.talk : set.base
}

export function setListening(on) {
  micBadge.style.display = on ? 'block' : 'none'
}

// Ekspresi sementara lalu kembali ke mood. Nama harus ada di EXPRESSIONS.
export function setExpression(name, ms = 3000) {
  if (!EXPRESSIONS[name]) return
  expression = name
  clearTimeout(expressionTimer)
  render()
  expressionTimer = setTimeout(() => {
    expression = null
    render()
  }, ms)
}

export function glitch(ms = 500) {
  face.src = glitchSprite
  pet.classList.add('glitch-fx')
  clearTimeout(glitchTimer)
  glitchTimer = setTimeout(() => {
    pet.classList.remove('glitch-fx')
    render()
  }, ms)
}

function scheduleAngryGlitch() {
  clearTimeout(angryTimer)
  if (currentMood !== 'marah') return
  angryTimer = setTimeout(() => {
    if (currentMood !== 'marah') return
    glitch(120 + Math.random() * 180)
    scheduleAngryGlitch()
  }, 900 + Math.random() * 1100)
}

// Mengubah mood dari state machine. animate=false dipakai saat memuat mood awal.
export function setMood(mood, animate = true) {
  if (!MOOD_EXPR[mood] || mood === currentMood) return
  currentMood = mood
  pet.dataset.mood = mood
  if (animate) glitch(600)
  else render()
  scheduleAngryGlitch()
}

// Berpindah bertahap dari mood sekarang ke target, satu tingkat per langkah, dengan glitch di tiap langkah.
// Dipakai saat user minta maaf supaya wajah berubah pelan-pelan: marah, kesal, sarkas, lalu netral.
export function walkToMood(target, stepMs = 1100) {
  clearTimeout(walkTimer)
  clearTimeout(expressionTimer)
  clearTimeout(angryTimer)

  const from = MOOD_LADDER.indexOf(currentMood)
  const to = MOOD_LADDER.indexOf(target)
  if (to < 0) return
  if (from < 0 || from === to) {
    setMood(target)
    return
  }

  const dir = to > from ? 1 : -1
  let i = from
  const step = () => {
    i += dir
    const name = MOOD_LADDER[i]
    currentMood = name
    pet.dataset.mood = name
    expression = i === to ? null : LADDER_EXPR[name]
    glitch(350)
    if (i !== to) {
      walkTimer = setTimeout(step, stepMs)
    } else {
      scheduleAngryGlitch()
    }
  }
  step()
}

// ms > 0: balon hilang otomatis. ms = 0: tetap tampil sampai diganti.
export function say(text, ms = 8000) {
  bubble.textContent = text
  bubble.classList.add('show')
  talking = true
  render()
  clearTimeout(bubbleTimer)
  if (ms > 0) {
    bubbleTimer = setTimeout(hideBubble, ms)
  }
}

function hideBubble() {
  bubble.classList.remove('show')
  talking = false
  render()
}

function scheduleTilt() {
  setTimeout(() => {
    if (currentMood !== 'marah') {
      face.classList.add('tilt')
      setTimeout(() => face.classList.remove('tilt'), 900)
    }
    scheduleTilt()
  }, 12000 + Math.random() * 10000)
}

export function startIdle() {
  render()
  scheduleTilt()
}


// Klik wajah: tampilkan atau sembunyikan chat.
pet.addEventListener('click', () => {
  pet.classList.add('poked')
  setTimeout(() => pet.classList.remove('poked'), 400)
  togglePanel()
})
