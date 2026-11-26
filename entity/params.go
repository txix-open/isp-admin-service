package entity

import "time"

type OrderParams struct {
	Field string // Поле сортировки
	Type  string // Порядок сортировки
}

type DateFromToParams struct {
	From time.Time // Дата с
	To   time.Time // Дата до
}
