package domain

// VoltmentSponsoredAd is an administrator-approved advertisement for a public channel.
type VoltmentSponsoredAd struct {
	ID string
	UserID int64
	ChannelID int64
	Username string
	Title string
	Message string
}
