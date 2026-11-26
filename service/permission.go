package service

import (
	"context"
	"isp-admin-service/conf"
	"isp-admin-service/domain"
)

type Permission struct {
	confPermissions []conf.Permission
}

func NewPermission(permissions []conf.Permission) Permission {
	return Permission{
		confPermissions: permissions,
	}
}

func (s Permission) All(ctx context.Context, request domain.RoleAllRequest) []domain.Permission {
	if request.ApplicationGroup == nil {
		return toDomain(s.confPermissions)
	}

	permissions := make([]domain.Permission, 0, len(s.confPermissions))
	for _, permission := range s.confPermissions {
		// Permission without application group is global and always included.
		if permission.ApplicationGroup != "" && permission.ApplicationGroup != *request.ApplicationGroup {
			continue
		}
		permissions = append(permissions, domain.Permission{
			Key:              permission.Key,
			Name:             permission.Name,
			ApplicationGroup: permission.ApplicationGroup,
		})
	}

	return permissions
}

func toDomain(permissions []conf.Permission) []domain.Permission {
	permList := make([]domain.Permission, 0, len(permissions))
	for _, perm := range permissions {
		permList = append(permList, domain.Permission{
			Key:              perm.Key,
			Name:             perm.Name,
			ApplicationGroup: perm.ApplicationGroup,
		})
	}

	return permList
}
