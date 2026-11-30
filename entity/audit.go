package entity

import (
	"time"
)

type Audit struct {
	Id        int
	UserId    int
	Message   string
	Event     string
	CreatedAt time.Time
}

type AuditPageRequest struct {
	Limit  uint64
	Offset uint64
	Order  *OrderParams
	Query  *AuditQuery
}

type AuditQuery struct {
	Id        *int
	UserId    []int
	Message   *string
	CreatedAt *DateFromToParams
}
