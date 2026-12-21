#!/bin/sh
# Pasang SAY di Raspberry Pi. Jalankan DI Pi sebagai root:  sudo sh install.sh
# Prasyarat: berkas say, say-img, dan semua berkas deploy ada di folder yang sama dengan skrip ini.
set -eu
[ "$(id -u)" = 0 ] || { echo "Jalankan dengan sudo."; exit 1; }
cd "$(dirname "$0")"
for c in curl sqlite3 nginx; do command -v $c >/dev/null 2>&1 || [ -x /usr/sbin/$c ] || { echo "Butuh $c (sudo apt install $c)"; exit 1; }; done
for f in say say-img; do [ -f "$f" ] || { echo "Berkas $f tidak ada di $(pwd)"; exit 1; }; done
# skrip dari Windows bisa membawa CRLF
sed -i 's/\r$//' healthcheck.sh backup.sh install.sh update.sh set-password.sh *.service *.timer *.conf say.env.example 2>/dev/null || true

id say >/dev/null 2>&1 || useradd --system --home /var/lib/say --shell /usr/sbin/nologin say
mkdir -p /opt/say /var/lib/say /var/backups/say /etc/say
chown say:say /var/lib/say /var/backups/say

install -m 0755 say say-img healthcheck.sh backup.sh update.sh set-password.sh /opt/say/
[ -f /etc/say/say.env ] || install -m 0600 -o root -g root say.env.example /etc/say/say.env
grep -q '^SAY_ADMIN_USER=' /etc/say/say.env || grep '^SAY_ADMIN_USER=' say.env.example >> /etc/say/say.env
install -m 0644 say.service say-health.service say-health.timer say-backup.service say-backup.timer /etc/systemd/system/

# nginx: tambah zona cache dan satu vhost baru; vhost lain tidak disentuh
NGU=$(awk '/^[ \t]*user[ \t]/{gsub(";","",$2); print $2; exit}' /etc/nginx/nginx.conf)
mkdir -p /var/cache/nginx/say
chown -R "${NGU:-www-data}" /var/cache/nginx/say
grep -q 'conf.d' /etc/nginx/nginx.conf || { echo "nginx.conf tidak memuat conf.d/*.conf; tambahkan manual."; exit 1; }
install -m 0644 nginx-say-cache.conf /etc/nginx/conf.d/say-cache.conf
install -m 0644 nginx-say.conf /etc/nginx/sites-available/sopayamyes
ln -sf /etc/nginx/sites-available/sopayamyes /etc/nginx/sites-enabled/sopayamyes
if /usr/sbin/nginx -t; then
  systemctl reload nginx
else
  echo "nginx -t GAGAL: vhost dilepas, nginx tidak di-reload."
  rm -f /etc/nginx/sites-enabled/sopayamyes /etc/nginx/conf.d/say-cache.conf
  exit 1
fi

systemctl daemon-reload
systemctl enable --now say.service say-health.timer say-backup.timer
sleep 3
curl -fsS http://127.0.0.1:8100/healthz && echo " <- healthz OK"
echo
echo "LANGKAH WAJIB berikutnya, atur sandi admin Anda sendiri:"
echo "  sudo sh /opt/say/set-password.sh"
echo "(Sandi acak sementara juga ada di log: journalctl -u say | grep 'ADMIN AWAL')"
echo "Uji lewat LAN:  curl -H 'Host: sopayamyes.my.id' http://127.0.0.1/ | head"
