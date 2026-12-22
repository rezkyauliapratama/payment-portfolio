#!/usr/bin/env bash
# demo-path.sh - rekam jalur demo end-to-end fixture (WP6).
#
# Menjalankan tiga skenario terhadap stack compose yang sudah sehat dan
# mencetak bukti JSON per langkah:
#   1. SUCCESS      : transfer 5 jt lewat rail sukses -> COMPLETED, jurnal
#                     ledger terbentuk, email notification terkirim, dan
#                     replay idempotency key mengembalikan transfer yang sama
#   2. RAIL FAILURE : rail diset gagal (RAIL_SUCCESS_RATE=0) -> transfer
#                     FAILED dengan hold dirilis (saldoavailable utuh)
#   3. COMPENSATION : ledger dimatikan setelah rail sukses -> debit jalan,
#                     jurnal gagal, credit rollback jalan -> COMPENSATED
#
# Prasyarat: stack sehat lewat `docker compose up -d` dengan .env terisi.
# Skrip ini hanya membaca state dan memanggil API; perubahan state dilakukan
# lewat API service dan compose untuk skenario 2 dan 3.
set -euo pipefail
cd "$(dirname "$0")/.."

if [ ! -f .env ]; then
  echo "ERROR: .env tidak ada. Jalankan: cp .env.example .env lalu ganti placeholder." >&2
  exit 2
fi
set -a; . ./.env; set +a
: "${PP_ADMIN_TOKEN:?PP_ADMIN_TOKEN wajib diset di .env}"

BASE=${BASE:-http://127.0.0.1}
GW=$BASE:8093/api/v1
ACC=$BASE:8090/api/v1
LED=$BASE:8091/api/v1
RAIL=$BASE:8080/api/v1
MAIL=$BASE:8025/api/v1
SRC=acc00001-0000-4000-8000-000000000001
COMPOSE="docker compose -p ${WP6_PROJECT:-wp6-demo}"

j() { python3 -m json.tool; }

echo "=== 0. state awal ==="
echo "-- saldo akun seed"; curl -s "$ACC/accounts/$SRC/balance" | j

echo "=== 1. SUCCESS path ==="
T1=$(curl -s -X POST "$GW/transfers" -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: demo-success-1' \
  -d "{\"sourceAccountId\":\"$SRC\",\"sourceAccountNumber\":\"1122334455\",\"sourceBankCode\":\"CENAIDJA\",\"destinationAccountNumber\":\"9876543210\",\"destinationBankCode\":\"BDINIDJA\",\"amount\":\"5000000.00\",\"currency\":\"IDR\",\"description\":\"demo: jalur sukses\"}")
echo "$T1" | j
TID1=$(echo "$T1" | python3 -c 'import json,sys;print(json.load(sys.stdin)["transferId"])')
[ "$(echo "$T1" | python3 -c 'import json,sys;print(json.load(sys.stdin)["status"])')" = "COMPLETED" ] || { echo "ERROR: success path tidak COMPLETED"; exit 3; }
echo "-- replay idempotency key sama"; curl -s -X POST "$GW/transfers" -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: demo-success-1' \
  -d "{\"sourceAccountId\":\"$SRC\",\"destinationAccountNumber\":\"9876543210\",\"destinationBankCode\":\"BDINIDJA\",\"amount\":\"5000000.00\"}" \
  | python3 -c 'import json,sys;d=json.load(sys.stdin);print("replay transferId:",d["transferId"],"status:",d["status"]);assert d["transferId"]=="'"$TID1"'"'
echo "-- saldo setelah debit 5 jt"; curl -s "$ACC/accounts/$SRC/balance" | j
echo "-- jurnal ledger untuk transfer ini"; curl -s "$LED/accounts/$SRC/transactions?limit=5" | j
echo "-- jumlah email di mailpit"; curl -s "$MAIL/messages" | python3 -c 'import json,sys;print("messages:",json.load(sys.stdin)["total"])'

echo "=== 2. RAIL FAILURE path ==="
RAIL_SUCCESS_RATE=0 $COMPOSE up -d mock-rail >/dev/null
sleep 6
T2=$(curl -s -X POST "$GW/transfers" -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: demo-railfail-1' \
  -d "{\"sourceAccountId\":\"$SRC\",\"sourceAccountNumber\":\"1122334455\",\"sourceBankCode\":\"CENAIDJA\",\"destinationAccountNumber\":\"7777888899\",\"destinationBankCode\":\"SNIAIDJA\",\"amount\":\"3000000.00\",\"currency\":\"IDR\",\"description\":\"demo: rail gagal, hold harus dirilis\"}")
echo "$T2" | j
[ "$(echo "$T2" | python3 -c 'import json,sys;print(json.load(sys.stdin)["status"])')" = "FAILED" ] || { echo "ERROR: rail failure path tidak FAILED"; exit 3; }
echo "-- saldo dan hold setelah release (available harus kembali utuh, hold 0)"; curl -s "$ACC/accounts/$SRC/balance" | j

echo "=== 3. COMPENSATION path (ledger dimatikan setelah rail sukses) ==="
RAIL_SUCCESS_RATE=100 $COMPOSE up -d mock-rail >/dev/null
$COMPOSE stop ledger-service >/dev/null
sleep 4
T3=$(curl -s -X POST "$GW/transfers" -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: demo-comp-1' \
  -d "{\"sourceAccountId\":\"$SRC\",\"sourceAccountNumber\":\"1122334455\",\"sourceBankCode\":\"CENAIDJA\",\"destinationAccountNumber\":\"9876543210\",\"destinationBankCode\":\"BDINIDJA\",\"amount\":\"2000000.00\",\"currency\":\"IDR\",\"description\":\"demo: journal gagal, compensation jalan\"}")
echo "$T3" | j
[ "$(echo "$T3" | python3 -c 'import json,sys;print(json.load(sys.stdin)["status"])')" = "COMPENSATED" ] || { echo "ERROR: compensation path tidak COMPENSATED"; exit 3; }
$COMPOSE start ledger-service >/dev/null
echo "-- saldo akhir (credit rollback harus mengembalikan available ke 20 jt)"; curl -s "$ACC/accounts/$SRC/balance" | j

echo "=== 4. ringkasan rail (admin) ==="
curl -s -H "Authorization: Bearer $PP_ADMIN_TOKEN" "$RAIL/admin/transactions" \
  | python3 -c 'import json,sys;d=json.load(sys.stdin);rows=d.get("data",d if isinstance(d,list) else []);print("rail transactions:",len(rows))'

echo "DEMO_SELESAI transfer_sukses=$TID1"
