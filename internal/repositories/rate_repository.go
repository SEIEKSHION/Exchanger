package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/SEIEKSHION/Exchanger/internal/models"
	"github.com/go-redis/redis/v8"

	_ "github.com/lib/pq"
)

type RateRepository struct {
	db            *sql.DB
	redis         *redis.Client
	cacheDuration time.Duration
}

func NewRateRepository(db *sql.DB, redis *redis.Client, cacheExpirationMinutes int) *RateRepository {
	return &RateRepository{
		db:            db,
		redis:         redis,
		cacheDuration: time.Duration(cacheExpirationMinutes) * time.Minute,
	}
}

func (r *RateRepository) GetRate(from, to string) (float64, error) {
	// Попробуем получить курс из кэша
	cacheKey := fmt.Sprintf("rate:%s:%s", from, to)
	cachedRate, err := r.redis.Get(context.Background(), cacheKey).Float64()
	if err == nil {
		// Курс найден в кэше
		return cachedRate, nil
	}

	// Если в кэше нет, ищем в базе данных
	query := `
        SELECT rate
        FROM exchange_rates
        WHERE from_code = $1 AND to_code = $2
        ORDER BY timestamp DESC
        LIMIT 1
    `

	var rate float64
	err = r.db.QueryRow(query, from, to).Scan(&rate)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("exchange rate not found for %s to %s", from, to)
		}
		return 0, err
	}

	// Сохраняем в кэш
	r.redis.Set(context.Background(), cacheKey, rate, r.cacheDuration)

	return rate, nil
}

func (r *RateRepository) SaveRate(rate models.ExchangeRate) error {
	// Сохраняем в базу данных
	query := `
        INSERT INTO exchange_rates (from_code, to_code, rate, source, timestamp)
        VALUES ($1, $2, $3, $4, $5)
    `

	_, err := r.db.Exec(query, rate.FromCode, rate.ToCode, rate.Rate, rate.Source, rate.Timestamp)
	if err != nil {
		return err
	}

	// Обновляем кэш
	cacheKey := fmt.Sprintf("rate:%s:%s", rate.FromCode, rate.ToCode)
	r.redis.Set(context.Background(), cacheKey, rate.Rate, r.cacheDuration)

	return nil
}

func (r *RateRepository) GetHistoricalRates(from, to string, days int) ([]models.HistoricalRate, error) {
	query := `
        SELECT timestamp, rate
        FROM exchange_rates
        WHERE from_code = $1 AND to_code = $2
        AND timestamp >= NOW() - INTERVAL '1 day' * $3
        ORDER BY timestamp ASC
    `

	rows, err := r.db.Query(query, from, to, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var historicalRates []models.HistoricalRate
	for rows.Next() {
		var hr models.HistoricalRate
		err := rows.Scan(&hr.Timestamp, &hr.Rate)
		if err != nil {
			return nil, err
		}
		historicalRates = append(historicalRates, hr)
	}

	return historicalRates, nil
}
