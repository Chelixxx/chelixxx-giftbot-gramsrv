package postgres

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"telesrv/internal/domain"
)

const voltraReferralReward int64 = 10000

func (s *StarsStore) EnsureVoltraReferralCode(ctx context.Context, userID int64) (string, error) {
	if userID <= 0 {
		return "", domain.ErrVoltraReferralInvalid
	}
	var existing string
	err := s.db.QueryRow(ctx, `SELECT code FROM public.voltra_referral_codes WHERE user_id=$1`, userID).Scan(&existing)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("read VOLTRA referral code: %w", err)
	}
	var raw [5]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("generate VOLTRA referral code: %w", err)
	}
	code := strings.ToUpper(hex.EncodeToString(raw[:]))
	_, err = s.db.Exec(ctx, `
INSERT INTO public.voltra_referral_codes(user_id, code)
VALUES($1, $2)
ON CONFLICT(user_id) DO NOTHING`, userID, code)
	if err != nil {
		return "", fmt.Errorf("create VOLTRA referral code: %w", err)
	}
	if err := s.db.QueryRow(ctx, `SELECT code FROM public.voltra_referral_codes WHERE user_id=$1`, userID).Scan(&existing); err != nil {
		return "", fmt.Errorf("read created VOLTRA referral code: %w", err)
	}
	return existing, nil
}

func (s *StarsStore) ClaimVoltraReferral(ctx context.Context, referredUserID int64, rawCode string, date int) (domain.StarsBalance, error) {
	code := strings.ToUpper(strings.TrimSpace(rawCode))
	if referredUserID <= 0 || len(code) != 10 || date <= 0 {
		return domain.StarsBalance{}, domain.ErrVoltraReferralInvalid
	}
	for _, ch := range code {
		if !((ch >= 'A' && ch <= 'F') || (ch >= '0' && ch <= '9')) {
			return domain.StarsBalance{}, domain.ErrVoltraReferralInvalid
		}
	}

	out := domain.StarsBalance{}
	err := withTx(ctx, s.db, "claim VOLTRA referral", func(tx pgx.Tx) error {
		var referrerUserID int64
		if err := tx.QueryRow(ctx, `
SELECT user_id FROM public.voltra_referral_codes WHERE code=$1 FOR UPDATE`, code).Scan(&referrerUserID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.ErrVoltraReferralInvalid
			}
			return fmt.Errorf("resolve VOLTRA referral code: %w", err)
		}
		if referrerUserID == referredUserID {
			return domain.ErrVoltraReferralSelf
		}

		tag, err := tx.Exec(ctx, `
INSERT INTO public.voltra_referral_claims(referred_user_id, referrer_user_id, referral_code, reward_stars)
VALUES($1, $2, $3, $4)
ON CONFLICT(referred_user_id) DO NOTHING`, referredUserID, referrerUserID, code, voltraReferralReward)
		if err != nil {
			return fmt.Errorf("record VOLTRA referral: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrVoltraReferralAlreadyClaimed
		}

		if err := tx.QueryRow(ctx, `
INSERT INTO stars_balances(user_id, balance, updated_at)
VALUES($1, $2, now())
ON CONFLICT(user_id) DO UPDATE
SET balance=stars_balances.balance + EXCLUDED.balance, updated_at=now()
RETURNING balance, granted`, referrerUserID, voltraReferralReward).Scan(&out.Balance, &out.Granted); err != nil {
			return fmt.Errorf("credit VOLTRA referral reward: %w", err)
		}
		out.UserID = referrerUserID
		return insertStarsTxn(ctx, tx, referrerUserID, voltraReferralReward, domain.StarsReasonTopup,
			domain.Peer{Type: domain.PeerTypeUser, ID: referredUserID}, date, "VOLTRA referral", "Награда за подтверждённую регистрацию приглашённого")
	})
	if err != nil {
		return domain.StarsBalance{}, err
	}
	return out, nil
}

func (s *StarsStore) VoltraReferralStats(ctx context.Context, userID int64) (string, int64, int64, error) {
	if userID <= 0 {
		return "", 0, 0, domain.ErrVoltraReferralInvalid
	}
	code, err := s.EnsureVoltraReferralCode(ctx, userID)
	if err != nil {
		return "", 0, 0, err
	}
	var count, total int64
	if err := s.db.QueryRow(ctx, `
SELECT count(*), COALESCE(sum(reward_stars), 0)
FROM public.voltra_referral_claims WHERE referrer_user_id=$1`, userID).Scan(&count, &total); err != nil {
		return "", 0, 0, fmt.Errorf("read VOLTRA referral stats: %w", err)
	}
	return code, count, total, nil
}
