# Contoh Konkuren: Pembangunan Rumah Sederhana (Go)

Program Go kecil ini menunjukkan penggunaan dasar konkruensi menggunakan
goroutine dan `sync.WaitGroup`. Program mensimulasikan tiga pekerja yang
membangun sebuah rumah dengan menjalankan setiap tugas secara konkuren dan
menunggu semua selesai sebelum supervisor menyatakan pembangunan selesai.

Files

- `main.go` — sumber program. Berisi tiga fungsi pekerja:
  - `pasangPondasi` (pondasi) — simulasi kerja 3 detik
  - `pasangTembok` (tembok) — simulasi kerja 2 detik
  - `pasangAtap` (atap) — simulasi kerja 1 detik

Cara kerja (ringkas)

- Fungsi `main` membuat sebuah `sync.WaitGroup` dan memanggil `wg.Add(3)` untuk
  mengatur jumlah goroutine yang harus ditunggu.
- Setiap fungsi pekerja diluncurkan sebagai goroutine dan menerima pointer ke
  `WaitGroup`. Di awal fungsi pekerja terdapat `defer wg.Done()` agar penghitung
  `WaitGroup` dikurangi ketika pekerja selesai.
- Supervisor (fungsi `main`) memanggil `wg.Wait()`, sehingga program akan
  menunggu sampai semua pekerja memanggil `Done()`.

Menjalankan (PowerShell di Windows)

Buka PowerShell di direktori yang sama dengan `main.go` lalu jalankan:

```powershell
go run .
```

atau secara eksplisit:

```powershell
go run main.go
```

Contoh keluaran yang diharapkan (urutan selesai dapat berbeda karena konkruensi):

```text
supervisor: Memulai pembangunan rumah...
supervisor: Menunggu semua pekerja selesai...
pekerja 1: Memasang pondasi...
pekerja 2: Memasang tembok...
pekerja 3:Memasang atap...
Atap selesai dipasang.
Tembok selesai dipasang.
Pondasi selesai dipasang.
supervisor: Pembangunan rumah selesai!
```

Catatan

- Waktu kerja disimulasikan dengan `time.Sleep` untuk meniru pekerjaan yang
  memakan waktu berbeda-beda. Pada program nyata, `time.Sleep` diganti dengan
  pekerjaan sebenarnya.
- `sync.WaitGroup` mencegah goroutine `main` keluar sebelum goroutine lain
  selesai.

Lisensi

- Bebas digunakan / salin.
