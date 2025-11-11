package domain

import "time"

type Link struct {
	ID         int64
	Code       string //короткий алиас
	URL        string //оригинальная ссылка
	Created_at time.Time
	Expires_at *time.Time //может быть nil
}

func (l Link) IsExpired() bool {
	return l.Expires_at != nil && time.Now().After(*l.Expires_at)
}
