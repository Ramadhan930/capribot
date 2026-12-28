package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// nagEvery adalah jeda antar pengingat ulang saat user belum menjawab.
// Sama dengan interval poll supaya tidak ada pengecekan yang sia-sia.
const nagEvery = 2 * time.Minute

type nagKind int

const (
	nagReminder nagKind = iota // jadwal akan dimulai, belum dijawab
	nagReason                  // tugas terlewat, alasan belum diberikan
)

type nagItem struct {
	key   string
	title string
	start string
	kind  nagKind
	last  time.Time
}

// nagBook menyimpan pengingat yang belum dijawab. Aman dipakai dari banyak goroutine.
type nagBook struct {
	mu    sync.Mutex
	items map[string]nagItem
}

var nags = &nagBook{items: make(map[string]nagItem)}

// put menambah atau mengganti pengingat untuk satu event.
func (b *nagBook) put(key, title, start string, kind nagKind, now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.items[key] = nagItem{key: key, title: title, start: start, kind: kind, last: now}
}

// remove menghapus pengingat untuk satu event, misalnya setelah kedaluwarsa.
func (b *nagBook) remove(key string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.items, key)
}

// ackAll dipanggil saat user mengirim pesan apa pun. Semua pengingat berhenti.
func (b *nagBook) ackAll() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.items = make(map[string]nagItem)
}

// due mengembalikan pengingat yang sudah waktunya diulang, lalu mencatat waktunya.
func (b *nagBook) due(now time.Time) []nagItem {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []nagItem
	for k, it := range b.items {
		if now.Sub(it.last) < nagEvery {
			continue
		}
		it.last = now
		b.items[k] = it
		out = append(out, it)
	}
	return out
}

var reminderNags = []string{
	"Choom, %s starts at %s and you still haven't answered me. Still alive?",
	"Second reminder: %s at %s. Don't make me come find you.",
	"%s at %s is still waiting. Say something, anything, choom.",
}

var reasonNags = []string{
	"You missed %s and I'm still waiting for your reason. Spill it, choom.",
	"Still no reason for missing %s. I'm not forgetting this, you know.",
}

// nagDue mengirim pengingat ulang untuk pesan yang belum dijawab.
// Tidak memakai Groq: kalimatnya dipilih dari daftar tetap supaya tidak memakai kuota.
func (a *App) nagDue(now time.Time) {
	for _, it := range nags.due(now) {
		var msg string
		if it.kind == nagReason {
			msg = fmt.Sprintf(reasonNags[rand.Intn(len(reasonNags))], it.title)
		} else {
			msg = fmt.Sprintf(reminderNags[rand.Intn(len(reminderNags))], it.title, it.start)
		}
		runtime.EventsEmit(a.ctx, "nag", map[string]string{"message": msg})
	}
}
