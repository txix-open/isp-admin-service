package tests_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"isp-admin-service/assembly"
	"isp-admin-service/conf"
	"isp-admin-service/domain"
	"isp-admin-service/entity"
	"isp-admin-service/repository"
	"isp-admin-service/service"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"
	"github.com/txix-open/isp-kit/dbx"
	"github.com/txix-open/isp-kit/http/httpcli"
	"github.com/txix-open/isp-kit/test"
	"github.com/txix-open/isp-kit/test/dbt"
	"github.com/txix-open/isp-kit/test/httpt"
)

type tokenService interface {
	GenerateToken(ctx context.Context, tokenRep service.TokenSaver, id int64) (string, string, error)
}

func TestUserTestSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, &UserTestSuite{})
}

type UserTestSuite struct {
	suite.Suite

	test         *test.Test
	db           *dbt.TestDb
	apiCli       *httpcli.Client
	httpCli      *httpcli.Client
	tokenService tokenService
}

func (s *UserTestSuite) SetupTest() {
	testInstance, _ := test.New(s.T())
	s.test = testInstance
	s.db = dbt.New(testInstance, dbx.WithMigrationRunner("../migrations", testInstance.Logger()))
	s.httpCli = httpcli.New()

	remote := conf.Remote{
		ExpireSec: 0,
	}
	cfg, err := assembly.NewLocator(testInstance.Logger(), s.httpCli, s.db).
		Config(s.T().Context(), remote, time.Minute)
	s.Require().NoError(err)

	server, apiCli := httpt.TestServer(testInstance, cfg.Handler)
	s.apiCli = apiCli

	testInstance.T().Cleanup(func() {
		server.Close()
	})

	tokenRep := repository.NewToken(s.db)
	s.tokenService = service.NewToken(tokenRep, 3600)
}

func (s *UserTestSuite) TestGetProfileHappyPath() {
	id := InsertUser(s.db, entity.User{
		FirstName: "name",
		LastName:  "surname",
		FullName:  "surname name",
		Email:     "a@a.ru",
		Password:  "password",
	})

	roleId := InsertRole(s.db, entity.Role{
		Name: "admin",
	})

	InsertUserRole(s.db, entity.UserRole{
		UserId: int(id),
		RoleId: int(roleId),
	})

	response := domain.AdminUserShort{}
	err := s.apiCli.Post("admin/user/get_profile").
		JsonRequestBody(domain.GetProfileRequest{ApplicationGroup: nil}).
		JsonResponseBody(&response).
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(id))).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)
	expected := domain.AdminUserShort{
		FirstName:   "name",
		LastName:    "surname",
		FullName:    "surname name",
		Email:       "a@a.ru",
		Role:        "admin",
		Roles:       []int{1},
		RoleNames:   []string{"admin"},
		Permissions: []string{},
	}
	s.Require().Equal(expected, response)
}

func (s *UserTestSuite) TestGetProfileHappyPathWithApplicationGroup() {
	id := InsertUser(s.db, entity.User{
		FirstName: "name",
		LastName:  "surname",
		FullName:  "surname name",
		Email:     "a@a.ru",
		Password:  "password",
	})

	roleId := InsertRole(s.db, entity.Role{
		Name:             "admin",
		ApplicationGroup: "any-ui",
	})

	InsertUserRole(s.db, entity.UserRole{
		UserId: int(id),
		RoleId: int(roleId),
	})

	response := domain.AdminUserShort{}
	err := s.apiCli.Post("admin/user/get_profile").
		JsonRequestBody(domain.GetProfileRequest{ApplicationGroup: new("any-ui")}).
		JsonResponseBody(&response).
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(id))).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)
	expected := domain.AdminUserShort{
		FirstName:   "name",
		LastName:    "surname",
		FullName:    "surname name",
		Email:       "a@a.ru",
		Role:        "admin",
		Roles:       []int{1},
		RoleNames:   []string{"admin"},
		Permissions: []string{},
	}
	s.Require().Equal(expected, response)
}

func (s *UserTestSuite) TestGetProfileGroupedRoleWithoutGroup() {
	id := InsertUser(s.db, entity.User{
		FirstName: "name",
		LastName:  "surname",
		FullName:  "surname name",
		Email:     "a@a.ru",
		Password:  "password",
	})

	roleId := InsertRole(s.db, entity.Role{
		Name:             "admin",
		ApplicationGroup: "any-ui",
	})

	InsertUserRole(s.db, entity.UserRole{
		UserId: int(id),
		RoleId: int(roleId),
	})

	response := domain.AdminUserShort{}
	err := s.apiCli.Post("admin/user/get_profile").
		JsonRequestBody(domain.GetProfileRequest{ApplicationGroup: nil}).
		JsonResponseBody(&response).
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(id))).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)
	expected := domain.AdminUserShort{
		FirstName:   "name",
		LastName:    "surname",
		FullName:    "surname name",
		Email:       "a@a.ru",
		Role:        "admin",
		Roles:       []int{1},
		RoleNames:   []string{"admin"},
		Permissions: []string{},
	}
	s.Require().Equal(expected, response)
}

func (s *UserTestSuite) TestGetProfileHappyPathWithDifferentApplicationGroup() {
	id := InsertUser(s.db, entity.User{
		FirstName: "name",
		LastName:  "surname",
		FullName:  "surname name",
		Email:     "a@a.ru",
		Password:  "password",
	})

	roleId := InsertRole(s.db, entity.Role{
		Name:             "admin",
		ApplicationGroup: "any-ui",
	})

	InsertUserRole(s.db, entity.UserRole{
		UserId: int(id),
		RoleId: int(roleId),
	})

	response := domain.AdminUserShort{}
	err := s.apiCli.Post("admin/user/get_profile").
		JsonRequestBody(domain.GetProfileRequest{ApplicationGroup: new("another-ui")}).
		JsonResponseBody(&response).
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(id))).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)
	expected := domain.AdminUserShort{
		FirstName:   "name",
		LastName:    "surname",
		FullName:    "surname name",
		Email:       "a@a.ru",
		Role:        "",
		Roles:       []int{},
		RoleNames:   nil,
		Permissions: []string{},
	}
	s.Require().Equal(expected, response)
}

func (s *UserTestSuite) TestGetProfileNotFound() {
	id := InsertUser(s.db, entity.User{
		FirstName: "name",
		LastName:  "surname",
		FullName:  "surname name",
		Email:     "a@b.ru",
		Password:  "password",
	})

	err := s.apiCli.Post("admin/user/get_profile").
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(id+1))).
		JsonRequestBody(domain.GetProfileRequest{ApplicationGroup: nil}).
		StatusCodeToError().
		DoWithoutResponse(s.T().Context())
	s.Require().Error(err)
	var httpErr httpcli.ErrorResponse
	s.Require().ErrorAs(err, &httpErr)
	s.Require().Equal(http.StatusNotFound, httpErr.StatusCode)
}

func (s *UserTestSuite) TestGetProfileOauth() {
	id := InsertOauthUser(s.db, entity.OauthUser{
		OauthUserId: "oauthUser1",
		FirstName:   "name",
		LastName:    "surname",
		FullName:    "surname name",
		Email:       "a@b.ru",
	})

	roleId := InsertRole(s.db, entity.Role{
		Name:             "admin",
		ApplicationGroup: "any-ui",
	})

	InsertUserRole(s.db, entity.UserRole{
		UserId: int(id),
		RoleId: int(roleId),
	})

	response := domain.AdminUserShort{}
	err := s.apiCli.
		Post("admin/user/get_profile").
		JsonRequestBody(domain.GetProfileRequest{ApplicationGroup: new("any-ui")}).
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(id))).
		JsonResponseBody(&response).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)
	expected := domain.AdminUserShort{
		FirstName:   "name",
		LastName:    "surname",
		FullName:    "surname name",
		Email:       "a@b.ru",
		Role:        "admin",
		Roles:       []int{1},
		RoleNames:   []string{"admin"},
		Permissions: []string{},
	}
	s.Require().Equal(expected, response)
}

func (s *UserTestSuite) TestGetUsers() {
	InsertUser(s.db, entity.User{Email: "a1@a.ru"})
	InsertUser(s.db, entity.User{Email: "b1@a.ru"})
	userId1 := InsertUser(s.db, entity.User{Email: "a1@b.ru"})
	userId2 := InsertUser(s.db, entity.User{Email: "a1@c.ru"})
	userId3 := InsertUser(s.db, entity.User{Email: "a1@d.ru"})

	roleId1 := InsertRole(s.db, entity.Role{Name: "test_role_1"})
	roleId2 := InsertRole(s.db, entity.Role{Name: "test_role_2"})

	InsertUserRole(s.db, entity.UserRole{RoleId: int(roleId1), UserId: int(userId1)})
	InsertUserRole(s.db, entity.UserRole{RoleId: int(roleId1), UserId: int(userId2)})
	InsertUserRole(s.db, entity.UserRole{RoleId: int(roleId1), UserId: int(userId3)})

	InsertUserRole(s.db, entity.UserRole{RoleId: int(roleId2), UserId: int(userId1)})
	InsertUserRole(s.db, entity.UserRole{RoleId: int(roleId2), UserId: int(userId2)})

	email := "a1@"

	response := domain.UsersResponse{}
	err := s.apiCli.Post("admin/user/get_users").
		JsonRequestBody(domain.UsersPageRequest{
			Limit:  5,
			Offset: 1,
			Order: &domain.OrderParams{
				Field: "email",
				Type:  "asc",
			},
			Query: &domain.UserQuery{
				Email: &email,
				Roles: []int{int(roleId2)},
			},
		}).
		JsonResponseBody(&response).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)

	roles := []int{int(roleId1), int(roleId2)}

	s.Require().Len(response.Items, 2)
	s.Require().EqualValues("a1@b.ru", response.Items[0].Email)
	s.Require().EqualValues(roles, response.Items[0].Roles)
	s.Require().EqualValues("a1@c.ru", response.Items[1].Email)
	s.Require().EqualValues(roles, response.Items[1].Roles)

	email = "test@mail.ru"
	err = s.apiCli.Post("admin/user/get_users").
		JsonRequestBody(domain.UsersPageRequest{
			Limit:  10,
			Offset: 0,
			Order: &domain.OrderParams{
				Field: "id",
				Type:  "asc",
			},
			Query: &domain.UserQuery{
				Id:    new(int(userId2)),
				Email: &email,
			},
		}).
		JsonResponseBody(&response).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)
	s.Require().Empty(response.Items)
}

func (s *UserTestSuite) TestAllGetUsers() {
	InsertUser(s.db, entity.User{Email: "a1@a.ru"})
	InsertUser(s.db, entity.User{Email: "b1@a.ru"})
	userId1 := InsertUser(s.db, entity.User{Email: "a1@b.ru"})
	userId2 := InsertUser(s.db, entity.User{Email: "a1@c.ru"})
	userId3 := InsertUser(s.db, entity.User{Email: "a1@d.ru"})

	roleId1 := InsertRole(s.db, entity.Role{Name: "test_role_1"})
	roleId2 := InsertRole(s.db, entity.Role{Name: "test_role_2"})

	InsertUserRole(s.db, entity.UserRole{RoleId: int(roleId1), UserId: int(userId1)})
	InsertUserRole(s.db, entity.UserRole{RoleId: int(roleId1), UserId: int(userId2)})
	InsertUserRole(s.db, entity.UserRole{RoleId: int(roleId1), UserId: int(userId3)})

	InsertUserRole(s.db, entity.UserRole{RoleId: int(roleId2), UserId: int(userId1)})
	InsertUserRole(s.db, entity.UserRole{RoleId: int(roleId2), UserId: int(userId2)})

	response := domain.UsersResponse{}
	err := s.apiCli.Post("admin/user/get_all_users").
		JsonResponseBody(&response).
		StatusCodeToError().
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)

	s.Require().Len(response.Items, 7)
}

func (s *UserTestSuite) TestGetUsersFilterByLastActiveAt() {
	userId1 := InsertUser(s.db, entity.User{Email: "test1@a.ru"})
	userId2 := InsertUser(s.db, entity.User{Email: "test2@a.ru"})
	userId3 := InsertUser(s.db, entity.User{Email: "test3@a.ru"})

	userTime1, err := time.Parse("2006-01-02T15:04:05Z", "2018-01-01T00:00:00Z")
	s.Require().NoError(err)

	userTime2, err := time.Parse("2006-01-02T15:04:05Z", "2020-01-01T00:00:00Z")
	s.Require().NoError(err)

	InsertTokenEntity(s.db, entity.Token{
		Token:     "test_token1",
		UserId:    userId1,
		Status:    entity.TokenStatusAllowed,
		ExpiredAt: userTime1.Add(1 * time.Hour),
		CreatedAt: userTime1,
		UpdatedAt: userTime1,
	})

	InsertTokenEntity(s.db, entity.Token{
		Token:     "test_token2",
		UserId:    userId2,
		Status:    entity.TokenStatusAllowed,
		ExpiredAt: userTime1.Add(25 * time.Hour),
		CreatedAt: userTime1.Add(24 * time.Hour),
		UpdatedAt: userTime1.Add(24 * time.Hour),
	})

	InsertTokenEntity(s.db, entity.Token{
		Token:     "test_token3",
		UserId:    userId3,
		Status:    entity.TokenStatusAllowed,
		ExpiredAt: userTime2.Add(1 * time.Hour),
		CreatedAt: userTime2,
		UpdatedAt: userTime2,
	})

	response := domain.UsersResponse{}
	err = s.apiCli.Post("admin/user/get_users").
		JsonRequestBody(domain.UsersPageRequest{
			Limit:  5,
			Offset: 0,
			Order: &domain.OrderParams{
				Field: "lastSessionCreatedAt",
				Type:  "desc",
			},
			Query: &domain.UserQuery{
				LastSessionCreatedAt: &domain.DateFromToParams{
					From: userTime1.Add(-48 * time.Hour),
					To:   userTime1.Add(48 * time.Hour),
				},
			},
		}).
		JsonResponseBody(&response).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)

	s.Require().Len(response.Items, 2)
	s.Require().EqualValues(userId2, response.Items[0].Id)
	s.Require().EqualValues(userId1, response.Items[1].Id)
}

func (s *UserTestSuite) TestGetUsersSortByName() {
	userIdViser1 := InsertUser(s.db, entity.User{Email: "a1@a.ru",
		FirstName: "admin_viser", LastName: "admin_viser", FullName: "admin_viser admin_viser"})
	userIdViser2 := InsertUser(s.db, entity.User{Email: "a1@b.ru",
		FirstName: "admin_visus", LastName: "admin_visus", FullName: "admin_visus admin_visus"})
	userIdScripts := InsertUser(s.db, entity.User{Email: "a1@c.ru",
		FirstName: "admin_scripts", LastName: "admin_scripts", FullName: "admin_scripts admin_scripts"})
	userIdAL := InsertUser(s.db, entity.User{Email: "a1@d.ru", FirstName: "А", LastName: "Л", FullName: "Л А"})

	response := domain.UsersResponse{}
	err := s.apiCli.Post("admin/user/get_users").
		JsonRequestBody(domain.UsersPageRequest{
			Limit:  10,
			Offset: 0,
			Order: &domain.OrderParams{
				Field: "userId",
				Type:  "asc",
			},
			Query: &domain.UserQuery{
				UserId: []int{int(userIdViser1), int(userIdViser2), int(userIdScripts), int(userIdAL)},
			},
		}).
		JsonResponseBody(&response).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)

	s.Require().Len(response.Items, 4)
	s.Require().EqualValues(userIdScripts, response.Items[0].Id)
	s.Require().EqualValues(userIdViser1, response.Items[1].Id)
	s.Require().EqualValues(userIdViser2, response.Items[2].Id)
	s.Require().EqualValues(userIdAL, response.Items[3].Id)
}

func (s *UserTestSuite) TestGetProfileEmptyBody() {
	id := InsertUser(s.db, entity.User{
		FirstName: "name",
		LastName:  "surname",
		FullName:  "surname name",
		Email:     "a@a.ru",
		Password:  "password",
	})

	roleId := InsertRole(s.db, entity.Role{
		Name:             "admin",
		ApplicationGroup: "any-ui",
	})

	InsertUserRole(s.db, entity.UserRole{
		UserId: int(id),
		RoleId: int(roleId),
	})

	response := domain.AdminUserShort{}
	err := s.apiCli.Post("admin/user/get_profile").
		JsonResponseBody(&response).
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(id))).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)
	expected := domain.AdminUserShort{
		FirstName:   "name",
		LastName:    "surname",
		FullName:    "surname name",
		Email:       "a@a.ru",
		Role:        "admin",
		Roles:       []int{1},
		RoleNames:   []string{"admin"},
		Permissions: []string{},
	}
	s.Require().Equal(expected, response)
}

func (s *UserTestSuite) TestCreateUserEmptyBody() {
	admin := InsertUser(s.db, entity.User{Email: "admin@a.ru"})

	err := s.apiCli.Post("admin/user/create_user").
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(admin))).
		StatusCodeToError().
		DoWithoutResponse(s.T().Context())
	s.Require().Error(err)
	var httpErr httpcli.ErrorResponse
	s.Require().ErrorAs(err, &httpErr)
	s.Require().Equal(http.StatusBadRequest, httpErr.StatusCode)
}

func (s *UserTestSuite) TestCreateUserHappyPath() {
	admin := InsertUser(s.db, entity.User{Email: "admin@a.ru"})

	preCount := 0
	s.db.Must().SelectRow(&preCount, "select count(*) from users")

	response := entity.User{}
	err := s.apiCli.
		Post("admin/user/create_user").
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(admin))).
		JsonRequestBody(domain.CreateUserRequest{
			FirstName: "name",
			LastName:  "surname",
			Email:     "a2@a.ru",
			Password:  "password",
		}).
		JsonResponseBody(&response).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)

	postCount := 0
	s.db.Must().SelectRow(&postCount, "select count(*) from users")

	s.Require().Equal(preCount+1, postCount)
	time.Sleep(1 * time.Second) // wait for go SaveAuditAsync()
}

func (s *UserTestSuite) TestCreateUserWithSameEmailOauthHappyPath() {
	firstOauthId := "user_a"
	admin := InsertOauthUser(s.db, entity.OauthUser{OauthUserId: firstOauthId, Email: "a2@a.ru"})

	preCount := 0
	s.db.Must().SelectRow(&preCount, "select count(*) from users")

	response := entity.User{}
	err := s.apiCli.
		Post("admin/user/create_user").
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(admin))).
		JsonRequestBody(domain.CreateUserRequest{
			FirstName: "name",
			LastName:  "surname",
			Email:     "a2@a.ru",
			Password:  "password",
		}).
		JsonResponseBody(&response).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)

	postCount := 0
	s.db.Must().SelectRow(&postCount, "select count(*) from users")

	s.Require().Equal(preCount+1, postCount)
	time.Sleep(1 * time.Second) // wait for go SaveAuditAsync()
}

func (s *UserTestSuite) TestCreateUserAlreadyExist() {
	id := InsertUser(s.db, entity.User{Email: "exists@a.ru"})

	err := s.apiCli.
		Post("admin/user/create_user").
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(id))).
		JsonRequestBody(domain.CreateUserRequest{
			FirstName: "name",
			LastName:  "surname",
			Email:     "exists@a.ru",
			Password:  "password",
		}).
		StatusCodeToError().
		DoWithoutResponse(s.T().Context())
	s.Require().Error(err)

	var httpErr httpcli.ErrorResponse
	s.Require().ErrorAs(err, &httpErr)
	s.Require().Equal(http.StatusConflict, httpErr.StatusCode)
}

func (s *AuthTestSuite) TestUpdateUserHappyPath() {
	id := InsertUser(s.db, entity.User{Email: "update@a.ru", Password: "password"})
	req := domain.UpdateUserRequest{
		Id:        id,
		FirstName: "name",
		LastName:  "surname",
		Email:     "update@a.ru",
	}
	response := domain.User{}
	err := s.httpCli.Post("admin/user/update_user").
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(id))).
		JsonRequestBody(req).
		JsonResponseBody(&response).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)
	expected := domain.UpdateUserRequest{
		Id:        response.Id,
		FirstName: response.FirstName,
		LastName:  response.LastName,
		Email:     response.Email,
	}
	s.Require().Equal(expected, req)

	time.Sleep(1 * time.Second) // wait for go SaveAuditAsync()
}

func (s *AuthTestSuite) TestUpdateOauthUserHappyPath() {
	id := InsertOauthUser(s.db, entity.OauthUser{OauthUserId: "123", Email: "oauth@a.ru", FullName: "surname name patronymic"})
	req := domain.UpdateUserRequest{
		Id:        id,
		FirstName: "nameUpd",
		LastName:  "surnameUpd",
		Email:     "oauth@a.ru",
	}
	response := domain.User{}
	err := s.httpCli.Post("admin/user/update_user").
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(id))).
		JsonRequestBody(req).
		JsonResponseBody(&response).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)
	expected := domain.UpdateUserRequest{
		Id:        response.Id,
		FirstName: response.FirstName,
		LastName:  response.LastName,
		Email:     response.Email,
	}
	s.Require().Equal(expected, req)
	s.Require().Equal("surnameUpd nameUpd", response.FullName)

	time.Sleep(1 * time.Second) // wait for go SaveAuditAsync()
}

func (s *AuthTestSuite) TestUpdateUserAlreadyExist() {
	admin := InsertUser(s.db, entity.User{Email: "a_exists@a.ru", Password: "password"})
	id := InsertUser(s.db, entity.User{Email: "b_exists@b.ru", Password: "password"})
	req := domain.UpdateUserRequest{
		Id:        id,
		FirstName: "name",
		LastName:  "surname",
		Email:     "a_exists@a.ru",
	}
	err := s.httpCli.Post("admin/user/update_user").
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(admin))).
		JsonRequestBody(req).
		StatusCodeToError().
		DoWithoutResponse(s.T().Context())
	s.Require().Error(err)

	var httpErr httpcli.ErrorResponse
	s.Require().ErrorAs(err, &httpErr)
	s.Require().Equal(http.StatusConflict, httpErr.StatusCode)
}

func (s *AuthTestSuite) TestUpdateUserWithOauthAlreadyExist() {
	firstOauthId := "user_a"
	secondOauthId := "user_b"

	admin := InsertOauthUser(s.db, entity.OauthUser{OauthUserId: firstOauthId, Email: "a_exists@a.ru"})
	id := InsertOauthUser(s.db, entity.OauthUser{OauthUserId: secondOauthId, Email: "b_exists@b.ru"})
	req := domain.UpdateUserRequest{
		Id:        id,
		FirstName: "name",
		LastName:  "surname",
		Email:     "a_exists@a.ru",
	}
	err := s.httpCli.Post("admin/user/update_user").
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(admin))).
		JsonRequestBody(req).
		StatusCodeToError().
		DoWithoutResponse(s.T().Context())
	s.Require().Error(err)

	var httpErr httpcli.ErrorResponse
	s.Require().ErrorAs(err, &httpErr)
	s.Require().Equal(http.StatusConflict, httpErr.StatusCode)
}

func (s *UserTestSuite) TestDeleteUsers() {
	admin := InsertUser(s.db, entity.User{Email: "a_del@a.ru"})
	InsertUser(s.db, entity.User{Email: "b_del@a.ru"})
	InsertUser(s.db, entity.User{Email: "a_del@b.ru"})
	InsertUser(s.db, entity.User{Email: "a_del@c.ru"})

	response := domain.DeleteResponse{}
	err := s.apiCli.
		Post("admin/user/delete_user").
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(admin))).
		JsonRequestBody(domain.IdentitiesRequest{Ids: []int64{3, 4}}).
		JsonResponseBody(&response).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)

	s.Require().Equal(2, response.Deleted)

	time.Sleep(1 * time.Second) // wait for go SaveAuditAsync()
}

func (s *UserTestSuite) TestBlockUser() {
	id := InsertUser(s.db, entity.User{
		FirstName: "John",
		LastName:  "Doe",
		Email:     "a_block@a.ru",
		Password:  "password",
		Blocked:   false,
	})
	token := uuid.New().String()
	InsertTokenEntity(s.db, entity.Token{
		Token:     token,
		UserId:    id,
		Status:    entity.TokenStatusAllowed,
		ExpiredAt: time.Now().Add(5 * time.Second),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})

	err := s.apiCli.Post("admin/user/block_user").
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(id))).
		StatusCodeToError().
		JsonRequestBody(domain.IdRequest{UserId: int(id)}).
		DoWithoutResponse(s.T().Context())
	s.Require().NoError(err)

	user, err := repository.NewUser(s.db).GetUserById(s.T().Context(), id)
	s.Require().NoError(err)
	s.Require().True(user.Blocked)

	t, err := repository.NewToken(s.db).Get(s.T().Context(), token)
	s.Require().NoError(err)
	s.EqualValues(entity.TokenStatusRevoked, t.Status)

	time.Sleep(1 * time.Second) // wait for go SaveAuditAsync()
}

func (s *UserTestSuite) TestChangePasswordUser() {
	// insert user with old password
	adminId := InsertUser(s.db, entity.User{Email: "a_del@a.ru", Password: "password"})

	InsertTokenEntity(s.db, entity.Token{
		Token:     "token-841297641213",
		UserId:    adminId,
		Status:    entity.TokenStatusAllowed,
		CreatedAt: time.Time{},
		ExpiredAt: time.Time{},
	})

	// check for err when invalid data
	invalidReq := domain.ChangePasswordRequest{OldPassword: "invalid", NewPassword: "new_password"}
	err := s.apiCli.Post("admin/user/change_password").
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(adminId))).
		JsonRequestBody(invalidReq).
		StatusCodeToError().
		DoWithoutResponse(s.T().Context())
	s.Require().Error(err)

	var httpErr httpcli.ErrorResponse
	s.Require().ErrorAs(err, &httpErr)
	s.Require().Equal(http.StatusBadRequest, httpErr.StatusCode)

	var body struct {
		ErrorCode    int    `json:"errorCode"`
		ErrorMessage string `json:"errorMessage"`
	}
	s.Require().NoError(json.Unmarshal(httpErr.Body, &body))
	s.Require().Equal(domain.ErrCodeInvalidPassword, body.ErrorCode)

	// change password
	changePswReq := domain.ChangePasswordRequest{OldPassword: "password", NewPassword: "new_password"}
	err = s.apiCli.Post("admin/user/change_password").
		Header(domain.AdminAuthIdHeader, strconv.Itoa(int(adminId))).
		JsonRequestBody(changePswReq).
		StatusCodeToError().
		DoWithoutResponse(s.T().Context())

	s.Require().NoError(err)

	var newPassword string
	s.db.Must().SelectRow(&newPassword, "select password from users where id = $1", adminId)

	notEqualErr := bcrypt.CompareHashAndPassword([]byte(newPassword), []byte(changePswReq.NewPassword))
	s.Require().NoError(notEqualErr)

	tokenInfo := SelectTokenEntityByToken(s.db, "token-841297641213")
	s.Require().Equal(entity.TokenStatusRevoked, tokenInfo.Status)

	time.Sleep(1 * time.Second) // wait for go SaveAuditAsync()
}
