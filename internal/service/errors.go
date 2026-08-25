package service

import "errors"

var ErrValidation = errors.New("validation failed")
var ErrMissingInstrument = errors.New("instrument does not exist")
var ErrInstrumentUnavailable = errors.New("instrument cannot be calibrated")
var ErrMissingCampaign = errors.New("calibration activity does not exist")
var ErrDuplicateMeasurement = errors.New("channel already has a measurement")
var ErrUnknownChannel = errors.New("channel is not part of this activity")
var ErrCampaignNotCollecting = errors.New("activity is not accepting measurements")
var ErrCampaignNotReviewable = errors.New("activity is not ready for review")
var ErrCampaignPublicationIncomplete = errors.New("activity start could not be published")
