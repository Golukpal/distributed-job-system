package service

import "errors"

var (
	ErrInvalidJobType        = errors.New("invalid job type")
	ErrInvalidPayload        = errors.New("invalid job payload")
	ErrInvalidAttempts       = errors.New(" invalid max attempts")
	ErrInvalidSchedule       = errors.New(" invalid schedule time")
	ErrInvalidIdempotencyKey = errors.New("invalid idempotency key")
	ErrJobNotFound           = errors.New("job not found")
)
