# Plan: Laravel Go Self-Benchmark (revisi 2026-12-04)

## 1. Tujuan
Mencoba Laravel Go (beta) lewat satu aplikasi di localhost yang menguji performa stack-nya sendiri. Konfigurasi tes diatur dari frontend, hasilnya tampil sebagai grafik.

**Di luar cakupan:** menguji URL luar, perbandingan dengan framework lain, deploy produksi, multi-user.

## 2. Stack
| Bagian | Pilihan |
|---|---|
| Backend | Laravel Go `go.laravel.com v0.2.0` (beta, di-pin di `go.mod`) |
| Frontend | Inertia + React |
| Database | PostgreSQL (Docker, port 5434) |
| Load generator | k6, dijalankan job queue lewat paket `process` |
| Live update | Inertia `usePoll` dulu; Reverb opsional (Fase 3b) |
| Grafik | Recharts |

Prasyarat: Go 1.27+ (otomatis lewat `GOTOOLCHAIN=auto`), Node.js LTS, Git, Docker, k6.

## 3. Menjalankan (tanpa Laravel CLI)
```powershell
npm run dev                         # dashboard: app :8000, queue worker, Vite
powershell -File scripts/target.ps1 # target: binary hasil build, :8001
```
Padanan CLI: `laravel <cmd>` = `go run . <cmd>`.

## 4. Arsitektur
```
Browser -> app :8000 (dashboard) -> queue -> worker -> k6 -> target :8001 -> DB target
              ^                                  |
              +---- usePoll <---- DB dashboard <-+
```
- `app` dan `target` memakai kode yang sama, tetapi proses terpisah. Target dijalankan dari binary hasil `go build` dengan env proses yang mengalahkan `.env`: `SERVER_PORT=8001`, `DATABASE_URL=<db target>`, `APP_DEBUG=false`, `LOG_LEVEL=warn`.
- Route `/bench/*` didaftarkan sebagai **`Bare`**: tanpa session, CSRF, dan prefix. Route `web` akan menolak POST dari k6 (CSRF) dan menulis session ke DB pada setiap request.
- `target` memakai database sendiri (`laravel_go_target`), sehingga data tes dan job dari `/bench/queue` tidak bercampur dengan antrean benchmark.
- `npm run dev` hanya untuk development. Pengukuran memakai hasil build.
- Hanya satu benchmark berjalan pada satu waktu: handler menolak run baru selama masih ada run `queued`/`running`.

## 5. Skenario
| Key | Method | Endpoint | Yang diukur |
|---|---|---|---|
| `plaintext` | GET | `/bench/plaintext` | routing dan HTTP dasar |
| `json` | GET | `/bench/json` | serialisasi JSON |
| `db_read` | GET | `/bench/db-read` | query lewat model (data di-seed, id acak) |
| `db_write` | POST | `/bench/db-write` | validasi dan insert |
| `queue` | POST | `/bench/queue` | dispatch job saja (target tidak punya worker) |

Frontend hanya mengirim `key`. Backend yang menentukan method, path, dan body. **Satu skenario per run**; perbandingan antar skenario lewat halaman Bandingkan.

## 6. Konfigurasi dari frontend
```json
{
  "scenario": "json",
  "startRate": 50,
  "stages": [
    { "target": 200, "duration": "30s" },
    { "target": 200, "duration": "1m" }
  ]
}
```
Preset: smoke, load, stress, spike (mengisi `startRate` dan `stages`).

Batas awal (sesuaikan setelah uji coba):
- rate maksimum 2000 iterasi per detik (5000 menghasilkan file output k6 berukuran GB)
- total durasi maksimum 5 menit
- maksimum 10 stage

## 7. Script k6 (`k6/bench.js`)
- Executor `ramping-arrival-rate`, satu request per iterasi, `discardResponseBodies: true`.
- Ringkasan diambil dari `--summary-export` (p95 keseluruhan tidak sama dengan rata-rata p95 per detik).
- Grafik per detik dari output JSON, dibaca per baris; hanya `http_reqs`, `http_req_duration`, `http_req_failed`, `dropped_iterations`, `vus`.

## 8. Data
**benchmark_runs**: `id`, `scenario`, `status` (queued, running, done, failed), `config` (jsonb), `started_at`, `finished_at`, `error`, ringkasan (`total_requests`, `avg_rps`, `p50_ms`, `p95_ms`, `p99_ms`, `error_rate`, `dropped_iterations`), metadata lingkungan (`laravel_version`, `k6_version`).

**benchmark_points** (per detik): `id`, `run_id`, `second`, `rps`, `p50_ms`, `p95_ms`, `p99_ms`, `error_rate`, `dropped`, `vus`

## 9. Halaman
1. **Run baru**: pilih skenario, preset, edit stage
2. **Detail run**: status, grafik live (RPS, latensi, error, dropped), ringkasan
3. **Riwayat**: daftar run
4. **Bandingkan**: dua run berdampingan

## 10. Tahapan
- [x] **Fase 0, cek framework.** Route Bare `/bench/*`, DB target, skrip target.
  - Selesai jika: `app` (:8000) dan `target` (:8001) hidup bersamaan.
- [x] **Fase 1, satu alur utuh.** `/bench/json`, form sederhana, job menjalankan k6, simpan ringkasan.
  - Selesai jika: klik Run menghasilkan angka di halaman.
  - Ringkasan dibaca dari `handleSummary` di `k6/bench.js` (satu baris JSON di stdout), bukan `--summary-export`, supaya job bisa dites dengan `processtest`.
- [x] **Fase 2, grafik.** Parse output JSON k6, agregasi per detik, tampilkan setelah selesai.
  - Selesai jika: total request pada grafik cocok dengan ringkasan k6. (Run #4: 299 = 299.)
  - Tanpa file: k6 menulis `--out json=-` ke stdout, job mengalirkannya ke `benchmark.Recorder` lewat `process.Stdout(...).Quietly()`, jadi sampel mentah tidak pernah ditampung. Metrik yang tidak dipakai dilewati tanpa di-decode.
  - `vus` adalah gauge k6 (VU yang sedang sibuk saat diambil), jadi pada endpoint cepat nilainya hampir selalu 0.
- [ ] **Fase 3, live.** Baca output selagi k6 berjalan (`process.Start` + `Chunks`), tampilkan dengan `usePoll`.
  - Selesai jika: grafik bergerak tanpa refresh.
  - 3b (opsional): ganti polling dengan Reverb.
- [ ] **Fase 4, dinamis penuh.** Semua skenario, preset, editor stage, validasi.
  - Selesai jika: input di luar batas ditolak.
- [ ] **Fase 5, perbandingan.** Riwayat, bandingkan run, reset data target, Docker Compose dengan limit CPU (target dan k6 sama-sama di container).

## 11. Aturan pengukuran
- Limit CPU dan RAM sama untuk setiap run yang dibandingkan.
- Warm-up dulu, lalu ulangi minimal 3 kali.
- Reset database target setelah tes tulis (termasuk tabel `jobs` target).
- `dropped_iterations` yang naik berarti target rate tidak tercapai.
- Angka di localhost bersifat relatif, bukan kapasitas server sungguhan.

## 12. Risiko
| Risiko | Penanganan |
|---|---|
| API beta berubah | pin versi, baca `docs/upgrade.md` bawaan modul sebelum upgrade |
| Job atau k6 terhenti di 60 detik | `JobOptions.Timeout` 7 menit, `process.Timeout` 6 menit (tanpa `IdleTimeout`: k6 `--quiet` diam selama run); retry sudah mati secara bawaan (`Tries: 1`) |
| Worker mati di tengah run | worker lain mengambil ulang job sekitar 1 menit kemudian dan menghitungnya sebagai satu percobaan; dengan `Tries: 1` job gagal permanen dan `Failed` menandai run `failed` |
| Worker memakai build lama (Windows: air me-restart lewat TASKKILL dan bisa meninggalkan `main.exe` lama) | job yang tipenya tidak dikenal gagal tanpa memanggil `Failed`, run tertinggal `queued` dan memblokir run baru. Restart `npm run dev` setelah menambah job; tandai run itu `failed` secara manual |
| File output k6 sangat besar | tidak ada file: output dialirkan dan diagregasi per baris; `systemTags: ['status']` memperpendek tiap baris. Biaya yang tersisa adalah CPU k6 untuk ~14 baris per request, jadi batas 2000/detik tetap berlaku |
| k6 dan target berebut CPU | pisahkan limit resource (Fase 5) |
