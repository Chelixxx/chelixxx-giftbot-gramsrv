CREATE TABLE public.voltra_referral_codes (
    user_id bigint PRIMARY KEY,
    code text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT voltra_referral_codes_user_positive CHECK (user_id > 0),
    CONSTRAINT voltra_referral_codes_format CHECK (code ~ '^[A-F0-9]{10}$')
);

CREATE TABLE public.voltra_referral_claims (
    referred_user_id bigint PRIMARY KEY,
    referrer_user_id bigint NOT NULL,
    referral_code text NOT NULL,
    reward_stars bigint NOT NULL DEFAULT 10000,
    claimed_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT voltra_referral_claims_referred_positive CHECK (referred_user_id > 0),
    CONSTRAINT voltra_referral_claims_referrer_positive CHECK (referrer_user_id > 0),
    CONSTRAINT voltra_referral_claims_not_self CHECK (referred_user_id <> referrer_user_id),
    CONSTRAINT voltra_referral_claims_reward CHECK (reward_stars = 10000)
);

CREATE INDEX voltra_referral_claims_referrer_idx
    ON public.voltra_referral_claims(referrer_user_id, claimed_at DESC);
