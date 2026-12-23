# SOT — Source of Truth: Sop Ayam Yes (SAY)

Dokumen ini satu-satunya acuan fakta proyek. Bila kode, CLAUDE.md, dan SOT berbeda, **SOT menang**. Ubah SOT dulu, baru kode.
Terakhir diperbarui: 2026-12-21. Sumber: flyer di [menu/](menu/) dan referensi gaya di [referensi/](referensi/).

## 1. Proyek

| Hal | Nilai |
|---|---|
| Domain | sopayamyes.my.id |
| Tujuan | Menampilkan menu (bukan toko online: tanpa keranjang/checkout/pembayaran) |
| Halaman publik | `/` menu pelanggan |
| Halaman admin | `/admin` kelola menu, harga, ketersediaan, foto |
| Bahasa | Indonesia (utama, bawaan) + Inggris (opsional, tombol ganti bahasa ID/EN). Admin hanya Indonesia |
| Pengguna | Pelanggan (banyak, dominan HP, lewat QR/link/medsos) dan admin (1–3 orang) |

## 2. Identitas brand (dari flyer)

- Nama: **Sop Ayam Yes!** — singkatan **SAY**. Tagline: **"Panas dan Segar"**. Label **Halal**.
- Alamat: Jl. Jelupang Utama No.41, Serpong Utara
- Telepon/WA: 0858 8265 9429
- GoFood: "SOP AYAM YES" (tautan GoFood: **belum ada, isi di admin**)
- Warna dari flyer: hijau daun (dominan), merah marun (label kategori), kuning-oranye (aksen/footer), putih gading (latar). Nilai hex final ditetapkan di `tokens.css` (lihat CLAUDE.md §3), bukan di sini.
- Aset logo SAY dan logo Sop Ayam Yes: **perlu file asli** (flyer hanya raster). Sampai ada, jangan menggambar ulang logo.

## 3. Data menu awal (seed)

Harga dalam rupiah penuh (integer). Urutan = urutan tampil.

**Menu Utama** (belum termasuk nasi putih, kecuali Sop Campur)

| Item | Harga |
|---|---|
| Sop Dada | 20000 |
| Sop Sayap | 15000 |
| Sop Paha | 20000 |
| Sop Daging | 20000 |
| Sop Uritan | 15000 |
| Sop Kulit | 15000 |
| Sop Kepala *(hanya di flyer foto, 14000; tidak ada di flyer teks)* | 14000 |
| Sop Brutu | 18000 |
| Sop Campur | 10000 |
| Sop Ceker | 15000 |

**Pelengkap**

| Item | Harga |
|---|---|
| Sate Telur Puyuh | 3000 |
| Sate Ati | 3000 |
| Sate Usus | 3000 |
| Perkedel | 3000 |
| Tempe / Tahu Bacem | 3000 |
| Mendoan (seporsi) | 10000 | *(menggantikan Tempe / Tahu Goreng, 2026-12-24)*
| Kerupuk | 2000 |
| Nasi Putih *(konflik: flyer teks 4000, flyer foto 3000)* | 4000 |

**Minuman** (varian es/panas = opsi, bukan item terpisah)

| Item | Varian | Harga |
|---|---|---|
| Teh Manis | Es / Panas | 5000 |
| Air Mineral | — | 5000 |
| Jeruk Peras | Es / Panas | 7000 |
| Kopi Hitam | — | 5000 |
| Kopi Susu | Es / Panas | 5000 |

> Seed di kode menyembunyikan **Sop Kepala** (`is_active=0`) sampai pemilik mengonfirmasi; Nasi Putih memakai 4000.

### Hal yang harus dikonfirmasi pemilik (jangan ditebak)
1. Harga Nasi Putih: 4000 atau 3000? (seed memakai 4000, flyer teks lebih baru dalam urutan file)
2. Apakah Sop Kepala masih dijual?
3. Diskon 20% di flyer foto: masih berlaku? Kalau ya, apakah tampil di web dan sampai kapan?
4. Foto per menu: flyer foto punya foto tiap sop, tapi file aslinya belum ada (hanya cuplikan flyer).
5. "Aneka Minuman" di flyer foto = kategori Minuman.

## 4. Model data

```
category(id, name, name_en?, note?, note_en?, sort, is_active)  -- note = catatan di bawah judul kategori
item(id, category_id, name, name_en?, price_idr INT, description?, description_en?, image_path?, is_available BOOL, is_active BOOL, sort, updated_at)
item_option(id, item_id, label, label_en?, sort) -- (bukan `option`) mis. "Es"/"Iced", "Panas"/"Hot"; harga sama
setting(key, value)                    -- alamat, telepon, gofood_url, banner_promo, banner_promo_en, buka/tutup
admin_user(id, username, password_hash)
menu_version(id=1, version INT)        -- naik setiap ada perubahan admin; dipakai untuk cache
```

- `is_available=false` → tampil "Habis", bukan hilang. `is_active=false` → disembunyikan.
- Harga disimpan integer, diformat di tampilan: `Rp20.000`.

## 5. Perilaku

**Publik (`/`)**: tab kategori menempel di atas (Semua, Menu Utama, Pelengkap, Minuman) → grid kartu menu (foto, nama, harga). Catatan "Menu utama belum termasuk nasi putih" tampil di bagian Menu Utama. Footer: alamat, telepon (tautan `tel:`/WhatsApp), tombol GoFood, label Halal. Tidak ada login, tidak ada keranjang.

**Admin (`/admin`)**: login → daftar item per kategori → ubah harga, nama, foto, ketersediaan, urutan; tambah/hapus item dan kategori; ubah pengaturan toko. Setiap simpan menaikkan `menu_version`. Wajib konfirmasi sebelum hapus. Harga diedit inline dengan validasi angka bulat ≥ 0.

### 5a. Bahasa (ID utama, EN opsional)

- Indonesia di `/`, Inggris di `/en/` (URL terpisah, bukan cookie): cache Nginx tetap sederhana tanpa `Vary`, bisa dibagikan, dan mudah diindeks (`<html lang>` + `hreflang` timbal balik).
- Tombol ganti bahasa "ID | EN" di header dan footer; pilihan diingat (localStorage) hanya untuk mengarahkan kunjungan berikutnya dari `/`; tidak ada pengalihan otomatis dari bahasa browser.
- Teks antarmuka (tombol, label, catatan, footer) di satu berkas kamus `id` dan `en`, kunci sama. Tidak ada string UI di dalam komponen.
- Nama hidangan: bila `name_en` kosong, **pakai `name`** (Sop Dada tetap Sop Dada); `description_en` kosong → pakai `description`, atau sembunyikan bila keduanya kosong. Jangan menerjemahkan otomatis di sisi pelanggan.
- Harga selalu `Rp20.000` di kedua bahasa. Catatan "Menu utama belum termasuk nasi putih, kecuali Sop Campur." = "Main dishes do not include steamed rice, except Sop Campur."
- Admin menyediakan kolom EN opsional di tiap item; tidak wajib.

## 6. Arsitektur & beban

Beban: pembacaan menu sangat banyak, penulisan hanya admin (jarang). Jadi seluruh strategi = **cache keras untuk baca, satu penulis untuk tulis**.

```
Pelanggan → Nginx (microcache + gzip/brotli + file statis)
              └→ app Go (satu proses, multi-core via goroutine)
                    └→ DB tunggal (baca ramai, tulis jarang)
```

- **Multi-core**: satu proses Go memakai semua core lewat goroutine (dibatasi `GOMAXPROCS=3` di Pi, lihat §6b); tidak perlu pm2. Bila kelak dipecah ke beberapa instance di belakang Nginx `upstream`, proses harus stateless.
- **Cache**: `GET /` dan `GET /api/menu` mengirim `ETag` = `menu_version`, `Cache-Control: public, max-age=30` (tanpa `stale-while-revalidate`, agar perubahan admin tampil ≤ ±1 menit lewat nginx + Cloudflare). Nginx `proxy_cache` menahan hampir semua trafik; app hanya dipanggil saat cache kosong.
- **Tulis**: hanya lewat `/admin`; setelah commit naikkan `menu_version` dan purge cache Nginx (atau tunggu TTL 30 dtk).
- **Gambar**: diproses sekali saat unggah (WebP/AVIF, beberapa ukuran, maks ±100 KB tampil), disajikan Nginx sebagai statis dengan `Cache-Control: immutable` dan nama file ber-hash.
- **DB**: SQLite mode WAL cukup untuk skala ini (banyak pembaca lintas-proses, satu penulis). Naik ke PostgreSQL bila data/penulis bertambah. *Keputusan terbuka, lihat §8.*
- `/admin` dan `/api/admin/*`: tanpa cache, dengan rate-limit; bukan bagian dari cache publik.
- Health check: `GET /healthz`. Restart otomatis oleh systemd.

## 6b. Stack, build, dan deploy (keputusan: Go + Rust, build di PC dengan Docker)

**Pembagian tugas**
- **Go**: server HTTP, `/`, `/en/`, `/admin`, login, CRUD, cache, SQLite. Satu proses memakai semua core lewat goroutine, jadi **tidak ada pm2/cluster**: batasi dengan `GOMAXPROCS=3` agar satu core tersisa untuk layanan lain di Pi, dan `GOMEMLIMIT=150MiB`.
- **Rust**: satu biner CLI kecil `say-img` (baca gambar, keluarkan WebP dalam beberapa ukuran). Go memanggilnya lewat `os/exec`, **satu proses sekali jalan, antrian satu per satu** agar RAM Pi aman. Tanpa FFI/cgo.
- Bila `say-img` ternyata bermasalah di ARM, cadangannya: kecilkan gambar di browser admin (`canvas` → WebP) dan server hanya menyimpan.

**Build (di PC ini, tidak di Pi)**
- Target Pi 2: Go `GOOS=linux GOARCH=arm GOARM=7`; Rust `armv7-unknown-linux-gnueabihf` (atau `-musl` bila ingin statis).
- Dibangun dalam Docker multi-stage (`Dockerfile.build`), hasilnya hanya dua biner (`say`, `say-img`) yang disalin keluar; Docker **tidak** dijalankan di Pi. Utamakan kompilasi silang (Go `GOARCH=arm`, Rust target armv7 + linker silang) dibanding emulasi QEMU `--platform linux/arm/v7` yang bisa sangat lambat untuk Rust; pakai QEMU hanya bila silang gagal.
- Biner yang dihasilkan harus diperiksa dengan `file say say-img` ("ARM, EABI5") sebelum dikirim.

**Deploy ke `pi@192.168.1.101`** (hanya dengan izin user saat itu)
- `scp` biner ke `/opt/say/`, unit `systemd` `say.service` (user non-root, `Restart=always`, `GOMAXPROCS`, `GOMEMLIMIT`), nginx vhost → `127.0.0.1:8100`, data di `/var/lib/say/` (SQLite, gambar), cadangan SQLite terjadwal.
- Rilis: unggah biner baru, `systemctl restart say`; simpan biner sebelumnya untuk rollback.

**Hasil uji build (2026-12-21, di PC, tanpa menyentuh Pi)** — Docker 29.10.2 berjalan, QEMU armv7 berfungsi.
- **Go: lolos.** `CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7` di image `golang:latest`, ±66 dtk (termasuk unduh modul). Biner 9,9 MB (pakai `-ldflags "-s -w"` untuk mengecilkan). Di emulasi armv7: `modernc.org/sqlite` in-memory bekerja. Catatan: `modernc.org/sqlite` v1.64 butuh Go ≥ 1.26, jadi pakai `golang:latest` atau kunci versi sqlite yang lebih lama; label "ARM, EABI5" belum diperiksa dengan `file` (bukti: berjalan di emulasi armv7).
- **Rust: lolos.** Kompilasi silang `armv7-unknown-linux-gnueabihf` dengan `gcc-arm-linux-gnueabihf` (tanpa QEMU), ±43 dtk. Biner 1,2 MB, `file`: "ELF 32-bit ARM, EABI5". glibc yang dibutuhkan ≤ 2.34 < 2.41 milik trixie, jadi akan jalan di Pi. Di emulasi: PNG terbaca, WebP tertulis.
- **Terselesaikan (uji lanjutan): crate `webp` 0.3 (libwebp) berhasil dikompilasi silang ke armv7 dan menulis WebP lossy** (gambar sintetis 800×600: lossy q75 ±24 KB vs lossless ±319 KB; bukan foto asli). Perintah lengkap di [docs/BUILD.md](docs/BUILD.md). Catatan di bawah tetap berlaku untuk crate `image` saja.
- **Temuan penting: crate `image` hanya bisa WebP *lossless*.** Untuk foto makanan, WebP lossless biasanya lebih besar daripada JPEG, jadi **belum memenuhi tujuan hemat data**. Opsi: (a) crate `webp` (binding `libwebp` C, bisa lossy; perlu dibuktikan kompilasi silangnya), (b) keluaran JPEG berkualitas ~80 progresif, (c) resize di browser admin (`canvas` → WebP lossy), tanpa Rust. Diputuskan saat membangun alat gambar; Rust tetap opsional.
- Gotcha di Git Bash: `export MSYS_NO_PATHCONV=1` dan jalur `C:/...` untuk `-v`/`-w` Docker.
- Biner uji ada di folder sementara, bukan di proyek.

## 6a. Diagram (Mermaid)

**Model data**

```mermaid
erDiagram
    category ||--o{ item : "berisi"
    item ||--o{ item_option : "punya varian"

    category {
        int id PK
        string name
        string name_en
        string note
        string note_en
        int sort
        boolean is_active
    }
    item {
        int id PK
        int category_id FK
        string name
        string name_en
        int price_idr
        string description
        string description_en
        string image_path
        boolean is_available
        boolean is_active
        int sort
        datetime updated_at
    }
    item_option {
        int id PK
        int item_id FK
        string label
        string label_en
        int sort
    }
    setting {
        string key PK
        string value
    }
    admin_user {
        int id PK
        string username
        string password_hash
    }
    menu_version {
        int id PK
        int version
    }
```

`setting`, `admin_user`, dan `menu_version` sengaja tanpa relasi ke tabel menu: `menu_version` hanya penanda cache, bukan kunci asing.

**Jalur permintaan**

```mermaid
flowchart LR
    U["Pelanggan atau admin"] --> CF["Cloudflare: TLS dan cache edge"]
    CF --> T["Cloudflare Tunnel (cloudflared)"]
    T --> N["Nginx port 80, vhost sopayamyes.my.id"]
    N -->|"/ dan /en/ : cache hit"| C[("say_cache")]
    N -->|"cache miss"| A["App Node, 2-3 worker, 127.0.0.1:8100"]
    N -->|"/admin dan /api/admin : tanpa cache"| A
    N -->|"/img/* : immutable"| S["Berkas gambar statis"]
    A --> D[("SQLite mode WAL")]
```

**Admin mengubah harga**

```mermaid
sequenceDiagram
    autonumber
    actor Admin
    actor Pelanggan
    participant N as Nginx
    participant A as App
    participant D as SQLite
    participant C as say_cache

    Admin->>N: POST /api/admin/items/12 (harga baru, token CSRF)
    N->>A: teruskan, tanpa cache
    A->>A: cek sesi, CSRF, validasi harga bulat >= 0
    A->>D: UPDATE item, naikkan menu_version (satu transaksi)
    D-->>A: commit
    A->>N: purge cache (atau tunggu TTL 30 detik)
    N->>C: hapus entri / dan /en/
    A-->>Admin: 200 tersimpan

    Pelanggan->>N: GET /
    N->>C: cari entri
    alt cache kosong
        C-->>N: miss
        N->>A: GET /
        A->>D: baca menu dan menu_version
        A-->>N: HTML + ETag = menu_version
        N->>C: simpan
    end
    N-->>Pelanggan: harga baru
```

## 7. Keamanan dasar

- Admin: password di-hash (argon2/bcrypt), sesi cookie `HttpOnly; Secure; SameSite=Lax`, rate-limit login, CSRF token pada semua mutasi.
- Validasi semua input di server; unggahan gambar dibatasi tipe & ukuran, nama file dibuat server.
- `/admin` diberi `noindex` dan tidak ada di sitemap. HTTPS wajib.
- Rahasia hanya di `.env`, tidak di repo.

## 8. Keputusan terbuka

| # | Pertanyaan | Default sementara |
|---|---|---|
| 1 | Hosting | **Tahap 1: `pi@192.168.1.101` (LAN).** Model/OS/jumlah core belum diverifikasi (cek `nproc`, `uname -m`). Tahap 2: akses publik lewat **Cloudflare Tunnel** (sudah dipakai situs lain); zona/sertifikat `sopayamyes.my.id` belum disiapkan, lihat §9a |
| 2 | Bahasa/runtime | **Diputuskan 2026-12-21: Go (web, admin, cache) + Rust (alat gambar).** Lihat §6b. Template server-side `html/template`, tanpa SPA berat |
| 3 | Database | SQLite WAL lewat `modernc.org/sqlite` (Go murni, tanpa CGO) |
| 4 | Jumlah admin & peran | 1 peran admin |
| 5 | Tautan GoFood | diisi lewat admin |
| 6 | Pesanan via WhatsApp | Tidak ada (di luar cakupan) |

## 9. Di luar cakupan

Keranjang, checkout, pembayaran, akun pelanggan, ulasan, bahasa selain ID/EN, antarmuka admin berbahasa Inggris, multi-cabang.

## 9a. Spesifikasi Pi (dicek 2026-12-21, hanya baca)

| Hal | Nilai |
|---|---|
| Model | Raspberry Pi 2 Model B Rev 1.1 |
| CPU | 4 core, **armv7l (32-bit)**, kernel 6.18 |
| RAM | 920 MB total, ±530 MB tersedia (sudah dipakai layanan lain); swap 4,9 GB |
| Disk | 57 GB, sisa 38 GB |
| OS | Raspbian 13 (trixie) |
| Terpasang | Node v20.19.2, SQLite 3.46.1, Python 3.13.5 |
| Nginx | **Sudah ada**, 1.26.3 di `/usr/sbin/nginx` (tidak ada di PATH user biasa), `worker_processes auto` |
| Belum ada | npm, pm2 |
| Port terpakai | 80 (nginx, banyak situs), 3000 (portal risenx.my.id), 8766 (aeri-headless), 8090/8091/8770, 53, 139, 445, Tailscale aktif |
| Vhost nginx yang ada | `/etc/nginx/sites-enabled/`: adguard, music-raspi, my-remote, portal (server_name `*.risenx.my.id`, `risenx.my.id`, `my-remote…`), proxy ke 127.0.0.1:3000/8090/8091/8766 |
| Akses | SSH tanpa sandi berhasil; `sudo` butuh password |

Konsekuensi:
- **Nginx bersama, jangan diganggu.** Port 80 sudah dipegang nginx yang melayani situs lain. SAY ditambahkan sebagai **satu vhost baru** (`/etc/nginx/sites-available/sopayamyes` + symlink ke `sites-enabled`, `server_name sopayamyes.my.id`) yang `proxy_pass` ke app kita di port lokal bebas (mis. 127.0.0.1:8100; 3000 dan 8090/8091/8766 terpakai). Jangan menyentuh vhost lain, jangan `default_server`, dan selalu `nginx -t` sebelum `reload` (bukan `restart`) agar situs lain tidak putus.
- `proxy_cache_path` belum ada di `nginx.conf`; cache SAY didefinisikan di berkas vhost/`conf.d` sendiri, zona bernama `say_cache`, dengan batas ukuran kecil (mis. 50 MB).
- Menyunting `/etc/nginx` butuh `sudo` (password): dikerjakan user atau setelah izin eksplisit.
- **Pi ini lemah dan berbagi dengan layanan lain.** 4 core 900 MHz, RAM sempit: app dibatasi ±150 MB per proses, mulai dengan 2–3 worker, bukan 4, dan sisakan satu core untuk sistem. Cache jadi lebih penting lagi: sajikan HTML statis hasil render, bukan render per permintaan.
- **32-bit ARM**: hindari dependensi native tanpa build armv7 (`sharp` perlu dicek). Pemrosesan gambar sebaiknya dilakukan di PC admin/saat unggah satu per satu, atau cukup unggah WebP yang sudah dikecilkan.
- `sudo` butuh password: pemasangan paket (npm, pm2) dan perubahan nginx perlu keterlibatan user. Dengan Go, npm/pm2/Node di Pi tidak dipakai; cukup `systemd` unit (§6b).
### Akses publik: Cloudflare Tunnel (tahap 2)

Situs lain di Pi ini diakses lewat **Cloudflare Tunnel**. TLS diakhiri di Cloudflare, jadi Pi tidak perlu sertifikat sendiri dan tidak ada port-forward. Status (2026-12-21): zona `sopayamyes.my.id` **sudah Active** di Cloudflare; tunnel sudah ada, public hostname `sopayamyes.my.id` → `http://localhost:80` sedang/akan diisi user. Vhost nginx di Pi belum dibuat, jadi sebelum itu domain akan menampilkan situs default/portal. (Teks di bawah = langkah asal, langkah 1 dan 2 selesai.)

Yang harus dibereskan (urut, dikerjakan user di dashboard Cloudflare/registrar; agent tidak punya aksesnya):
1. Tambahkan `sopayamyes.my.id` sebagai situs (zona) di akun Cloudflare yang sama, lalu ganti nameserver di registrar `.my.id` ke nameserver Cloudflare. Tunggu zona berstatus Active; Universal SSL terbit otomatis setelahnya (beberapa menit sampai beberapa jam).
2. Di tunnel yang sudah ada: tambah **Public hostname** `sopayamyes.my.id` (dan `www` bila perlu) → service `http://localhost:80`. Nginx memilih vhost lewat `server_name`, sama seperti situs lain. DNS CNAME ke tunnel dibuat otomatis oleh Cloudflare.
3. SSL/TLS mode: dengan service `http://localhost:80` sertifikat origin **tidak diperlukan**. Hanya bila tunnel diarahkan ke `https://` baru perlu Cloudflare Origin Certificate di nginx.
4. Cloudflare menambah lapisan cache dan perlindungan di depan Pi: atur Cache Rules untuk `/` dan `/en/` (hormati `Cache-Control` kita), bypass untuk `/admin*` dan `/api/admin*`, aktifkan "Always Use HTTPS".
5. Header `CF-Connecting-IP` dipakai untuk rate-limit login admin (bukan IP tunnel); cookie sesi `Secure` tetap berlaku karena pengguna mengakses lewat HTTPS.

Sebelum DNS siap, uji lewat LAN: `http://192.168.1.101` dengan header `Host: sopayamyes.my.id` (`curl -H`), atau Tailscale.

## 10. Perangkat & zoom

- Target: HP (utama), tablet, desktop; semuanya didukung dan diuji (CLAUDE.md §4a).
- Zoom di HP/tablet **dilarang** (keputusan pemilik 2026-12-21); desktop tidak diblokir. Imbalannya: teks besar dan area sentuh besar.

## 11. Referensi web (pola, bukan untuk disalin)

Hasil baca statis; warna, tipografi, dan jumlah kolom tidak terbaca. Verifikasi visual di browser sebelum meniru.

| Situs | Pola yang berguna | Catatan |
|---|---|---|
| mcdonalds.co.id/menu | Tautan kategori anchor di halaman (10 kategori); kartu = foto + nama, tanpa harga di daftar | Menu dropdown di header, tombol "Pesan Sekarang" |
| hokben.co.id | Header: logo tengah, nav Home/Menu/Outlet/Promo; hero carousel promo; kartu = foto, nama, harga "Rp. X" | Ada tombol Details/+Order: **tidak dipakai** (kita tanpa pesan online) |
| pizzahut.co.id | Tidak terbaca (halaman dirender JS) | Perlu dibuka manual di browser |

Untuk SAY: ambil kategori sticky + kartu foto/nama/harga; tanpa carousel otomatis, tanpa keranjang.

## 11a. Keputusan desain & operasional (2026-12-23)

**Tampilan publik**
- Tema terang saja (gading), keputusan pemilik 2026-12-24: tema gelap dan tombol tema dihapus; halaman tidak mengikuti mode gelap perangkat.
- Header datar: logo 44 px + teks "Sop Ayam Yes!", ID/EN teks bergaris bawah.
- Dock bawah di HP = pintasan kategori + Kontak (maks. 4 item).
- Judul kategori = teks polos besar (tanpa label marun, tanpa pita selang-seling), catatan kategori satu baris redup di bawahnya (pola katalog McD, 2026-12-24). Desktop ≥1024: rel kategori kiri yang menempel (+ tombol GoFood bila ada); 3 kolom di 1024–1279, 4 kolom ≥1280.
- Kartu foto 4:3 tanpa kotak (foto membulat, nama dan harga di latar halaman). Item tanpa foto: slot 4:3 berwarna hangat dengan ikon kategori di tengah, sejajar dengan kartu berfoto; harga rata bawah dalam satu baris.
- Ikon Pelengkap: ikon gabungan "nasi / sate" (sketsa pemilik).
- Logo Halal: logo resmi Halal Indonesia (BPJPH) di pelat putih; teks tidak mengklaim sertifikasi. Pemilik wajib memastikan usaha memang bersertifikat.
- Foto asli dipakai; Pelengkap dan Kopi Hitam belum berfoto (diunggah lewat /admin).
- Kalimat hero (2026-12-24): "Menu lengkap dan harga terbaru Sop Ayam Yes! di Jelupang, Serpong Utara." Tombol dialog GoFood: "Buka di browser ini".
- Belum diputuskan: keterangan foto "Bagian dalam restoran" (fotonya tampak bagian luar).

**SEO**
- Search Console: properti Domain diverifikasi lewat TXT di DNS Cloudflare (jangan dihapus). Sitemap `/sitemap.xml` dikirim.
- JSON-LD: WebSite (nama "Sop Ayam Yes!") + Restaurant dengan menu dan harga. Favicon PNG/ICO persegi.
- "Buka di peta" memakai tautan Google Maps berbasis `cid` tempat SAY.

**Cloudflare (paket gratis)**
- Halaman publik di-cache Cloudflare (kecuali `/admin*` dan `/api*`); TTL mengikuti header origin. Perubahan harga bisa terlambat tampil hingga ±30 dtk (paling lama ±5 mnt).
- HTTPS dipaksa; perlindungan bot dan pembatasan login aktif di Cloudflare. `/healthz` tidak di-cache (`no-store`).
- Rincian pengaturan dan cara membatalkan: `catatan-setup-google-cloudflare.md` (lokal, di-gitignore, jangan di-commit).

**Beban (diukur 2026-12-23, LAN, tanpa Cloudflare)**
- Pi melayani ±580 halaman/dtk (batas CPU); antrean panjang pada 500 koneksi serentak. RAM aman. Dengan cache Cloudflare, sebagian besar lalu lintas tidak sampai ke Pi.
- Opsi berikutnya (belum): halaman pra-kompres di nginx; Cloudflare Zero Trust Access untuk `/admin` (mengubah cara login, keputusan pemilik).

## 12. Riwayat perubahan SOT

- 2026-12-21: dibuat dari flyer menu dan referensi gaya.
- 2026-12-21: tambah bahasa Inggris opsional (§5a).
- 2026-12-21: tambah target Raspberry Pi, larangan zoom HP, dukungan desktop, referensi web.
- 2026-12-23: tambah §11a (keputusan desain, SEO, Cloudflare, hasil uji beban).
- 2026-12-24: Tempe / Tahu Goreng diganti Mendoan (seporsi) Rp10.000; catatan nasi putih: kecuali Sop Campur (keputusan pemilik).
- 2026-12-24: desain bagian menu dirombak mengikuti pola McD: judul polos, catatan redup, kartu tanpa kotak, rel kategori kiri di desktop (§11a).
- 2026-12-24: tema terang saja, tema gelap dan tombolnya dihapus; slot foto kosong 4:3; kalimat hero dan tombol dialog GoFood baru (keputusan pemilik, §11a).
- 2026-12-24: HTML publik tanpa `stale-while-revalidate` (perubahan admin tampil ≤ ±1 menit); CSP mengizinkan Cloudflare Web Analytics.
