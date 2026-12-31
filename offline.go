package main

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"capri-test/internal/llm"
)

// Pemahaman tanpa model. Hanya dipakai saat kuota Groq habis atau model tidak bisa dihubungi.
// Yang dikenali hanya perintah yang jelas: tambah, geser, hapus, dan tanya jadwal.
// Penilaian alasan tugas terlewat tetap butuh model.

var (
	reClockWord = regexp.MustCompile(`(?i)\b(?:jam|pukul|at)\s*(\d{1,2})(?:[:.](\d{2}))?\s*(am|pm)?\b`)
	reClockFull = regexp.MustCompile(`(?i)\b(\d{1,2})[:.](\d{2})\s*(am|pm)?\b`)
	reClockAmPm = regexp.MustCompile(`(?i)\b(\d{1,2})\s*(am|pm)\b`)
	reDuration  = regexp.MustCompile(`(?i)(\d{1,3})\s*(?:menit|minutes?|min)\b`)
	reSplitTo   = regexp.MustCompile(`(?i)\b(?:ke|to|jadi)\b`)
)

var (
	offlineCancelWords = []string{"hapus", "hapuskan", "batalkan", "delete", "remove", "cancel"}
	offlineMoveWords   = []string{"geser", "pindahkan", "pindah", "reschedule", "move", "undur", "majukan", "mundurkan", "ubah jadwal", "ganti jam", "ubah jam"}
	offlineAddWords    = []string{"tambahkan", "tambah", "jadwalkan", "ingatkan", "ingetin", "buat", "add", "schedule", "remind"}
	offlineQueryWords  = []string{"apa", "ada", "jadwal", "tugas", "task", "agenda", "what", "free", "kosong", "lihat"}
	offlineYesWords    = []string{"ya", "yes", "y", "iya", "oke", "ok", "boleh", "setuju", "lanjut"}
	offlineNoWords     = []string{"tidak", "no", "nggak", "enggak", "batal", "jangan"}
	offlinePeriodPM    = []string{"sore", "malam", "siang", "afternoon", "evening", "night"}
	offlinePeriodAM    = []string{"pagi", "morning"}
	offlineExtraWords  = []string{"tolong", "please", "aku", "saya", "untuk", "di", "kalender", "calendar", "google",
		"capri", "jam", "pukul", "besok", "lusa", "tomorrow", "hari", "ini", "today", "minggu", "senin", "selasa",
		"rabu", "kamis", "jumat", "sabtu", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday",
		"sunday", "pagi", "siang", "sore", "malam", "menit", "minutes", "min", "selama"}
	// Kata perintah dan waktu yang dibuang dari judul. Event bernama "morning testing" tetap aman.
	offlineFillers = append(append(append(append([]string{}, offlineCancelWords...), offlineMoveWords...),
		offlineAddWords...), offlineExtraWords...)
)

var offlineWeekdays = []struct {
	day   time.Weekday
	names []string
}{
	{time.Monday, []string{"senin", "monday"}},
	{time.Tuesday, []string{"selasa", "tuesday"}},
	{time.Wednesday, []string{"rabu", "wednesday"}},
	{time.Thursday, []string{"kamis", "thursday"}},
	{time.Friday, []string{"jumat", "jum'at", "friday"}},
	{time.Saturday, []string{"sabtu", "saturday"}},
	{time.Sunday, []string{"minggu", "sunday"}},
}

// containsWord mencocokkan kata utuh, tanpa membedakan huruf besar kecil.
func containsWord(s string, words []string) bool {
	for _, w := range words {
		if regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(w) + `\b`).MatchString(s) {
			return true
		}
	}
	return false
}

func removeWords(s string, words []string) string {
	for _, w := range words {
		s = regexp.MustCompile(`(?i)\b`+regexp.QuoteMeta(w)+`\b`).ReplaceAllString(s, " ")
	}
	return s
}

// cleanTitle membuang kata perintah, waktu, dan pengisi dari judul.
func cleanTitle(s string) string {
	s = removeWords(s, offlineFillers)
	s = strings.Trim(strings.Join(strings.Fields(s), " "), " ,.!?:;-")
	if s == "" {
		return "Untitled"
	}
	return s
}

// findClock mencari jam dalam kalimat. span adalah posisi teks jam agar bisa dibuang dari judul.
func findClock(s string) (int, int, [2]int, bool) {
	if m := reClockWord.FindStringSubmatchIndex(s); m != nil {
		h, _ := strconv.Atoi(s[m[2]:m[3]])
		mi := 0
		if m[4] >= 0 {
			mi, _ = strconv.Atoi(s[m[4]:m[5]])
		}
		ap := ""
		if m[6] >= 0 {
			ap = s[m[6]:m[7]]
		}
		return finishClock(s, h, mi, ap, [2]int{m[0], m[1]})
	}
	if m := reClockFull.FindStringSubmatchIndex(s); m != nil {
		h, _ := strconv.Atoi(s[m[2]:m[3]])
		mi, _ := strconv.Atoi(s[m[4]:m[5]])
		ap := ""
		if m[6] >= 0 {
			ap = s[m[6]:m[7]]
		}
		return finishClock(s, h, mi, ap, [2]int{m[0], m[1]})
	}
	if m := reClockAmPm.FindStringSubmatchIndex(s); m != nil {
		h, _ := strconv.Atoi(s[m[2]:m[3]])
		ap := s[m[4]:m[5]]
		return finishClock(s, h, 0, ap, [2]int{m[0], m[1]})
	}
	return 0, 0, [2]int{}, false
}

// finishClock menerapkan am/pm dan kata periode (sore, malam, pagi) lalu memvalidasi jamnya.
func finishClock(s string, h, mi int, ap string, span [2]int) (int, int, [2]int, bool) {
	ap = strings.ToLower(ap)
	switch {
	case ap == "pm" && h < 12:
		h += 12
	case ap == "am" && h == 12:
		h = 0
	case ap == "" && containsWord(s, offlinePeriodPM) && h >= 1 && h < 12:
		h += 12
	case ap == "" && containsWord(s, offlinePeriodAM) && h == 12:
		h = 0
	}
	if h < 0 || h > 23 || mi < 0 || mi > 59 {
		return 0, 0, span, false
	}
	return h, mi, span, true
}

// dayWord membaca hari yang disebut: lusa, besok, hari ini, atau nama hari. found false berarti tidak ada.
func dayWord(s string, now time.Time) (time.Time, bool) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	switch {
	case containsWord(s, []string{"lusa", "day after tomorrow"}):
		return today.AddDate(0, 0, 2), true
	case containsWord(s, []string{"besok", "tomorrow"}):
		return today.AddDate(0, 0, 1), true
	case containsWord(s, []string{"hari ini", "today"}):
		return today, true
	}
	for _, w := range offlineWeekdays {
		if containsWord(s, w.names) {
			off := (int(w.day) - int(now.Weekday()) + 7) % 7
			return today.AddDate(0, 0, off), true
		}
	}
	return today, false
}

// matchCandidate mencari satu jadwal yang namanya cocok. Nol berarti tidak ada atau lebih dari satu cocok.
func matchCandidate(name string, cands []candidate) int {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" || n == "untitled" {
		return 0
	}
	hits, idx := 0, 0
	for i, c := range cands {
		t := strings.ToLower(c.title)
		if strings.Contains(t, n) || strings.Contains(n, t) {
			hits++
			idx = i + 1
		}
	}
	if hits == 1 {
		return idx
	}
	return 0
}

func offlineCreate(text, low string, now time.Time) llm.TalkResult {
	h, m, span, ok := findClock(low)
	if !ok {
		return llm.TalkResult{
			Intent: llm.IntentChat,
			Reply:  "What time should I put it at? Say something like 'tomorrow 9am'.",
			Mood:   "neutral",
		}
	}
	day, _ := dayWord(low, now)
	start := time.Date(day.Year(), day.Month(), day.Day(), h, m, 0, 0, now.Location())

	rest := low
	if len(text) == len(low) {
		rest = text[:span[0]] + " " + text[span[1]:]
	}
	dur := 60
	if d := reDuration.FindStringSubmatch(low); d != nil {
		if n, err := strconv.Atoi(d[1]); err == nil && n > 0 && n <= 1440 {
			dur = n
		}
	}
	rest = reDuration.ReplaceAllString(rest, " ")
	return llm.TalkResult{
		Intent:      llm.IntentCreate,
		Title:       cleanTitle(rest),
		Start:       start.Format(time.RFC3339),
		DurationMin: dur,
		Mood:        "neutral",
	}
}

// offlineChange menyiapkan geser atau hapus. Target dan jam baru diambil dari kalimat, lalu dicocokkan
// dengan jadwal yang ada. Perubahan tetap menunggu persetujuan lewat dispatch.
func offlineChange(kind string, low string, cands []candidate, now time.Time) llm.TalkResult {
	target := low
	newPart := low
	loc := reSplitTo.FindStringIndex(low)
	if loc != nil {
		target = low[:loc[0]]
		newPart = low[loc[1]:]
	}
	h, m, span, ok := findClock(newPart)
	if loc == nil && ok {
		target = newPart[:span[0]] + " " + newPart[span[1]:]
	}

	res := llm.TalkResult{Intent: kind, Mood: "neutral"}
	res.Target = matchCandidate(cleanTitle(target), cands)
	if kind == llm.IntentCancel {
		return res
	}
	if !ok {
		return llm.TalkResult{
			Intent: llm.IntentChat,
			Reply:  "What's the new time? Say something like 'jam 15'.",
			Mood:   "neutral",
		}
	}

	base := now
	if res.Target > 0 {
		base = cands[res.Target-1].start
	}
	if d, found := dayWord(newPart, now); found {
		base = d
	}
	start := time.Date(base.Year(), base.Month(), base.Day(), h, m, 0, 0, now.Location())
	res.Start = start.Format(time.RFC3339)
	return res
}

func offlineQuery(low string, now time.Time) llm.TalkResult {
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	to := from.AddDate(0, 0, 1)
	if containsWord(low, []string{"minggu ini", "this week"}) {
		to = from.AddDate(0, 0, 7)
	} else if d, found := dayWord(low, now); found {
		from = d
		to = d.AddDate(0, 0, 1)
	}
	return llm.TalkResult{
		Intent: llm.IntentQuery,
		From:   from.Format(time.RFC3339),
		To:     to.Format(time.RFC3339),
		Reply:  "Here's your list.",
		Mood:   "neutral",
	}
}

// offlineRoute memilih maksud dari perintah yang jelas. Kalau tidak ada yang cocok, Capri memberi petunjuk.
func offlineRoute(text string, cands []candidate) llm.TalkResult {
	now := time.Now()
	low := strings.ToLower(text)

	if _, ok := actions.peek(); ok {
		if containsWord(low, offlineYesWords) {
			return llm.TalkResult{Intent: llm.IntentConfirm, Mood: "neutral"}
		}
		if containsWord(low, offlineNoWords) {
			return llm.TalkResult{Intent: llm.IntentDeny, Mood: "neutral"}
		}
	}

	if res, ok := offlineDone(low); ok {
		return res
	}

	// Kalimat perintah jadwal ("tambah pergi ke dokter") bukan mode keluar.
	if !containsWord(low, offlineCancelWords) && !containsWord(low, offlineMoveWords) && !containsWord(low, offlineAddWords) {
		if res, ok := offlineAway(low, now); ok {
			return res
		}
	}

	switch {
	case containsWord(low, offlineCancelWords):
		return offlineChange(llm.IntentCancel, low, cands, now)
	case containsWord(low, offlineMoveWords):
		return offlineChange(llm.IntentMove, low, cands, now)
	case containsWord(low, offlineAddWords):
		return offlineCreate(text, low, now)
	case containsWord(low, offlineQueryWords) || strings.HasSuffix(strings.TrimSpace(low), "?"):
		return offlineQuery(low, now)
	}
	return llm.TalkResult{
		Intent: llm.IntentChat,
		Reply:  "I can't use the AI right now, so I can only add, move, cancel, or list your events. Try: 'add meeting tomorrow 9am' or 'what's on tomorrow'.",
		Mood:   "neutral",
	}
}

var (
	offlineDoneWords = []string{"sudah selesai", "udah selesai", "dah selesai", "sudah beres", "udah beres", "finished", "i'm done", "im done", "is done"}
	offlineNotDone   = []string{"belum", "not", "tidak", "nggak", "enggak", "kalau", "when", "if"}
)

// offlineDone mengenali laporan selesai tanpa model. Kalimat tanya atau sangkalan dilewati.
func offlineDone(low string) (llm.TalkResult, bool) {
	if !containsWord(low, offlineDoneWords) || containsWord(low, offlineNotDone) || strings.HasSuffix(strings.TrimSpace(low), "?") {
		return llm.TalkResult{}, false
	}
	task := cleanTitle(removeWords(low, append([]string{"sudah", "udah"}, offlineDoneWords...)))
	if task == "Untitled" {
		task = ""
	}
	return llm.TalkResult{Intent: llm.IntentDone, Task: task, Mood: "happy"}, true
}
