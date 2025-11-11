package domain

import "errors"

var (
	ErrLinkNotFound = errors.New("link not found")
	ErrLinkExpired  = errors.New("link is expired")
	ErrInvalidLink  = errors.New("invalid link")
)
