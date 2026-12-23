<div align="center">
  <img src="web/static/apple-touch-icon.png" alt="Sop Ayam Yes! logo" width="96">
  <h1>Sop Ayam Yes! — Web Menu</h1>
  <p><strong>The menu and prices of Sop Ayam Yes! (SAY), running on a Raspberry Pi 2.</strong></p>
  <p>Customers open the menu at <a href="https://sopayamyes.my.id"><code>sopayamyes.my.id</code></a> on a phone or computer. The owner changes prices, photos and availability at <code>/admin</code>. This is a menu, not an online shop: no cart, checkout or payment.</p>
  <p>
    <a href="https://sopayamyes.my.id"><img src="https://raw.githubusercontent.com/cloudrisenx/web-menu/status/status.svg" alt="Site status, checked every hour" height="20"></a>
    <img src="https://img.shields.io/badge/platform-Raspberry%20Pi%20(armv7)-c51a4a?style=flat-square" alt="Platform: Raspberry Pi (armv7)">
    <img src="https://img.shields.io/badge/web-Go-00add8?style=flat-square&logo=go&logoColor=white" alt="web: Go">
    <img src="https://img.shields.io/badge/images-Rust-333?style=flat-square&logo=rust&logoColor=white" alt="images: Rust">
  </p>

  <h3><a href="https://sopayamyes.my.id">Open the live site</a> · <a href="https://sopayamyes.my.id/en/">English version</a></h3>

  <p>
    <a href="#features">Features</a> ·
    <a href="#screenshots">Screenshots</a> ·
    <a href="#go-and-rust-who-does-what">Go and Rust</a> ·
    <a href="#installation">Installation</a> ·
    <a href="#usage">Usage</a> ·
    <a href="#building-from-source">Build from source</a> ·
    <a href="SOT.md">SOT</a>
  </p>
</div>

> [!IMPORTANT]
> **Most of the code in this project was written by an AI coding agent.** It was directed, run and tried out by the project owner. Not every part has been reviewed line by line. Read the code you rely on, and keep your own backups.

<p align="center">
  <img src="docs/screenshots/desktop-home.webp" alt="Home on a computer: a photo of chicken soup, the opening line, the Lihat menu (See menu) and Telepon kami (Call us) buttons, then the category rail and Menu Utama (Main dishes)" width="100%">
</p>

## Why this site

The owner cannot change a menu on a flyer or a delivery app in seconds. This site gives one address with the latest menu and prices. It opens fast on mobile data and runs on a small Raspberry Pi that was already there.

| | SAY web menu | Flyer / menu photo |
| --- | --- | --- |
| Change a price | From a phone at `/admin`, live in about 1 minute | Reprint or redesign |
| "Habis" (Sold out) label | A switch per dish | None |
| Languages | Indonesian and English | One |
| Opened from | Links, QR codes, social media, search engines | A shared picture |

## Table of contents

- [Why this site](#why-this-site)
- [Features](#features)
- [Screenshots](#screenshots)
- [Go and Rust: who does what](#go-and-rust-who-does-what)
- [Installation](#installation)
- [Usage](#usage)
- [Building from source](#building-from-source)
- [Notes](#notes)
- [License](#license)
- [Acknowledgements](#acknowledgements)

## Features

**For customers**
- **Menu by category:** tabs that stick and follow your scrolling (a bottom dock on phones, a left rail on computers). Each category has its own link, for example `/#minuman`.
- **Clear prices:** shown as `Rp20.000` with aligned digits, variants (iced/hot), a "Habis" (Sold out) label, and category notes such as "Menu utama belum termasuk nasi putih" (main dishes do not include white rice).
- **Two languages:** Indonesian at `/`, English at `/en/`, with an ID | EN button. Dishes without an English name keep their original name.
- **Contact:** the address with a map link, the phone number, and a GoFood button once its link is filled in at admin.
- **Phones and computers:** 2 columns on phones, 3 on tablets, 4 on wide screens. Zoom on phones is turned off by the owner's choice; text and touch targets are large instead.
- **Light:** the page is complete without JavaScript. A small script only moves the tab marker, picks the language and opens the contact dialog.

**For the admin (`/admin`)**
- **Prices and availability:** changed right in the menu list, without opening another page.
- **Manage the menu:** add, edit, delete and reorder dishes (up/down buttons) and categories.
- **Photos:** upload JPG, PNG or WebP. They are rotated by EXIF, cropped to 4:3 and saved as WebP in two sizes.
- **Pengaturan (Settings):** address, phone, GoFood link and promo notice (ID and EN).

**For the server owner**
- **Layered cache:** pages are rendered once per menu version, served with `ETag`, then cached by nginx and Cloudflare.
- **Recovers on its own:** systemd restarts the app, a health check runs every minute, backups run daily, and a release that fails goes back to the old version.
- **Secure by default:** bcrypt passwords, signed session cookies, CSRF, login rate limits, a strict CSP, and `/admin` with no cache and `noindex`.

## Screenshots

The dish photos and prices come from a development database; the current prices are on the [live site](https://sopayamyes.my.id).

<p align="center">
  <img src="docs/screenshots/desktop-menu.webp" alt="Menu Utama (Main dishes) on a computer: the category rail on the left and four columns of menu cards with photo, name and price" width="100%">
</p>

<p align="center">
  <img src="docs/screenshots/phone-home.webp" alt="Home on a phone" width="32%">
  <img src="docs/screenshots/phone-menu.webp" alt="Menu Utama (Main dishes) on a phone: two columns of cards and the category dock at the bottom" width="32%">
  <img src="docs/screenshots/phone-contact.webp" alt="Contact and location on a phone: address, map link, phone and a photo of the place" width="32%">
</p>

## Go and Rust: who does what

This project builds **two programs**. Both are built on a PC with Docker and sent to the Pi as 32-bit ARM binaries. The Pi never compiles anything.

| Part | Language / tool | Job | Code |
| --- | --- | --- | --- |
| **`say`** | Go | A single-process HTTP server: the public pages `/` and `/en/`, the admin at `/admin` (sign-in, menu, prices, photos, settings), `sitemap.xml`, `robots.txt`, `/healthz`. Stores data in SQLite through `modernc.org/sqlite` (pure Go, no CGO). HTML templates, CSS, JS and icons are embedded in the binary (`go:embed`). Renders each page once per `menu_version` and answers `304` when the `ETag` matches. Uses every core through goroutines (capped at `GOMAXPROCS=3` on the Pi). | [main.go](main.go), [public.go](public.go), [admin.go](admin.go), [db.go](db.go), [web/](web/) |
| **`say-img`** | Rust | A command-line tool for **one photo per call**: `say-img <input> <outdir> <name>`. Reads JPG/PNG/WebP (capped at 10,000 px and 256 MB of allocation), rotates by EXIF, crops the center to 4:3, then writes `<name>-400.webp` and `<name>-800.webp` (lossy WebP through libwebp). Files are written to a temporary name and then renamed, so they are never half-written. | [tools/say-img/src/main.rs](tools/say-img/src/main.rs) |
| Go → Rust | `os/exec` | When the admin uploads a photo, `say` saves the upload to a temporary file, then runs `say-img` as a separate process, one at a time to keep the Pi's RAM safe. The server names the file from a hash of its content, and photos are served with `Cache-Control: immutable`. No FFI or cgo. | `processImage` in [admin.go](admin.go) |
| **nginx** | config | One vhost in the existing nginx: forwards to `say` at `127.0.0.1:8100`, caches the public pages, gzip, keeps serving the cached copy while the app is down, no cache for `/admin`. | [deploy/nginx-say.conf](deploy/nginx-say.conf) |
| **systemd** | units and timers | Runs `say` as its own user with `Restart=always`, checks `/healthz` every minute, backs up SQLite and photos every day. | [deploy/](deploy/) |
| **Cloudflare Tunnel** | `cloudflared` | Carries [`sopayamyes.my.id`](https://sopayamyes.my.id) to nginx on the Pi without opening router ports. TLS and edge cache are at Cloudflare. The visitor's real IP is read from `CF-Connecting-IP`. | Cloudflare dashboard |

```mermaid
flowchart LR
    U["Customer or admin"] --> CF["Cloudflare: TLS and edge cache"]
    CF --> T["Cloudflare Tunnel"]
    T --> N["nginx :80, vhost sopayamyes.my.id"]
    N -->|"public pages"| C[("nginx cache")]
    N -->|"cache empty, /admin"| A["say (Go) 127.0.0.1:8100"]
    A --> D[("SQLite, WAL mode")]
    A -->|"photo upload, os/exec"| R["say-img (Rust)"]
    R -->|"-400.webp, -800.webp"| F[("photo folder")]
```

Many reads, few writes: almost every visit is answered by the Cloudflare or nginx cache. `say` only works when the cache is empty or when the admin saves a change (which raises `menu_version`).

### Why Go for the server

- **One file to copy.** Go builds the whole server, with its pages, CSS and icons embedded, into a single static binary. Cross-compiling it for the Pi's 32-bit ARM takes one Docker command, with no CGO and no runtime to install on the Pi.
- **Fits a weak Pi.** A Pi 2 has 4 slow cores and about 500 MB of free RAM. One Go process uses all cores through goroutines and stays small in memory, with no extra process manager.
- **Everything needed is in the standard library:** HTTP server, HTML templates with safe escaping, `embed`, and crypto for sessions. SQLite comes from a pure-Go driver.

### Why Rust only for images

- **It is the one heavy job.** Decoding a phone photo, rotating, cropping and encoding WebP uses far more CPU and memory than serving a page. Everything else is light, and most visits are answered from the cache anyway.
- **Go's own image libraries only decode WebP.** Good lossy WebP encoding from Go usually means libwebp through cgo, which breaks the "no CGO" rule and makes cross-compiling harder. Rust links libwebp into its own small binary instead.
- **Uploads are untrusted files.** Rust decodes them memory-safely, with hard limits on image size and memory.
- **A separate process protects the server.** If a bad photo crashes `say-img` or uses too much memory, only that one call fails. The web server keeps running, and photos are processed one at a time.
- **Rewriting the rest in Rust would add work with no gain** for a site this small: the HTTP, database and template parts are simpler in Go.

## Installation

You need a Raspberry Pi with 32-bit Raspberry Pi OS (tested on a Pi 2 Model B with Raspbian 13) that has `nginx`, `curl` and `sqlite3` installed, and a PC with Docker. Replace `PI-ADDRESS` with your Pi's address.

1. [Build](#building-from-source) both binaries on the PC. You get `out/say` and `out/say-img`.
2. Copy the install files and binaries to the Pi:

   ```sh
   ssh pi@PI-ADDRESS "rm -rf /tmp/say-deploy"
   scp -r deploy pi@PI-ADDRESS:/tmp/say-deploy
   scp out/say out/say-img pi@PI-ADDRESS:/tmp/say-deploy/
   ```

3. Install (asks for your sudo password):

   ```sh
   ssh -t pi@PI-ADDRESS "sudo sh /tmp/say-deploy/install.sh"
   ```

   The script creates the `say` system user, installs the binaries to `/opt/say`, data to `/var/lib/say` and config to `/etc/say/say.env`, starts the service and timers, then adds one nginx vhost. If `nginx -t` fails, the vhost is removed and nginx is not reloaded, so other sites on the Pi are not affected.
4. Set the admin password (typed hidden, not saved in shell history):

   ```sh
   ssh -t pi@PI-ADDRESS "sudo sh /opt/say/set-password.sh"
   ```

5. In Cloudflare Zero Trust, on your tunnel, add a public hostname for your domain with the service `http://localhost:80`.
6. Test from your local network: `curl -H 'Host: sopayamyes.my.id' http://PI-ADDRESS/ | head`.

### Running on a PC (development)

You need Go 1.26+ or Docker. Without `say-img` the app still runs; only photo uploads fail. The database and starter menu are created on first run.

```sh
SAY_INSECURE_COOKIES=1 SAY_ADMIN_PASSWORD='sandi-lokal-12345' go run .
# public http://127.0.0.1:8100/   admin http://127.0.0.1:8100/admin
```

| Variable | Default | Notes |
| --- | --- | --- |
| `SAY_ADDR` | `127.0.0.1:8100` | listen address |
| `SAY_DATA` | `./data` | folder for SQLite, photos and the session secret |
| `SAY_BASE_URL` | `https://sopayamyes.my.id` | for `canonical` and `hreflang` |
| `SAY_IMG` | `say-img` | path to the Rust image tool |
| `SAY_ADMIN_USER` / `SAY_ADMIN_PASSWORD` | `admin` / random | only when the first admin is created; a random password is printed once in the log |
| `SAY_INSECURE_COOKIES` | not set | `1` turns off the `Secure` attribute (only for testing over HTTP) |
| `GOMAXPROCS`, `GOMEMLIMIT` | Go defaults | core and memory limits |

## Usage

| To… | Do this |
| --- | --- |
| **Change a price** | Open `/admin`, type the new price in the dish's row, save. It shows on the site in about 1 minute. |
| **Mark a dish sold out** | Turn off the available switch in the dish's row; the card on the site shows "Habis" (Sold out). |
| **Replace a photo** | Open the dish in `/admin` and upload a JPG/PNG/WebP (max. 8 MB). `say-img` crops and resizes it. |
| **Fill in the GoFood link or a promo** | Open **Pengaturan** (Settings) in `/admin`. |
| **Change the admin password** | On the Pi: `sudo sh /opt/say/set-password.sh`. Old sessions are signed out. |
| **Release a new version** | Build, copy the binaries to `/tmp/say-new` on the Pi, then run `sudo sh /opt/say/update.sh /tmp/say-new`. If `/healthz` fails, the old version is put back. |
| **See status and logs** | `systemctl status say`, `journalctl -u say -f`, `systemctl list-timers 'say-*'`. |

## Building from source

You need [Docker](https://docs.docker.com/get-docker/) on the PC. From PowerShell in the project folder:

```powershell
.\build.ps1    # runs the Go tests, then builds out\say and out\say-img (32-bit ARM, EABI5)
```

`build.ps1` is mostly two Docker commands:

```sh
# Go: pure cross-compile, no CGO and no emulation
docker run --rm -v "$PWD:/src" -v "$PWD/out:/out" -w /src \
  -e CGO_ENABLED=0 -e GOOS=linux -e GOARCH=arm -e GOARM=7 golang:latest \
  go build -trimpath -ldflags "-s -w" -o /out/say .

# Rust: armv7 target with a cross linker (libwebp is cross-compiled too through CC_...)
docker run --rm -v "$PWD/tools/say-img:/src" -v "$PWD/out:/out" -w /src \
  -e CARGO_TARGET_ARMV7_UNKNOWN_LINUX_GNUEABIHF_LINKER=arm-linux-gnueabihf-gcc \
  -e CC_armv7_unknown_linux_gnueabihf=arm-linux-gnueabihf-gcc rust:latest sh -c \
  "apt-get update -qq && apt-get install -y -qq gcc-arm-linux-gnueabihf \
   && rustup target add armv7-unknown-linux-gnueabihf \
   && cargo build --release --target armv7-unknown-linux-gnueabihf \
   && cp target/armv7-unknown-linux-gnueabihf/release/say-img /out/"
```

In Git Bash, run `export MSYS_NO_PATHCONV=1` first. Tests only: `go vet ./... && go test ./...`. Details and notes are in [docs/BUILD.md](docs/BUILD.md).

## Notes

- [SOT.md](SOT.md) is the project's source of facts (starter menu, brand, architecture, decisions). If it differs from another document, SOT wins. Rules for developers and agents are in [CLAUDE.md](CLAUDE.md).
- Prices on the site come from the database, not from this README.
- Daily backups are on the same SD card as the data. Copy them to another device from time to time.
- The `MemoryMax` limit in the systemd unit only works when the memory cgroup is on. It is off in stock Raspberry Pi OS, so `GOMEMLIMIT` keeps memory in check.
- The Halal logo is shown on the business owner's responsibility; the site does not claim certification.
- Most of the code was written by an AI coding agent (see the note above).

## License

Code: [PolyForm Noncommercial 1.0.0](LICENSE), copyright © 2026 Rifandi Setiawan. You may use, change and share the code for noncommercial purposes; selling it or using it commercially is not allowed without permission. The Sop Ayam Yes! name, logo, photos and menu text are not covered: see [NOTICE.md](NOTICE.md).

## Acknowledgements

- [modernc.org/sqlite](https://gitlab.com/cznic/sqlite): SQLite in pure Go, so the binary builds without CGO.
- [golang.org/x/crypto](https://pkg.go.dev/golang.org/x/crypto): bcrypt for the admin password.
- [image](https://github.com/image-rs/image) and [webp](https://crates.io/crates/webp) (libwebp) for the Rust image tool.
- nginx, systemd and Cloudflare Tunnel for serving it from a Raspberry Pi.
