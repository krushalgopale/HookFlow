package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/krushalgopale/HookFlow/internal/models"
)

func GetDashboardSummary(
	db *pgxpool.Pool,
	ctx context.Context,
	environmentID string,
) (models.DashBoardSummary, error) {
	var summary models.DashBoardSummary

	// Count total events
	err := db.QueryRow(
		ctx,
		`SELECT COUNT (*) FROM events WHERE environment_id = $1`,
		environmentID).Scan(
		&summary.TotalEvents,
	)
	if err != nil {
		return summary, err
	}

	err = db.QueryRow(
		ctx,
		`SELECT
            COUNT(*),
            COUNT(*) FILTER (
                WHERE d.status = 'success'
            ),
            COUNT(*) FILTER (
                WHERE d.status = 'failed'
                AND d.next_attempt_at IS NULL
            ),
            COUNT(*) FILTER (
                WHERE d.status = 'pending'
            ),
            COUNT(*) FILTER (
                WHERE d.status = 'failed'
                AND d.next_attempt_at IS NOT NULL
            ),
            COUNT(*) FILTER (
                WHERE d.status = 'failed'
                AND d.next_attempt_at IS NULL
                AND d.attempt_count >= d.max_attempts
            )
         FROM deliveries d
         INNER JOIN events e ON e.id = d.event_id
         WHERE e.environment_id = $1`,
		environmentID,
	).Scan(
		&summary.TotalDeliveries,
		&summary.SuccessfulDeliveries,
		&summary.FailedDeliveries,
		&summary.PendingDeliveries,
		&summary.RetryingDeliveries,
		&summary.RetryExhausted,
	)
	if err != nil {
		return summary, err
	}

	// Count total delivery attempts
	err = db.QueryRow(
		ctx,
		`SELECT COUNT(*)
         FROM delivery_attempts da
         INNER JOIN deliveries d ON d.id = da.delivery_id
         INNER JOIN events e ON e.id = d.event_id
         WHERE e.environment_id = $1`,
		environmentID,
	).Scan(&summary.TotalAttempts)
	if err != nil {
		return summary, err
	}

	// Calculate success rate
	completedDeliveries := summary.SuccessfulDeliveries +
		summary.FailedDeliveries

	if completedDeliveries > 0 {
		summary.SuccessRate =
			float64(summary.SuccessfulDeliveries) /
				float64(completedDeliveries) * 100
	}

	return summary, nil
}

func GetDashboardMetrics(
	db *pgxpool.Pool,
	ctx context.Context,
	environmentID string,
	timeRange string,
) (models.DashboardMetrics, error) {
	metrics := models.DashboardMetrics{
		Range:      timeRange,
		Events:     []models.EventMetric{},
		Deliveries: []models.DeliveryMetric{},
		Attempts:   []models.AttemptMetric{},
	}

	var interval string
	var step string
	var from time.Time

	now := time.Now().UTC()

	switch timeRange {
	case "24h":
		interval = "hour"
		step = "1 hour"
		from = now.Add(-24 * time.Hour)

	case "7d":
		interval = "day"
		step = "24 hours"
		from = now.AddDate(0, 0, -7)

	case "30d":
		interval = "day"
		step = "24 hours"
		from = now.AddDate(0, 0, -30)

	default:
		return metrics, fmt.Errorf("invalid time range")
	}

	metrics.Interval = interval

	// Event metrics
	eventRows, err := db.Query(
		ctx,
		`SELECT
            b.bucket,
            COALESCE(em.total_events, 0)
         FROM generate_series(
            DATE_TRUNC($1, $3::timestamptz, 'UTC'),
            DATE_TRUNC($1, $4::timestamptz, 'UTC'),
            $5::interval
         ) AS b(bucket)
         LEFT JOIN (
            SELECT
                DATE_TRUNC($1, created_at, 'UTC') AS bucket,
                COUNT(*) AS total_events
            FROM events
            WHERE environment_id = $2
            AND created_at >= $3
            AND created_at <= $4
            GROUP BY bucket
         ) AS em ON em.bucket = b.bucket
         ORDER BY b.bucket ASC`,
		interval,
		environmentID,
		from,
		now,
		step,
	)
	if err != nil {
		return metrics, err
	}
	defer eventRows.Close()

	for eventRows.Next() {
		var metric models.EventMetric

		err := eventRows.Scan(
			&metric.Timestamp,
			&metric.TotalEvents,
		)
		if err != nil {
			return metrics, err
		}

		metrics.Events = append(metrics.Events, metric)
	}

	if err := eventRows.Err(); err != nil {
		return metrics, err
	}

	// Delivery metrics
	deliveryRows, err := db.Query(
		ctx,
		`SELECT
            b.bucket,
            COALESCE(dm.total_deliveries, 0),
            COALESCE(dm.successful_deliveries, 0),
            COALESCE(dm.failed_deliveries, 0),
            COALESCE(dm.pending_deliveries, 0),
            COALESCE(dm.retrying_deliveries, 0)
         FROM generate_series(
            DATE_TRUNC($1, $3::timestamptz, 'UTC'),
            DATE_TRUNC($1, $4::timestamptz, 'UTC'),
            $5::interval
         ) AS b(bucket)
         LEFT JOIN (
            SELECT
                DATE_TRUNC($1, d.created_at, 'UTC') AS bucket,
                COUNT(*) AS total_deliveries,
                COUNT(*) FILTER (
                    WHERE d.status = 'success'
                ) AS successful_deliveries,
                COUNT(*) FILTER (
                    WHERE d.status = 'failed'
                    AND d.next_attempt_at IS NULL
                ) AS failed_deliveries,
                COUNT(*) FILTER (
                    WHERE d.status = 'pending'
                ) AS pending_deliveries,
                COUNT(*) FILTER (
                    WHERE d.status = 'failed'
                    AND d.next_attempt_at IS NOT NULL
                ) AS retrying_deliveries
            FROM deliveries d
            INNER JOIN events e ON e.id = d.event_id
            WHERE e.environment_id = $2
            AND d.created_at >= $3
            AND d.created_at <= $4
            GROUP BY bucket
         ) AS dm ON dm.bucket = b.bucket
         ORDER BY b.bucket ASC`,
		interval,
		environmentID,
		from,
		now,
		step,
	)
	if err != nil {
		return metrics, err
	}
	defer deliveryRows.Close()

	for deliveryRows.Next() {
		var metric models.DeliveryMetric

		err := deliveryRows.Scan(
			&metric.Timestamp,
			&metric.TotalDeliveries,
			&metric.SuccessfulDeliveries,
			&metric.FailedDeliveries,
			&metric.PendingDeliveries,
			&metric.RetryingDeliveries,
		)
		if err != nil {
			return metrics, err
		}

		metrics.Deliveries = append(metrics.Deliveries, metric)
	}

	if err := deliveryRows.Err(); err != nil {
		return metrics, err
	}

	// Delivery attempt metrics
	attemptRows, err := db.Query(
		ctx,
		`SELECT
            b.bucket,
            COALESCE(am.total_attempts, 0),
            COALESCE(am.successful_attempts, 0),
            COALESCE(am.failed_attempts, 0)
         FROM generate_series(
            DATE_TRUNC($1, $3::timestamptz, 'UTC'),
            DATE_TRUNC($1, $4::timestamptz, 'UTC'),
            $5::interval
         ) AS b(bucket)
         LEFT JOIN (
            SELECT
                DATE_TRUNC($1, da.created_at, 'UTC') AS bucket,
                COUNT(*) AS total_attempts,
                COUNT(*) FILTER (
                    WHERE da.status = 'success'
                ) AS successful_attempts,
                COUNT(*) FILTER (
                    WHERE da.status = 'failed'
                ) AS failed_attempts
            FROM delivery_attempts da
            INNER JOIN deliveries d ON d.id = da.delivery_id
            INNER JOIN events e ON e.id = d.event_id
            WHERE e.environment_id = $2
            AND da.created_at >= $3
            AND da.created_at <= $4
            GROUP BY bucket
         ) AS am ON am.bucket = b.bucket
         ORDER BY b.bucket ASC`,
		interval,
		environmentID,
		from,
		now,
		step,
	)
	if err != nil {
		return metrics, err
	}
	defer attemptRows.Close()

	for attemptRows.Next() {
		var metric models.AttemptMetric

		err := attemptRows.Scan(
			&metric.Timestamp,
			&metric.TotalAttempts,
			&metric.SuccessfulAttempts,
			&metric.FailedAttempts,
		)
		if err != nil {
			return metrics, err
		}

		metrics.Attempts = append(metrics.Attempts, metric)
	}

	if err := attemptRows.Err(); err != nil {
		return metrics, err
	}

	return metrics, nil
}
