package main

import "runtime"

// IsWindows dipakai UI untuk menyembunyikan fitur yang hanya jalan di WSL (suara lewat PulseAudio,
// dan Connect Calendar yang mencetak URL ke terminal).
func (a *App) IsWindows() bool {
	return runtime.GOOS == "windows"
}
