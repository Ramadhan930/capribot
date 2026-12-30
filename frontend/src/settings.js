import { GetSettings, SaveSettings } from '../wailsjs/go/main/App.js'
import { errText } from './util.js'

const autoEl = document.getElementById('set-autostart')
const tgEl = document.getElementById('set-telegram')
const hoursEl = document.getElementById('set-hours')
const statusEl = document.getElementById('set-status')

// Menampilkan pengaturan saat ini. Autostart dimatikan di luar Windows.
export async function loadSettings() {
  try {
    const s = await GetSettings()
    autoEl.checked = s.autostart
    autoEl.disabled = !s.autostartSupported
    tgEl.checked = s.telegramEnabled
    hoursEl.value = s.awayHours
    statusEl.textContent = s.autostartSupported ? '' : 'Autostart is only available on Windows.'
  } catch (err) {
    statusEl.textContent = 'Could not load: ' + errText(err)
  }
}

async function save() {
  statusEl.textContent = 'Saving...'
  const s = {
    autostart: autoEl.checked,
    telegramEnabled: tgEl.checked,
    awayHours: Number(hoursEl.value),
  }
  try {
    await SaveSettings(s)
    statusEl.textContent = 'Saved.'
  } catch (err) {
    statusEl.textContent = 'Error: ' + errText(err)
    loadSettings() // kembalikan tampilan ke kondisi yang benar-benar tersimpan
  }
}

export function initSettings() {
  for (const el of [autoEl, tgEl, hoursEl]) {
    el.addEventListener('change', save)
  }
}
