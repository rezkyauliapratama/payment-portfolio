-- migrations/002_seeding_bank_accounts.sql
-- Seed mock bank accounts for testing

-- ============================================================
-- SEED: Bank Accounts
-- Purpose: Create test accounts for various Indonesian banks
-- ============================================================

-- BRI Accounts
INSERT INTO accounts (
    id, bank_code, account_number, account_name, account_type,
    balance, currency, status, is_active, is_blocked, created_at, updated_at
) VALUES
(
    'ba110000-0000-4000-8000-000000000001'::uuid,
    'BRINIDJA',  -- Bank BRI
    '1234567890',
    'John Doe',
    'savings',
    50000000.00,  -- IDR 50 juta
    'IDR',
    'active',
    true,
    false,
    NOW(),
    NOW()
),
(
    'ba110000-0000-4000-8000-000000000002'::uuid,
    'BRINIDJA',
    '1111222233',
    'Andi Wijaya',
    'checking',
    120000000.00,  -- IDR 120 juta
    'IDR',
    'active',
    true,
    false,
    NOW(),
    NOW()
);

-- Mandiri Accounts
INSERT INTO accounts (
    id, bank_code, account_number, account_name, account_type,
    balance, currency, status, is_active, is_blocked, created_at, updated_at
) VALUES
(
    'ba110000-0000-4000-8000-000000000003'::uuid,
    'BMRIIDJA',  -- Bank Mandiri
    '0987654321',
    'Jane Smith',
    'savings',
    75000000.00,  -- IDR 75 juta
    'IDR',
    'active',
    true,
    false,
    NOW(),
    NOW()
),
(
    'ba110000-0000-4000-8000-000000000004'::uuid,
    'BMRIIDJA',
    '5555666677',
    'Budi Santoso',
    'current',
    250000000.00,  -- IDR 250 juta
    'IDR',
    'active',
    true,
    false,
    NOW(),
    NOW()
);

-- BCA Accounts
INSERT INTO accounts (
    id, bank_code, account_number, account_name, account_type,
    balance, currency, status, is_active, is_blocked, created_at, updated_at
) VALUES
(
    'ba110000-0000-4000-8000-000000000005'::uuid,
    'CENAIDJA',  -- Bank BCA
    '1122334455',
    'Alice Johnson',
    'savings',
    100000000.00,  -- IDR 100 juta
    'IDR',
    'active',
    true,
    false,
    NOW(),
    NOW()
),
(
    'ba110000-0000-4000-8000-000000000006'::uuid,
    'CENAIDJA',
    '9988776655',
    'PT Sukses Jaya',
    'current',
    500000000.00,  -- IDR 500 juta (corporate)
    'IDR',
    'active',
    true,
    false,
    NOW(),
    NOW()
);

-- BNI Accounts
INSERT INTO accounts (
    id, bank_code, account_number, account_name, account_type,
    balance, currency, status, is_active, is_blocked, created_at, updated_at
) VALUES
(
    'ba110000-0000-4000-8000-000000000007'::uuid,
    'BNINIDJA',  -- Bank BNI
    '6677889900',
    'Bob Brown',
    'savings',
    30000000.00,  -- IDR 30 juta
    'IDR',
    'active',
    true,
    false,
    NOW(),
    NOW()
),
(
    'ba110000-0000-4000-8000-000000000008'::uuid,
    'BNINIDJA',
    '4444333322',
    'Charlie Davis',
    'checking',
    85000000.00,  -- IDR 85 juta
    'IDR',
    'active',
    true,
    false,
    NOW(),
    NOW()
);

-- Bank Sinarmas Accounts
INSERT INTO accounts (
    id, bank_code, account_number, account_name, account_type,
    balance, currency, status, is_active, is_blocked, created_at, updated_at
) VALUES
(
    'ba110000-0000-4000-8000-000000000009'::uuid,
    'SNIAIDJA',  -- Bank Sinarmas
    '7777888899',
    'Rezky Aulia Pratama',
    'savings',
    150000000.00,  -- IDR 150 juta
    'IDR',
    'active',
    true,
    false,
    NOW(),
    NOW()
),
(
    'ba110000-0000-4000-8000-000000000010'::uuid,
    'SNIAIDJA',
    '2222111100',
    'PT Teknologi Indonesia',
    'current',
    1000000000.00,  -- IDR 1 miliar (corporate)
    'IDR',
    'active',
    true,
    false,
    NOW(),
    NOW()
);

-- BankDinar Accounts (smaller bank)
INSERT INTO accounts (
    id, bank_code, account_number, account_name, account_type,
    balance, currency, status, is_active, is_blocked, created_at, updated_at
) VALUES
(
    'ba110000-0000-4000-8000-000000000011'::uuid,
    'BDINIDJA',  -- Bank Dinar
    '9876543210',
    'David Lee',
    'savings',
    25000000.00,  -- IDR 25 juta
    'IDR',
    'active',
    true,
    false,
    NOW(),
    NOW()
);

-- Test accounts with special statuses
INSERT INTO accounts (
    id, bank_code, account_number, account_name, account_type,
    balance, currency, status, is_active, is_blocked, created_at, updated_at
) VALUES
-- Blocked account for testing
(
    'ba110000-0000-4000-8000-000000000012'::uuid,
    'BRINIDJA',
    '9999888877',
    'Blocked Account Test',
    'savings',
    10000000.00,
    'IDR',
    'blocked',
    false,
    true,
    NOW(),
    NOW()
),
-- Low balance account for testing insufficient funds
(
    'ba110000-0000-4000-8000-000000000013'::uuid,
    'BMRIIDJA',
    '1111000099',
    'Low Balance Test',
    'savings',
    1000.00,  -- IDR 1000 only
    'IDR',
    'active',
    true,
    false,
    NOW(),
    NOW()
),
-- Closed account for testing
(
    'ba110000-0000-4000-8000-000000000014'::uuid,
    'CENAIDJA',
    '0000111122',
    'Closed Account Test',
    'savings',
    0.00,
    'IDR',
    'closed',
    false,
    false,
    NOW(),
    NOW()
);

-- ============================================================
-- SAMPLE TRANSACTION DATA (optional)
-- ============================================================
INSERT INTO transactions (
    transaction_id, reference_id, idempotency_key,
    source_bank_code, source_account_number,
    dest_bank_code, dest_account_number,
    amount, currency, fee, description,
    status, response_code, response_msg,
    created_at, updated_at, completed_at
) VALUES 
-- Completed transaction
(
    'RAIL-SEED-0001',
    'REF-SEED-0005',
    'IDEM-SEED-0009',
    'CENAIDJA',
    '1122334455',
    'BDINIDJA',
    '9876543210',
    5000000.00,  -- IDR 5 juta
    'IDR',
    2500.00,
    'Transfer untuk pembayaran invoice #INV-001',
    'COMPLETED',
    '00',
    'Transaction successful',
    NOW() - INTERVAL '5 hours',
    NOW() - INTERVAL '5 hours',
    NOW() - INTERVAL '4 hours 59 minutes'
),
-- Another completed transaction
(
    'RAIL-SEED-0002',
    'REF-SEED-0006',
    'IDEM-SEED-0010',
    'BMRIIDJA',
    '5555666677',
    'SNIAIDJA',
    '7777888899',
    10000000.00,  -- IDR 10 juta
    'IDR',
    10000.00,
    'Transfer gaji karyawan bulan Februari 2026',
    'COMPLETED',
    '00',
    'Transaction successful',
    NOW() - INTERVAL '2 hours',
    NOW() - INTERVAL '2 hours',
    NOW() - INTERVAL '1 hour 58 minutes'
),
-- Pending transaction
(
    'RAIL-SEED-0003',
    'REF-SEED-0007',
    'IDEM-SEED-0011',
    'SNIAIDJA',
    '7777888899',
    'CENAIDJA',
    '1122334455',
    2500000.00,  -- IDR 2.5 juta
    'IDR',
    2500.00,
    'Transfer untuk testing',
    'PENDING',
    '00',
    'Transaction initiated',
    NOW() - INTERVAL '10 minutes',
    NOW() - INTERVAL '10 minutes',
    NULL
),
-- Failed transaction (insufficient funds)
(
    'RAIL-SEED-0004',
    'REF-SEED-0008',
    'IDEM-SEED-0012',
    'BMRIIDJA',
    '1111000099',  -- Low balance account
    'BRINIDJA',
    '1234567890',
    50000000.00,  -- IDR 50 juta (too much)
    'IDR',
    25000.00,
    'Transfer gagal - saldo tidak cukup',
    'FAILED',
    '42',
    'Insufficient funds',
    NOW() - INTERVAL '1 hour',
    NOW() - INTERVAL '1 hour',
    NOW() - INTERVAL '59 minutes'
),
-- Gateway-originated rail fault (WP1): source fixture bank CENAIDJA, rail
-- system error; the gateway seed references this id as its compensated path.
(
    'RAIL-SEED-0005',
    'REF-SEED-0009',
    'IDEM-SEED-0013',
    'CENAIDJA',
    '1122334455',
    'SNIAIDJA',
    '7777888899',
    12000000.00,
    'IDR',
    2500.00,
    'Transfer gagal - rail system error (seeded fault)',
    'FAILED',
    '50',
    'System error',
    NOW() - INTERVAL '30 minutes',
    NOW() - INTERVAL '30 minutes',
    NOW() - INTERVAL '29 minutes'
);

-- ============================================================
-- VERIFICATION QUERIES
-- ============================================================
DO $$
DECLARE
    account_count INT;
    transaction_count INT;
    total_balance DECIMAL;
BEGIN
    SELECT COUNT(*) INTO account_count FROM accounts;
    SELECT COUNT(*) INTO transaction_count FROM transactions;
    SELECT SUM(balance) INTO total_balance FROM accounts WHERE is_active = true;
    
    RAISE NOTICE '========================================';
    RAISE NOTICE 'Migration 002_seeding_bank_accounts.sql completed successfully';
    RAISE NOTICE '========================================';
    RAISE NOTICE 'Total accounts created: %', account_count;
    RAISE NOTICE 'Total transactions created: %', transaction_count;
    RAISE NOTICE 'Total active balance: IDR %', total_balance;
    RAISE NOTICE '========================================';
END $$;
