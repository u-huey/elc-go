package domain

import "time"

type Connection struct {
	ID           string
	ClientName   string
	RedirectHost string
	Scopes       []string
	UserName     string
	Role         string
	Mine         bool
	CreatedAt    time.Time
	LastUsedAt   *time.Time
}
