-- ADR-008: enforce the append-only ledger at the database level.
-- The ledger service connects as ledger_app, which may read and insert but can
-- never update or delete ledger rows. The password is taken from the container
-- environment (PP_DB_PASSWORD) so no secret is stored in this file.
\getenv app_password PP_DB_PASSWORD

CREATE ROLE ledger_app LOGIN PASSWORD :'app_password';

GRANT CONNECT ON DATABASE ledger TO ledger_app;
GRANT USAGE ON SCHEMA public TO ledger_app;
GRANT SELECT, INSERT ON ALL TABLES IN SCHEMA public TO ledger_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO ledger_app;

-- Explicit deny, kept visible so the append-only contract is auditable.
REVOKE UPDATE, DELETE ON ALL TABLES IN SCHEMA public FROM ledger_app;
REVOKE CREATE ON SCHEMA public FROM ledger_app;

ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT ON TABLES TO ledger_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public REVOKE UPDATE, DELETE ON TABLES FROM ledger_app;
