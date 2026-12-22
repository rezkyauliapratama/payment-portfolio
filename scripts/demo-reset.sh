#!/usr/bin/env bash
# demo-reset.sh - kembalikan fixture ke state seed deterministik (WP1).
#
# Semua data demo hidup di migration initdb, jadi reset = buang volume lalu
# boot ulang. Skrip ini aman dijalankan kapan pun: tidak menyentuh image,
# tidak menyentuh repo, dan menolak jalan bila kredensial env belum diset.
#
# Pakai:
#   cp .env.example .env   # sekali saja, lalu ganti placeholder
#   scripts/demo-reset.sh
set -euo pipefail

cd "$(dirname "$0")/.."

if [ ! -f .env ]; then
  echo "ERROR: .env tidak ada. Jalankan: cp .env.example .env lalu ganti nilai placeholder." >&2
  exit 2
fi
set -a; . ./.env; set +a
: "${PP_DB_PASSWORD:?PP_DB_PASSWORD wajib diset di .env}"
: "${PP_ADMIN_TOKEN:?PP_ADMIN_TOKEN wajib diset di .env}"

echo "[reset] menurunkan stack dan membuang volume data..."
docker compose down -v

echo "[reset] boot ulang stack dari migration seed..."
docker compose up -d --build

echo "[reset] menunggu semua container healthy (maks 180 detik)..."
for _ in $(seq 1 60); do
  BAD=$(docker compose ps --format json 2>/dev/null \
        | python3 -c 'import json,sys
healthy=0; total=0
for line in sys.stdin:
    line=line.strip()
    if not line: continue
    obj=json.loads(line)
    total+=1
    if "healthy" in (obj.get("Health") or obj.get("State") or ""): healthy+=1
print(f"{healthy}/{total}")')
  case "$BAD" in
    12/12) break;;
  esac
  sleep 3
done
echo "[reset] status akhir: $BAD"
[ "$BAD" = "12/12" ] || { echo "ERROR: tidak semua container healthy; periksa docker compose ps" >&2; exit 3; }

echo "[reset] seed cast:"
echo "  account-service: 1122334455 (saldo 25jt), 9988776655 (saldo 150jt)"
echo "  gateway history: fee00001-...-0001 COMPLETED, fee00001-...-0002 COMPENSATED"
echo "  rail: 14 akun peserta + 5 transaksi seed (RAIL-SEED-0001..0005)"
echo "[reset] selesai. Endpoint: rail 8080, notification 8081, account 8090, ledger 8091, fee 8092, gateway 8093, mailpit 8025"
