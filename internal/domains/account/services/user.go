package services

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/account/stores"
)

const jwtExpiry = 24 * time.Hour

type UserService interface {
	Read(ctx *gofr.Context, id int) (*User, error)
	Create(ctx *gofr.Context, payload *UserCreate) (*User, error)

	generateHMACPassword(password string) string
	isValidHMACPassword(hash, password string) bool
	generateJWT(ctx *gofr.Context, user *stores.User, authMethod string) (string, error)
}

type User struct {
	ID        int
	Name      string
	UserName  string
	Password  string
	Email     string
	Role      stores.Role
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UserCreate struct {
	Name     string
	UserName string
	Password string
	Email    string
}

type userService struct {
	jwtSecretKey []byte
	pwdSecretKey string
	store        stores.UserStore
}

func NewUserService(jwtSecretKey []byte, pwdSecretKey string, store stores.UserStore) *userService {
	return &userService{
		jwtSecretKey: jwtSecretKey,
		pwdSecretKey: pwdSecretKey,
		store:        store,
	}
}

func (s *userService) Read(ctx *gofr.Context, id int) (*User, error) {
	user, err := s.store.Retrieve(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.buildResp(ctx, user)
}

func (s *userService) Create(ctx *gofr.Context, payload *UserCreate) (*User, error) {
	model := &stores.User{
		Name:      payload.Name,
		UserName:  payload.UserName,
		Password:  s.generateHMACPassword(payload.Password),
		Email:     sql.NullString{String: payload.Email, Valid: payload.Email != ""},
		Role:      stores.Member,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	user, err := s.store.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return s.buildResp(ctx, user)
}

func (*userService) buildResp(_ *gofr.Context, model *stores.User) (*User, error) {
	return &User{
		ID:        model.ID,
		Name:      model.Name,
		UserName:  model.UserName,
		Password:  model.Password,
		Email:     model.Email.String,
		Role:      model.Role,
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}, nil
}

func (s *userService) generateHMACPassword(password string) string {
	key := []byte(s.pwdSecretKey)
	message := []byte(password)
	hash := hmac.New(sha256.New, key)

	hash.Write(message)

	return hex.EncodeToString(hash.Sum(nil))
}

func (s *userService) isValidHMACPassword(hash, password string) bool {
	expectedHash := s.generateHMACPassword(password)

	return hmac.Equal([]byte(hash), []byte(expectedHash))
}

func (s *userService) generateJWT(ctx *gofr.Context, user *stores.User, authMethod string) (string, error) {
	claims := jwt.MapClaims{
		"sub":  strconv.Itoa(user.ID),
		"role": user.Role.String(),
		"auth": authMethod,
		"exp":  time.Now().Add(jwtExpiry).Unix(),
		"iat":  time.Now().Unix(),
	}

	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	token, err := jwtToken.SignedString(s.jwtSecretKey)
	if err != nil {
		ctx.Logger.Errorf("failed to create jwt token for user, err %v", err)

		return "", ErrInternal
	}

	return token, nil
}
