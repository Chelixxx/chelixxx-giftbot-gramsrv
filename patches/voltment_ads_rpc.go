package rpc

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/iamxvbaba/td/tg"

	"telesrv/internal/domain"
)

var voltmentAdUsername = regexp.MustCompile(`^[A-Za-z0-9_]{3,32}$`)

type voltmentSponsoredService interface {
	SelectVoltmentSponsoredAd(context.Context, int64) (domain.VoltmentSponsoredAd, bool, error)
	RegisterVoltmentSponsoredImpression(context.Context, domain.SponsoredMessageImpression) (domain.SponsoredMessageImpression, bool, error)
}

func (r *Router) voltmentSponsoredMessages(ctx context.Context, req *tg.MessagesGetSponsoredMessagesRequest) (tg.MessagesSponsoredMessagesClass, error) {
	empty := &tg.MessagesSponsoredMessagesEmpty{}
	userID, authorized, err := r.currentUserID(ctx)
	if err != nil {
		return nil, internalErr()
	}
	if !authorized || userID <= 0 || req == nil || req.MsgID != 0 || r.deps.Users == nil || r.deps.Channels == nil {
		return empty, nil
	}
	service, ok := r.deps.Moderation.(voltmentSponsoredService)
	if !ok {
		return empty, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 750*time.Millisecond)
	defer cancel()
	peer, err := r.checkedDomainPeerFromInputPeer(ctx, userID, req.Peer)
	if err != nil || peer.Type != domain.PeerTypeChannel {
		return empty, nil
	}
	view, err := r.deps.Channels.ResolveChannel(ctx, userID, peer.ID)
	if err != nil || view.Forbidden || view.Channel.Deleted || !view.Channel.Broadcast ||
		view.Channel.Megagroup || view.Channel.Username == "" || view.Channel.RestrictedSponsored {
		return empty, nil
	}
	now := r.clock.Now().UTC()
	u, found, err := r.deps.Users.ByID(ctx, userID, userID)
	if err != nil || !found || u.Deleted || u.Bot || u.PremiumActiveAt(now.Unix()) {
		return empty, nil
	}
	ad, found, err := service.SelectVoltmentSponsoredAd(ctx, peer.ID)
	if err != nil || !found || ad.UserID == userID || ad.ChannelID == peer.ID ||
		!voltmentAdUsername.MatchString(ad.Username) || utf8.RuneCountInString(ad.Message) < 1 ||
		utf8.RuneCountInString(ad.Message) > 160 || ad.Title == "" {
		return empty, nil
	}
	target, err := r.deps.Channels.ResolveChannel(ctx, userID, ad.ChannelID)
	if err != nil || target.Forbidden || target.Channel.Deleted || target.Channel.Fake || target.Channel.Scam ||
		!target.Channel.Broadcast || target.Channel.Megagroup || target.Channel.Username != ad.Username ||
		target.Channel.Title != ad.Title || target.Channel.CreatorUserID != ad.UserID {
		return empty, nil
	}
	// The deep link is resolved by the current VOLTRA client, not by an external site.
	link := "tg://resolve?domain=" + ad.Username
	// Stable daily IDs keep requests idempotent and let users report the same ad.
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	id := sha256.Sum256([]byte(fmt.Sprintf("voltment-ad:%s:%d:%d:%s", ad.ID, userID, peer.ID, day.Format("2006-01-02"))))
	evidence, err := json.Marshal(map[string]string{"campaign_id": ad.ID, "title": ad.Title, "message": ad.Message, "url": link})
	if err != nil {
		return empty, nil
	}
	impression, err := domain.NewSponsoredMessageImpression(userID, id[:], domain.Peer{Type: domain.PeerTypeChannel, ID: ad.ChannelID}, ad.UserID, evidence, now, day.Add(7*24*time.Hour))
	if err != nil {
		return empty, nil
	}
	saved, _, err := service.RegisterVoltmentSponsoredImpression(ctx, impression)
	if err != nil || saved.ReportID != 0 {
		return empty, nil
	}
	return &tg.MessagesSponsoredMessages{
		Messages: []tg.SponsoredMessage{{RandomID: id[:], URL: link, Title: ad.Title, Message: ad.Message, ButtonText: "Open channel", CanReport: true}},
		Chats: []tg.ChatClass{tgChannelChatForView(userID, target)},
		Users: []tg.UserClass{},
	}, nil
}
