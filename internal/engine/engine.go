package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	irv1alpha1 "incident-runbook-operator/api/v1alpha1"
	"incident-runbook-operator/internal/engine/audit"
	"incident-runbook-operator/internal/engine/steps"
	"incident-runbook-operator/internal/integrations/prometheus"
)

// ExecutionEngine executes runbook steps for incidents
type ExecutionEngine struct {
	client           client.Client
	log              logr.Logger
	prometheusClient *prometheus.Client
}

// ExecutionEngineConfig holds configuration for the engine
type ExecutionEngineConfig struct {
	PrometheusBaseURL string
	PrometheusTimeout int // seconds
}

// NewExecutionEngine creates a new execution engine
func NewExecutionEngine(c client.Client, log logr.Logger) *ExecutionEngine {
	return &ExecutionEngine{
		client: c,
		log:    log,
	}
}

// NewExecutionEngineWithPrometheus creates a new execution engine with Prometheus integration
func NewExecutionEngineWithPrometheus(c client.Client, log logr.Logger, config ExecutionEngineConfig) *ExecutionEngine {
	engine := &ExecutionEngine{
		client: c,
		log:    log,
	}

	if config.PrometheusBaseURL != "" {
		promConfig := prometheus.ClientConfig{
			BaseURL: config.PrometheusBaseURL,
		}
		if config.PrometheusTimeout > 0 {
			promConfig.Timeout = time.Duration(config.PrometheusTimeout) * time.Second
		}
		engine.prometheusClient = prometheus.NewClient(promConfig, log)
		log.Info("prometheus integration enabled", "baseURL", config.PrometheusBaseURL)
	}

	return engine
}

// SelectRunbook selects the best matching runbook for an incident
func (e *ExecutionEngine) SelectRunbook(ctx context.Context, incident *irv1alpha1.Incident, runbooks *irv1alpha1.RunbookList) (*irv1alpha1.Runbook, error) {
	if incident.Spec.RunbookRef != "" {
		rb := &irv1alpha1.Runbook{}
		key := client.ObjectKey{
			Name:      incident.Spec.RunbookRef,
			Namespace: incident.Namespace,
		}
		if err := e.client.Get(ctx, key, rb); err != nil {
			e.log.Error(err, "failed to fetch explicit runbook ref", "ref", incident.Spec.RunbookRef)
			return nil, err
		}
		e.log.Info("using explicit runbook ref", "runbook", rb.Name)
		return rb, nil
	}

	matcher := NewMatcher()
	for i := range runbooks.Items {
		rb := &runbooks.Items[i]
		if matcher.Matches(rb, incident) {
			e.log.Info("selected runbook via matching", "runbook", rb.Name, "incident", incident.Name)
			return rb, nil
		}
	}

	e.log.Info("no matching runbook found for incident", "incident", incident.Name)
	return nil, nil
}

// ExecuteDiagnosticsOnly executes only diagnostics steps from a runbook
func (e *ExecutionEngine) ExecuteDiagnosticsOnly(ctx context.Context, incident *irv1alpha1.Incident, runbook *irv1alpha1.Runbook) ([]string, error) {
	e.log.Info("executing diagnostics-only runbook", "runbook", runbook.Name, "incident", incident.Name)

	var diagnosticResults []string
	diagnosticsStep := steps.NewDiagnosticsExecutor(e.client, e.log)

	for _, step := range runbook.Spec.Steps {
		if step.Type != irv1alpha1.StepTypeDiagnostics {
			e.log.V(1).Info("skipping non-diagnostics step", "step", step.Name, "type", step.Type)
			continue
		}

		e.log.Info("executing diagnostics step", "step", step.Name)
		result, err := diagnosticsStep.Execute(ctx, &step, incident)
		if err != nil {
			e.log.Error(err, "diagnostics step failed", "step", step.Name)
			diagnosticResults = append(diagnosticResults, fmt.Sprintf("FAILED: %s - %v", step.Name, err))
			continue
		}

		diagnosticResults = append(diagnosticResults, result)
		e.log.Info("diagnostics step completed", "step", step.Name)
	}

	return diagnosticResults, nil
}

// ExecuteGates executes gate steps that guard subsequent actions
func (e *ExecutionEngine) ExecuteGates(ctx context.Context, incident *irv1alpha1.Incident, runbook *irv1alpha1.Runbook) ([]string, error) {
	e.log.Info("executing gate steps", "runbook", runbook.Name, "incident", incident.Name)

	var gateResults []string
	gateExecutor := steps.NewGateExecutor(e.client, e.log, e.prometheusClient)

	for _, step := range runbook.Spec.Steps {
		if step.Type != irv1alpha1.StepTypePrometheusGate {
			e.log.V(1).Info("skipping non-gate step", "step", step.Name, "type", step.Type)
			continue
		}

		e.log.Info("executing gate step", "step", step.Name)
		result, err := gateExecutor.Execute(ctx, &step, incident)
		if err != nil {
			e.log.Error(err, "gate step failed", "step", step.Name)
			gateResults = append(gateResults, fmt.Sprintf("FAILED: %s - %v", step.Name, err))
			return gateResults, err
		}

		gateResults = append(gateResults, result)
		e.log.Info("gate step passed", "step", step.Name)
	}

	return gateResults, nil
}

// ReconcileIncident orchestrates runbook selection and execution
func (e *ExecutionEngine) ReconcileIncident(ctx context.Context, incident *irv1alpha1.Incident) error {
	auditLog := audit.NewAuditLogger(e.log)

	// Check if we've already executed diagnostics to avoid duplicates
	if audit.HasAuditEntry(incident, "execute_diagnostics", "success") {
		e.log.V(1).Info("diagnostics already executed, skipping", "incident", incident.Name)
		return nil
	}

	// Fetch all runbooks in the namespace
	runbooks := &irv1alpha1.RunbookList{}
	if err := e.client.List(ctx, runbooks, client.InNamespace(incident.Namespace)); err != nil {
		e.log.Error(err, "failed to list runbooks")
		return err
	}

	// Select best matching runbook
	runbook, err := e.SelectRunbook(ctx, incident, runbooks)
	if err != nil {
		auditLog.LogError(incident, "select_runbook", err.Error())
		return err
	}

	if runbook == nil {
		e.log.Info("no runbook found, skipping execution", "incident", incident.Name)
		return nil
	}

	// Execute diagnostics-only steps
	results, err := e.ExecuteDiagnosticsOnly(ctx, incident, runbook)
	if err != nil {
		auditLog.LogError(incident, "execute_diagnostics", err.Error())
		return err
	}

	// Log successful execution
	auditLog.LogDiagnostics(incident, runbook.Name, results)

	return nil
}
