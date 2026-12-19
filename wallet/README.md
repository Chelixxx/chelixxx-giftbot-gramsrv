# VOLTRA Wallet — VLTR internal ledger

This folder contains the first-stage internal asset specification and UI prototype for VOLTRIX (VLTR).

## Asset model
- Asset code: VLTR; display name: VOLTRIX; precision: 6 decimals.
- Custodial internal ledger tied to authenticated VOLTRA user IDs.
- Network label: VOLTRA Internal (not a public blockchain).
- No Gram balance migration, external deposits, withdrawals, bridges, swaps, staking, cash-out or public-chain token in this phase.
- Planned welcome distribution: exactly 1 VLTR per eligible VOLTRA user, once only. The production issuance job must use a unique idempotency key per user and write an audit/ledger entry; reruns must not issue a second unit.

## Marketplace and hourly average
- Sellers create offers by choosing the amount of VLTR and their own asking price in Telegram Stars per 1 VLTR.
- Offers reserve/lock the listed VLTR so it cannot be transferred or listed twice.
- The displayed hourly average is calculated from active offers only, using a quantity-weighted mean of remaining listed VLTR. If all offers have one VLTR, this is the arithmetic mean: 15, 20 and 12 Stars => 15.666667 Stars/VLTR (display 15.67).
- A server worker must recalculate and store one snapshot every hour in `voltrix_market_price_hourly`; the UI should show the snapshot timestamp and number of active offers. If there are no active offers, show “not enough offers” rather than zero as a market price.
- This is an average asking price, not a completed-sale price, price guarantee or investment valuation. It can change when users edit/cancel offers.
- Purchase settlement must be server-authoritative: only finalize a trade after the supported Telegram payment confirmation is verified. Do not promise peer-to-peer Stars payout or cash-out until platform rules and an approved payout flow are implemented.

## Security invariants
1. Authenticated server-side user ID is the only source of seller/buyer identity.
2. Clients cannot mutate balances, listings, escrow or trade status directly.
3. Listing creation atomically reserves available VLTR; cancellation releases only unfilled units.
4. Purchases and transfers are atomic, journaled and idempotent.
5. Amounts are positive integer micro-units; no floating-point balance arithmetic.
6. Reject self-purchase, insufficient available balance, invalid recipient and overflow.
7. Every balance mutation is represented by ledger entries.
8. Administrative issuance is separately permissioned and audited.
9. Never equate VLTR to fiat, TON or Stars. Stars are only the seller's chosen listing denomination.
10. No private keys or signing secrets are held by this internal ledger.

## API contract (planned)
- `wallet.v1.getBalance`
- `wallet.v1.getTransactions`
- `wallet.v1.getReceiveAddress`
- `wallet.v1.transfer`
- `wallet.v1.getAssetInfo`
- `market.v1.createListing`, `market.v1.cancelListing`, `market.v1.listOffers`, `market.v1.getHourlyAverage`

All methods require authenticated VOLTRA account context. Never accept a client-supplied seller ID.

## Database and UI
- Ledger schema: `migrations/20261219090000_voltrix_wallet.up.sql`
- Marketplace and hourly snapshot schema: `migrations/20261219100000_voltrix_market.up.sql`
- Standalone prototype: `ui/index.html`; Android preview bundles the local UI.

## Production integration status
This branch is a foundation/specification and UI prototype. It is not yet a production wallet and is not connected to the live VOLTRA database/client. The Go server still needs the wallet and marketplace RPC/domain/store integration, idempotent welcome issuance, a trusted hourly worker, and a reviewed Telegram payment settlement path. The APK is a local preview shell, not a live connected wallet.
