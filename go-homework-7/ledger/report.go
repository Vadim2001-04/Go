package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

// ReportSummary contains spending totals for a requested date interval.
type ReportSummary struct {
	From       string             `json:"from"`
	To         string             `json:"to"`
	Total      float64            `json:"total"`
	ByCategory map[string]float64 `json:"by_category"`
}

// GetReportSummary returns an aggregated report, using Redis as a short-lived cache.
func redisNil() error { return redis.Nil }

func logCache(status, detail string) { log.Printf("Redis report cache %s: %s", status, detail) }

func GetReportSummary(ctx context.Context, from, to string) (ReportSummary, error) {
	if _, err := time.Parse("2006-01-02", from); err != nil {
		return ReportSummary{}, errors.New("from must use YYYY-MM-DD format")
	}
	if _, err := time.Parse("2006-01-02", to); err != nil {
		return ReportSummary{}, errors.New("to must use YYYY-MM-DD format")
	}
	if from > to {
		return ReportSummary{}, errors.New("from date must not be after to date")
	}
	if db == nil {
		return ReportSummary{}, errors.New("database is not initialized")
	}

	cacheKey := fmt.Sprintf("report:summary:%s:%s", from, to)
	if redisClient != nil {
		cached, err := redisClient.Get(ctx, cacheKey).Result()
		if err == nil {
			var report ReportSummary
			if json.Unmarshal([]byte(cached), &report) == nil {
				logCache("hit", cacheKey)
				return report, nil
			}
			logCache("invalid cache entry", cacheKey)
		} else if err != redisNil() {
			logCache("read error", err.Error())
		}
	}

	report := ReportSummary{
		From:       from,
		To:         to,
		ByCategory: make(map[string]float64),
	}

	rows, err := db.QueryContext(ctx,
		`SELECT category, COALESCE(SUM(amount), 0)
		 FROM expenses
		 WHERE date >= $1 AND date <= $2
		 GROUP BY category
		 ORDER BY category`,
		from, to,
	)
	if err != nil {
		return ReportSummary{}, fmt.Errorf("query report summary: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var category string
		var amount float64
		if err := rows.Scan(&category, &amount); err != nil {
			return ReportSummary{}, fmt.Errorf("scan report row: %w", err)
		}
		report.ByCategory[category] = amount
		report.Total += amount
	}
	if err := rows.Err(); err != nil {
		return ReportSummary{}, fmt.Errorf("iterate report rows: %w", err)
	}

	if redisClient != nil {
		if encoded, err := json.Marshal(report); err == nil {
			if err := redisClient.Set(ctx, cacheKey, encoded, 30*time.Second).Err(); err != nil {
				logCache("write error", err.Error())
			} else {
				logCache("miss; value cached", cacheKey)
			}
		}
	}
	return report, nil
}
