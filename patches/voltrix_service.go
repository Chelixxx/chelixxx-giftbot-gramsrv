package stars

import (
	"context"
	"strings"

	"telesrv/internal/domain"
	"telesrv/internal/store"
)

func WithVoltrixStore(st store.VoltrixStore) Option {
	return func(s *Service) { s.voltrixStore = st }
}

func (s *Service) voltrix() (store.VoltrixStore, error) {
	if s == nil || s.voltrixStore == nil {
		return nil, domain.ErrVoltrixAccountInvalid
	}
	return s.voltrixStore, nil
}

func (s *Service) VoltrixBalance(ctx context.Context, userID int64) (domain.VoltrixBalance, error) {
	st, err := s.voltrix()
	if err != nil { return domain.VoltrixBalance{}, err }
	if userID <= 0 { return domain.VoltrixBalance{}, domain.ErrVoltrixAccountInvalid }
	return st.Balance(ctx, userID)
}

func (s *Service) VoltrixTransfer(ctx context.Context, req domain.VoltrixTransferRequest) (domain.VoltrixTransferResult, error) {
	st, err := s.voltrix()
	if err != nil { return domain.VoltrixTransferResult{}, err }
	req.Memo = strings.TrimSpace(req.Memo)
	if req.FromUserID <= 0 || req.ToUserID <= 0 || req.FromUserID == req.ToUserID ||
		req.AmountUnits <= 0 || strings.TrimSpace(req.CommandKey) == "" {
		return domain.VoltrixTransferResult{}, domain.ErrVoltrixAmountInvalid
	}
	return st.Transfer(ctx, req)
}

func (s *Service) VoltrixCreateListing(ctx context.Context, req domain.VoltrixListingRequest) (domain.VoltrixListing, error) {
	st, err := s.voltrix()
	if err != nil { return domain.VoltrixListing{}, err }
	if req.SellerUserID <= 0 || req.AmountUnits <= 0 || req.AskStarsMicros <= 0 ||
		strings.TrimSpace(req.CommandKey) == "" {
		return domain.VoltrixListing{}, domain.ErrVoltrixAmountInvalid
	}
	return st.CreateListing(ctx, req)
}

func (s *Service) VoltrixCancelListing(ctx context.Context, userID int64, listingID string) (domain.VoltrixListing, error) {
	st, err := s.voltrix()
	if err != nil { return domain.VoltrixListing{}, err }
	if userID <= 0 || strings.TrimSpace(listingID) == "" {
		return domain.VoltrixListing{}, domain.ErrVoltrixListingNotFound
	}
	return st.CancelListing(ctx, userID, listingID)
}

func (s *Service) VoltrixMarket(ctx context.Context) (domain.VoltrixMarket, error) {
	st, err := s.voltrix()
	if err != nil { return domain.VoltrixMarket{}, err }
	return st.Market(ctx, s.now())
}
