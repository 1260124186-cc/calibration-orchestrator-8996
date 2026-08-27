package store

import "errors"

var ErrNotFound = errors.New("record not found")
var ErrConflict = errors.New("record conflict")
var ErrInvalidTransition = errors.New("invalid lifecycle transition")
var ErrCampaignPublicationClosed = errors.New("campaign publication is closed")
