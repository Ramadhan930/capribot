package persona

import "time"

// Mood adalah keadaan emosi Capri. Hanya state machine ini yang boleh mengubahnya.
type Mood string

const (
	Senang Mood = "senang"
	Netral Mood = "netral"
	Sarkas Mood = "sarkas"
	Kesal  Mood = "kesal"
	Marah  Mood = "marah"
	Peduli Mood = "peduli"
)

// Event adalah peristiwa yang menggerakkan state machine.
type Event int

const (
	OnTime   Event = iota // user menyelesaikan tugas tepat waktu
	Missed                // user melewatkan tugas tanpa alasan valid
	Excused               // user melewatkan tugas dengan alasan valid
	Tick                  // waktu berlalu, dipanggil berkala
	Apology               // user minta maaf: mood kembali ke netral, streak tidak berubah
)

// StreakTarget adalah jumlah selesai tepat waktu berturut-turut untuk mood senang.
const StreakTarget = 5

// RecoveryInterval adalah jeda sebelum mood yang tidak nyaman mereda satu tingkat.
const RecoveryInterval = time.Hour

// State menyimpan kondisi persona. Ukurannya kecil dan bisa disalin dengan aman.
type State struct {
	Mood       Mood
	Streak     int // selesai tepat waktu berturut-turut
	Missed     int // lewat tanpa alasan berturut-turut
	LastChange time.Time
}

// New membuat state awal dengan mood netral.
func New(now time.Time) State {
	return State{Mood: Netral, LastChange: now}
}

// Apply menerapkan satu peristiwa dan mengembalikan state baru.
// Fungsi ini murni: tidak menyimpan apa pun dan tidak memanggil LLM.
func Apply(s State, ev Event, now time.Time) State {
	switch ev {
	case OnTime:
		s.Streak++
		s.Missed = 0
		if s.Streak >= StreakTarget {
			s.Mood = Senang
		} else {
			s.Mood = stepUp(s.Mood)
		}

	case Missed:
		s.Streak = 0
		s.Missed++
		if s.Missed >= 2 {
			s.Mood = Marah
		} else {
			s.Mood = Kesal
		}

	case Excused:
		// Alasan valid tidak memutus streak dan tidak menambah hitungan lewat.
		s.Mood = Peduli

	case Tick:
		if now.Sub(s.LastChange) >= RecoveryInterval {
			switch s.Mood {
			case Marah:
				s.Mood = Kesal
			case Kesal:
				s.Mood = Netral
			case Peduli, Sarkas:
				s.Mood = Netral
			default:
				return s
			}
			s.LastChange = now
		}
		return s

	case Apology:
		s.Mood = calmer(s.Mood)
	}

	s.LastChange = now
	return s
}

// stepUp menaikkan mood satu tingkat ke arah senang.
func stepUp(m Mood) Mood {
	switch m {
	case Marah:
		return Kesal
	case Kesal, Sarkas:
		return Netral
	case Netral, Peduli:
		return Senang
	default:
		return m
	}
}

// calmer menenangkan mood yang marah, kesal, atau sarkas ke netral.
// Mood lain dibiarkan.
func calmer(m Mood) Mood {
	switch m {
	case Marah, Kesal, Sarkas:
		return Netral
	default:
		return m
	}
}
