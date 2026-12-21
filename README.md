# Sop Ayam Yes! — Web Menu

Situs etalase menu untuk **Sop Ayam Yes! (SAY)**, Jl. Jelupang Utama No.41, Serpong Utara. Pelanggan melihat menu dan harga di `sopayamyes.my.id`; pemilik mengatur menu, harga, foto, dan ketersediaan lewat `/admin`. Ini etalase, **bukan toko online**: tanpa keranjang, checkout, atau pembayaran.

Dirancang untuk berjalan di perangkat kecil (Raspberry Pi 2 Model B, 4 core 32-bit, RAM ±900 MB) dan tetap sanggup melayani banyak pengunjung berkat cache berlapis dan satu proses yang memakai semua core.

## Fitur

**Pelanggan**
- Menu per kategori dengan tab yang menempel di atas dan mengikuti gulir; setiap kategori punya tautan langsung (`/#minuman`).
- Dua bahasa: Indonesia di `/` (utama) dan Inggris di `/en/`, dengan tombol ID | EN.
- Harga `Rp20.000`, varian (es/panas), tanda "Habis", dan catatan per kategori.
- Mobile-first dan responsif sampai desktop (2 → 3 → 4 kolom). Zoom di HP dinonaktifkan sesuai keputusan pemilik; sebagai gantinya teks dan area sentuh dibuat besar.
- Tanpa JavaScript berat: JS hanya untuk penanda tab dan pilihan bahasa; halaman tetap lengkap tanpa JS.

**Admin (`/admin`)**
- Ubah harga dan ketersediaan langsung dari daftar; urutkan menu; tambah, ubah, hapus menu dan kategori.
- Unggah foto (JPG, PNG, WebP): otomatis dipotong 4:3 dan dikonversi ke WebP dalam dua ukuran.
- Pengaturan alamat, telepon, tautan GoFood, dan pengumuman promo (ID dan EN).
- Nama dan deskripsi Inggris bersifat opsional; bila kosong, nama aslinya dipakai.

## Arsitektur

```mermaid
flowchart LR
    U["Pelanggan atau admin"] --> CF["Cloudflare: TLS dan cache edge"]
    CF --> T["Cloudflare Tunnel (cloudflared)"]
    T --> N["Nginx port 80, vhost sopayamyes.my.id"]
    N -->|"halaman publik: cache"| C[("say_cache")]
    N -->|"cache miss"| A["say (Go), 127.0.0.1:8100"]
    N -->|"/admin: tanpa cache"| A
    A --> D[("SQLite mode WAL")]
    A -->|"unggah foto"| R["say-img (Rust)"]
```

| Komponen | Peran |
|---|---|
| **say** (Go) | Server HTTP, halaman publik dan admin, SQLite (`modernc.org/sqlite`, tanpa CGO), sesi dan CSRF. Satu proses memakai semua core lewat goroutine. |
| **say-img** (Rust) | Alat baris perintah untuk foto: putar sesuai EXIF, potong 4:3, tulis `*-400.webp` dan `*-800.webp` (lossy, libwebp). Dipanggil satu per satu. |
| **Nginx** | Cache halaman publik 30 detik, `stale` bila app mati, admin tanpa cache. |

Strategi beban: pembacaan menu jauh lebih sering daripada penulisan, jadi halaman publik dirender sekali per versi menu (`menu_version`) dan dilayani dari memori dengan `ETag` (balasan 304), lalu di-cache lagi oleh Nginx. Penulisan hanya dari admin.

## Struktur proyek

```
main.go, public.go, admin.go, db.go   aplikasi Go
main_test.go                          tes
web/templates, web/static             HTML dan CSS/JS (disematkan ke biner)
tools/say-img/                        alat gambar Rust
deploy/                               berkas pemasangan di Raspberry Pi
build.ps1                             build silang armv7 lewat Docker
docs/BUILD.md                         catatan build
SOT.md                                sumber kebenaran: data, aturan, keputusan
CLAUDE.md                             aturan untuk agent dan pengembang
```

`SOT.md` adalah acuan fakta proyek (menu, harga, brand, arsitektur). Bila ada perbedaan dengan dokumen lain, SOT yang berlaku.

## Menjalankan secara lokal

Butuh Go 1.26+ (atau Docker). Tanpa `say-img`, aplikasi tetap berjalan; hanya unggah foto yang gagal.

```bash
SAY_INSECURE_COOKIES=1 SAY_ADMIN_PASSWORD='sandi-lokal-12345' go run .
# publik  http://127.0.0.1:8100/      admin  http://127.0.0.1:8100/admin  (user: admin)
```

Tanpa Go terpasang (Docker):

```bash
docker run --rm -p 8100:8100 -v "$PWD:/src" -w /src \
  -e SAY_ADDR=0.0.0.0:8100 -e SAY_DATA=/tmp/say -e SAY_INSECURE_COOKIES=1 -e SAY_ADMIN_PASSWORD='sandi-lokal-12345' \
  golang:latest go run .
```

Basis data dan data awal (menu, harga, alamat) dibuat otomatis saat pertama kali jalan.

### Konfigurasi (variabel lingkungan)

| Variabel | Bawaan | Keterangan |
|---|---|---|
| `SAY_ADDR` | `127.0.0.1:8100` | alamat dengar |
| `SAY_DATA` | `./data` | folder SQLite, foto, rahasia sesi |
| `SAY_BASE_URL` | `https://sopayamyes.my.id` | untuk `canonical` dan `hreflang` |
| `SAY_IMG` | `say-img` | lokasi alat gambar |
| `SAY_ADMIN_USER` / `SAY_ADMIN_PASSWORD` | `admin` / acak | dipakai hanya saat admin pertama dibuat; bila sandi kosong, dibuat acak dan dicetak sekali di log |
| `SAY_INSECURE_COOKIES` | tidak diatur | `1` mematikan atribut `Secure` (hanya untuk uji lewat HTTP) |
| `GOMAXPROCS`, `GOMEMLIMIT` | bawaan Go | batas core dan memori |

Ganti sandi admin: `echo 'sandi-baru-123' | say passwd admin` (minimal 10 karakter).

### Pengujian

```bash
go vet ./... && go test ./...
```

Tes mencakup format harga dan telepon, kedua bahasa, `ETag` 304, kenaikan versi menu setelah ubah harga, serta penolakan akses admin tanpa sesi atau dengan cookie palsu.

## Build untuk Raspberry Pi

Build dilakukan di PC dengan Docker Desktop (Pi tidak dipakai untuk kompilasi). Dari PowerShell di folder proyek:

```powershell
.\build.ps1        # hasil: out\say dan out\say-img (ARM 32-bit, EABI5)
```

Rincian dan catatan di [docs/BUILD.md](docs/BUILD.md).

## Pemasangan di Raspberry Pi

Target: `pi@192.168.1.101`, Raspbian 13, nginx sudah terpasang dan melayani situs lain (SAY hanya menambah satu vhost). Butuh `curl` dan `sqlite3` di Pi.

**1. Salin (dari PC, PowerShell)**

```powershell
ssh pi@192.168.1.101 "rm -rf /tmp/say-deploy"
scp -r deploy pi@192.168.1.101:/tmp/say-deploy
scp out/say out/say-img pi@192.168.1.101:/tmp/say-deploy/
```

**2. Pasang dan jalankan (minta password sudo)**

```powershell
ssh -t pi@192.168.1.101 "sudo sh /tmp/say-deploy/install.sh"
```

Skrip membuat pengguna sistem `say`, memasang biner ke `/opt/say`, data ke `/var/lib/say`, konfigurasi ke `/etc/say/say.env`, mengaktifkan service dan timer, lalu menambah vhost nginx. Jika `nginx -t` gagal, vhost dilepas dan nginx tidak di-reload, sehingga situs lain tidak terganggu. Pengguna admin: `saverosavage`. Segera setelah itu atur sandinya (diketik tersembunyi, tidak masuk riwayat):

```powershell
ssh -t pi@192.168.1.101 "sudo sh /opt/say/set-password.sh"
```

**3. Arahkan domain.** Di Cloudflare Zero Trust, pada tunnel yang sudah ada, tambahkan public hostname `sopayamyes.my.id` dengan layanan `http://localhost:80`.

**4. Uji**

```bash
curl -H 'Host: sopayamyes.my.id' http://192.168.1.101/ | head      # dari jaringan lokal
systemctl status say                                               # di Pi
```

### Self-healing dan pemeliharaan

| Mekanisme | Cara kerja |
|---|---|
| Hidup kembali otomatis | `Restart=always`, jeda 3 detik, tanpa batas percobaan; ikut hidup saat Pi menyala |
| Pemeriksa kesehatan | `say-health.timer` memanggil `/healthz` tiap menit; gagal 2 kali berturut-turut → `say` di-restart (menangani proses yang menggantung) |
| Batas sumber daya | `GOMAXPROCS=3` dan `GOMEMLIMIT=150MiB` (batas lunak memori Go), satu konversi gambar sekali jalan. `MemoryMax=220M` baru berlaku bila cgroup memori aktif; di Raspberry Pi OS bawaan ia nonaktif (`cgroup_disable=memory`) |
| Pengerasan | pengguna terpisah, `ProtectSystem=strict`, hanya `/var/lib/say` yang bisa ditulis |
| Layanan tetap tampil | Nginx memakai versi cache bila app sedang mati atau restart |
| Cadangan | `say-backup.timer` tiap hari 03:30: salinan SQLite yang konsisten dan foto ke `/var/backups/say`, disimpan 14 hari |
| Rilis aman | `update.sh` memasang versi baru, menunggu `/healthz`, dan **kembali ke versi lama otomatis** bila gagal |

Cadangan berada di kartu SD yang sama dengan data; salin ke perangkat lain secara berkala.

**Rilis versi baru**

```powershell
.\build.ps1
ssh pi@192.168.1.101 "rm -rf /tmp/say-new && mkdir /tmp/say-new"
scp out/say out/say-img pi@192.168.1.101:/tmp/say-new/
ssh -t pi@192.168.1.101 "sudo sh /opt/say/update.sh /tmp/say-new"
```

**Perintah harian di Pi**

```bash
systemctl status say                      # status
journalctl -u say -f                      # log langsung
systemctl list-timers 'say-*'             # jadwal pemeriksa dan cadangan
sudo systemctl restart say                # restart manual
echo 'sandi-baru-123' | sudo -u say env SAY_DATA=/var/lib/say /opt/say/say passwd admin   # ganti sandi admin
```

## Keamanan

- Sandi admin di-hash dengan bcrypt; sesi berupa cookie `HttpOnly`, `Secure`, `SameSite=Lax`, bertanda tangan HMAC dan batal otomatis bila sandi diganti.
- Token CSRF pada semua perubahan; batas 5 percobaan login gagal per 10 menit per alamat IP (IP asli dibaca dari `CF-Connecting-IP` hanya bila sambungan datang dari nginx lokal).
- Validasi input di server; unggahan dibatasi 8 MB, tipe diperiksa oleh decoder gambar, dan nama berkas dibuat server (hash isi).
- Header `Content-Security-Policy` ketat (tanpa skrip dan gaya inline), `X-Content-Type-Options`, `frame-ancestors 'none'`; `/admin` bertanda `noindex` dan tanpa cache.

## Status

Sudah diverifikasi: tes Go lolos; biner armv7 dibangun dan dijalankan di emulasi, dengan alur halaman publik, login, ubah harga, unggah foto, dan pembatasan login lolos.

Belum dilakukan: pemasangan di Raspberry Pi asli (skrip di `deploy/` baru diperiksa sintaksnya), pemeriksaan tampilan visual di browser dan perangkat nyata, uji beban, serta penggantian placeholder dengan foto dan logo asli. Detail dan hal yang menunggu keputusan pemilik ada di [SOT.md](SOT.md) (harga Nasi Putih, Sop Kepala, diskon 20%).

## Lisensi

Belum ditentukan.
