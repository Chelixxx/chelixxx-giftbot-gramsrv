-- VOLTRIX internal marketplace: listings are offers, not guaranteed trades.
CREATE TABLE IF NOT EXISTS public.voltrix_market_listings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    seller_user_id bigint NOT NULL REFERENCES public.voltrix_wallets(user_id),
    amount_units bigint NOT NULL CHECK (amount_units > 0),
    remaining_units bigint NOT NULL CHECK (remaining_units >= 0 AND remaining_units <= amount_units),
    ask_stars_per_vltr numeric(20,6) NOT NULL CHECK (ask_stars_per_vltr > 0),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','filled','cancelled','paused')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS voltrix_market_active_idx
    ON public.voltrix_market_listings(status, created_at)
    WHERE status = 'active';

-- Hourly snapshot: weighted mean of active asking prices by remaining VLTR quantity.
-- Example: three one-VLTR offers at 15, 20 and 12 Stars => 15.666667 Stars/VLTR.
CREATE TABLE IF NOT EXISTS public.voltrix_market_price_hourly (
    hour_at timestamptz PRIMARY KEY,
    average_ask_stars_per_vltr numeric(20,6) NOT NULL CHECK (average_ask_stars_per_vltr >= 0),
    active_listing_count integer NOT NULL CHECK (active_listing_count >= 0),
    total_listed_units bigint NOT NULL CHECK (total_listed_units >= 0),
    calculated_at timestamptz NOT NULL DEFAULT now()
);
