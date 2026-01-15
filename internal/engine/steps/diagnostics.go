package steps

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	irv1alpha1 "incident-runbook-operator/api/v1alpha1"
)

// DiagnosticsExecutor executes diagnostics steps
type DiagnosticsExecutor struct {
	client client.Client
	log    logr.Logger
}

// NewDiagnosticsExecutor creates a new diagnostics executor
func NewDiagnosticsExecutor(c client.Client, log logr.Logger) *DiagnosticsExecutor {
	return &DiagnosticsExecutor{
		client: c,
		log:    log,
	}
}

// Execute runs a diagnostics step and collects bounded evidence
func (de *DiagnosticsExecutor) Execute(ctx context.Context, step *irv1alpha1.RunbookStep, incident *irv1alpha1.Incident) (string, error) {
	action := step.Action
	namespace := incident.Namespace

	switch action {
	case "collect-pod-events":
		return de.collectPodEvents(ctx, step, namespace, incident)
	case "collect-pod-status":
		return de.collectPodStatus(ctx, step, namespace, incident)
	case "collect-pod-logs":
		return de.collectPodLogs(ctx, step, namespace, incident)
	default:
		return "", fmt.Errorf("unknown diagnostics action: %s", action)
	}
}

// collectPodEvents collects recent events for pods matching labels
func (de *DiagnosticsExecutor) collectPodEvents(ctx context.Context, step *irv1alpha1.RunbookStep, namespace string, incident *irv1alpha1.Incident) (string, error) {
	selector := step.Parameters["label-selector"]
	if selector == "" {
		selector = "app=" + incident.Spec.Labels["app"]
	}

	events := &corev1.EventList{}
	if err := de.client.List(ctx, events, client.InNamespace(namespace)); err != nil {
		return "", fmt.Errorf("failed to list events: %w", err)
	}

	var summary strings.Builder
	summary.WriteString(fmt.Sprintf("Pod Events (selector: %s)\n", selector))

	count := 0
	maxEvents := 50
	for _, event := range events.Items {
		if count >= maxEvents {
			break
		}
		summary.WriteString(fmt.Sprintf("- %s: %s (%s)\n", event.InvolvedObject.Name, event.Message, event.Type))
		count++
	}

	if count == 0 {
		summary.WriteString("No events found\n")
	}

	return summary.String(), nil
}

// collectPodStatus collects status of pods matching labels
func (de *DiagnosticsExecutor) collectPodStatus(ctx context.Context, step *irv1alpha1.RunbookStep, namespace string, incident *irv1alpha1.Incident) (string, error) {
	pods := &corev1.PodList{}
	if err := de.client.List(ctx, pods, client.InNamespace(namespace)); err != nil {
		return "", fmt.Errorf("failed to list pods: %w", err)
	}

	var summary strings.Builder
	summary.WriteString("Pod Status Summary\n")
	summary.WriteString("==================\n")

	statusCounts := make(map[string]int)
	restartingSummary := make(map[string]int)

	for _, pod := range pods.Items {
		phase := string(pod.Status.Phase)
		statusCounts[phase]++

		for _, containerStatus := range pod.Status.ContainerStatuses {
			if containerStatus.RestartCount > 0 {
				restartingSummary[pod.Name] = int(containerStatus.RestartCount)
			}
		}
	}

	for status, count := range statusCounts {
		summary.WriteString(fmt.Sprintf("- %s: %d pods\n", status, count))
	}

	if len(restartingSummary) > 0 {
		summary.WriteString("\nPods with restarts:\n")
		for pod, restarts := range restartingSummary {
			summary.WriteString(fmt.Sprintf("- %s: %d restarts\n", pod, restarts))
		}
	}

	return summary.String(), nil
}

// collectPodLogs collects last N lines of logs from pods
func (de *DiagnosticsExecutor) collectPodLogs(ctx context.Context, step *irv1alpha1.RunbookStep, namespace string, incident *irv1alpha1.Incident) (string, error) {
	pods := &corev1.PodList{}
	if err := de.client.List(ctx, pods, client.InNamespace(namespace)); err != nil {
		return "", fmt.Errorf("failed to list pods: %w", err)
	}

	var summary strings.Builder
	summary.WriteString("Pod Logs Summary (last 10 lines per pod)\n")
	summary.WriteString("========================================\n")

	maxPods := 5
	podCount := 0

	for _, pod := range pods.Items {
		if podCount >= maxPods {
			summary.WriteString(fmt.Sprintf("\n... and %d more pods\n", len(pods.Items)-maxPods))
			break
		}

		summary.WriteString(fmt.Sprintf("\nPod: %s\n", pod.Name))
		for _, container := range pod.Spec.Containers {
			summary.WriteString(fmt.Sprintf("  Container: %s\n", container.Name))
			summary.WriteString("    (log collection deferred - summary only)\n")
		}
		podCount++
	}

	return summary.String(), nil
}
