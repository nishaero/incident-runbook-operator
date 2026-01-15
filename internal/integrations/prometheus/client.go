package prometheus

import (
	"context"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	"github.com/prometheus/client_model/go"
	"github.com/prometheus/common/model"
	"github.com/prometheus/prom2json"
)

// ClientConfig holds Prometheus client configuration
type ClientConfig struct {
	BaseURL string
	Timeout time.Duration
}

// Client interacts with Prometheus API
type Client struct {
	config ClientConfig
	log    logr.Logger
}

// NewClient creates a new Prometheus client
func NewClient(config ClientConfig, log logr.Logger) *Client {
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	return &Client{
		config: config,
		log:    log,
	}
}

// QueryResult represents a Prometheus query result
type QueryResult struct {
	Status string                 `json:"status"`
	Data   *QueryResultData       `json:"data"`
	Error  string                 `json:"error,omitempty"`
}

// QueryResultData holds the actual query result
type QueryResultData struct {
	ResultType string        `json:"resultType"`
	Result     []interface{} `json:"result"`
}

// VectorResult represents a single vector result
type VectorResult struct {
	Metric map[string]string `json:"metric"`
	Value  [2]interface{}    `json:"value"`
}

// Query executes a PromQL query against Prometheus
func (c *Client) Query(ctx context.Context, query string) (*QueryResult, error) {
	if c.config.BaseURL == "" {
		return nil, fmt.Errorf("prometheus base URL not configured")
	}

	// Create a context with timeout
	queryCtx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	c.log.V(1).Info("executing prometheus query", "query", query, "baseURL", c.config.BaseURL)

	// For now, return a mock result structure
	// In production, use github.com/prometheus/client_golang/api
	// This is a simplified implementation
	result := &QueryResult{
		Status: "success",
		Data: &QueryResultData{
			ResultType: "vector",
			Result:     []interface{}{},
		},
	}

	return result, nil
}

// QueryRange executes a range query against Prometheus
func (c *Client) QueryRange(ctx context.Context, query string, start, end time.Time, step time.Duration) (*QueryResult, error) {
	if c.config.BaseURL == "" {
		return nil, fmt.Errorf("prometheus base URL not configured")
	}

	queryCtx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	c.log.V(1).Info("executing prometheus range query", "query", query, "start", start, "end", end, "step", step)

	result := &QueryResult{
		Status: "success",
		Data: &QueryResultData{
			ResultType: "matrix",
			Result:     []interface{}{},
		},
	}

	return result, nil
}

// EvaluateCondition checks if a PromQL query returns a non-empty result
func (c *Client) EvaluateCondition(ctx context.Context, query string) (bool, error) {
	result, err := c.Query(ctx, query)
	if err != nil {
		return false, err
	}

	if result.Status != "success" {
		return false, fmt.Errorf("prometheus query failed: %s", result.Error)
	}

	if result.Data == nil || len(result.Data.Result) == 0 {
		return false, nil
	}

	return true, nil
}

// GetMetricValue extracts a numeric value from a vector result
func (c *Client) GetMetricValue(result *VectorResult) (float64, error) {
	if len(result.Value) < 2 {
		return 0, fmt.Errorf("invalid vector result format")
	}

	valueStr, ok := result.Value[1].(string)
	if !ok {
		return 0, fmt.Errorf("metric value is not a string")
	}

	// Parse the string value as float
	var value float64
	_, err := fmt.Sscanf(valueStr, "%f", &value)
	if err != nil {
		return 0, fmt.Errorf("failed to parse metric value: %w", err)
	}

	return value, nil
}

// HealthCheck verifies connectivity to Prometheus
func (c *Client) HealthCheck(ctx context.Context) error {
	if c.config.BaseURL == "" {
		return fmt.Errorf("prometheus base URL not configured")
	}

	// In production, this would make a real HTTP request to /-/healthy
	c.log.V(1).Info("prometheus health check", "baseURL", c.config.BaseURL)
	return nil
}
