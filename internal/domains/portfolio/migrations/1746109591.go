package migrations

import "gofr.dev/pkg/gofr/migration"

func SetupInitialSchemas() migration.Migrate {
	return migration.Migrate{
		UP: func(d migration.Datasource) error {
			if _, err := d.SQL.Exec(`CREATE TABLE portfolios (
										id INT PRIMARY KEY AUTO_INCREMENT,
										user_id INT NOT NULL,
										name VARCHAR(50) NOT NULL,
										cash_balance DECIMAL(10,2) NOT NULL,
										created_at TIMESTAMP NOT NULL,
										updated_at TIMESTAMP NOT NULL,

                        				INDEX idx_portfolios_user_id (user_id)
									);`); err != nil {
				return err
			}

			if _, err := d.SQL.Exec(`CREATE TABLE universes (
										id INT PRIMARY KEY AUTO_INCREMENT,
										portfolio_id INT NOT NULL,
										name VARCHAR(100) NOT NULL,
										created_at TIMESTAMP NOT NULL,
										updated_at TIMESTAMP NOT NULL,

										CONSTRAINT uk_universes_portfolio_id UNIQUE (portfolio_id),
										CONSTRAINT fk_universes_portfolio_id FOREIGN KEY (portfolio_id) REFERENCES portfolios(id) ON DELETE CASCADE
									);`); err != nil {
				return err
			}

			if _, err := d.SQL.Exec(`CREATE TABLE universe_securities (
                                        id INT PRIMARY KEY AUTO_INCREMENT,
										universe_id INT NOT NULL,
										security_id INT NOT NULL,
										quantity DECIMAL(10,5) NULL,
										avg_price DECIMAL(10,2) NULL,
										created_at TIMESTAMP NOT NULL,
										updated_at TIMESTAMP NOT NULL,

                                        CONSTRAINT fk_universe_securities_universe_id FOREIGN KEY (universe_id) REFERENCES universes(id) ON DELETE CASCADE,
                                        CONSTRAINT uk_universe_securities_universe_security UNIQUE (universe_id, security_id)
									);`); err != nil {
				return err
			}

			if _, err := d.SQL.Exec(`CREATE TABLE strategies (
										id INT PRIMARY KEY AUTO_INCREMENT,
										portfolio_id INT NOT NULL,
										name VARCHAR(100) NOT NULL,
										rebalance_interval INT NOT NULL,
										no_of_holdings INT NOT NULL,
										created_at TIMESTAMP NOT NULL,
										updated_at TIMESTAMP NOT NULL,

										CONSTRAINT uk_strategies_portfolio_id UNIQUE (portfolio_id),
										CONSTRAINT fk_strategies_portfolio_id FOREIGN KEY (portfolio_id) REFERENCES portfolios(id) ON DELETE CASCADE
									);`); err != nil {
				return err
			}

			if _, err := d.SQL.Exec(`CREATE TABLE strategy_metrics (
										id INT PRIMARY KEY AUTO_INCREMENT,
										strategy_id INT NOT NULL,
										metric_id INT NOT NULL,
										weight DECIMAL(10,2) NOT NULL,
										created_at TIMESTAMP NOT NULL,
										updated_at TIMESTAMP NOT NULL,

                                        CONSTRAINT fk_strategy_metrics_strategy_id FOREIGN KEY (strategy_id) REFERENCES strategies(id) ON DELETE CASCADE,
                                        CONSTRAINT uk_strategy_metrics_strategy_metric UNIQUE (strategy_id, metric_id)
									);`); err != nil {
				return err
			}

			return nil
		},
	}
}
