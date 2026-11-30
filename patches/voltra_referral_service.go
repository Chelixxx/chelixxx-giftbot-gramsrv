package stars

import (
	"context"
	"fmt"

	"telesrv/internal/domain"
)

type voltraReferralStore interface {
	ClaimVoltraReferral(context.Context, int64, string, int) (domain.StarsBalance, error)
	VoltraReferralStats(context.Context, int64) (string, int64, int64, error)
}

func (s *Service) VoltraReferralStats(ctx context.Context, userID int64) (string, int64, int64, error) {
	store, ok := s.store.(voltraReferralStore)
	if !ok {
		return "", 0, 0, domain.ErrVoltraReferralUnavailable
	}
	code, count, total, err := store.VoltraReferralStats(ctx, userID)
	if err != nil {
		return "", 0, 0, fmt.Errorf("%w: %v", domain.ErrVoltraReferralUnavailable, err)
	}
	return code, count, total, nil
}

func (s *Service) ClaimVoltraReferral(ctx context.Context, userID int64, code string) (domain.StarsBalance, error) {
	store, ok := s.store.(voltraReferralStore)
	if !ok {
		return domain.StarsBalance{}, domain.ErrVoltraReferralUnavailable
	}
	return store.ClaimVoltraReferral(ctx, userID, code, int(s.now().Unix()))
}
