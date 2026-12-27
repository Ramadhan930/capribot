package calendar

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	gcal "google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

const scope = gcal.CalendarReadonlyScope

// LoadClientConfig membaca client secret dari Google Cloud Console.
func LoadClientConfig(path string) (*oauth2.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("calendar: baca client secret: %w", err)
	}
	cfg, err := google.ConfigFromJSON(data, scope)
	if err != nil {
		return nil, fmt.Errorf("calendar: parse client secret: %w", err)
	}
	return cfg, nil
}

// Login menjalankan alur OAuth desktop. URL persetujuan dicetak di terminal,
// lalu server lokal menunggu redirect dari browser dan menyimpan token.
func Login(ctx context.Context, cfg *oauth2.Config, tokenPath string) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("calendar: listen: %w", err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port

	state, err := randomState()
	if err != nil {
		return err
	}
	cfg.RedirectURL = fmt.Sprintf("http://127.0.0.1:%d/callback", port)

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("state") != state {
			http.Error(w, "state tidak cocok", http.StatusBadRequest)
			errCh <- errors.New("calendar: state OAuth tidak cocok")
			return
		}
		if e := q.Get("error"); e != "" {
			http.Error(w, "otorisasi ditolak", http.StatusBadRequest)
			errCh <- fmt.Errorf("calendar: otorisasi ditolak: %s", e)
			return
		}
		code := q.Get("code")
		if code == "" {
			http.Error(w, "kode tidak ada", http.StatusBadRequest)
			errCh <- errors.New("calendar: kode OAuth kosong")
			return
		}
		fmt.Fprint(w, "Capri terhubung dengan Google Calendar. Kamu boleh menutup tab ini.")
		codeCh <- code
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)
	defer srv.Shutdown(context.Background())

	authURL := cfg.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
	fmt.Println("Buka URL ini di browser Windows untuk menghubungkan Google Calendar:")
	fmt.Println(authURL)

	waitCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()

	var code string
	select {
	case code = <-codeCh:
	case err := <-errCh:
		return err
	case <-waitCtx.Done():
		return errors.New("calendar: menunggu persetujuan Google habis waktu")
	}

	tok, err := cfg.Exchange(ctx, code)
	if err != nil {
		return fmt.Errorf("calendar: tukar kode: %w", err)
	}
	return saveToken(tokenPath, tok)
}

// Service membuat client Calendar dari token tersimpan. Access token diperbarui otomatis
// memakai refresh token.
func Service(ctx context.Context, cfg *oauth2.Config, tokenPath string) (*gcal.Service, error) {
	tok, err := loadToken(tokenPath)
	if err != nil {
		return nil, errors.New("calendar: belum terhubung, jalankan ConnectCalendar dulu")
	}
	return gcal.NewService(ctx, option.WithTokenSource(cfg.TokenSource(ctx, tok)))
}

func saveToken(path string, tok *oauth2.Token) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("calendar: buat folder token: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("calendar: buka file token: %w", err)
	}
	defer f.Close()
	if err := json.NewEncoder(f).Encode(tok); err != nil {
		return fmt.Errorf("calendar: tulis token: %w", err)
	}
	return nil
}

func loadToken(path string) (*oauth2.Token, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var tok oauth2.Token
	if err := json.NewDecoder(f).Decode(&tok); err != nil {
		return nil, err
	}
	return &tok, nil
}

func randomState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("calendar: buat state: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
