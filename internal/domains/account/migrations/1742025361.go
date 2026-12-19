package migrations

import "gofr.dev/pkg/gofr/migration"

func SetupInitialSchemas() migration.Migrate {
	return migration.Migrate{
		UP: func(d migration.Datasource) error {
			if _, err := d.SQL.Exec(`CREATE TABLE users (
										id INT AUTO_INCREMENT PRIMARY KEY,
										name VARCHAR(100) NOT NULL,
										username VARCHAR(50),
										password VARCHAR(100) NOT NULL,
										email VARCHAR(200) UNIQUE,
										role INT NOT NULL,
										created_at TIMESTAMP NOT NULL,
										updated_at TIMESTAMP NOT NULL,

										CONSTRAINT uk_users_username UNIQUE (username)
									);`); err != nil {
				return err
			}

			if _, err := d.SQL.Exec(`CREATE TABLE user_identities (
										id INT AUTO_INCREMENT PRIMARY KEY,
										user_id INT NOT NULL,
										auth_provider INT NOT NULL,
										auth_provider_user_id VARCHAR(255) NOT NULL,
										created_at TIMESTAMP NOT NULL,

										CONSTRAINT uk_user_identities_user_auth_provider UNIQUE (user_id, auth_provider),
										CONSTRAINT uk_user_identities_auth_provider_auth_provider_user_id UNIQUE (auth_provider, auth_provider_user_id),
										CONSTRAINT fk_user_identities_user_id FOREIGN KEY (user_id) REFERENCES users(id)
									);`); err != nil {
				return err
			}

			return nil
		},
	}
}
