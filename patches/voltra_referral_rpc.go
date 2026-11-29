package rpc

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/iamxvbaba/td/tg"
	"github.com/iamxvbaba/td/tgerr"

	"telesrv/internal/domain"
)

type voltraReferralService interface {
	VoltraReferralStats(ctx context.Context, userID int64) (string, int64, int64, error)
	ClaimVoltraReferral(ctx context.Context, userID int64, code string) (domain.StarsBalance, error)
}

// tryHandleVoltraReferral turns referral commands sent to Saved Messages into
// normal outgoing Saved Messages replies. It only operates for an authenticated
// account and never trusts a user ID supplied by the client.
func (r *Router) tryHandleVoltraReferral(ctx context.Context, req *tg.MessagesSendMessageRequest) (bool, error) {
	if req == nil {
		return false, nil
	}
	fields := strings.Fields(strings.TrimSpace(req.Message))
	if len(fields) == 0 {
		return false, nil
	}
	command := strings.ToLower(strings.SplitN(fields[0], "@", 2)[0])
	if command != "/referral" && command != "/referral_claim" {
		return false, nil
	}
	userID, _, err := r.currentUserID(ctx)
	if err != nil || userID <= 0 {
		return true, tgerr.New(401, "AUTH_KEY_UNREGISTERED")
	}
	peer, ok := r.domainPeerFromInputPeer(userID, req.Peer)
	if !ok || peer.Type != domain.PeerTypeUser || peer.ID != userID {
		return false, nil
	}
	svc, ok := r.deps.Stars.(voltraReferralService)
	if !ok || svc == nil {
		return true, tgerr.New(503, "REFERRAL_SERVICE_UNAVAILABLE")
	}

	switch command {
	case "/referral":
		if len(fields) != 1 {
			return true, tgerr.New(400, "REFERRAL_COMMAND_INVALID")
		}
		code, count, total, err := svc.VoltraReferralStats(ctx, userID)
		if err != nil {
			return true, tgerr.New(503, "REFERRAL_SERVICE_UNAVAILABLE")
		}
		req.Message = "🎁 VOLTRA — реферальная программа\n\nТвоя ссылка: https://voltra-site.layero.dev/?ref=" + code +
			"\nКод приглашения: " + code +
			"\n\nПодтверждённых приглашений: " + strconv.FormatInt(count, 10) +
			"\nПолучено звёзд: " + strconv.FormatInt(total, 10) +
			" ⭐\n\nПосле регистрации приглашённый должен отправить в Избранное:\n/referral_claim " + code +
			"\nЗа одного подтверждённого приглашённого начисляется 10 000 ⭐."
		return false, nil
	case "/referral_claim":
		if len(fields) != 2 {
			return true, tgerr.New(400, "REFERRAL_CODE_INVALID")
		}
		_, err := svc.ClaimVoltraReferral(ctx, userID, fields[1])
		switch {
		case err == nil:
			req.Message = "✅ Приглашение подтверждено! Владелец ссылки получит 10 000 ⭐."
			return false, nil
		case errors.Is(err, domain.ErrVoltraReferralInvalid):
			return true, tgerr.New(400, "REFERRAL_CODE_INVALID")
		case errors.Is(err, domain.ErrVoltraReferralSelf):
			return true, tgerr.New(400, "REFERRAL_SELF_NOT_ALLOWED")
		case errors.Is(err, domain.ErrVoltraReferralAlreadyClaimed):
			return true, tgerr.New(400, "REFERRAL_ALREADY_CLAIMED")
		default:
			return true, tgerr.New(503, "REFERRAL_SERVICE_UNAVAILABLE")
		}
	}
	return false, nil
}
