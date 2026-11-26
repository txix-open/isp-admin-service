package entity

import (
	"time"
)

const (
	TokenStatusAllowed = "ALLOWED"
	TokenStatusRevoked = "REVOKED"
	TokenStatusExpired = "EXPIRED"
)

type Token struct {
	Id        int
	Token     string
	UserId    int64
	Status    string
	ExpiredAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

type SessionPageRequest struct {
	Limit  uint64
	Offset uint64
	Order  *OrderParams
	Query  *SessionQuery
}

type SessionQuery struct {
	Id        *int
	UserId    []int
	Status    []string
	CreatedAt *DateFromToParams
	ExpiredAt *DateFromToParams
}
