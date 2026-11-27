package models

import "time"

type FailureRequest struct {
	StatusCode   int    `json:"status_code"`
	ResponseBody string `json:"response_body"`
	Attempt      int    `json:"attempt"`
}

type FailureResponse struct {
	LikelyCause       string   `json:"likely_cause"`
	Evidence          []string `json:"evidence"`
	RecommendedAction string   `json:"recommended_action"`
	Confidence        string   `json:"confidence"`
}

type InvestigationRequest struct {
	Delivery Delivery          `json:"delivery"`
	Attempts []DeliveryAttempt `json:"attempts"`
}

type DeliveryList struct {
    ID              string    `json:"id"`
    Status          string    `json:"status"`
    EventType       string    `json:"event_type"`
    DestinationName string    `json:"destination_name"`
    CreatedAt       time.Time `json:"created_at"`
}

type AskRequest struct {
	Question      string `json:"question"`
	EnvironmentID string `json:"environment_id"`
}

type AskToolCall struct {
	ToolCallID string         `json:"tool_call_id"`
	ToolName   string         `json:"tool_name"`
	Arguments  map[string]any `json:"arguments"`
}

type AskResponse struct {
	Type      string           `json:"type"`
	Answer    *string          `json:"answer"`
	ToolCalls []AskToolCall    `json:"tool_calls"`
	Messages  []map[string]any `json:"messages"`
}

type AskToolResult struct {
	ToolCallID string         `json:"tool_call_id"`
	Result     map[string]any `json:"result"`
}

type AskToolResultRequest struct {
	Messages       []map[string]any `json:"messages"`
	Results        []AskToolResult  `json:"results"`
	AllowToolCalls bool             `json:"allow_tool_calls"`
}

type CountDeliveriesToolResponse struct {
	Count int64 `json:"count"`
}

type ListDeliveriesToolRequest struct {
	Status string `json:"status"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}

type ListDeliveriesToolResponse struct {
	Deliveries []DeliveryList `json:"deliveries"`
	Total      int                `json:"total"`
}

type GetDeliveryDetailsToolRequest struct {
	DeliveryID string `json:"delivery_id"`
}

type GetDeliveryAttemptsToolRequest struct {
	DeliveryID string `json:"delivery_id"`
}
