package steps

import (
	"context"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	irv1alpha1 "incident-runbook-operator/api/v1alpha1"
	"incident-runbook-operator/internal/integrations/prometheus"
)

// GateExecutor executes gate steps that evaluate conditions
type GateExecutor struct {
	client           client.Client
	log              logr.Logger
	prometheusClient *prometheus.Client
}

// NewGateExecutor creates a new gate executor
func NewGateExecutor(c client.Client, log logr.Logger, promClient *prometheus.Client) *GateExecutor {
	return &GateExecutor{
		client:           c,
		log:              log,
		prometheusClient: promClient,
	}
}

// Execute runs a gate step until success or timeout
func (ge *GateExecutor) Execute(ctx context.Context, step *irv1alpha1.RunbookStep, incident *irv1alpha1.Incident) (string, error) {
	action := step.Action
	timeout := 5 * time.Minute // default timeout

	if step.TimeoutSeconds != nil && *step.TimeoutSeconds > 0 {
		timeout = time.Duration(*step.TimeoutSeconds) * time.Second
	}

	switch action {
	case "prometheus-gate":
		return ge.prometheusGate(ctx, step, incident, timeout)
	default:
		return "", fmt.Errorf("unknown gate action: %s", action)
	}
}

// prometheusGate evaluates a Prometheus PromQL query until it succeeds
func (ge *GateExecutor) prometheusGate(ctx context.Context, step *irv1alpha1.RunbookStep, incident *irv1alpha1.Incident, timeout time.Duration) (string, error) {
	if ge.prometheusClient == nil {
		return "", fmt.Errorf("prometheus client not configured")
	}

	query := step.Parameters["query"]
	if query == "" {
		return "", fmt.Errorf("prometheus-gate requires 'query' parameter")
	}

	pollInterval := 10 * time.Second
	if intervalStr, ok := step.Parameters["poll-interval-seconds"]; ok {
		if interval, err := time.ParseDuration(intervalStr + "s"); err == nil {
			pollInterval = interval
		}
	}

	ge.log.Info("starting prometheus gate", "query", query, "timeout", timeout)

	startTime := time.Now()
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	attempts := 0
	for {
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("prometheus gate cancelled: %w", ctx.Err())
		case <-ticker.C:
			attempts++
			ge.log.V(1).Info("evaluating prometheus gate", "attempt", attempts, "query", query)

			satisfied, err := ge.prometheusClient.EvaluateCondition(ctx, query)
			if err != nil {
				ge.log.V(1).Info("prometheus query error", "attempt", attempts, "error", err)
				// Continue polling on query errors
			} else if satisfied {
				elapsed := time.Since(startTime)
				ge.log.Info("prometheus gate passed", "attempts", attempts, "elapsed", elapsed)
				return fmt.Sprintf("Gate passed after %d attempts in %s", attempts, elapsed), nil
			}

			// Check timeout
			if time.Since(startTime) > timeout {
				return "", fmt.Errorf("prometheus gate timeout after %d attempts", attempts)
			}
		}
	}
}
