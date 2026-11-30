package domain

import "errors"

var (
	ErrVoltraReferralInvalid = errors.New("voltra referral: code is invalid")
	ErrVoltraReferralSelf = errors.New("voltra referral: self referral is forbidden")
	ErrVoltraReferralAlreadyClaimed = errors.New("voltra referral: account already claimed a referral")
	ErrVoltraReferralUnavailable = errors.New("voltra referral: service unavailable")
)
