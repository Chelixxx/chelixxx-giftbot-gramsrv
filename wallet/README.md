# VOLTRA Wallet — VLTR internal ledger

This folder contains the first-stage internal asset specification and implementation plan for VOLTRIX (VLTR).

## Asset model
- Asset code: VLTR
- Display name: VOLTRIX
- Precision: 6 decimal places
- Custody: custodial internal ledger, tied to authenticated VOLTRA user IDs
- Network label: VOLTRA Internal (not a public blockchain)
- Transfers: internal account-to-account only
- No external deposits, withdrawals, bridges, swaps, staking, or market price promises in this phase.

## Security invariants
1. The authenticated server-side user ID is the only source of sender identity.
2. Clients cannot submit arbitrary sender IDs or mutate balances.
3. Every transfer is atomic and journaled with a unique idempotency key.
4. Amounts are positive integer micro-units; no floating-point balance arithmetic.
5. Lock sender and recipient rows in deterministic order to avoid race conditions.
6. Reject self-transfer, insufficient balance, invalid recipient and overflow.
7. Every balance mutation is represented by paired journal entries whose sum is zero.
8. Administrative issuance is a separately permissioned, audited operation with a reason.
9. Do not equate VLTR to fiat, TON, Stars or other assets unless a separately reviewed conversion facility exists.
10. No private keys or signing secrets are held by this internal ledger.

## API contract (planned)
- `wallet.v1.getBalance`
- `wallet.v1.getTransactions`
- `wallet.v1.getReceiveAddress`
- `wallet.v1.transfer`
- `wallet.v1.getAssetInfo`

All methods require an authenticated VOLTRA account. `transfer` accepts only recipient handle/address, amount in integer micro-units and an idempotency key. It never accepts a sender ID.

## Database
See `migrations/20261219090000_voltrix_wallet.up.sql`.

## UI
See `ui/index.html` for a standalone responsive wallet interface mock. It uses clearly marked local demo data and does not send funds or call a production API.

## Production integration status
This branch is a foundation/specification and UI prototype. It is not yet a production wallet and is not connected to the live VOLTRA database or client. Before deployment, the Go server must implement the RPC/domain/store integration and the Web client must add a wallet route and real authenticated RPC methods.