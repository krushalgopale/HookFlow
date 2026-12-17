package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/krushalgopale/HookFlow/internal/models"
)

// Deliveries
func SaveDelivery(
	db *pgxpool.Pool,
	ctx context.Context,
	deliveryID string,
	eventID string,
	destinationID string,
) error {
	_, err := db.Exec(
		ctx,
		`INSERT INTO deliveries (id, event_id, destination_id, status) VALUES ($1, $2, $3, $4)`,
		deliveryID,
		eventID,
		destinationID,
		"pending",
	)

	return err
}

func GetDeliveryByEnvironment(
	db *pgxpool.Pool,
	ctx context.Context,
	deliveryID string,
	environmentID string,
) (models.Delivery, error) {
	var delivery models.Delivery

	err := db.QueryRow(
		ctx,
		`SELECT d.id, d.event_id, d.destination_id, e.type, dest.name, d.status, d.response_status, d.response_body, d.error, d.attempt_count, d.created_at, d.updated_at FROM deliveries d INNER JOIN destinations dest ON d.destination_id = dest.id INNER JOIN events e ON d.event_id = e.id WHERE d.id = $1 AND e.environment_id = $2`,
		deliveryID,
		environmentID,
	).Scan(
		&delivery.ID,
		&delivery.EventID,
		&delivery.DestinationID,
		&delivery.EventType,
		&delivery.DestinationName,
		&delivery.Status,
		&delivery.ResponseStatus,
		&delivery.ResponseBody,
		&delivery.Error,
		&delivery.AttemptCount,
		&delivery.CreatedAt,
		&delivery.UpdatedAt,
	)
	if err != nil {
		return models.Delivery{}, err
	}

	return delivery, nil
}

func ListDeliveriesByEnvironment(
	db *pgxpool.Pool,
	ctx context.Context,
	environmentID string,
	status string,
	destinationName string,
	from *time.Time,
	to *time.Time,
	responseStatus *int,
	retryExhausted *bool,
	limit int,
	offset int,
) ([]models.DeliveryListItem, int, error) {
	rows, err := db.Query(
		ctx,
		`SELECT d.id, d.status, e.type, dest.name, d.created_at FROM deliveries d INNER JOIN destinations dest ON dest.id = d.destination_id INNER JOIN events e ON d.event_id = e.id WHERE e.environment_id = $1 AND ($2 = '' OR d.status = $2) AND ($3 = '' OR LOWER(dest.name) = LOWER($3)) AND ($4::timestamptz IS NULL OR d.created_at >= $4) AND ($5::timestamptz IS NULL OR d.created_at <= $5) AND ($6::integer IS NULL OR d.response_status = $6) AND ($7::boolean IS NULL OR ($7 = TRUE AND d.status = 'failed' AND d.attempt_count >= d.max_attempts) OR ($7 = FALSE AND NOT (d.status = 'failed' AND d.attempt_count >= d.max_attempts))) ORDER BY d.created_at DESC LIMIT $8 OFFSET $9`,
		environmentID,
		status,
		destinationName,
		from,
		to,
		responseStatus,
		retryExhausted,
		limit,
		offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var deliveries []models.DeliveryListItem

	for rows.Next() {
		var delivery models.DeliveryListItem

		err := rows.Scan(
			&delivery.ID,
			&delivery.Status,
			&delivery.EventType,
			&delivery.DestinationName,
			&delivery.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		deliveries = append(deliveries, delivery)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var total int

	err = db.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM deliveries d INNER JOIN destinations dest ON dest.id = d.destination_id INNER JOIN events e ON d.event_id = e.id WHERE e.environment_id = $1 AND ($2 = '' OR d.status = $2) AND ($3 = '' OR LOWER(dest.name) = LOWER($3)) AND ($4::timestamptz IS NULL OR d.created_at >= $4) AND ($5::timestamptz IS NULL OR d.created_at <= $5) AND ($6::integer IS NULL OR d.response_status = $6) AND ($7::boolean IS NULL OR ($7 = TRUE AND d.status = 'failed' AND d.attempt_count >= d.max_attempts) OR ($7 = FALSE AND NOT (d.status = 'failed' AND d.attempt_count >= d.max_attempts)))`,
		environmentID,
		status,
		destinationName,
		from,
		to,
		responseStatus,
		retryExhausted,
		).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return deliveries, total, nil
}

func GetDeliveryByEvent(
	db *pgxpool.Pool,
	ctx context.Context,
	deliveryID string,
	eventID string,
	environmentID string,
) (models.Delivery, error) {
	var delivery models.Delivery
	err := db.QueryRow(
		ctx,
		`SELECT d.id, d.event_id, d.destination_id, e.type, dest.name, d.status, d.response_status, d.response_body, d.error, d.attempt_count, d.created_at, d.updated_at FROM deliveries d INNER JOIN destinations dest ON d.destination_id = dest.id INNER JOIN events e ON d.event_id = e.id WHERE d.id = $1 AND d.event_id = $2 AND e.environment_id = $3`,
		deliveryID,
		eventID,
		environmentID,
	).Scan(
		&delivery.ID,
		&delivery.EventID,
		&delivery.DestinationID,
		&delivery.EventType,
		&delivery.DestinationName,
		&delivery.Status,
		&delivery.ResponseStatus,
		&delivery.ResponseBody,
		&delivery.Error,
		&delivery.AttemptCount,
		&delivery.CreatedAt,
		&delivery.UpdatedAt,
	)
	if err != nil {
		return models.Delivery{}, err
	}

	return delivery, nil
}

func ListDeliveriesByEvent(
	db *pgxpool.Pool,
	ctx context.Context,
	eventID string,
	environmentID string,
	status string,
	destinationName string,
	from *time.Time,
	to *time.Time,
	responseStatus *int,
) ([]models.DeliveryListItem, error) {
	rows, err := db.Query(
		ctx,
		`SELECT d.id, d.status, e.type, dest.name, d.created_at FROM deliveries d INNER JOIN destinations dest ON d.destination_id = dest.id INNER JOIN events e ON d.event_id = e.id WHERE d.event_id = $1 AND e.environment_id = $2 AND ($3 = '' OR d.status = $3) AND ($4 = '' OR LOWER(dest.name) = LOWER($4)) AND ($5::timestamptz IS NULL OR d.created_at >= $5) AND ($6::timestamptz IS NULL OR d.created_at <= $6) AND ($7::integer IS NULL OR d.response_status = $7) ORDER BY d.created_at DESC`,
		eventID,
		environmentID,
		status,
		destinationName,
		from,
		to,
		responseStatus,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var deliveries []models.DeliveryListItem
	for rows.Next() {
		var delivery models.DeliveryListItem

		err := rows.Scan(
			&delivery.ID,
			&delivery.Status,
			&delivery.EventType,
			&delivery.DestinationName,
			&delivery.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		deliveries = append(deliveries, delivery)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return deliveries, nil
}

// Delivery Execution
func UpdateDeliveryResults(
	db *pgxpool.Pool,
	ctx context.Context,
	deliveryID string,
	status string,
	responseStatus *int,
	responseBody *string,
	deliveryError *string,
	nextAttemptAt *time.Time,
) error {
	result, err := db.Exec(
		ctx,
		`UPDATE deliveries SET status = $1, response_status = $2, response_body = $3, error = $4, attempt_count = attempt_count + 1, next_attempt_at = $5, updated_at = CURRENT_TIMESTAMP WHERE id = $6`,
		status,
		responseStatus,
		responseBody,
		deliveryError,
		nextAttemptAt,
		deliveryID,
	)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func GetDeliveryForExecution(
	db *pgxpool.Pool,
	ctx context.Context,
	deliveryID string,
) (models.Delivery, error) {
	var delivery models.Delivery
	err := db.QueryRow(
		ctx,
		`SELECT id, event_id, destination_id, status, attempt_count, max_attempts, next_attempt_at FROM deliveries WHERE id = $1`,
		deliveryID,
	).Scan(
		&delivery.ID,
		&delivery.EventID,
		&delivery.DestinationID,
		&delivery.Status,
		&delivery.AttemptCount,
		&delivery.MaxAttempts,
		&delivery.NextAttemptAt,
	)
	if err != nil {
		return models.Delivery{}, err
	}

	return delivery, nil
}

// Delivery Attempts

func SaveDeliveryAttempt(
	db *pgxpool.Pool,
	ctx context.Context,
	attempt models.DeliveryAttempt,
) error {
	_, err := db.Exec(
		ctx,
		`INSERT INTO delivery_attempts (id, delivery_id, attempt_number, status, response_status, response_body, error) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		attempt.ID,
		attempt.DeliveryID,
		attempt.AttemptNumber,
		attempt.Status,
		attempt.ResponseStatus,
		attempt.ResponseBody,
		attempt.Error,
	)
	if err != nil {
		return err
	}

	return nil
}

func ListDeliveryAttemptByDeliveryID(
	db *pgxpool.Pool,
	ctx context.Context,
	deliveryID string,
	environmentID string,
	status string,
	destinationName string,
	from *time.Time,
	to *time.Time,
	responseStatus *int,
	limit int,
	offset int,
) ([]models.DeliveryAttemptListItem, int, error) {
	rows, err := db.Query(
		ctx,
		`SELECT da.id, dest.name, da.attempt_number, da.status, da.created_at FROM delivery_attempts da INNER JOIN deliveries d ON d.id = da.delivery_id INNER JOIN destinations dest ON d.destination_id = dest.id WHERE da.delivery_id = $1 AND dest.environment_id = $2 AND ($3 = '' OR da.status = $3) AND ($4 = '' OR LOWER(dest.name) = LOWER($4)) AND ($5::timestamptz IS NULL OR da.created_at >= $5) AND ($6::timestamptz IS NULL OR da.created_at <= $6) AND ($7::integer IS NULL OR da.response_status = $7) ORDER BY da.attempt_number ASC LIMIT $8 OFFSET $9`,
		deliveryID,
		environmentID,
		status,
		destinationName,
		from,
		to,
		responseStatus,
		limit,
		offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var deliveryAttempts []models.DeliveryAttemptListItem

	for rows.Next() {
		var deliveryAttempt models.DeliveryAttemptListItem

		err := rows.Scan(
			&deliveryAttempt.ID,
			&deliveryAttempt.DestinationName,
			&deliveryAttempt.AttemptNumber,
			&deliveryAttempt.Status,
			&deliveryAttempt.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		deliveryAttempts = append(deliveryAttempts, deliveryAttempt)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var total int

	err = db.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM delivery_attempts da INNER JOIN deliveries d ON d.id = da.delivery_id INNER JOIN destinations dest ON d.destination_id = dest.id WHERE da.delivery_id = $1 AND dest.environment_id = $2 AND ($3 = '' OR da.status = $3) AND ($4 = '' OR LOWER(dest.name) = LOWER($4)) AND ($5::timestamptz IS NULL OR da.created_at >= $5) AND ($6::timestamptz IS NULL OR da.created_at <= $6) AND ($7::integer IS NULL OR da.response_status = $7)`,
		deliveryID,
		environmentID,
		status,
		destinationName,
		from,
		to,
		responseStatus,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return deliveryAttempts, total, nil
}

// AI Delivery

func GetDeliveryAttemptsForInvestigation(
    db *pgxpool.Pool,
    ctx context.Context,
    deliveryID string,
) ([]models.DeliveryAttempt, error) {
    // Database operation
    rows, err := db.Query(
        ctx,
        `SELECT id, delivery_id, attempt_number, status, response_status, response_body, error, created_at FROM delivery_attempts WHERE delivery_id = $1 ORDER BY attempt_number ASC`,
        deliveryID,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var attempts []models.DeliveryAttempt

    for rows.Next() {
        var attempt models.DeliveryAttempt

        err := rows.Scan(
            &attempt.ID,
            &attempt.DeliveryID,
            &attempt.AttemptNumber,
            &attempt.Status,
            &attempt.ResponseStatus,
            &attempt.ResponseBody,
            &attempt.Error,
            &attempt.CreatedAt,
        )
        if err != nil {
            return nil, err
        }

        attempts = append(attempts, attempt)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return attempts, nil
}

func CountDeliveriesByEnvironment(
	db *pgxpool.Pool,
	ctx context.Context,
	environmentID string,
	status string,
) (int64, error) {
	var count int64

	err := db.QueryRow(
		ctx,
		`SELECT COUNT(*)
		 FROM deliveries d
		 INNER JOIN events e ON e.id = d.event_id
		 WHERE e.environment_id = $1
		   AND ($2 = '' OR d.status = $2)`,
		environmentID,
		status,
	).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func ListDeliveriesForAI(
	db *pgxpool.Pool,
	ctx context.Context,
	environmentID string,
	status string,
	destinationName string,
	from *time.Time,
	to *time.Time,
	responseStatus *int,
	retryExhausted *bool,
	limit int,
	offset int,
) ([]models.DeliveryList, int, error) {
	rows, err := db.Query(
		ctx,
		`SELECT d.id, d.status, e.type, dest.name, d.created_at
		FROM deliveries d
		INNER JOIN destinations dest ON dest.id = d.destination_id
		INNER JOIN events e ON d.event_id = e.id
		WHERE e.environment_id = $1
		AND ($2 = '' OR d.status = $2)
		AND ($3 = '' OR LOWER(dest.name) = LOWER($3))
		AND ($4::timestamptz IS NULL OR d.created_at >= $4)
		AND ($5::timestamptz IS NULL OR d.created_at <= $5)
		AND ($6::integer IS NULL OR d.response_status = $6)
		AND (
			$7::boolean IS NULL
			OR ($7 = TRUE AND d.status = 'failed' AND d.attempt_count >= d.max_attempts)
			OR ($7 = FALSE AND NOT (d.status = 'failed' AND d.attempt_count >= d.max_attempts))
		)
		ORDER BY d.created_at DESC
		LIMIT $8 OFFSET $9`,
		environmentID,
		status,
		destinationName,
		from,
		to,
		responseStatus,
		retryExhausted,
		limit,
		offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var deliveries []models.DeliveryList

	for rows.Next() {
		var delivery models.DeliveryList

		err := rows.Scan(
			&delivery.ID,
			&delivery.Status,
			&delivery.EventType,
			&delivery.DestinationName,
			&delivery.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		deliveries = append(deliveries, delivery)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var total int

	err = db.QueryRow(
		ctx,
		`SELECT COUNT(*)
		FROM deliveries d
		INNER JOIN destinations dest ON dest.id = d.destination_id
		INNER JOIN events e ON d.event_id = e.id
		WHERE e.environment_id = $1
		AND ($2 = '' OR d.status = $2)
		AND ($3 = '' OR LOWER(dest.name) = LOWER($3))
		AND ($4::timestamptz IS NULL OR d.created_at >= $4)
		AND ($5::timestamptz IS NULL OR d.created_at <= $5)
		AND ($6::integer IS NULL OR d.response_status = $6)
		AND (
			$7::boolean IS NULL
			OR ($7 = TRUE AND d.status = 'failed' AND d.attempt_count >= d.max_attempts)
			OR ($7 = FALSE AND NOT (d.status = 'failed' AND d.attempt_count >= d.max_attempts))
		)`,
		environmentID,
		status,
		destinationName,
		from,
		to,
		responseStatus,
		retryExhausted,
	).Scan(&total)

	if err != nil {
		return nil, 0, err
	}

	return deliveries, total, nil
}
