# Capri

Asisten desktop pribadi dengan wajah dan kepribadian sarkas-tapi-peduli. Capri mengingatkan jadwal, menanyakan alasan saat tugas terlewat, dan bisa menambah, menggeser, atau menghapus jadwal lewat chat. Setiap perubahan kalender selalu meminta persetujuan kamu.

## Apa yang ada di v1
- Chat tunggal: obrolan, tugas terlewat, dan jadwal lewat kalimat biasa atau suara
- Pengingat 15 menit sebelum jadwal, diulang sampai kamu menjawab
- Penilaian alasan tugas terlewat (excused atau invalid), dan mood yang berubah sesuai
- Jadwal ke Google Calendar (opsional), atau disimpan lokal jika Google belum terhubung
- Dashboard (mood, streak, tugas terlewat, sisa kuota) dan riwayat chat

## Persyaratan
- Windows 10 atau 11 dengan WSL2 dan Ubuntu (untuk pengembangan)
- Atau file `Capri.exe` dari rilis (untuk pemakaian)
- Kunci API Groq gratis dari https://console.groq.com

## Pasang dan jalankan (rilis Windows)
1. Unduh `Capri.exe` dari halaman Releases.
2. Buat kunci Groq di console Groq, lalu buat file `%USERPROFILE%\.capri\config.json` dengan isi:
   ```json
   {"groq_api_key": "kunci_kamu"}
   ```
3. Jalankan `Capri.exe`. Windows SmartScreen mungkin memberi peringatan karena aplikasi belum bertanda tangan. Pilih **More info**, lalu **Run anyway**.

## Google Calendar (opsional)
Tanpa Google, jadwal tetap disimpan lokal dan diingatkan. Untuk menghubungkan Google, buat proyek di Google Cloud, aktifkan Google Calendar API, buat OAuth client (Desktop app), lalu simpan file client secret sebagai `%USERPROFILE%\.capri\google_client.json`. Dari menu, pilih **Connect Capri**.

## Kuota
Setiap akun Groq gratis punya batas harian. Capri membagi jatahnya lokal: 60 untuk chat dan 30 untuk penilaian alasan. Sisanya terlihat di Dashboard. Kalau habis, Capri memberi tahu dan mencoba lagi besok. Setiap orang sebaiknya memakai kunci Groq sendiri.

## Privasi
- Setiap pesan yang kamu ketik atau ucapkan, beserta riwayat percakapan singkat sebagai konteks, dikirim ke Groq untuk diproses. Rekaman suara dikirim ke Groq untuk transkripsi.
- Data disimpan hanya di komputermu: `%USERPROFILE%\.capri\` (database, riwayat chat, token Google, dan penghitung kuota).
- Capri tidak menjual atau membagikan data ke pihak lain selain Groq dan Google (jika kamu menghubungkannya).
- Untuk menghapus semua data, hapus folder `%USERPROFILE%\.capri\`. Untuk mencabut akses Google, buka https://myaccount.google.com/permissions.

## Pengembangan (WSL)

go test ./...
wails dev -tags webkit2_41
wails build -tags webkit2_41

Di WSL, jalankan `export GODEBUG=netdns=go+4` agar koneksi ke Google memakai IPv4.

## Lisensi
Tentukan sebelum publik. Kalau belum, tambahkan `LICENSE` dengan pilihan yang kamu inginkan.
