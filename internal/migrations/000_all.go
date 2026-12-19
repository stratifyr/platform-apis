package migrations

import (
	"gofr.dev/pkg/gofr/migration"

	account "github.com/stratifyr/platform-apis/internal/domains/account/migrations"
	data "github.com/stratifyr/platform-apis/internal/domains/data/migrations"
	portfolio "github.com/stratifyr/platform-apis/internal/domains/portfolio/migrations"
	security "github.com/stratifyr/platform-apis/internal/domains/security/migrations"
)

func All() map[int64]migration.Migrate {
	return map[int64]migration.Migrate{
		1742025361: account.SetupInitialSchemas(),
		1742025362: security.SetupInitialSchemas(),
		1746109591: portfolio.SetupInitialSchemas(),
		1797677731: data.SetupInitialSchemas(),
	}
}
