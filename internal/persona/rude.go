package persona

import "time"

// ApplyRude menurunkan mood satu tingkat setelah user bersikap kasar.
// Senang, netral, peduli, dan sarkas turun ke kesal; kesal turun ke marah; marah tetap marah.
// LastChange hanya diperbarui kalau mood benar-benar berubah.
func ApplyRude(s State, now time.Time) State {
	next := s.Mood
	switch s.Mood {
	case Marah:
		// sudah paling marah
	case Kesal:
		next = Marah
	default:
		next = Kesal
	}
	if next != s.Mood {
		s.Mood = next
		s.LastChange = now
	}
	return s
}
