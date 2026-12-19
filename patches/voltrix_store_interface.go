package store

import (
	"context"
	"time"

	"telesrv/internal/domain"
)

// VoltrixStore persists the VOLTRA-internal VLTR ledger and user asking-price market.
// It is deliberately separate from TON and Stars balances.
type VoltrixStore interface {
	Balance(context.Context, int64) (domain.VoltrixBalance, error)
	Transfer(context.Context, domain.VoltrixTransferRequest) (domain.VoltrixTransferResult, error)
	CreateListing(context.Context, domain.VoltrixListingRequest) (domain.VoltrixListing, error)
	CancelListing(context.Context, int64, string) (domain.VoltrixListing, error)
	Market(context.Context, time.Time) (domain.VoltrixMarket, error)
}
