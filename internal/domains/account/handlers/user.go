package handlers

import (
	"time"

	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/http/response"

	"github.com/stratifyr/platform-apis/internal/domains/account/services"
	"github.com/stratifyr/platform-apis/internal/middlewares"
)

type User struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	UserName  string `json:"userName"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type userHandler struct {
	svc services.UserService
}

func NewUserHandler(svc services.UserService) *userHandler {
	return &userHandler{svc: svc}
}

func (h *userHandler) Read(ctx *gofr.Context) (any, error) {
	user, err := h.svc.Read(ctx, middlewares.GetUserID(ctx))
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(User).FromModel(user),
	}}, nil
}

func (*User) FromModel(model *services.User) *User {
	return &User{
		ID:        model.ID,
		Name:      model.Name,
		UserName:  model.UserName,
		Email:     model.Email,
		Role:      model.Role.String(),
		CreatedAt: model.CreatedAt.Format(time.RFC3339),
		UpdatedAt: model.UpdatedAt.Format(time.RFC3339),
	}
}
