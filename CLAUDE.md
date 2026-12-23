# CLAUDE.md — Sop Ayam Yes (sopayamyes.my.id)

Web menu makanan: halaman publik `/` untuk pelanggan, `/admin` untuk mengatur menu dan harga.
**Fakta (menu, harga, brand, arsitektur) ada di [SOT.md](SOT.md). Baca dulu sebelum mengerjakan apa pun.** Bila ada konflik, SOT menang.

## 1. Cara kerja agent

1. **Baca SOT.md**, lalu kode yang akan disentuh. Jangan menebak harga, nama menu, alamat, atau nomor telepon: ambil dari SOT/DB.
2. **Perubahan fakta → ubah SOT dulu** (dan catat di §10 SOT), baru kode.
3. **Diff sekecil mungkin yang tuntas.** Pakai yang sudah ada di proyek dan standar platform sebelum menambah dependensi. Tidak ada fitur yang tidak diminta (SOT §9 daftar yang di luar cakupan).
4. **Sebelum menulis UI**, jalankan skill `/ui-ux-pro-max` untuk keputusan UX/komponen dan `/hallmark` untuk halaman baru (aturannya diringkas di §3–§5). Halaman yang sudah ada dan hanya diubah sedikit: ikuti sistem desain yang sudah ada, jangan jalankan Hallmark ulang kecuali diminta (`/hallmark redesign`).
5. **Verifikasi sebelum menyatakan selesai**: jalankan app, buka di lebar 360 px dan 1280 px, uji alur yang diubah. Laporkan jujur apa yang diuji dan tidak diuji.
6. **Tanya dulu** untuk hal yang sulit dibalik: hapus data/tabel, ubah skema DB, ubah konfigurasi server produksi, deploy.
7. Sesi panjang: simpan keputusan yang tidak terlihat dari kode ke SOT, bukan ke ingatan sesi.

### Git
- Jangan tambahkan `Co-Authored-By: Claude`, "Generated with Claude Code", atau atribusi Claude/Anthropic apa pun di commit, tag, atau PR.
- Pakai identitas git global komputer ini; jangan ubah `user.name`/`user.email`.
- Push hanya dengan akun GitHub `cloudrisenx`; bila akun aktif berbeda, berhenti dan beri tahu user.
- Commit/push hanya bila diminta.

## 2. Prinsip produk

- Ini **etalase menu**, bukan toko. Tidak ada keranjang/checkout.
- Pelanggan dominan di HP, jaringan seluler biasa: **mobile-first**, ringan, cepat. **Desktop adalah warga kelas satu**, bukan HP yang dilebarkan: keduanya harus dirancang dan diuji (lihat §4a).
- Referensi gaya web: mcdonalds.co.id/menu, hokben.co.id, pizzahut.co.id (pola di SOT §11). Ambil polanya (navigasi kategori, kartu produk, footer), jangan menyalin aset, logo, atau teks mereka.
- Admin harus bisa ubah harga dalam ≤3 ketukan dari layar utama admin.
- Bahasa: **Indonesia utama** (`/`), **Inggris opsional** (`/en/`) lewat tombol ID | EN di header. Admin hanya Indonesia. Aturan lengkap di SOT §5a. Teks ringkas, tanpa jargon.
  - Semua string UI di kamus `id`/`en` berkunci sama; dilarang menulis teks UI langsung di komponen.
  - Tombol ganti bahasa: area sentuh ≥ 44 px, `aria-label` dan `lang`/`hreflang` benar, tidak mengalihkan otomatis berdasarkan bahasa browser.
  - Panjang teks Inggris bisa berbeda: layout tidak boleh patah di salah satu bahasa (uji keduanya di 360 px).
  - Nama hidangan tanpa `name_en` tetap memakai nama aslinya; jangan menerjemahkan otomatis.

## 3. Desain visual

Arah: **hangat, segar, rapi seperti flyer SAY** (hijau daun, merah marun, kuning-oranye, putih gading) dengan tata letak katalog bersih seperti referensi di [referensi/](referensi/): tab kategori di atas, grid kartu dengan foto, nama, harga.

- **Tema terang saja** (keputusan pemilik 2026-12-24): tidak ada tema gelap, tombol tema, atau aturan `prefers-color-scheme: dark`; `color-scheme: light`.
- **Token dulu.** Semua warna dan font lewat variabel di `:root` (`tokens.css`). Tidak ada hex atau `font-family` literal di luar blok token. Warna semantik: `--primary` (hijau), `--accent-red` (label/harga), `--accent-yellow` (sorotan), `--bg`, `--surface`, `--text`.
- **Kontras** teks ≥ 4.5:1 (cek hijau/kuning di atas putih; kuning hanya sebagai latar dengan teks gelap).
- **Tipografi**: maksimal 2 keluarga font, isi 16 px ke atas, line-height ≥ 1.5. Harga memakai angka tabular (`font-variant-numeric: tabular-nums`) agar sejajar. Label dan tab: huruf biasa (sentence case), tanpa huruf kapital berjarak, tanpa eyebrow.
- **Ikon**: SVG saja (satu set konsisten). Dilarang emoji sebagai ikon.
- **Foto**: nyata atau placeholder netral. Jangan gambar ulang logo atau ilustrasi; jangan mengarang testimoni, jumlah pelanggan, atau metrik.
- Dilarang: kartu di dalam kartu, gradien ungu-biru, jendela browser/OS gambar tangan, teks meta bertitik-tengah dan panah di tautan.
- Wadah konten dibatasi lebar dan di tengah; di layar lebar yang tumbuh adalah margin, bukan grid.
- `overflow-x: clip` pada `html` dan `body` (bukan `hidden`, bukan `100vw`). Track grid berisi gambar: `minmax(0, 1fr)`.

## 4. Layout, UX, dan komponen

**Halaman publik**
- Header ringkas: logo SAY, label Halal. Hero hanya nama, satu kalimat, dan dua aksi (lihat menu, GoFood). Sudah terlihat tanpa scroll di 360×640.
- Tab kategori menempel (sticky), bisa digeser horizontal, menandai kategori aktif sesuai scroll; kategori punya anchor dan deep link (`/#minuman`).
- Kartu menu: foto rasio tetap (cegah CLS), nama, harga `Rp20.000`, status "Habis" bila tidak tersedia. Varian (es/panas) tampil sebagai teks kecil.
- Catatan "Menu utama belum termasuk nasi putih" tampil jelas di bagian Menu Utama.
- Footer: alamat, telepon (`tel:`), tombol GoFood, Halal. Tombol hubungi mudah dijangkau jempol.
- Sudut: radius konsisten per tingkat; satu gaya tombol utama.

**Admin (`/admin`)**
- Tampilan padat dan fungsional, tanpa dekorasi: daftar per kategori, edit harga inline, sakelar tersedia/habis, tarik-urut (disediakan juga tombol naik/turun untuk keyboard), unggah foto dengan pratinjau.
- Label selalu terlihat (bukan placeholder saja), galat di dekat kolomnya, pesan sukses/gagal setelah simpan, konfirmasi sebelum hapus, tombol simpan menampilkan status memuat dan dinonaktifkan saat berjalan.
- Dapat dipakai dari HP (admin sering mengubah harga dari ponsel).
- `noindex`, tidak bergaya sama berat dengan halaman publik, tetapi memakai token yang sama.

**Aksesibilitas (kritis)**
- Setiap elemen interaktif punya `:focus-visible` yang muncul seketika; jangan pernah menghapus outline tanpa pengganti.
- Area sentuh ≥ 44×44 px, jarak ≥ 8 px. Jangan bergantung pada hover.
- Tombol ikon punya `aria-label`; gambar punya `alt` bermakna (nama menu); urutan Tab logis; tab kategori memakai semantik yang benar.
- Status tidak hanya dengan warna ("Habis" juga berupa teks).
- Delapan status untuk tiap kontrol: default, hover, focus-visible, active, disabled, loading, error, selected.

## 4a. Responsif (HP + desktop) dan larangan zoom

**Titik uji wajib**: 360, 390, 768, 1024, 1280, 1920 px. Tanpa scroll horizontal di semuanya.

| Lebar | Layout |
|---|---|
| < 640 | 2 kolom kartu (foto di atas), tab kategori sticky yang bisa digeser, aksi utama di jangkauan jempol |
| 640–1023 | 3 kolom, tab sticky |
| 1024–1279 | 3 kolom di samping rel kategori kiri yang menempel (sticky), navigasi atas lengkap, hover halus pada kartu (tambahan, bukan syarat) |
| ≥ 1280 | 4 kolom di samping rel kategori kiri |
| ≥ 1440 | wadah dibatasi (±1200 px) dan di tengah; yang melebar hanya margin |

- Gunakan `minmax(0, 1fr)`, `clamp()` untuk ukuran font/spasi, dan breakpoint yang sama di seluruh proyek (satu set token). Jangan lebar piksel tetap pada wadah.
- Desktop: ketuk dan klik sama baiknya; jangan sembunyikan fungsi di balik hover. Admin di desktop memakai tabel/daftar yang lebih lebar, bukan tampilan HP yang dibentangkan.
- Hormati safe-area (`env(safe-area-inset-*)`) pada elemen yang menempel di tepi.

**Zoom di HP dilarang** (keputusan pemilik; tampilan harus terasa seperti aplikasi):
```html
<meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=1, user-scalable=no, viewport-fit=cover">
```
```css
html { touch-action: manipulation; -webkit-text-size-adjust: 100%; }
input, select, textarea { font-size: 16px; } /* cegah auto-zoom iOS saat fokus */
```
- iOS Safari mengabaikan `user-scalable=no` untuk cubit; tambahkan di JS kecil: `document.addEventListener('gesturestart', e => e.preventDefault())`.
- **Konsekuensi yang diterima**: ini bertentangan dengan WCAG 1.4.4 dan pedoman `/ui-ux-pro-max` (anti-pola "disable zoom"). Sebagai pengganti, teks isi minimal 16 px (nama menu 17–18 px, harga tebal 18 px+), kontras tinggi, dan area sentuh besar, supaya pengguna tidak perlu memperbesar. Jangan memperkecil teks di bawah itu dengan alasan "toh bisa di-zoom".
- Larangan ini hanya untuk HP/tablet. Desktop tidak diblokir (zoom browser tetap jalan).

## 5. Animasi

Gerak itu bumbu, bukan hidangan utama. Tujuannya memberi umpan balik dan kontinuitas, bukan pamer.

- Hanya animasikan `transform` dan `opacity`. **Dilarang** `transition: all` dan menganimasikan `width`/`height`/`top`/`left`.
- Durasi: umpan balik mikro 120–180 ms, transisi elemen 200–300 ms, tidak ada yang >400 ms. Masuk lebih lambat dari keluar. Easing `ease-out` untuk masuk, `ease-in` untuk keluar. Jangan satu durasi untuk semuanya.
- Yang boleh: reveal kartu menu saat masuk viewport (fade + naik ≤12 px, stagger ≤40 ms, maksimal satu jenis reveal per halaman), penanda tab aktif bergeser, tekan tombol (scale 0.98), skeleton saat memuat.
- Konten **harus terlihat tanpa JS** dan tanpa animasi (reveal ditambahkan lewat enhancement).
- Wajib `@media (prefers-reduced-motion: reduce)`: matikan reveal dan pergeseran, sisakan perubahan warna/opacity instan.
- Tidak ada animasi berulang tanpa henti, parallax, atau autoplay yang menghambat membaca menu. Admin: nyaris tanpa animasi.
- Pustaka animasi (GSAP dsb.) tidak dipakai; CSS cukup.

## 6. Performa & beban (banyak pelanggan, multi-core)

Detail arsitektur di SOT §6. Aturan kerja:

- **Baca ramai, tulis jarang → cache.** Respons publik memakai `ETag` + `Cache-Control` (+ `stale-while-revalidate`); Nginx `proxy_cache` di depan. Jangan menambahkan endpoint publik yang menyentuh DB tanpa cache.
- **Stack: Go (web/admin) + Rust (`say-img`, alat gambar)**, dibangun di PC dengan Docker dan dikirim sebagai biner armv7 (SOT §6b). Satu proses Go memakai semua core lewat goroutine (`GOMAXPROCS=3` di Pi); tanpa pm2. Jangan menambah dependensi yang butuh CGO. Tidak boleh menyimpan sesi/state yang hanya ada di memori; sesi admin di cookie bertanda tangan atau tabel DB.
- Satu penulis: mutasi hanya dari `/admin`, lalu naikkan `menu_version` dan purge cache.
- **Anggaran halaman publik**: HTML+CSS+JS awal ≤ 100 KB terkompresi, JS minimal (idealnya hampir nol), gambar WebP/AVIF dengan `srcset`, `loading="lazy"` di bawah lipatan, dimensi eksplisit, CLS < 0.1, LCP < 2.5 dtk di 4G.
- Gambar diproses sekali saat unggah dan diberi nama ber-hash dengan `immutable`.
- Sebelum klaim "kuat menahan beban", ukur: `autocannon`/`k6` pada `/` dengan cache hangat dan dingin; laporkan angka sebenarnya.

### Target deploy awal
Dipasang dulu di `pi@192.168.1.101`: **Raspberry Pi 2 Model B, armv7l 32-bit, 4 core, ±530 MB RAM tersedia**, nginx bersama sudah melayani situs lain di port 80 (SAY = satu vhost baru, jangan menyentuh vhost lain, `nginx -t` lalu `reload`), port 3000/8090/8091/8766 terpakai, belum ada npm/pm2, `sudo` butuh password (detail SOT §9a). Rancang untuk perangkat selemah ini: HTML statis ter-cache, JS nyaris nol, 2–3 worker. Aturan:
- **Jangan SSH, salin berkas, atau mengubah apa pun di perangkat itu tanpa izin eksplisit user** pada saat itu. Deploy = tindakan keluar; tanyakan dulu.
- Semua yang dipilih harus punya build ARM (Node, Nginx, SQLite aman). Hindari dependensi biner native tanpa cek ARM; `sharp` ada build ARM64 tetapi periksa.
- RAM terbatas: hati-hati dengan proses gambar paralel; proses gambar satu per satu saat unggah.
- Pembagian core ditangani runtime Go (§6 di atas); Nginx di depan, app di port lokal.
- Build dan deploy: Docker di PC → biner armv7 → `scp` → `systemd` (SOT §6b). Periksa arsitektur biner dengan `file` sebelum kirim.
- Akses publik lewat Cloudflare Tunnel (TLS di Cloudflare). Zona dan sertifikat `sopayamyes.my.id` belum ada; langkahnya di SOT §9a dan dikerjakan user di dashboard Cloudflare. Selama belum siap, uji di LAN dengan header `Host`.
- Karena ada Cloudflare di depan: `/admin*` dan `/api/admin*` jangan ter-cache; baca IP asli dari `CF-Connecting-IP`.

## 7. Keamanan

Hash password (argon2/bcrypt), cookie `HttpOnly; Secure; SameSite=Lax`, CSRF pada mutasi, rate-limit login dan `/api/admin/*`, validasi input di server, batasi tipe/ukuran unggahan, rahasia hanya di `.env`. Detail SOT §7.

## 8. Berkas dan struktur

- [docs/BUILD.md](docs/BUILD.md): perintah build Docker Go + Rust ke armv7 (sudah diuji). [SOT.md](SOT.md): fakta proyek. [menu/](menu/): flyer menu asli. [referensi/](referensi/): contoh gaya katalog.
- Struktur kode ditetapkan saat stack dipilih (SOT §8); setelah itu catat strukturnya di sini.
- `tokens.css` adalah satu-satunya tempat warna dan font.

## 9. Checklist sebelum selesai (UI)

- [ ] Fakta (harga, alamat, telepon) cocok dengan SOT/DB
- [ ] Tampil benar di 360, 768, 1280, 1920 px, tanpa scroll horizontal
- [ ] `/` (ID) dan `/en/` (EN) sama-sama benar; tombol ganti bahasa jalan; tak ada string UI di luar kamus
- [ ] Viewport melarang zoom di HP; input 16 px; teks isi ≥ 16 px
- [ ] Kontras ≥ 4.5:1, fokus terlihat, bisa dipakai dengan keyboard
- [ ] Tanpa `transition: all`; ada `prefers-reduced-motion`; konten terlihat tanpa JS
- [ ] Tanpa emoji ikon, tanpa metrik/testimoni karangan
- [ ] Gambar berdimensi, lazy, WebP/AVIF; CLS < 0.1
- [ ] Respons publik ter-cache; tidak ada state di memori proses
- [ ] Jika skill Hallmark dijalankan: `sloplint` bersih (bila Node tersedia)
