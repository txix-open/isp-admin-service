package controller

import (
	"context"
	"net/http"

	"isp-admin-service/domain"

	"github.com/txix-open/isp-kit/errors"
)

type DownloadService interface {
	DownloadUsers(ctx context.Context, req domain.UsersPageRequest, w http.ResponseWriter) error
	DownloadSessions(ctx context.Context, req domain.SessionPageRequest, w http.ResponseWriter) error
	DownloadAudit(ctx context.Context, req domain.AuditPageRequest, w http.ResponseWriter) error
	DownloadRoles(ctx context.Context, req domain.RoleAllRequest, w http.ResponseWriter) error
}

type Download struct {
	service DownloadService
}

func NewDownload(service DownloadService) Download {
	return Download{
		service: service,
	}
}

// Users
//
//	@Tags		Download
//	@Summary	Скачать список пользователей в csv
//	@Accept		json
//	@Produce	text/csv
//	@Param		body	body	domain.UsersRequest	true	"Тело запроса"
//	@Success	200
//	@Failure	500	{object}	apierrors.Error	"Внутренняя ошибка сервиса ```{errorCode: -1}```"
//	@Router		/user/download [POST]
func (c Download) Users(ctx context.Context, req domain.UsersRequest, w http.ResponseWriter) error {
	getReq := domain.UsersPageRequest{
		ApplicationGroupRequest: req.ApplicationGroupRequest,
		Order:                   req.Order,
		Query:                   req.Query,
	}

	err := c.service.DownloadUsers(ctx, getReq, w)
	if err != nil {
		return errors.WithMessage(err, "download users")
	}

	return nil
}

// Sessions
//
//	@Tags		Download
//	@Summary	Скачать список сессий в csv
//	@Accept		json
//	@Produce	text/csv
//	@Param		body	body	domain.SessionRequest	true	"Тело запроса"
//	@Success	200
//	@Failure	500	{object}	apierrors.Error	"Внутренняя ошибка сервиса ```{errorCode: -1}```"
//	@Router		/session/download [POST]
func (c Download) Sessions(ctx context.Context, req domain.SessionRequest, w http.ResponseWriter) error {
	getReq := domain.SessionPageRequest{
		Order: req.Order,
		Query: req.Query,
	}

	err := c.service.DownloadSessions(ctx, getReq, w)
	if err != nil {
		return errors.WithMessage(err, "download sessions")
	}

	return nil
}

// Audit
//
//	@Tags		Download
//	@Summary	Скачать журнал аудита в csv
//	@Accept		json
//	@Produce	text/csv
//	@Param		body	body	domain.AuditRequest	true	"Тело запроса"
//	@Success	200
//	@Failure	500	{object}	apierrors.Error	"Внутренняя ошибка сервиса ```{errorCode: -1}```"
//	@Router		/log/download [POST]
func (c Download) Audit(ctx context.Context, req domain.AuditRequest, w http.ResponseWriter) error {
	getReq := domain.AuditPageRequest{
		Order: req.Order,
		Query: req.Query,
	}

	err := c.service.DownloadAudit(ctx, getReq, w)
	if err != nil {
		return errors.WithMessage(err, "download audit")
	}

	return nil
}

// Roles
//
//	@Tags		Download
//	@Summary	Скачать матрицу ролей в csv
//	@Accept		json
//	@Produce	text/csv
//	@Param		body	body	domain.RoleAllRequest	true	"Тело запроса"
//	@Success	200
//	@Failure	500	{object}	apierrors.Error	"Внутренняя ошибка сервиса ```{errorCode: -1}```"
//	@Router		/role/download [POST]
func (c Download) Roles(ctx context.Context, req domain.RoleAllRequest, w http.ResponseWriter) error {
	err := c.service.DownloadRoles(ctx, req, w)
	if err != nil {
		return errors.WithMessage(err, "download roles")
	}

	return nil
}
