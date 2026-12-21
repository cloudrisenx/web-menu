#!/bin/sh
# Atur atau ganti sandi admin SAY secara interaktif. Jalankan DI Pi:  sudo sh /opt/say/set-password.sh
# Sandi diketik tersembunyi dan dikirim lewat stdin: tidak tampil di layar, riwayat shell, atau daftar proses.
# Sesi login lama otomatis batal setelah sandi diganti.
set -eu
[ "$(id -u)" = 0 ] || { echo "Jalankan dengan sudo."; exit 1; }
ENVF=/etc/say/say.env
ADMIN_USER=$(grep -E '^SAY_ADMIN_USER=' "$ENVF" 2>/dev/null | tail -1 | cut -d= -f2-)
ADMIN_USER=${ADMIN_USER:-admin}
trap 'stty echo 2>/dev/null || true' EXIT INT TERM
echo "Pengguna admin: $ADMIN_USER"
printf "Sandi baru (minimal 10 karakter): "; stty -echo; read -r P1; stty echo; echo
printf "Ulangi sandi: ";                     stty -echo; read -r P2; stty echo; echo
[ "$P1" = "$P2" ] || { echo "Sandi tidak sama. Tidak ada yang diubah."; exit 1; }
[ "${#P1}" -ge 10 ] || { echo "Minimal 10 karakter. Tidak ada yang diubah."; exit 1; }
printf '%s\n' "$P1" | runuser -u say -- env SAY_DATA=/var/lib/say /opt/say/say passwd "$ADMIN_USER"
echo "Selesai. Masuk di /admin dengan pengguna '$ADMIN_USER'."
