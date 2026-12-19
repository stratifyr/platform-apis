package authproviders

import (
	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/config"

	"github.com/stratifyr/platform-apis/internal/domains/account/stores"
)

type AuthProvider interface {
	Authorize(ctx *gofr.Context, params map[string]string) (*User, error)
}

type User struct {
	ID    string
	Name  string
	Email string
}

func NewGateway(cfg config.Config) *Gateway {
	return &Gateway{
		google: NewGoogleClient(cfg),
	}
}

type Gateway struct {
	google AuthProvider
}

func (g *Gateway) GetClient(authProvider stores.AuthProvider) (AuthProvider, error) {
	switch authProvider {
	case stores.Google:
		return g.google, nil
	default:
		return nil, ErrUnsupportedAuthProvider
	}
}
