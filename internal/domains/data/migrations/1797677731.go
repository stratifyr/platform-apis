package migrations

import "gofr.dev/pkg/gofr/migration"

func SetupInitialSchemas() migration.Migrate {
	return migration.Migrate{
		UP: func(d migration.Datasource) error {
			if _, err := d.SQL.Exec(`CREATE TABLE jobs (
										id INT PRIMARY KEY AUTO_INCREMENT,
										type INT NOT NULL,
										status enum('CREATED', 'COMPLETED', 'FAILED') NOT NULL,
										logs JSON NULL,
										created_at TIMESTAMP NOT NULL,
										updated_at TIMESTAMP NOT NULL,
										
                             			INDEX idx_jobs (status)
									);`); err != nil {
				return err
			}

			return nil
		},
	}
}
