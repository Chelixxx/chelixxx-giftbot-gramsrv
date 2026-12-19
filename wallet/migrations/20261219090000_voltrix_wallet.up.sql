-- VOLTRIX (VLTR) internal ledger.
-- Balances are held as integer micro-units (1 VLTR = 1,000,000 units).
-- This does not create a public blockchain token.

CREATE TABLE IF NOT EXISTS public.voltrix_wallets (
    user_id bigint PRIMARY KEY,
    wallet_address text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    status text NOT NULL DEFAULT 'active',
    CONSTRAINT voltrix_wallet_user_positive CHECK (user_id > 0),
    CONSTRAINT voltrix_wallet_address_format CHECK (wallet_address ~ '^vltr_[A-F0-9]{32}$'),
    CONSTRAINT voltrix_wallet_status CHECK (status IN ('active', 'frozen', 'closed'))
);

CREATE TABLE IF NOT EXISTS public.voltrix_balances (
    user_id bigint PRIMARY KEY REFERENCES public.voltrix_wallets(user_id),
    balance_units bigint NOT NULL DEFAULT 0,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT voltrix_balance_nonnegative CHECK (balance_units >= 0)
);

CREATE TABLE IF NOT EXISTS public.voltrix_transfers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    idempotency_key text NOT NULL UNIQUE,
    sender_user_id bigint NOT NULL REFERENCES public.voltrix_wallets(user_id),
    recipient_user_id bigint NOT NULL REFERENCES public.voltrix_wallets(user_id),
    amount_units bigint NOT NULL,
    fee_units bigint NOT NULL DEFAULT 0,
    status text NOT NULL DEFAULT 'completed',
    memo text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT voltrix_transfer_amount_positive CHECK (amount_units > 0),
    CONSTRAINT voltrix_transfer_fee_nonnegative CHECK (fee_units >= 0),
    CONSTRAINT voltrix_transfer_not_self CHECK (sender_user_id <> recipient_user_id),
    CONSTRAINT voltrix_transfer_status CHECK (status IN ('completed', 'reversed'))
);

CREATE INDEX IF NOT EXISTS voltrix_transfers_sender_created_idx
    ON public.voltrix_transfers(sender_user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS voltrix_transfers_recipient_created_idx
    ON public.voltrix_transfers(recipient_user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS public.voltrix_ledger_entries (
    id bigserial PRIMARY KEY,
    transfer_id uuid REFERENCES public.voltrix_transfers(id),
    user_id bigint NOT NULL REFERENCES public.voltrix_wallets(user_id),
    delta_units bigint NOT NULL,
    entry_type text NOT NULL,
    memo text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT voltrix_ledger_entry_type CHECK (entry_type IN ('transfer_in', 'transfer_out', 'issuance', 'reversal', 'fee'))
);

CREATE INDEX IF NOT EXISTS voltrix_ledger_user_created_idx
    ON public.voltrix_ledger_entries(user_id, created_at DESC);

-- Administrative issuance approvals are separate from regular transfers.
CREATE TABLE IF NOT EXISTS public.voltrix_issuance_audit (
    id bigserial PRIMARY KEY,
    admin_user_id bigint NOT NULL,
    recipient_user_id bigint NOT NULL REFERENCES public.voltrix_wallets(user_id),
    amount_units bigint NOT NULL CHECK (amount_units > 0),
    reason text NOT NULL CHECK (length(trim(reason)) BETWEEN 5 AND 500),
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Public-facing receive addresses are aliases only. They are not blockchain addresses.
COMMENT ON COLUMN public.voltrix_wallets.wallet_address IS
'Internal VOLTRA account alias. Not a public-chain address; cannot receive on-chain assets.';
COMMENT ON COLUMN public.voltrix_balances.balance_units IS
'Integer micro-units. Divide by 1000000 for display; do not use floating-point arithmetic.';
