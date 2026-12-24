package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"telesrv/internal/domain"
)

// SelectVoltmentSponsoredAd is optional: instances without Voltment return no ad.
func (s *ModerationReportStore) SelectVoltmentSponsoredAd(ctx context.Context, placementID int64) (domain.VoltmentSponsoredAd, bool, error) {
	var a domain.VoltmentSponsoredAd
	if s == nil || s.db == nil {
		return a, false, nil
	}
	err := s.db.QueryRow(ctx, `
SELECT a.id::text, a.user_id, a.channel_id, a.username, a.title, a.message
FROM voltment.ad_campaigns a
JOIN public.channels ch ON ch.id = a.channel_id
JOIN voltment.ad_settings cfg ON cfg.singleton AND cfg.enabled
WHERE a.status = 'active' AND a.starts_at <= now() AND a.ends_at > now()
  AND ch.broadcast AND NOT ch.megagroup AND NOT ch.deleted
  AND ch.username = a.username AND ch.title = a.title AND ch.creator_user_id = a.user_id
  AND a.channel_id <> $1
ORDER BY md5(a.id::text || $1::text || current_date::text)
LIMIT 1`, placementID).Scan(&a.ID, &a.UserID, &a.ChannelID, &a.Username, &a.Title, &a.Message)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, false, nil
	}
	return a, err == nil, err
}
