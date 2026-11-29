package tests_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"isp-admin-service/assembly"
	"isp-admin-service/conf"
	"isp-admin-service/domain"
	"isp-admin-service/entity"

	"github.com/stretchr/testify/suite"

	"github.com/txix-open/isp-kit/dbx"
	"github.com/txix-open/isp-kit/errors"
	"github.com/txix-open/isp-kit/http/httpcli"
	"github.com/txix-open/isp-kit/test"
	"github.com/txix-open/isp-kit/test/dbt"
	"github.com/txix-open/isp-kit/test/httpt"
)

func TestPermissionsTestSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, &PermissionsTestSuite{})
}

type PermissionsTestSuite struct {
	suite.Suite

	test    *test.Test
	db      *dbt.TestDb
	httpCli *httpcli.Client
	adminId int64
}

func (s *PermissionsTestSuite) SetupTest() {
	testInstance, _ := test.New(s.T())
	s.test = testInstance
	s.db = dbt.New(testInstance, dbx.WithMigrationRunner("../migrations", testInstance.Logger()))

	remote := conf.Remote{
		ExpireSec: 0,
		Permissions: []conf.Permission{
			{
				Key:  "global_perm",
				Name: "Глобальное право",
			},
			{
				Key:              "groupA_perm",
				Name:             "Право группы A",
				ApplicationGroup: "groupA",
			},
			{
				Key:              "groupB_perm",
				Name:             "Право группы B",
				ApplicationGroup: "groupB",
			},
		},
	}
	cfg, err := assembly.NewLocator(testInstance.Logger(), httpcli.New(), s.db).
		Config(s.T().Context(), remote, time.Minute)
	s.Require().NoError(err)

	server, apiCli := httpt.TestServer(testInstance, cfg.Handler)
	s.httpCli = apiCli

	testInstance.T().Cleanup(func() {
		server.Close()
	})

	s.adminId = InsertUser(s.db, entity.User{
		Email: "admin@test.ru",
	})
}

func (s *PermissionsTestSuite) TestGetPermissionsWithoutGroup() {
	permissions := []domain.Permission{}
	_, err := s.request(domain.ApplicationGroupRequest{}, &permissions)
	s.Require().NoError(err)

	keys := permissionKeys(permissions)
	s.Require().Len(permissions, 3)
	s.Require().Contains(keys, "global_perm")
	s.Require().Contains(keys, "groupA_perm")
	s.Require().Contains(keys, "groupB_perm")
}

func (s *PermissionsTestSuite) TestGetPermissionsWithApplicationGroup() {
	permissions := []domain.Permission{}
	_, err := s.request(domain.ApplicationGroupRequest{ApplicationGroup: new("groupA")}, &permissions)
	s.Require().NoError(err)

	keys := permissionKeys(permissions)
	s.Require().Len(permissions, 2)
	s.Require().Contains(keys, "global_perm")
	s.Require().Contains(keys, "groupA_perm")
	s.Require().NotContains(keys, "groupB_perm")
}

func (s *PermissionsTestSuite) TestGetPermissionsUnknownApplicationGroup() {
	permissions := []domain.Permission{}
	_, err := s.request(domain.ApplicationGroupRequest{ApplicationGroup: new("groupC")}, &permissions)
	s.Require().NoError(err)

	keys := permissionKeys(permissions)
	s.Require().Len(permissions, 1)
	s.Require().Contains(keys, "global_perm")
}

func (s *PermissionsTestSuite) TestGetPermissionsEmptyBody() {
	permissions := []domain.Permission{}
	err := s.httpCli.Post("admin/user/get_permissions").
		JsonResponseBody(&permissions).
		StatusCodeToError().
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(s.adminId))).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)

	keys := permissionKeys(permissions)
	s.Require().Len(permissions, 3)
	s.Require().Contains(keys, "global_perm")
	s.Require().Contains(keys, "groupA_perm")
	s.Require().Contains(keys, "groupB_perm")
}

func (s *PermissionsTestSuite) TestGetPermissionsInvalidApplicationGroup() {
	permissions := []domain.Permission{}
	statusCode, err := s.request(domain.ApplicationGroupRequest{ApplicationGroup: new("")}, &permissions)

	s.Require().Error(err)
	s.Require().Equal(http.StatusBadRequest, statusCode)
	s.Require().Empty(permissions)
}

func permissionKeys(permissions []domain.Permission) []string {
	keys := make([]string, 0, len(permissions))
	for _, permission := range permissions {
		keys = append(keys, permission.Key)
	}

	return keys
}

func (s *PermissionsTestSuite) request(req, resp any) (int, error) {
	err := s.httpCli.Post("admin/user/get_permissions").
		JsonRequestBody(req).
		JsonResponseBody(resp).
		StatusCodeToError().
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(s.adminId))).
		DoWithoutResponse(s.T().Context())
	if err != nil {
		return http.StatusBadRequest, errors.WithMessagef(err, "request admin/user/get_permissions")
	}

	return http.StatusOK, nil
}
