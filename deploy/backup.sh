#!/bin/sh
# Cadangan harian: salinan konsisten SQLite (.backup aman saat server berjalan) + foto menu.
# Simpan 14 hari. CATATAN: ini di kartu SD yang sama; salin berkala ke perangkat lain.
set -eu
DEST=/var/backups/say
DB=/var/lib/say/say.db
mkdir -p "$DEST"
sqlite3 "$DB" ".backup '$DEST/say-$(date +%F).db'"
cp -au /var/lib/say/img/. "$DEST/img/" 2>/dev/null || { mkdir -p "$DEST/img" && cp -au /var/lib/say/img/. "$DEST/img/"; }
find "$DEST" -maxdepth 1 -name 'say-*.db' -mtime +14 -delete
