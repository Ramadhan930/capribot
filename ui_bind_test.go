package main

import "testing"

func TestTaskKnownRequiresDataMatch(t *testing.T) {
	cands := []candidate{{title: "morning testing"}, {title: "Rapat tim"}}
	recent := []string{"morning testing - missed"}

	if !taskKnown("morning testing", cands, nil) {
		t.Error("nama yang sama persis dengan jadwal harus dikenali")
	}
	if !taskKnown("the morning testing", cands, nil) {
		t.Error("nama yang memuat judul jadwal harus dikenali")
	}
	if taskKnown("slacking off", cands, recent) {
		t.Error("nama yang tidak ada di data tidak boleh dikenali sebagai tugas")
	}
	if taskKnown("", cands, recent) {
		t.Error("nama kosong tidak boleh dikenali")
	}
}
