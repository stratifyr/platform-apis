package services

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"fmt"
	"math/big"
	"strings"
	"time"

	"gofr.dev/pkg/gofr"
	gofrHTTP "gofr.dev/pkg/gofr/http"

	authProviders "github.com/stratifyr/platform-apis/internal/domains/account/services/auth-providers"
	"github.com/stratifyr/platform-apis/internal/domains/account/stores"
	"github.com/stratifyr/platform-apis/internal/domains/portfolio/client"
)

const (
	PasswordAuth = "password"
	ProviderAuth = "provider"

	randomPasswordBytes = 32
	playUserNameLength  = 5
)

type AuthService interface {
	Login(ctx *gofr.Context, payload *Login) (*Token, error)
	Signup(ctx *gofr.Context, payload *Signup) (*Token, error)
	ResetPassword(ctx *gofr.Context, payload *ResetPassword) (*Token, error)
}

type Login struct {
	UserName           string
	Password           string
	AuthProvider       string
	AuthProviderParams map[string]string
	PlayUser           bool
}

type Signup struct {
	Name     string
	UserName string
	Password string
	Email    string
}

type ResetPassword struct {
	UserID      int
	OldPassword string
	NewPassword string
}

type Token struct {
	Token string
}

type authService struct {
	authProviderGateway    *authProviders.Gateway
	userService            UserService
	userIdentityStore      stores.UserIdentityStore
	userStore              stores.UserStore
	portfolioServiceClient client.PortfolioClient
}

func NewAuthService(authProviderGateway *authProviders.Gateway, userService UserService,
	userIdentityStore stores.UserIdentityStore, userStore stores.UserStore,
	portfolioServiceClient client.PortfolioClient) *authService {
	return &authService{
		authProviderGateway:    authProviderGateway,
		userService:            userService,
		userIdentityStore:      userIdentityStore,
		userStore:              userStore,
		portfolioServiceClient: portfolioServiceClient,
	}
}

func (s *authService) Login(ctx *gofr.Context, payload *Login) (*Token, error) {
	if payload.PlayUser {
		return s.loginAsPlayUser(ctx)
	}

	if payload.AuthProvider != "" {
		return s.loginWithAuthProvider(ctx, payload)
	}

	return s.loginWithPassword(ctx, payload)
}

func (s *authService) Signup(ctx *gofr.Context, payload *Signup) (*Token, error) {
	count, err := s.userStore.Count(ctx, &stores.UserFilter{UserName: payload.UserName})
	if err != nil {
		return nil, err
	}

	if count != 0 {
		return nil, ErrUsernameTaken
	}

	user := &stores.User{
		Name:      payload.Name,
		UserName:  payload.UserName,
		Password:  s.userService.generateHMACPassword(payload.Password),
		Email:     sql.NullString{String: payload.Email, Valid: true},
		Role:      stores.Member,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	user, err = s.userStore.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	token, err := s.userService.generateJWT(ctx, user, PasswordAuth)
	if err != nil {
		return nil, err
	}

	return &Token{Token: token}, nil
}

func (s *authService) ResetPassword(ctx *gofr.Context, payload *ResetPassword) (*Token, error) {
	user, err := s.userStore.Retrieve(ctx, payload.UserID)
	if err != nil {
		return nil, err
	}

	hmacPassword := user.Password

	if !s.userService.isValidHMACPassword(hmacPassword, payload.OldPassword) {
		return nil, ErrInvalidPassword
	}

	user.Password = s.userService.generateHMACPassword(payload.NewPassword)
	user.UpdatedAt = time.Now().UTC()

	user, err = s.userStore.Update(ctx, user.ID, user)
	if err != nil {
		return nil, err
	}

	token, err := s.userService.generateJWT(ctx, user, PasswordAuth)
	if err != nil {
		return nil, err
	}

	return &Token{Token: token}, nil
}

func (s *authService) loginAsPlayUser(ctx *gofr.Context) (*Token, error) {
	userName, err := s.generatePlayUserName()
	if err != nil {
		return nil, err
	}

	password := fmt.Sprintf("pass-%s", userName)

	playUser := &stores.User{
		Name:      "Play User",
		UserName:  userName,
		Password:  s.userService.generateHMACPassword(password),
		Email:     sql.NullString{Valid: false},
		Role:      stores.Play,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	user, err := s.userStore.Create(ctx, playUser)
	if err != nil {
		return nil, err
	}

	if err = s.createPlayPortfolio(ctx, user.ID); err != nil {
		ctx.Logger.Warnf("failed to create play portfolio for play user, err %v", err)
	}

	token, err := s.userService.generateJWT(ctx, user, PasswordAuth)
	if err != nil {
		return nil, err
	}

	return &Token{Token: token}, nil
}

func (s *authService) loginWithAuthProvider(ctx *gofr.Context, payload *Login) (*Token, error) {
	authProvider, err := stores.AuthProviderFromString(payload.AuthProvider)
	if err != nil {
		return nil, gofrHTTP.ErrorInvalidParam{Params: []string{"authProvider"}}
	}

	authMethod := strings.ToLower(ProviderAuth + "-" + authProvider.String())

	authClient, err := s.authProviderGateway.GetClient(authProvider)
	if err != nil {
		return nil, err
	}

	authProviderUser, err := authClient.Authorize(ctx, payload.AuthProviderParams)
	if err != nil {
		return nil, err
	}

	userIdentities, err := s.userIdentityStore.Index(ctx,
		&stores.UserIdentityFilter{AuthProvider: authProvider, AuthProviderUserID: authProviderUser.ID}, 0, 0)
	if err != nil {
		return nil, err
	}

	if len(userIdentities) == 0 {
		return s.loginWithNewIdentity(ctx, authProvider, authProviderUser, authMethod)
	}

	user, err := s.userStore.Retrieve(ctx, userIdentities[0].UserID)
	if err != nil {
		return nil, err
	}

	token, err := s.userService.generateJWT(ctx, user, authMethod)
	if err != nil {
		return nil, err
	}

	return &Token{Token: token}, nil
}

func (s *authService) loginWithPassword(ctx *gofr.Context, payload *Login) (*Token, error) {
	if payload.UserName == "" || payload.Password == "" {
		return nil, gofrHTTP.ErrorMissingParam{Params: []string{"userName", "password"}}
	}

	users, err := s.userStore.Index(ctx, &stores.UserFilter{UserName: payload.UserName}, 1, 0)
	if err != nil {
		return nil, err
	}

	if len(users) != 1 {
		return nil, ErrInvalidCredentials
	}

	hmacPassword := users[0].Password

	if !s.userService.isValidHMACPassword(hmacPassword, payload.Password) {
		return nil, ErrInvalidCredentials
	}

	token, err := s.userService.generateJWT(ctx, users[0], PasswordAuth)
	if err != nil {
		return nil, err
	}

	return &Token{Token: token}, nil
}

func (s *authService) loginWithNewIdentity(ctx *gofr.Context, authProvider stores.AuthProvider,
	authProviderUser *authProviders.User, authMethod string) (*Token, error) {
	if authProviderUser.Email == "" {
		return nil, ErrNoLinkedAuthProvider
	}

	users, err := s.userStore.Index(ctx, &stores.UserFilter{Email: authProviderUser.Email}, 0, 0)
	if err != nil {
		return nil, err
	}

	var user *stores.User

	if len(users) > 0 {
		user = users[0]
	} else {
		user, err = s.createUser(ctx, authProviderUser)
		if err != nil {
			return nil, err
		}
	}

	if _, err = s.userIdentityStore.Create(ctx, &stores.UserIdentity{
		UserID:             user.ID,
		AuthProvider:       authProvider,
		AuthProviderUserID: authProviderUser.ID,
		CreatedAt:          time.Now().UTC(),
	}); err != nil {
		return nil, err
	}

	token, err := s.userService.generateJWT(ctx, user, authMethod)
	if err != nil {
		return nil, err
	}

	return &Token{Token: token}, nil
}

func (s *authService) createUser(ctx *gofr.Context, authProviderUser *authProviders.User) (*stores.User, error) {
	b := make([]byte, randomPasswordBytes)
	if _, err := rand.Read(b); err != nil {
		ctx.Logger.Errorf("failed to generate random password for user, err %v", err)

		return nil, ErrInternal
	}

	user, err := s.userService.Create(ctx, &UserCreate{
		Name:     authProviderUser.Name,
		UserName: authProviderUser.Email,
		Password: base64.URLEncoding.EncodeToString(b),
		Email:    authProviderUser.Email,
	})
	if err != nil {
		return nil, err
	}

	return s.userStore.Retrieve(ctx, user.ID)
}

func (*authService) generatePlayUserName() (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	result := make([]byte, playUserNameLength)

	for i := range result {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", ErrInternal
		}

		result[i] = charset[num.Int64()]
	}

	return fmt.Sprintf("play-%s", result), nil
}

func (s *authService) createPlayPortfolio(ctx *gofr.Context, userID int) error {
	return s.portfolioServiceClient.CreatePlayPortfolio(ctx, userID)
}
