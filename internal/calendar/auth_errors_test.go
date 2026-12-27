package calendar

import (
	"errors"
	"fmt"
	"testing"

	"golang.org/x/oauth2"
)

func TestIsRevokedWrapped(t *testing.T) {
	err := fmt.Errorf("calendar: ambil event: %w", &oauth2.RetrieveError{ErrorCode: "invalid_grant"})
	if !IsRevoked(err) {
		t.Error("error invalid_grant yang dibungkus harus terdeteksi")
	}
}

func TestIsRevokedOtherErrors(t *testing.T) {
	if IsRevoked(nil) {
		t.Error("nil bukan revoked")
	}
	if IsRevoked(errors.New("network timeout")) {
		t.Error("error jaringan biasa bukan revoked")
	}
	err := fmt.Errorf("x: %w", &oauth2.RetrieveError{ErrorCode: "temporarily_unavailable"})
	if IsRevoked(err) {
		t.Error("error selain invalid_grant bukan revoked")
	}
}
