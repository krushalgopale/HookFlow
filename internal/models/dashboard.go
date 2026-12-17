package models

import "time"

type DashBoardSummary struct {
	TotalEvents          int64   `json:"total_events"`
	TotalDeliveries      int64   `json:"total_deliveries"`
	SuccessfulDeliveries int64   `json:"successful_deliveries"`
	FailedDeliveries     int64   `json:"failed_deliveries"`
	PendingDeliveries    int64   `json:"pending_deliveries"`
	RetryingDeliveries   int64   `json:"retrying_deliveries"`
	RetryExhausted       int64   `json:"retry_exhausted"`
	TotalAttempts        int64   `json:"total_attempts"`
	SuccessRate          float64 `json:"success_rate"`
}

type EventMetric struct {
	Timestamp   time.Time `json:"timestamp"`
	TotalEvents int64     `json:"total_events"`
}

type DeliveryMetric struct {
	Timestamp            time.Time `json:"timestamp"`
	TotalDeliveries      int64     `json:"total_deliveries"`
	SuccessfulDeliveries int64     `json:"successful_deliveries"`
	FailedDeliveries     int64     `json:"failed_deliveries"`
	PendingDeliveries    int64     `json:"pending_deliveries"`
	RetryingDeliveries   int64     `json:"retrying_deliveries"`
}

type AttemptMetric struct {
	Timestamp          time.Time `json:"timestamp"`
	TotalAttempts      int64     `json:"total_attempts"`
	SuccessfulAttempts int64     `json:"successful_attempts"`
	FailedAttempts     int64     `json:"failed_attempts"`
}

type DashboardMetrics struct {
	Range      string           `json:"range"`
	Interval   string           `json:"interval"`
	Events     []EventMetric    `json:"events"`
	Deliveries []DeliveryMetric `json:"deliveries"`
	Attempts   []AttemptMetric  `json:"attempts"`
}
