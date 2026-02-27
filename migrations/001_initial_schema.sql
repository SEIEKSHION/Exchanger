-- +migrate Up
CREATE TABLE IF NOT EXISTS currencies (
                                          id SERIAL PRIMARY KEY,
                                          code VARCHAR(3) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    symbol VARCHAR(5),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

CREATE TABLE IF NOT EXISTS exchange_rates (
                                              id SERIAL PRIMARY KEY,
                                              from_code VARCHAR(3) NOT NULL,
    to_code VARCHAR(3) NOT NULL,
    rate DECIMAL(15, 8) NOT NULL,
    source VARCHAR(100),
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (from_code) REFERENCES currencies(code),
    FOREIGN KEY (to_code) REFERENCES currencies(code)
    );

CREATE INDEX idx_exchange_rates_from_to ON exchange_rates (from_code, to_code);
CREATE INDEX idx_exchange_rates_timestamp ON exchange_rates (timestamp);

CREATE TABLE IF NOT EXISTS conversion_history (
                                                  id SERIAL PRIMARY KEY,
                                                  from_code VARCHAR(3) NOT NULL,
    to_code VARCHAR(3) NOT NULL,
    amount DECIMAL(15, 2) NOT NULL,
    result DECIMAL(15, 2) NOT NULL,
    rate DECIMAL(15, 8) NOT NULL,
    user_id INTEGER,
    ip VARCHAR(45),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (from_code) REFERENCES currencies(code),
    FOREIGN KEY (to_code) REFERENCES currencies(code)
    );

INSERT INTO currencies (code, name, symbol) VALUES
                                                ('USD', 'US Dollar', '$'),
                                                ('EUR', 'Euro', '€'),
                                                ('GBP', 'British Pound', '£'),
                                                ('JPY', 'Japanese Yen', '¥'),
                                                ('RUB', 'Russian Ruble', '₽'),
                                                ('CNY', 'Chinese Yuan', '¥'),
                                                ('CAD', 'Canadian Dollar', 'C$'),
                                                ('AUD', 'Australian Dollar', 'A$'),
                                                ('CHF', 'Swiss Franc', 'Fr'),
                                                ('INR', 'Indian Rupee', '₹');

-- +migrate Down
DROP TABLE IF EXISTS conversion_history;
DROP TABLE IF EXISTS exchange_rates;
DROP TABLE IF EXISTS currencies;