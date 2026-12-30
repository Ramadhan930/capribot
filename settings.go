package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// Settings adalah pengaturan yang bisa diubah dari menu. Disimpan di settings.json.
type Settings struct {
	Autostart       bool `json:"autostart"`
	TelegramEnabled bool `json:"telegramEnabled"`
	AwayHours       int  `json:"awayHours"`
}

// SettingsView menambahkan informasi yang dibutuhkan UI, misalnya apakah autostart tersedia.
type SettingsView struct {
	Settings
	AutostartSupported bool `json:"autostartSupported"`
}

var (
	settingsMu  sync.Mutex
	appSettings = defaultSettings()
)

func defaultSettings() Settings {
	return Settings{Autostart: false, TelegramEnabled: true, AwayHours: awayDefaultHours}
}

func settingsPath() string {
	return filepath.Join(configDir(), "settings.json")
}

// loadAppSettings memuat settings.json saat aplikasi dibuka. Kalau belum ada, dipakai default.
func loadAppSettings() {
	s := defaultSettings()
	if data, err := os.ReadFile(settingsPath()); err == nil {
		_ = json.Unmarshal(data, &s)
	}
	if s.AwayHours < 1 || s.AwayHours > 24 {
		s.AwayHours = awayDefaultHours
	}
	settingsMu.Lock()
	appSettings = s
	settingsMu.Unlock()
}

func currentSettings() Settings {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	return appSettings
}

// GetSettings dipanggil UI saat layar Settings dibuka.
func (a *App) GetSettings() SettingsView {
	return SettingsView{
		Settings:           currentSettings(),
		AutostartSupported: runtime.GOOS == "windows",
	}
}

// SaveSettings menerapkan dan menyimpan pengaturan. Kalau autostart gagal diterapkan, pengaturan tidak disimpan.
func (a *App) SaveSettings(s Settings) error {
	if s.AwayHours < 1 || s.AwayHours > 24 {
		return errors.New("jam mode keluar harus antara 1 dan 24")
	}
	if err := setAutostart(s.Autostart); err != nil {
		return err
	}
	settingsMu.Lock()
	appSettings = s
	settingsMu.Unlock()

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(settingsPath(), data, 0o600)
}

// startupShortcut adalah lokasi shortcut autostart di folder Startup pengguna.
func startupShortcut() (string, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return "", errors.New("APPDATA tidak ditemukan")
	}
	return filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "Capri.lnk"), nil
}

// setAutostart membuat atau menghapus shortcut di folder Startup. Hanya berfungsi di Windows.
func setAutostart(on bool) error {
	if runtime.GOOS != "windows" {
		if on {
			return errors.New("autostart hanya tersedia di Windows")
		}
		return nil
	}
	lnk, err := startupShortcut()
	if err != nil {
		return err
	}
	if !on {
		if err := os.Remove(lnk); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	script := fmt.Sprintf(
		"$s=(New-Object -ComObject WScript.Shell).CreateShortcut(%s);$s.TargetPath=%s;$s.WorkingDirectory=%s;$s.Save()",
		psQuote(lnk), psQuote(exe), psQuote(filepath.Dir(exe)))
	out, err := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script).CombinedOutput()
	if err != nil {
		return fmt.Errorf("buat shortcut autostart gagal: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// psQuote membungkus teks sebagai string literal PowerShell dengan tanda kutip tunggal.
func psQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}
