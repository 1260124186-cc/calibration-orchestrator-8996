package store

import "errors"

var ErrNotFound = errors.New("record not found")
var ErrConflict = errors.New("record conflict")
var ErrInvalidTransition = errors.New("invalid lifecycle transition")

var ErrEventRejected = errors.New("event rejected by persistence policy")
