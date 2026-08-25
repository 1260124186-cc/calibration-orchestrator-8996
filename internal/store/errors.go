package store

import "errors"

var ErrNotFound = errors.New("record not found")
var ErrConflict = errors.New("record conflict")
var ErrInvalidTransition = errors.New("invalid lifecycle transition")
var ErrCaptureLeaseOpen = errors.New("capture session has not been released")
