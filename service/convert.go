package service

import (
	"isp-admin-service/domain"
	"isp-admin-service/entity"
)

func defaultOrder() *domain.OrderParams {
	return &domain.OrderParams{
		Field: domain.DefaultOrderField,
		Type:  domain.DefaultOrderType,
	}
}

func toOrderParams(order *domain.OrderParams) *entity.OrderParams {
	if order == nil {
		return nil
	}

	return &entity.OrderParams{
		Field: order.Field,
		Type:  order.Type,
	}
}

func toDateFromToParams(d *domain.DateFromToParams) *entity.DateFromToParams {
	if d == nil {
		return nil
	}

	return &entity.DateFromToParams{
		From: d.From,
		To:   d.To,
	}
}
