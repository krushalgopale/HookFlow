package handler

import (
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/krushalgopale/HookFlow/internal/middleware"
	"github.com/krushalgopale/HookFlow/internal/repository"
)

func GetDashboardSummary(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Path parameter
		environmentID := r.PathValue("env_id")

		// Get user ID from request context
		userID, ok := r.Context().Value(middleware.UserIDKey).(string)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Check environment ownership
		belongs, err := repository.EnvironmentBelongsToUser(
			db, r.Context(), environmentID, userID,
		)
		if err != nil {
			http.Error(w, "Failed to check environment ownership", http.StatusInternalServerError)
			return
		}

		if !belongs {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		// Database operation
		summary, err := repository.GetDashboardSummary(
			db, r.Context(), environmentID,
		)
		if err != nil {
			http.Error(w, "Failed to fetch dashboard summary", http.StatusInternalServerError)
			return
		}

		// Server response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(summary)
	}
}

func GetDashboardMetrics(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Path parameter
		environmentID := r.PathValue("env_id")

		// Get user ID from request context
		userID, ok := r.Context().Value(middleware.UserIDKey).(string)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Check environment ownership
		belongs, err := repository.EnvironmentBelongsToUser(
			db, r.Context(), environmentID, userID,
		)
		if err != nil {
			http.Error(w, "Failed to check environment ownership", http.StatusInternalServerError)
			return
		}

		if !belongs {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		// Query parameter
		timeRange := r.URL.Query().Get("range")

		// Default time range
		if timeRange == "" {
			timeRange = "7d"
		}

		// Validate time range
		if timeRange != "24h" && timeRange != "7d" && timeRange != "30d" {
			http.Error(w, "Invalid range. Allowed values: 24h, 7d, 30d", http.StatusBadRequest)
			return
		}

		// Database operation
		metrics, err := repository.GetDashboardMetrics(
			db,
			r.Context(),
			environmentID,
			timeRange,
		)
		if err != nil {
			http.Error(w, "Failed to fetch dashboard metrics", http.StatusInternalServerError)
			return
		}

		// Server response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(metrics)
	}
}
