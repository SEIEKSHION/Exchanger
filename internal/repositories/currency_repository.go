package repositories

import (
	"database/sql"

	"github.com/SEIEKSHION/Exchanger/internal/models"

	_ "github.com/lib/pq"
)

type CurrencyRepository struct {
	db *sql.DB
}

func NewCurrencyRepository(db *sql.DB) *CurrencyRepository {
	return &CurrencyRepository{db: db}
}

func (r *CurrencyRepository) GetAll() ([]models.Currency, error) {
	query := `
        SELECT id, code, name, symbol, created_at, updated_at
        FROM currencies
        ORDER BY code
    `

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var currencies []models.Currency
	for rows.Next() {
		var currency models.Currency
		err := rows.Scan(
			&currency.ID,
			&currency.Code,
			&currency.Name,
			&currency.Symbol,
			&currency.CreatedAt,
			&currency.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		currencies = append(currencies, currency)
	}

	return currencies, nil
}

func (r *CurrencyRepository) GetByCode(code string) (*models.Currency, error) {
	query := `
        SELECT id, code, name, symbol, created_at, updated_at
        FROM currencies
        WHERE code = $1
    `

	var currency models.Currency
	err := r.db.QueryRow(query, code).Scan(
		&currency.ID,
		&currency.Code,
		&currency.Name,
		&currency.Symbol,
		&currency.CreatedAt,
		&currency.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &currency, nil
}

func (r *CurrencyRepository) Create(currency *models.Currency) error {
	query := `
        INSERT INTO currencies (code, name, symbol)
        VALUES ($1, $2, $3)
        RETURNING id, created_at, updated_at
    `

	err := r.db.QueryRow(
		query,
		currency.Code,
		currency.Name,
		currency.Symbol,
	).Scan(
		&currency.ID,
		&currency.CreatedAt,
		&currency.UpdatedAt,
	)

	return err
}
