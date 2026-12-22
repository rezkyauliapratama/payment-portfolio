# ADR-008 — Era 1 scope: reliability dan observability pindah ke overlay ai-reliability-lab

- Status: Accepted
- Date: 2026-12-22
- Owners: Rezky Aulia Pratama
- Scope: repo payment-portfolio (fixture) dan relasinya dengan ai-reliability-lab (overlay)

## Context

- README mengklaim Era 1 membuktikan idempotency, circuit breakers, SLOs, graceful degradation, dan full observability.
- ARCHITECTURE menaruh retry plus circuit breaker (M2) dan Prometheus plus Grafana (M2) sebagai milestone Era 1.
- Audit kode 21 Des 2026 menemukan: nol endpoint /metrics; nol dependensi prometheus atau opentelemetry; nol circuit breaker; client rail di gateway hanya timeout tanpa retry atau backoff; RECONCILE_CRON dibaca di config ledger tetapi tidak ada implementasi; migration ledger mengklaim append-only lewat komentar tanpa GRANT atau REVOKE.
- Peran fixture di 2027: dunia deterministik ber-tag v1.0.0 untuk ai-reliability-lab; overlay lab sudah menyediakan fault injection, assertion SLO, dan stack OTel plus Prometheus plus Grafana sebagai alat ukur.
- Kapasitas build dibatasi 12 jam per minggu; membangun M2 di dalam fixture menduplikasi kemampuan overlay lab.

## Options considered

- Opsi 1: implementasi M2 lengkap di fixture (retry, breaker, metrics, reconcile, grants). Biaya sekitar 3-4 hari; tumpang tindih dengan overlay lab; klaim README jadi benar di tag.
- Opsi 2 (dipilih): fixture dipersempit ke correctness money movement; demonstrasi reliability dan observability pindah ke overlay lab; dokumen diamendemen; dua item integritas (reconcile dan grants) dibereskan di tempat karena keduanya klaim correctness dan keamanan, bukan observability.
- Opsi 3: biarkan dokumen apa adanya dan tag v1.0.0 dengan klaim yang tidak cocok kode. Ditolak: bertentangan dengan positioning proof over promises.

## Decision

1. Scope Era 1 pada tag v1.0.0 adalah M0 plus M1 saja: idempotency, account holds dengan TTL dan sweeper, double-entry ledger dengan trigger keseimbangan, compensation orchestration, fee stub, simulasi rail gaya BI-FAST, dan notifikasi. Tidak ada retry, backoff, circuit breaker, atau metrics di fixture.
2. Retry policy, circuit breaker, SLO metrics, Prometheus, dan Grafana hidup di overlay ai-reliability-lab sebagai harness pengukur fixture, bukan tertanam di fixture. Absennya retry di fixture disengaja supaya fault injection lab menghasilkan kegagalan yang bersih dan attributable.
3. RECONCILE_CRON dihapus dari config ledger dan dari compose. Rekonsiliasi periodik keluar dari scope fixture; integritas ledger dijaga trigger keseimbangan per jurnal. Bila nanti dibutuhkan, buka ADR-009.
4. Append-only ledger dibuat nyata: migration `002_append_only_role.sql` menambahkan role aplikasi `ledger_app` dengan grant SELECT dan INSERT saja pada tabel ledger, plus REVOKE UPDATE dan DELETE eksplisit; compose mengarahkan DATABASE_URL ledger-service ke role tersebut; diverifikasi test di WP4.
5. Amandemen dokumen: bullet Era 1 di README menjadi idempotency, compensation, append-only ledger, dan structured log siap SLO, dengan pointer bahwa reliability dan observability dibuktikan eksternal oleh ai-reliability-lab sesuai ADR-008; tabel milestone di ARCHITECTURE menandai M2 sebagai moved to lab overlay (ADR-008); ADR-002 http-first tetap berlaku.
6. Gateway mempertahankan timeout rail dan polling status; tidak menambah retry sebelum tag v1.0.0.

## Consequences

- Positif: satu sumber demonstrasi reliability; fixture kecil dan deterministik; klaim tag v1.0.0 cocok kode; overlay lab mendapat subjek ukur yang nyata.
- Trade-off: fixture berdiri sendiri tidak lagi memamerkan pola resilience SRE; pembaca repo fixture diarahkan ke repo lab; tidak ada cross-check periodik ledger versus account, dimitigasi trigger keseimbangan dan test WP4.
- Rollback atau revisit: bila lab tidak kunjung shipped sampai akhir Q3 2027, evaluasi ulang Opsi 1 dengan scope M2 minimal berupa endpoint metrics saja.

## Verification (acceptance WP2)

- grep -rE "prometheus|opentelemetry|circuit" services/ mengembalikan nol hit di kode fixture setelah amandemen.
- Migration ledger memuat REVOKE UPDATE dan REVOKE DELETE; test WP4 membuktikan role aplikasi menolak update.
- compose dan config ledger tidak lagi memuat RECONCILE_CRON.
- README dan ARCHITECTURE memperbarui klaim Era 1 dan M2; CI docs check lulus.
- ADR ini tercatat di docs/adr/ADR-008-era1-scope-reliability-lab.md lewat PR worktree, bukan edit langsung main.
