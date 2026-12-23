<div align="center">
  <img src="web/static/apple-touch-icon.png" alt="Logo Sop Ayam Yes!" width="96">
  <h1>Sop Ayam Yes! — Web Menu</h1>
  <p><strong>Etalase menu dan harga Sop Ayam Yes! (SAY), berjalan di sebuah Raspberry Pi 2.</strong></p>
  <p>Pelanggan membuka menu di <code>sopayamyes.my.id</code> dari HP atau komputer; pemilik mengubah harga, foto, dan ketersediaan lewat <code>/admin</code>. Ini etalase, bukan toko online: tanpa keranjang, checkout, atau pembayaran.</p>

  <p>
    <img src="https://img.shields.io/badge/platform-Raspberry%20Pi%20(armv7)-c51a4a?style=flat-square" alt="Platform: Raspberry Pi (armv7)">
    <img src="https://img.shields.io/badge/web-Go-00add8?style=flat-square&logo=go&logoColor=white" alt="Web: Go">
    <img src="https://img.shields.io/badge/gambar-Rust-333?style=flat-square&logo=rust&logoColor=white" alt="Gambar: Rust">
  </p>

  <p>
    <a href="#fitur">Fitur</a> ·
    <a href="#tangkapan-layar">Tangkapan layar</a> ·
    <a href="#go-dan-rust-siapa-mengerjakan-apa">Go dan Rust</a> ·
    <a href="#instalasi">Instalasi</a> ·
    <a href="#pemakaian">Pemakaian</a> ·
    <a href="#build-dari-sumber">Build dari sumber</a> ·
    <a href="SOT.md">SOT</a>
  </p>
</div>

> [!IMPORTANT]
> **Sebagian besar kode proyek ini ditulis oleh AI coding agent**, diarahkan, dijalankan, dan dicoba oleh pemilik proyek. Tidak semua bagian sudah ditinjau baris per baris. Baca kode yang Anda andalkan dan simpan cadangan data Anda sendiri.

<p align="center">
  <img src="docs/screenshots/desktop-home.webp" alt="Beranda di desktop: foto sop ayam, kalimat pembuka, tombol Lihat menu dan Telepon kami, lalu rel kategori dan Menu Utama" width="100%">
</p>

## Mengapa web ini

Menu di flyer dan aplikasi pesan-antar tidak bisa diubah pemilik dalam hitungan detik. Web ini memberi satu alamat dengan menu dan harga terbaru, ringan dibuka di jaringan seluler, dan cukup dijalankan di Raspberry Pi kecil yang sudah ada.

| | Web menu SAY | Flyer / foto menu |
| --- | --- | --- |
| Ubah harga | Dari HP lewat `/admin`, tampil dalam ±1 menit | Cetak atau desain ulang |
| Tanda "Habis" | Sakelar per menu | Tidak ada |
| Bahasa | Indonesia dan Inggris | Satu |
| Dibuka dari | Tautan, QR, media sosial, mesin pencari | Gambar yang dibagikan |

## Daftar isi

- [Mengapa web ini](#mengapa-web-ini)
- [Fitur](#fitur)
- [Tangkapan layar](#tangkapan-layar)
- [Go dan Rust: siapa mengerjakan apa](#go-dan-rust-siapa-mengerjakan-apa)
- [Instalasi](#instalasi)
- [Pemakaian](#pemakaian)
- [Build dari sumber](#build-dari-sumber)
- [Catatan](#catatan)
- [Lisensi](#lisensi)
- [Terima kasih](#terima-kasih)

## Fitur

**Untuk pelanggan**
- **Menu per kategori:** tab yang menempel dan mengikuti gulir (dock bawah di HP, rel kiri di desktop); setiap kategori punya tautan langsung, misalnya `/#minuman`.
- **Harga jelas:** format `Rp20.000` dengan angka sejajar, varian (es/panas), tanda "Habis", dan catatan kategori seperti "Menu utama belum termasuk nasi putih".
- **Dua bahasa:** Indonesia di `/`, Inggris di `/en/`, dengan tombol ID | EN. Nama menu tanpa versi Inggris tetap memakai nama aslinya.
- **Kontak:** alamat dengan tautan peta, telepon, dan tombol GoFood bila tautannya sudah diisi di admin.
- **HP dan desktop:** 2 kolom di HP, 3 di tablet, 4 di desktop lebar. Zoom di HP dimatikan atas keputusan pemilik; sebagai gantinya teks dan area sentuh dibuat besar.
- **Ringan:** halaman tetap lengkap tanpa JavaScript; JS kecil hanya untuk penanda tab, pilihan bahasa, dan dialog kontak.

**Untuk admin (`/admin`)**
- **Harga dan ketersediaan:** diubah langsung dari daftar menu, tanpa membuka halaman lain.
- **Kelola menu:** tambah, ubah, hapus, dan urutkan menu (tombol naik/turun) serta kategori.
- **Foto:** unggah JPG, PNG, atau WebP; otomatis diputar sesuai EXIF, dipotong 4:3, dan dijadikan WebP dua ukuran.
- **Pengaturan:** alamat, telepon, tautan GoFood, dan pengumuman promo (ID dan EN).

**Untuk pemilik server**
- **Cache berlapis:** halaman dirender sekali per versi menu, dilayani dengan `ETag`, lalu di-cache nginx dan Cloudflare.
- **Pulih sendiri:** systemd menyalakan ulang app, pemeriksa kesehatan tiap menit, cadangan harian, dan rilis yang kembali ke versi lama bila gagal.
- **Aman secara bawaan:** sandi bcrypt, cookie sesi bertanda tangan, CSRF, pembatasan login, CSP ketat, `/admin` tanpa cache dan `noindex`.

## Tangkapan layar

Foto menu dan harga diambil dari basis data pengembangan; harga yang berlaku ada di situsnya.

<p align="center">
  <img src="docs/screenshots/desktop-menu.webp" alt="Menu Utama di desktop: rel kategori di kiri dan kartu menu empat kolom dengan foto, nama, dan harga" width="100%">
</p>

<p align="center">
  <img src="docs/screenshots/phone-home.webp" alt="Beranda di HP" width="32%">
  <img src="docs/screenshots/phone-menu.webp" alt="Menu Utama di HP: kartu dua kolom dan dock kategori di bawah" width="32%">
  <img src="docs/screenshots/phone-contact.webp" alt="Kontak dan lokasi di HP: alamat, tautan peta, telepon, dan foto tempat" width="32%">
</p>

## Go dan Rust: siapa mengerjakan apa

Proyek ini menghasilkan **dua program**. Keduanya dibangun di PC dengan Docker dan dikirim ke Pi sebagai biner ARM 32-bit; Pi tidak pernah mengompilasi apa pun.

| Bagian | Bahasa / alat | Tugas | Kode |
| --- | --- | --- | --- |
| **`say`** | Go | Server HTTP satu proses: halaman publik `/` dan `/en/`, admin `/admin` (login, ubah menu, harga, foto, pengaturan), `sitemap.xml`, `robots.txt`, `/healthz`. Menyimpan data di SQLite lewat `modernc.org/sqlite` (Go murni, tanpa CGO). Template HTML, CSS, JS, dan ikon disematkan ke dalam biner (`go:embed`). Merender halaman sekali per `menu_version` dan menjawab `304` bila `ETag` cocok. Memakai semua core lewat goroutine (dibatasi `GOMAXPROCS=3` di Pi). | [main.go](main.go), [public.go](public.go), [admin.go](admin.go), [db.go](db.go), [web/](web/) |
| **`say-img`** | Rust | Alat baris perintah untuk **satu foto per panggilan**: `say-img <input> <outdir> <nama>`. Membaca JPG/PNG/WebP (dibatasi 10.000 px dan 256 MB alokasi), memutar sesuai EXIF, memotong tengah 4:3, lalu menulis `<nama>-400.webp` dan `<nama>-800.webp` (WebP lossy lewat libwebp). Berkas ditulis sementara lalu di-rename, jadi tidak pernah setengah jadi. | [tools/say-img/src/main.rs](tools/say-img/src/main.rs) |
| Go → Rust | `os/exec` | Saat admin mengunggah foto, `say` menyimpan unggahan sementara, lalu menjalankan `say-img` sebagai proses terpisah, satu per satu agar RAM Pi aman. Nama berkas dibuat server dari hash isi, dan foto disajikan dengan `Cache-Control: immutable`. Tanpa FFI atau cgo. | `processImage` di [admin.go](admin.go) |
| **nginx** | konfigurasi | Satu vhost di nginx yang sudah ada: meneruskan ke `say` di `127.0.0.1:8100`, cache halaman publik, gzip, tetap melayani salinan cache bila app sedang mati, `/admin` tanpa cache. | [deploy/nginx-say.conf](deploy/nginx-say.conf) |
| **systemd** | unit dan timer | Menjalankan `say` sebagai pengguna terpisah dengan `Restart=always`, pemeriksa `/healthz` tiap menit, cadangan SQLite dan foto tiap hari. | [deploy/](deploy/) |
| **Cloudflare Tunnel** | `cloudflared` | Membawa `sopayamyes.my.id` ke nginx di Pi tanpa membuka port router; TLS dan cache tepi di Cloudflare. IP asli pengunjung dibaca dari `CF-Connecting-IP`. | dashboard Cloudflare |

```mermaid
flowchart LR
    U["Pelanggan atau admin"] --> CF["Cloudflare: TLS dan cache tepi"]
    CF --> T["Cloudflare Tunnel"]
    T --> N["nginx :80, vhost sopayamyes.my.id"]
    N -->|"halaman publik"| C[("cache nginx")]
    N -->|"cache kosong, /admin"| A["say (Go) 127.0.0.1:8100"]
    A --> D[("SQLite, mode WAL")]
    A -->|"unggah foto, os/exec"| R["say-img (Rust)"]
    R -->|"-400.webp, -800.webp"| F[("folder foto")]
```

Baca ramai, tulis jarang: hampir semua kunjungan dijawab cache Cloudflare atau nginx, `say` hanya bekerja saat cache kosong atau saat admin menyimpan perubahan (yang menaikkan `menu_version`).

## Instalasi

Butuh Raspberry Pi dengan Raspberry Pi OS 32-bit (dicoba di Pi 2 Model B, Raspbian 13) yang sudah memasang `nginx`, `curl`, dan `sqlite3`, serta PC dengan Docker. Ganti `PI-ADDRESS` dengan alamat Pi Anda.

1. [Build](#build-dari-sumber) kedua biner di PC. Hasilnya `out/say` dan `out/say-img`.
2. Salin berkas pemasangan dan biner ke Pi:

   ```sh
   ssh pi@PI-ADDRESS "rm -rf /tmp/say-deploy"
   scp -r deploy pi@PI-ADDRESS:/tmp/say-deploy
   scp out/say out/say-img pi@PI-ADDRESS:/tmp/say-deploy/
   ```

3. Pasang (meminta sandi sudo):

   ```sh
   ssh -t pi@PI-ADDRESS "sudo sh /tmp/say-deploy/install.sh"
   ```

   Skrip membuat pengguna sistem `say`, memasang biner ke `/opt/say`, data ke `/var/lib/say`, konfigurasi ke `/etc/say/say.env`, menyalakan service dan timer, lalu menambah satu vhost nginx. Bila `nginx -t` gagal, vhost dilepas dan nginx tidak di-reload, jadi situs lain di Pi tidak terganggu.
4. Atur sandi admin (diketik tersembunyi, tidak masuk riwayat shell):

   ```sh
   ssh -t pi@PI-ADDRESS "sudo sh /opt/say/set-password.sh"
   ```

5. Di Cloudflare Zero Trust, pada tunnel Anda, tambahkan public hostname untuk domain Anda dengan layanan `http://localhost:80`.
6. Uji dari jaringan lokal: `curl -H 'Host: sopayamyes.my.id' http://PI-ADDRESS/ | head`.

### Menjalankan di PC (pengembangan)

Butuh Go 1.26+ atau Docker. Tanpa `say-img`, app tetap jalan; hanya unggah foto yang gagal. Basis data dan menu awal dibuat otomatis saat pertama kali jalan.

```sh
SAY_INSECURE_COOKIES=1 SAY_ADMIN_PASSWORD='sandi-lokal-12345' go run .
# publik http://127.0.0.1:8100/   admin http://127.0.0.1:8100/admin
```

| Variabel | Bawaan | Keterangan |
| --- | --- | --- |
| `SAY_ADDR` | `127.0.0.1:8100` | alamat dengar |
| `SAY_DATA` | `./data` | folder SQLite, foto, rahasia sesi |
| `SAY_BASE_URL` | `https://sopayamyes.my.id` | untuk `canonical` dan `hreflang` |
| `SAY_IMG` | `say-img` | lokasi alat gambar Rust |
| `SAY_ADMIN_USER` / `SAY_ADMIN_PASSWORD` | `admin` / acak | hanya saat admin pertama dibuat; sandi acak dicetak sekali di log |
| `SAY_INSECURE_COOKIES` | tidak diatur | `1` mematikan atribut `Secure` (hanya untuk uji lewat HTTP) |
| `GOMAXPROCS`, `GOMEMLIMIT` | bawaan Go | batas core dan memori |

## Pemakaian

| Untuk… | Lakukan ini |
| --- | --- |
| **Mengubah harga** | Buka `/admin`, ketik harga baru di baris menu, simpan. Tampil di situs dalam ±1 menit. |
| **Menandai menu habis** | Matikan sakelar tersedia di baris menu; kartu di situs menampilkan "Habis". |
| **Mengganti foto** | Buka menu di `/admin`, unggah JPG/PNG/WebP (maks. 8 MB). `say-img` memotong dan mengecilkannya. |
| **Mengisi tautan GoFood atau promo** | Buka **Pengaturan** di `/admin`. |
| **Mengganti sandi admin** | Di Pi: `sudo sh /opt/say/set-password.sh`. Sesi lama otomatis batal. |
| **Merilis versi baru** | Build, salin biner ke `/tmp/say-new` di Pi, lalu `sudo sh /opt/say/update.sh /tmp/say-new`. Bila `/healthz` gagal, versi lama dipasang kembali. |
| **Melihat status dan log** | `systemctl status say`, `journalctl -u say -f`, `systemctl list-timers 'say-*'`. |

## Build dari sumber

Butuh [Docker](https://docs.docker.com/get-docker/) di PC. Dari PowerShell di folder proyek:

```powershell
.\build.ps1    # menjalankan tes Go, lalu menghasilkan out\say dan out\say-img (ARM 32-bit, EABI5)
```

Isi `build.ps1` pada dasarnya dua perintah Docker:

```sh
# Go: kompilasi silang murni, tanpa CGO dan tanpa emulasi
docker run --rm -v "$PWD:/src" -v "$PWD/out:/out" -w /src \
  -e CGO_ENABLED=0 -e GOOS=linux -e GOARCH=arm -e GOARM=7 golang:latest \
  go build -trimpath -ldflags "-s -w" -o /out/say .

# Rust: target armv7 dengan linker silang (libwebp ikut dikompilasi silang lewat CC_...)
docker run --rm -v "$PWD/tools/say-img:/src" -v "$PWD/out:/out" -w /src \
  -e CARGO_TARGET_ARMV7_UNKNOWN_LINUX_GNUEABIHF_LINKER=arm-linux-gnueabihf-gcc \
  -e CC_armv7_unknown_linux_gnueabihf=arm-linux-gnueabihf-gcc rust:latest sh -c \
  "apt-get update -qq && apt-get install -y -qq gcc-arm-linux-gnueabihf \
   && rustup target add armv7-unknown-linux-gnueabihf \
   && cargo build --release --target armv7-unknown-linux-gnueabihf \
   && cp target/armv7-unknown-linux-gnueabihf/release/say-img /out/"
```

Di Git Bash, jalankan `export MSYS_NO_PATHCONV=1` dulu. Tes saja: `go vet ./... && go test ./...`. Rincian dan catatan ada di [docs/BUILD.md](docs/BUILD.md).

## Catatan

- [SOT.md](SOT.md) adalah acuan fakta proyek (menu awal, brand, arsitektur, keputusan). Bila berbeda dengan dokumen lain, SOT yang berlaku. Aturan untuk pengembang dan agent ada di [CLAUDE.md](CLAUDE.md).
- Harga di situs dibaca dari basis data, bukan dari README ini.
- Cadangan harian berada di kartu SD yang sama dengan data. Salin ke perangkat lain secara berkala.
- Batas memori `MemoryMax` di unit systemd baru berlaku bila cgroup memori aktif; di Raspberry Pi OS bawaan ia nonaktif, jadi `GOMEMLIMIT` yang menjaga memori.
- Logo Halal ditampilkan atas tanggung jawab pemilik usaha; situs tidak mengklaim sertifikasi.
- Sebagian besar kode ditulis oleh AI coding agent (lihat catatan di atas).

## Lisensi

Hak cipta © 2026 Steven Savero. Kode boleh dipakai ulang dan diubah untuk proyek sendiri, tetapi **tidak boleh dijual**. Nama, logo, foto, dan teks Sop Ayam Yes! tidak termasuk dalam izin ini. Lengkapnya di [LICENSE](LICENSE).

## Terima kasih

- [modernc.org/sqlite](https://gitlab.com/cznic/sqlite): SQLite dalam Go murni, sehingga biner bisa dibangun tanpa CGO.
- [golang.org/x/crypto](https://pkg.go.dev/golang.org/x/crypto): bcrypt untuk sandi admin.
- [image](https://github.com/image-rs/image) dan [webp](https://crates.io/crates/webp) (libwebp) untuk alat gambar Rust.
- nginx, systemd, dan Cloudflare Tunnel untuk menyajikannya dari sebuah Raspberry Pi.
