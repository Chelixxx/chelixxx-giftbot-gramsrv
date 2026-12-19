# VLTR internal ledger security review checklist

Before production launch:
- [ ] Add Go domain types using int64 micro-units, avoiding float64 for balances.
- [ ] Add store methods backed by PostgreSQL transactions.
- [ ] Integrate with the pinned gramsrv Router dependency graph using server-authenticated user IDs only.
- [ ] Add authenticated RPC methods and strict request validation.
- [ ] Enforce idempotency key uniqueness and return prior outcome on retry.
- [ ] Lock wallet rows in sorted user-ID order within transfer transaction.
- [ ] Insert paired ledger entries and update both balances in the same transaction.
- [ ] Add audited, role-gated issuance endpoint; never expose issuance to ordinary clients.
- [ ] Rate-limit transfers and apply account freeze/abuse controls.
- [ ] Add integration tests for concurrent sends, retries, insufficient balance, self-send and rollback.
- [ ] Add reconciliation job: wallet balance must equal sum of ledger deltas.
- [ ] Add backups, restore drill, monitoring and audit access controls.
- [ ] Only after security review, connect the Web client UI to the authenticated RPC API.
- [ ] Do not advertise blockchain deposits/withdrawals or a market value until a real public network and custody design exist.

This phase is a prototype and design foundation. No live balances are changed by files in this folder.