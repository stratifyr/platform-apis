package main

import (
	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/account"
	data "github.com/stratifyr/platform-apis/internal/domains/data"
	"github.com/stratifyr/platform-apis/internal/domains/portfolio"
	"github.com/stratifyr/platform-apis/internal/domains/security"
	"github.com/stratifyr/platform-apis/internal/middlewares"
	"github.com/stratifyr/platform-apis/internal/migrations"
)

func main() {
	app := gofr.New()

	app.Migrate(migrations.All())
	app.UseMiddleware(middlewares.Auth(app))

	account.Register(app)
	security.Register(app)
	data.Register(app)
	portfolio.Register(app)

	app.Run()
}
