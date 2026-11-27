package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/krushalgopale/HookFlow/internal/ai"
	"github.com/krushalgopale/HookFlow/internal/middleware"
	"github.com/krushalgopale/HookFlow/internal/models"
	"github.com/krushalgopale/HookFlow/internal/repository"
)

func AnalyzeFailure(client *ai.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input models.FailureRequest

		err := json.NewDecoder(r.Body).Decode(&input)
		if err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if input.StatusCode < 100 || input.StatusCode > 599 ||
			input.Attempt < 1 ||
			len(input.ResponseBody) > 5000 {
			http.Error(w, "Invalid failure details", http.StatusBadRequest)
			return
		}

		result, err := client.Analyze(r.Context(), input)
		if err != nil {
			http.Error(w, "AI analysis service unavailable", http.StatusBadGateway)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}

func InvestigateDelivery(db *pgxpool.Pool, client *ai.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Path parameter
		deliveryID := r.PathValue("id")
		environmentID := r.PathValue("env_id")

		// Get User Id from request context
		userID, ok := r.Context().Value(middleware.UserIDKey).(string)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Check environment ownership
		belongs, err := repository.EnvironmentBelongsToUser(db, r.Context(), environmentID, userID)
		if err != nil {
			http.Error(w, "Failed to check environment ownership", http.StatusInternalServerError)
			return
		}

		if !belongs {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		// Database operation
		delivery, err := repository.GetDeliveryByEnvironment(
			db,
			r.Context(),
			deliveryID,
			environmentID,
		)
		// Error handling
		if err != nil {
			if err == pgx.ErrNoRows {
				http.Error(w, "delivery not found", http.StatusNotFound)
				return
			}

			http.Error(w, "Failed to get delivery", http.StatusInternalServerError)
			return
		}

		// Database operation
		attempts, err := repository.GetDeliveryAttemptsForInvestigation(db, r.Context(), deliveryID)
		// Error handling
		if err != nil {
			if err == pgx.ErrNoRows {
				http.Error(w, "delivery attempts not found", http.StatusNotFound)
				return
			}

			http.Error(w, "Failed to get delivery attempts", http.StatusInternalServerError)
			return
		}

		// AI operation
		input := models.InvestigationRequest{
			Delivery: delivery,
			Attempts: attempts,
		}

		result, err := client.Investigate(r.Context(), input)
		// Error handling
		if err != nil {
			http.Error(w, "AI investigation service unavailable", http.StatusBadGateway)
			return
		}

		// Server response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(result)
	}
}

func AskHookFlow(db *pgxpool.Pool, client *ai.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		environmentID := r.PathValue("env_id")

		userID, ok := r.Context().Value(middleware.UserIDKey).(string)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		var request models.AskRequest

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&request); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		request.Question = strings.TrimSpace(request.Question)
		if request.Question == "" || len(request.Question) > 1000 {
			http.Error(
				w,
				"Question must contain between 1 and 1000 characters",
				http.StatusBadRequest,
			)
			return
		}

		// Verify environment ownership.
		belongs, err := repository.EnvironmentBelongsToUser(
			db,
			r.Context(),
			environmentID,
			userID,
		)
		if err != nil {
			http.Error(
				w,
				"Failed to check environment ownership",
				http.StatusInternalServerError,
			)
			return
		}

		if !belongs {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		request.EnvironmentID = environmentID

		// Ask AI to analyze the question.
		response, err := client.Ask(r.Context(), request)
		if err != nil {
			http.Error(w, "AI request failed", http.StatusBadGateway)
			return
		}

		const (
			maxRounds        = 3
			maxCallsPerRound = 5
			maxTotalCalls    = 15
		)

		totalToolCalls := 0

		// Multi-round tool execution.
		for round := 1; round <= maxRounds; round++ {

			// Handle final AI answer.
			if response.Type == "answer" {
				if response.Answer == nil ||
					strings.TrimSpace(*response.Answer) == "" {
					http.Error(w, "Invalid AI response", http.StatusBadGateway)
					return
				}

				writeAskJSON(w, *response.Answer)
				return
			}

			// Validate AI response type and tool calls.
			if response.Type != "tool_calls" ||
				len(response.ToolCalls) == 0 ||
				len(response.ToolCalls) > maxCallsPerRound {
				http.Error(w, "Invalid AI tool calls", http.StatusBadGateway)
				return
			}

			if totalToolCalls+len(response.ToolCalls) > maxTotalCalls {
				http.Error(
					w,
					"Maximum tool execution limit reached",
					http.StatusBadGateway,
				)
				return
			}

			results := make([]models.AskToolResult, 0, len(response.ToolCalls))

			// Execute all tools requested in this round.
			for _, toolCall := range response.ToolCalls {
				if toolCall.ToolCallID == "" || toolCall.Arguments == nil {
					http.Error(w, "Invalid AI tool arguments", http.StatusBadGateway)
					return
				}

				toolResult, err := executeAskTool(
					db,
					r.Context(),
					environmentID,
					toolCall,
				)
				if err != nil {
					http.Error(
						w,
						"Failed to execute AI tool",
						http.StatusInternalServerError,
					)
					return
				}

				results = append(results, models.AskToolResult{
					ToolCallID: toolCall.ToolCallID,
					Result:     toolResult,
				})

				totalToolCalls++
			}

			// Allow additional tool calls until the final round.
			allowToolCalls := round < maxRounds

			resultRequest := models.AskToolResultRequest{
				Messages:       response.Messages,
				Results:        results,
				AllowToolCalls: allowToolCalls,
			}

			response, err = client.CompleteAsk(
				r.Context(),
				resultRequest,
			)
			if err != nil {
				http.Error(
					w,
					"Failed to generate AI answer",
					http.StatusBadGateway,
				)
				return
			}

			// Immediately handle the response, including after round 3.
			if response.Type == "answer" {
				if response.Answer == nil ||
					strings.TrimSpace(*response.Answer) == "" {
					http.Error(w, "Invalid AI response", http.StatusBadGateway)
					return
				}

				writeAskJSON(w, *response.Answer)
				return
			}
		}

		// Defensive fallback.
		http.Error(
			w,
			"AI could not generate a final answer",
			http.StatusBadGateway,
		)
	}
}

func executeAskTool(
	db *pgxpool.Pool,
	ctx context.Context,
	environmentID string,
	toolCall models.AskToolCall,
) (map[string]any, error) {
	switch toolCall.ToolName {

	case "count_deliveries":
		status, ok := toolCall.Arguments["status"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid status argument")
		}

		result, err := CountDeliveriesTool(
			db,
			ctx,
			environmentID,
			status,
		)
		if err != nil {
			return nil, err
		}

		return map[string]any{
			"count": result.Count,
		}, nil

	case "list_deliveries":
		status, ok := toolCall.Arguments["status"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid status argument")
		}

		limit, ok := toolCall.Arguments["limit"].(float64)
		if !ok || limit != float64(int(limit)) {
			return nil, fmt.Errorf("invalid limit argument")
		}

		offset, ok := toolCall.Arguments["offset"].(float64)
		if !ok || offset != float64(int(offset)) {
			return nil, fmt.Errorf("invalid offset argument")
		}

		result, err := ListDeliveriesTool(
			ctx,
			db,
			environmentID,
			models.ListDeliveriesToolRequest{
				Status: status,
				Limit:  int(limit),
				Offset: int(offset),
			},
		)
		if err != nil {
			return nil, err
		}

		return map[string]any{
			"deliveries": result.Deliveries,
			"total":      result.Total,
		}, nil

	case "get_delivery_details":
		deliveryID, ok := toolCall.Arguments["delivery_id"].(string)
		if !ok || strings.TrimSpace(deliveryID) == "" {
			return nil, fmt.Errorf("invalid delivery ID")
		}

		delivery, err := GetDeliveryDetailsTool(
			ctx,
			db,
			environmentID,
			models.GetDeliveryDetailsToolRequest{
				DeliveryID: deliveryID,
			},
		)
		if err != nil {
			return nil, err
		}

		return map[string]any{
			"delivery": delivery,
		}, nil

	case "get_delivery_attempts":
		deliveryID, ok := toolCall.Arguments["delivery_id"].(string)
		if !ok || strings.TrimSpace(deliveryID) == "" {
			return nil, fmt.Errorf("invalid delivery ID")
		}

		attempts, err := GetDeliveryAttemptsTool(
			ctx,
			db,
			environmentID,
			models.GetDeliveryAttemptsToolRequest{
				DeliveryID: deliveryID,
			},
		)
		if err != nil {
			return nil, err
		}

		return map[string]any{
			"attempts": attempts,
		}, nil

	default:
		return nil, fmt.Errorf("unsupported AI tool: %s", toolCall.ToolName)
	}
}

// Response function
func writeAskJSON(w http.ResponseWriter, answer string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"answer": answer,
	})
}

// Tool functions
func CountDeliveriesTool(
	db *pgxpool.Pool,
	ctx context.Context,
	environmentID string,
	status string,
) (models.CountDeliveriesToolResponse, error) {
	switch status {
	case "", "pending", "processing", "success", "failed":
		// Valid status.
	default:
		return models.CountDeliveriesToolResponse{}, fmt.Errorf("invalid delivery status")
	}

	count, err := repository.CountDeliveriesByEnvironment(db, ctx, environmentID, status)
	if err != nil {
		return models.CountDeliveriesToolResponse{}, err
	}

	return models.CountDeliveriesToolResponse{
		Count: count,
	}, nil
}

func ListDeliveriesTool(
	ctx context.Context,
	db *pgxpool.Pool,
	environmentID string,
	request models.ListDeliveriesToolRequest,
) (models.ListDeliveriesToolResponse, error) {
	if request.Limit < 1 || request.Limit > 100 {
		return models.ListDeliveriesToolResponse{}, fmt.Errorf("limit must be between 1 and 100")
	}

	if request.Offset < 0 {
		return models.ListDeliveriesToolResponse{}, fmt.Errorf("offset cannot be negative")
	}

	switch request.Status {
	case "", "pending", "processing", "success", "failed":
		// Valid status.
	default:
		return models.ListDeliveriesToolResponse{}, fmt.Errorf("invalid delivery status")
	}

	deliveries, total, err := repository.ListDeliveriesForAI(
		db,
		ctx,
		environmentID,
		request.Status,
		"",
		nil,
		nil,
		nil,
		nil,
		request.Limit,
		request.Offset,
	)
	if err != nil {
		return models.ListDeliveriesToolResponse{}, err
	}

	return models.ListDeliveriesToolResponse{
		Deliveries: deliveries,
		Total:      total,
	}, nil
}

func GetDeliveryDetailsTool(
	ctx context.Context,
	db *pgxpool.Pool,
	environmentID string,
	request models.GetDeliveryDetailsToolRequest,
) (models.Delivery, error) {
	request.DeliveryID = strings.TrimSpace(request.DeliveryID)

	if request.DeliveryID == "" {
		return models.Delivery{}, fmt.Errorf("delivery ID is required")
	}

	delivery, err := repository.GetDeliveryByEnvironment(
		db,
		ctx,
		request.DeliveryID,
		environmentID,
	)
	if err != nil {
		return models.Delivery{}, err
	}

	return delivery, nil
}

func GetDeliveryAttemptsTool(
	ctx context.Context,
	db *pgxpool.Pool,
	environmentID string,
	request models.GetDeliveryAttemptsToolRequest,
) ([]models.DeliveryAttempt, error) {
	request.DeliveryID = strings.TrimSpace(request.DeliveryID)

	if request.DeliveryID == "" {
		return nil, errors.New("delivery ID is required")
	}

	// Verify that the delivery belongs to this environment.
	_, err := repository.GetDeliveryByEnvironment(
		db,
		ctx,
		request.DeliveryID,
		environmentID,
	)
	if err != nil {
		return nil, err
	}

	attempts, err := repository.GetDeliveryAttemptsForInvestigation(
		db,
		ctx,
		request.DeliveryID,
	)
	if err != nil {
		return nil, err
	}

	return attempts, nil
}
