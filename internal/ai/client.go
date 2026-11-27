package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/krushalgopale/HookFlow/internal/models"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) Analyze(
	ctx context.Context,
	request models.FailureRequest,
) (models.FailureResponse, error) {
	var result models.FailureResponse

	// JSON marshalling
	body, err := json.Marshal(request)
	if err != nil {
		return result, fmt.Errorf("Failed to marshal AI request: %w", err)
	}

	// Post request
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/analyze",
		bytes.NewReader(body),
	)
	if err != nil {
		return result, fmt.Errorf("Failed to create AI request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return result, fmt.Errorf("Failed to call AI service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf(
			"AI service returned HTTP %d",
			resp.StatusCode,
		)
	}

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return result, fmt.Errorf("Failed to decode AI response: %w", err)
	}

	return result, nil
}

func (c *Client) Investigate(
	ctx context.Context,
	request models.InvestigationRequest,
) (models.FailureResponse, error) {
	var result models.FailureResponse

	// JSON marshalling
	body, err := json.Marshal(request)
	if err != nil {
		return result, fmt.Errorf("Failed to marshal investigation request: %w", err)
	}

	// Post request
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/investigate",
		bytes.NewReader(body),
	)
	if err != nil {
		return result, fmt.Errorf("Failed to create investigation request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return result, fmt.Errorf("Failed to call AI service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf(
			"AI service returned HTTP %d",
			resp.StatusCode,
		)
	}

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return result, fmt.Errorf("Failed to decode investigation response: %w", err)
	}

	return result, nil
}

func (c *Client) Ask(ctx context.Context, request models.AskRequest) (models.AskResponse, error) {
	var result models.AskResponse

	// JSON marshalling
	body, err := json.Marshal(request)
	if err != nil {
		return result, fmt.Errorf("Failed to marshal AI ask request: %w", err)
	}

	// Post request
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/ask",
		bytes.NewReader(body),
	)
	if err != nil {
		return result, fmt.Errorf("Failed to create AI ask request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return result, fmt.Errorf("Failed to call AI service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return result, fmt.Errorf(
			"AI ask returned status %d: %s",
			resp.StatusCode,
			string(responseBody),
		)
	}

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return result, fmt.Errorf("Failed to decode AI ask response: %w", err)
	}

	return result, nil
}

func (c *Client) CompleteAsk(
	ctx context.Context,
	request models.AskToolResultRequest,
) (models.AskResponse, error) {
	var response models.AskResponse

	// JSON marshalling
	body, err := json.Marshal(request)
	if err != nil {
		return response, fmt.Errorf("Failed to marshal ask tool result request: %w", err)
	}

	// Post request
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/ask/result",
		bytes.NewReader(body),
	)
	if err != nil {
		return response, fmt.Errorf("Failed to create ask result request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return response, fmt.Errorf("Failed to call AI ask result endpoint: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return response, fmt.Errorf(
			"AI ask result returned status %d: %s",
			resp.StatusCode,
			string(responseBody),
		)
	}

	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		return response, fmt.Errorf("Failed to decode AI ask result response: %w", err)
	}

	return response, nil
}
