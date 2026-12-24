package moderation

import (
	"context"

	"telesrv/internal/domain"
)

func (s *Service) SelectVoltmentSponsoredAd(ctx context.Context, placementID int64) (domain.VoltmentSponsoredAd, bool, error) {
	if s == nil || s.registry == nil {
		return domain.VoltmentSponsoredAd{}, false, nil
	}
	store, ok := s.registry.(interface {
		SelectVoltmentSponsoredAd(context.Context, int64) (domain.VoltmentSponsoredAd, bool, error)
	})
	if !ok {
		return domain.VoltmentSponsoredAd{}, false, nil
	}
	return store.SelectVoltmentSponsoredAd(ctx, placementID)
}

func (s *Service) RegisterVoltmentSponsoredImpression(ctx context.Context, impression domain.SponsoredMessageImpression) (domain.SponsoredMessageImpression, bool, error) {
	if s == nil || s.registry == nil {
		return domain.SponsoredMessageImpression{}, false, domain.ErrModerationEvidenceNotFound
	}
	return s.registry.CreateSponsoredMessageImpression(ctx, impression)
}
