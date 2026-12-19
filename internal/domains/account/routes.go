package account

import (
	"encoding/base64"

	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/account/handlers"
	"github.com/stratifyr/platform-apis/internal/domains/account/services"
	"github.com/stratifyr/platform-apis/internal/domains/account/services/auth-providers"
	"github.com/stratifyr/platform-apis/internal/domains/account/stores"
	"github.com/stratifyr/platform-apis/internal/domains/portfolio/client"
)

func Register(app *gofr.App) {
	app.AddHTTPService("oauth2-googleapis", app.Config.Get("GOOGLE_OAUTH_API_HOST"))

	jwtSecretKey, err := base64.StdEncoding.DecodeString(app.Config.Get("JWT_SECRET_KEY"))
	if err != nil {
		app.Logger().Fatalf("invalid JWT_SECRET_KEY: %v", err)
	}

	if len(jwtSecretKey) == 0 {
		app.Logger().Fatal("missing JWT_SECRET_KEY")
	}

	pwdSecretKey := app.Config.Get("PASSWORD_HMAC_SECRET_KEY")
	if pwdSecretKey == "" {
		app.Logger().Fatal("missing PASSWORD_HMAC_SECRET_KEY")
	}

	portfolioClient := client.NewPortfolioClient()

	userStore := stores.NewUserStore()
	userIdentityStore := stores.NewUserIdentityStore()

	userService := services.NewUserService(jwtSecretKey, pwdSecretKey, userStore)
	authService := services.NewAuthService(authproviders.NewGateway(app.Config), userService, userIdentityStore, userStore, portfolioClient)

	userHandler := handlers.NewUserHandler(userService)
	authHandler := handlers.NewAuthHandler(authService)

	app.GET("/me", userHandler.Read)
	app.POST("/login", authHandler.Login)
	app.POST("/signup", authHandler.Signup)
	app.POST("/reset-password", authHandler.ResetPassword)
}
