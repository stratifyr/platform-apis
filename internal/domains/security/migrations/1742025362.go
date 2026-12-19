package migrations

import "gofr.dev/pkg/gofr/migration"

func SetupInitialSchemas() migration.Migrate {
	return migration.Migrate{
		UP: func(d migration.Datasource) error {
			if _, err := d.SQL.Exec(`CREATE TABLE exchanges (
										id INT PRIMARY KEY AUTO_INCREMENT,
										name VARCHAR(50) NOT NULL UNIQUE,
										currency INT NOT NULL,
										forex_rate DECIMAL(10,2) NOT NULL,
										created_at TIMESTAMP NOT NULL,
										updated_at TIMESTAMP NOT NULL
									);`); err != nil {
				return err
			}

			if _, err := d.SQL.Exec(`CREATE TABLE securities (
										id INT PRIMARY KEY AUTO_INCREMENT,
										exchange_id INT NOT NULL,
										isin VARCHAR(50) NOT NULL,
										symbol VARCHAR(50) NOT NULL UNIQUE,
										industry INT NOT NULL,
										name VARCHAR(100) NOT NULL,
										image VARCHAR(200) NOT NULL,
										ltp DECIMAL(10,2) NOT NULL,
										volume BIGINT NOT NULL,
										free_float_shares BIGINT NOT NULL,
										created_at TIMESTAMP NOT NULL,
										updated_at TIMESTAMP NOT NULL,
										
										CONSTRAINT fk_securities_exchange_id FOREIGN KEY (exchange_id) REFERENCES exchanges(id)
									);`); err != nil {
				return err
			}

			if _, err := d.SQL.Exec(`CREATE TABLE security_stats (
										id INT PRIMARY KEY AUTO_INCREMENT,
										security_id INT NOT NULL,
										date DATE NOT NULL,
										open DECIMAL(10,2) NOT NULL,
										close DECIMAL(10,2) NOT NULL,
										high DECIMAL(10,2) NOT NULL,
										low DECIMAL(10,2) NOT NULL,
										volume BIGINT NOT NULL,
										created_at TIMESTAMP NOT NULL,
										updated_at TIMESTAMP NOT NULL,
                             
                                        CONSTRAINT uk_security_stats_security_id_date UNIQUE (security_id, date),
										CONSTRAINT fk_security_stats_security_id FOREIGN KEY (security_id) REFERENCES securities(id),
                                        INDEX idx_security_stats_security_id_date (security_id, date)
									);`); err != nil {
				return err
			}

			if _, err := d.SQL.Exec(`CREATE TABLE indices (
										id INT PRIMARY KEY AUTO_INCREMENT,
										exchange_id INT NULL,
										name VARCHAR(100) NOT NULL UNIQUE,
										value DECIMAL(10,2) NOT NULL,
										created_at TIMESTAMP NOT NULL,
										updated_at TIMESTAMP NOT NULL,
										
										CONSTRAINT fk_indices_exchange_id FOREIGN KEY (exchange_id) REFERENCES exchanges(id)
									);`); err != nil {
				return err
			}

			if _, err := d.SQL.Exec(`CREATE TABLE index_stats (
										id INT PRIMARY KEY AUTO_INCREMENT,
										index_id INT NOT NULL,
										date DATE NOT NULL,
										open DECIMAL(10,2) NOT NULL,
										close DECIMAL(10,2) NOT NULL,
										high DECIMAL(10,2) NOT NULL,
										low DECIMAL(10,2) NOT NULL,
										created_at TIMESTAMP NOT NULL,
										updated_at TIMESTAMP NOT NULL,
                             
                                        CONSTRAINT uk_index_stats_index_date UNIQUE (index_id, date),
										CONSTRAINT fk_index_stats_index_id FOREIGN KEY (index_id) REFERENCES indices(id),
                                        INDEX idx_index_stats_index_id_date (index_id, date)
									);`); err != nil {
				return err
			}

			if _, err := d.SQL.Exec(`CREATE TABLE index_constituents (
                                        id INT PRIMARY KEY AUTO_INCREMENT,
										index_id INT NOT NULL,
										security_id INT NOT NULL,
										
                                        CONSTRAINT fk_index_constituents_index_id FOREIGN KEY (index_id) REFERENCES indices(id) ON DELETE CASCADE,
                                        CONSTRAINT fk_index_constituents_security_id FOREIGN KEY (security_id) REFERENCES securities(id),
                                        CONSTRAINT uk_index_constituents_index_security UNIQUE (index_id, security_id)
									);`); err != nil {
				return err
			}

			if _, err := d.SQL.Exec(`CREATE TABLE market_holidays (
										id INT PRIMARY KEY AUTO_INCREMENT,
										exchange_id INT NULL,
										date DATE NOT NULL,
										description VARCHAR(100) NOT NULL,
										created_at TIMESTAMP NOT NULL,
										updated_at TIMESTAMP NOT NULL,
										
                             			CONSTRAINT uk_market_holidays_exchange_id_date UNIQUE (exchange_id, date),
                             			CONSTRAINT fk_market_holidays_exchange_id FOREIGN KEY (exchange_id) REFERENCES exchanges(id)
									);`); err != nil {
				return err
			}

			return nil
		},
	}
}
