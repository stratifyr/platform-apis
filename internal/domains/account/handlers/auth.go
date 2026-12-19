package handlers

import (
	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/http"
	"gofr.dev/pkg/gofr/http/response"

	"github.com/stratifyr/platform-apis/internal/domains/account/services"
	"github.com/stratifyr/platform-apis/internal/middlewares"
)

type Login struct {
	UserName           string            `json:"userName"`
	Password           string            `json:"password"`
	AuthProvider       string            `json:"authProvider"`
	AuthProviderParams map[string]string `json:"authProviderParams"`
	PlayUser           bool              `json:"playUser"`
}

type Signup struct {
	Name     string `json:"name"`
	UserName string `json:"userName"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

type ResetPassword struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

type Token struct {
	Token string `json:"token"`
}

type authHandler struct {
	svc services.AuthService
}

func NewAuthHandler(svc services.AuthService) *authHandler {
	return &authHandler{svc: svc}
}

func (h *authHandler) Login(ctx *gofr.Context) (any, error) {
	var payload Login

	if err := ctx.Bind(&payload); err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"body"}}
	}

	model := &services.Login{
		UserName:           payload.UserName,
		Password:           payload.Password,
		AuthProvider:       payload.AuthProvider,
		AuthProviderParams: payload.AuthProviderParams,
		PlayUser:           payload.PlayUser,
	}

	token, err := h.svc.Login(ctx, model)
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(Token).FromModel(token),
	}}, nil
}

func (h *authHandler) Signup(ctx *gofr.Context) (any, error) {
	var payload Signup

	if err := ctx.Bind(&payload); err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"body"}}
	}

	model := &services.Signup{
		Name:     payload.Name,
		UserName: payload.UserName,
		Password: payload.Password,
		Email:    payload.Email,
	}

	token, err := h.svc.Signup(ctx, model)
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(Token).FromModel(token),
	}}, nil
}

func (h *authHandler) ResetPassword(ctx *gofr.Context) (any, error) {
	var payload ResetPassword

	if err := ctx.Bind(&payload); err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"body"}}
	}

	model := &services.ResetPassword{
		UserID:      middlewares.GetUserID(ctx),
		OldPassword: payload.OldPassword,
		NewPassword: payload.NewPassword,
	}

	token, err := h.svc.ResetPassword(ctx, model)
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(Token).FromModel(token),
	}}, nil
}

func (*Token) FromModel(model *services.Token) *Token {
	return &Token{
		Token: model.Token,
	}
}
