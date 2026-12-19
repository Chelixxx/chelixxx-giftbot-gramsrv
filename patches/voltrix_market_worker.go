package main

import (
	"context"
	"time"

	"go.uber.org/zap"

	"telesrv/internal/store/postgres"
)

// runVoltrixMarketSnapshotWorker writes one weighted-ask snapshot per hour.
// The wallet API reads the stored hour snapshot; it never calculates a trade
// price or treats an asking price as a completed-sale valuation.
func runVoltrixMarketSnapshotWorker(ctx context.Context, market *postgres.VoltrixStore, logger *zap.Logger) {
	refresh := func() {
		if _, err := market.Market(ctx, time.Now()); err != nil && logger != nil {
			logger.Warn("VOLTRIX hourly market snapshot failed", zap.Error(err))
		}
	}
	go func() {
		next := time.Now().Truncate(time.Hour).Add(time.Hour)
		timer := time.NewTimer(time.Until(next))
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
				refresh()
				next = time.Now().Truncate(time.Hour).Add(time.Hour)
				timer.Reset(time.Until(next))
			}
		}
	}()
}
