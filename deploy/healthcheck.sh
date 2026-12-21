#!/bin/sh
# Dipanggil say-health.timer tiap menit. Restart say bila /healthz gagal 2 kali berturut-turut
# (mis. proses menggantung tapi belum mati, yang tidak ditangkap Restart=always).
URL=http://127.0.0.1:8100/healthz
FLAG=/run/say-health.fail
if curl -fsS --max-time 5 "$URL" >/dev/null 2>&1; then
  rm -f "$FLAG"
  exit 0
fi
if [ -f "$FLAG" ]; then
  logger -t say-health "healthz gagal 2x berturut-turut, restart say.service"
  rm -f "$FLAG"
  systemctl reset-failed say.service 2>/dev/null
  systemctl restart say.service
else
  touch "$FLAG"
fi
