# BUILD — Go + Rust untuk Raspberry Pi 2 (armv7), dibangun di PC dengan Docker

Status: **`build.ps1` di akar proyek sudah dijalankan** (2026-12-21) pada kode SAY yang sebenarnya dan menghasilkan `out\say` (Go) dan `out\say-img` (Rust), keduanya ARM 32-bit EABI5; biner itu juga sudah dijalankan di emulasi armv7. Gunakan `.\build.ps1`; perintah mentah di bawah dipertahankan sebagai penjelasan cara kerjanya.

Target: Pi 2 Model B, `armv7l` 32-bit, Raspbian 13 (trixie, glibc 2.41). Pi **tidak** dipakai untuk build.

## Prasyarat di PC
- Docker Desktop **berjalan** (`docker info` tidak error). Emulasi armv7 (QEMU) sudah aktif: `docker run --rm --platform linux/arm/v7 debian:trixie-slim uname -m` harus mencetak `armv7l`.
- Git Bash: `export MSYS_NO_PATHCONV=1` dan pakai jalur `C:/...` untuk `-v`/`-w` (kalau tidak, jalur dirusak). PowerShell: tidak perlu.

## Go (web, admin) — kompilasi silang, tanpa emulasi
```bash
docker run --rm -v C:/path/src:/src -v C:/path/out:/out -w /src \
  -e CGO_ENABLED=0 -e GOOS=linux -e GOARCH=arm -e GOARM=7 \
  golang:latest sh -c 'go build -ldflags "-s -w" -o /out/say .'
```
- `CGO_ENABLED=0` wajib (SQLite memakai `modernc.org/sqlite`, Go murni). Dependensi yang butuh CGO dilarang.
- Pakai `golang:latest`: `modernc.org/sqlite` v1.64 butuh Go ≥ 1.26 (`golang:1.24` gagal).
- Waktu uji ±66 dtk pertama kali (unduh image dan modul), biner uji 9,9 MB sebelum `-s -w`.

## Rust (alat gambar `say-img`) — kompilasi silang dengan linker silang, tanpa QEMU
```bash
docker run --rm -v C:/path/rs:/src -v C:/path/out:/out -w /src \
  -e CARGO_TARGET_ARMV7_UNKNOWN_LINUX_GNUEABIHF_LINKER=arm-linux-gnueabihf-gcc \
  -e CC_armv7_unknown_linux_gnueabihf=arm-linux-gnueabihf-gcc \
  rust:latest sh -c 'apt-get update -qq && apt-get install -y -qq gcc-arm-linux-gnueabihf \
    && rustup target add armv7-unknown-linux-gnueabihf \
    && cargo build --release --target armv7-unknown-linux-gnueabihf \
    && cp target/armv7-unknown-linux-gnueabihf/release/say-img /out/'
```
- **WebP lossy** memakai crate `webp = "0.3"` (binding `libwebp`, C). Variabel `CC_armv7_unknown_linux_gnueabihf` diperlukan agar C ikut dikompilasi silang. Terbukti: gambar uji sintetis 800×600 → lossy q75 ±24 KB vs lossless ±319 KB (bukan foto asli; ukuran foto akan beda).
- Crate `image` saja hanya bisa WebP lossless; jangan dipakai untuk menulis WebP.
- Waktu uji ±40 dtk, biner ±0,46 MB (`strip = true`, `opt-level = "s"`).
- glibc yang dibutuhkan ≤ 2.34 < 2.41 di trixie, jadi cocok di Pi.

## Verifikasi biner sebelum dikirim
```bash
# arsitektur
docker run --rm -v C:/path/out:/o debian:trixie-slim sh -c 'apt-get update -qq && apt-get install -y -qq file >/dev/null && file /o/say /o/say-img'
#   harus: "ELF 32-bit LSB executable, ARM, EABI5"
# jalan di emulasi armv7
docker run --rm --platform linux/arm/v7 -v C:/path/out:/o debian:trixie-slim /o/say-img
```
(`golang` image tidak punya `file`; Go belum diperiksa dengan `file`, hanya dijalankan di emulasi.)

## Kirim ke Pi (butuh izin user saat itu)
`scp` biner ke `pi@192.168.1.101:/opt/say/`, lalu `sudo systemctl restart say` (butuh password sudo). Simpan biner sebelumnya untuk rollback. Rincian unit systemd, vhost nginx, data di `/var/lib/say`: SOT §6b dan §9a.

## Catatan
- Pi 2: 4 core, RAM sempit. Proses `say-img` dijalankan satu per satu. `GOMAXPROCS=3`, `GOMEMLIMIT=150MiB`.
- Cache image Docker (`golang`, `rust`, `debian:trixie-slim`) tersimpan setelah build pertama.
