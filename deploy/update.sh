#!/bin/sh
# Rilis versi baru dengan pembatalan otomatis. Jalankan DI Pi:  sudo sh update.sh /tmp/say-deploy
# Berkas baru (say, say-img) ada di folder argumen. Bila healthz gagal setelah restart, kembali ke versi lama.
set -eu
[ "$(id -u)" = 0 ] || { echo "Jalankan dengan sudo."; exit 1; }
SRC="${1:?folder berisi say dan say-img}"
cd /opt/say
for f in say say-img; do [ -f "$SRC/$f" ] || { echo "$SRC/$f tidak ada"; exit 1; }; done
cp -f say say.prev; [ -f say-img ] && cp -f say-img say-img.prev
install -m 0755 "$SRC/say" /opt/say/say.new
install -m 0755 "$SRC/say-img" /opt/say/say-img.new
mv -f say.new say; mv -f say-img.new say-img
systemctl restart say.service
for i in 1 2 3 4 5 6 7 8 9 10; do
  sleep 2
  if curl -fsS --max-time 4 http://127.0.0.1:8100/healthz >/dev/null 2>&1; then echo "Rilis OK (versi lama tersimpan: say.prev)"; exit 0; fi
done
echo "healthz gagal, KEMBALI ke versi lama"
mv -f say.prev say; [ -f say-img.prev ] && mv -f say-img.prev say-img
systemctl restart say.service
exit 1
