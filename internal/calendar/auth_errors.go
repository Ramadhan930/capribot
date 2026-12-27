package calendar

import (
	"errors"
	"strings"

	"golang.org/x/oauth2"
)

// IsRevoked melaporkan apakah error berasal dari refresh token yang dicabut atau kedaluwarsa.
// Dalam kondisi ini hanya login ulang yang bisa memperbaikinya.
func IsRevoked(err error) bool {
	if err == nil {
		return false
	}
	var re *oauth2.RetrieveError
	if errors.As(err, &re) && re.ErrorCode == "invalid_grant" {
		return true
	}
	// Cadangan kalau error sudah dibungkus library lain tanpa mempertahankan tipe aslinya.
	return strings.Contains(err.Error(), "invalid_grant")
}
