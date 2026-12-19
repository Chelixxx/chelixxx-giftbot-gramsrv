-- VOLTRIX (VLTR) is a VOLTRA-internal ledger, not a public-chain token.
CREATE TABLE IF NOT EXISTS public.voltrix_wallets (
    user_id bigint PRIMARY KEY,
    wallet_address text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','frozen','closed')),
    CONSTRAINT voltrix_wallet_user_positive CHECK (user_id > 0),
    CONSTRAINT voltrix_wallet_address_format CHECK (wallet_address ~ '^vltr_[A-F0-9]{32}$')
);
CREATE TABLE IF NOT EXISTS public.voltrix_balances (
    user_id bigint PRIMARY KEY REFERENCES public.voltrix_wallets(user_id) ON DELETE RESTRICT,
    balance_units bigint NOT NULL DEFAULT 0 CHECK (balance_units >= 0),
    held_units bigint NOT NULL DEFAULT 0 CHECK (held_units >= 0 AND held_units <= balance_units),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS public.voltrix_transfers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    idempotency_key text NOT NULL UNIQUE,
    sender_user_id bigint NOT NULL REFERENCES public.voltrix_wallets(user_id),
    recipient_user_id bigint NOT NULL REFERENCES public.voltrix_wallets(user_id),
    amount_units bigint NOT NULL CHECK (amount_units > 0),
    memo text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT voltrix_transfer_not_self CHECK (sender_user_id <> recipient_user_id)
);
CREATE INDEX IF NOT EXISTS voltrix_transfers_sender_created_idx ON public.voltrix_transfers(sender_user_id,created_at DESC);
CREATE INDEX IF NOT EXISTS voltrix_transfers_recipient_created_idx ON public.voltrix_transfers(recipient_user_id,created_at DESC);
CREATE TABLE IF NOT EXISTS public.voltrix_ledger_entries (
    id bigserial PRIMARY KEY,
    transfer_id uuid REFERENCES public.voltrix_transfers(id) ON DELETE RESTRICT,
    user_id bigint NOT NULL REFERENCES public.voltrix_wallets(user_id) ON DELETE RESTRICT,
    delta_units bigint NOT NULL CHECK (delta_units <> 0),
    entry_type text NOT NULL CHECK (entry_type IN ('transfer_in','transfer_out','issuance','reversal')),
    memo text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS voltrix_ledger_user_created_idx ON public.voltrix_ledger_entries(user_id,created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS voltrix_ledger_single_issuance_idx ON public.voltrix_ledger_entries(user_id) WHERE entry_type='issuance';

-- Existing eligible VOLTRA accounts receive exactly one welcome VLTR in this migration.
INSERT INTO public.voltrix_wallets(user_id,wallet_address)
SELECT id,'vltr_' || upper(replace(gen_random_uuid()::text,'-',''))
FROM public.users WHERE id>0 AND NOT is_bot AND deleted_at IS NULL AND id<>777000
ON CONFLICT(user_id) DO NOTHING;
INSERT INTO public.voltrix_balances(user_id,balance_units,held_units)
SELECT user_id,1000000,0 FROM public.voltrix_wallets
ON CONFLICT(user_id) DO NOTHING;
INSERT INTO public.voltrix_ledger_entries(user_id,delta_units,entry_type,memo)
SELECT b.user_id,1000000,'issuance','VOLTRA welcome grant'
FROM public.voltrix_balances b
WHERE NOT EXISTS (
    SELECT 1 FROM public.voltrix_ledger_entries e
    WHERE e.user_id=b.user_id AND e.entry_type='issuance'
);
