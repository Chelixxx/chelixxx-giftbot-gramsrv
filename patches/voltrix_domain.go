package domain

import (
	"errors"
	"time"
)

var (
	ErrVoltrixAccountInvalid   = errors.New("voltrix: account is invalid")
	ErrVoltrixInsufficient     = errors.New("voltrix: insufficient available balance")
	ErrVoltrixAmountInvalid   = errors.New("voltrix: amount is invalid")
	ErrVoltrixListingNotFound = errors.New("voltrix: listing not found")
	ErrVoltrixIdempotency     = errors.New("voltrix: idempotency key reused with different request")
)

const VoltrixUnitsPerToken int64 = 1_000_000

type VoltrixBalance struct {
	UserID         int64
	Address        string
	BalanceUnits   int64
	HeldUnits      int64
	AvailableUnits int64
}

type VoltrixTransferRequest struct {
	FromUserID    int64
	ToUserID      int64
	AmountUnits   int64
	CommandKey    string
	Memo          string
	CreatedAt     time.Time
}

type VoltrixTransferResult struct {
	TransferID string
	Balance    VoltrixBalance
	Duplicate  bool
}

type VoltrixListingRequest struct {
	SellerUserID  int64
	AmountUnits   int64
	AskStarsMicros int64
	CommandKey    string
	CreatedAt     time.Time
}

type VoltrixListing struct {
	ID             string
	SellerUserID   int64
	AmountUnits    int64
	RemainingUnits int64
	AskStarsMicros int64
	Status         string
	CreatedAt      time.Time
}

type VoltrixMarket struct {
	HourAt                  time.Time
	AverageAskStarsMicros   int64
	ActiveListingCount      int
	TotalListedUnits        int64
	Listings                []VoltrixListing
}
