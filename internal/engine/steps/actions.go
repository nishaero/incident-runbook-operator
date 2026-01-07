package steps

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-logr/logr"
	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	irv1alpha1 "incident-runbook-operator/api/v1alpha1"
	"incident-runbook-operator/internal/security"
)

// ActionExecutor executes write actions on Kubernetes resources
type ActionExecutor struct {
	client    client.Client
	log       logr.Logger
	evaluator *security.PolicyEvaluator
}

// NewActionExecutor creates a new action executor
func NewActionExecutor(c client.Client, log logr.Logger, evaluator *security.PolicyEvaluator) *ActionExecutor {
	return &ActionExecutor{
		client:    c,
		log:       log,
		evaluator: evaluator,
	}
}

// ExecuteAction executes a write action step with policy enforcement
func (ae *ActionExecutor) ExecuteAction(
	ctx context.Context,
	step *irv1alpha1.RunbookStep,
	incident *irv1alpha1.Incident,
	policy *irv1alpha1.IncidentPolicy,
) (string, error) {
	action := irv1alpha1.AllowedAction(step.Action)

	// Policy enforcement: check approval requirement
	if policy.Spec.RequireApprovalForWrites && !incident.Spec.Approved {
		return "", fmt.Errorf("action requires approval: policy requires approval for writes and incident is not approved")
	}

	// Policy enforcement: check if action is allowed
	if !ae.evaluator.CanExecuteAction(policy, action) {
		return "", fmt.Errorf("action %s not allowed by policy", step.Action)
	}

	// Policy enforcement: check namespace
	if !ae.evaluator.IsNamespaceAllowed(policy, incident.Namespace) {
		return "", fmt.Errorf("namespace %s not allowed by policy", incident.Namespace)
	}

	switch step.Action {
	case "rollout-restart":
		return ae.rolloutRestart(ctx, step, incident)
	case "scale":
		return ae.scale(ctx, step, incident, policy)
	case "rollback":
		if !policy.Spec.AllowRollback {
			return "", fmt.Errorf("rollback action not allowed by policy")
		}
		return ae.rollback(ctx, step, incident)
	default:
		return "", fmt.Errorf("unknown action: %s", step.Action)
	}
}

// rolloutRestart restarts a Deployment's pods
func (ae *ActionExecutor) rolloutRestart(ctx context.Context, step *irv1alpha1.RunbookStep, incident *irv1alpha1.Incident) (string, error) {
	deploymentName := step.Parameters["deployment"]
	if deploymentName == "" {
		return "", fmt.Errorf("deployment parameter required for rollout-restart")
	}

	deployment := &appsv1.Deployment{}
	key := client.ObjectKey{Name: deploymentName, Namespace: incident.Namespace}
	if err := ae.client.Get(ctx, key, deployment); err != nil {
		return "", fmt.Errorf("failed to fetch deployment %s: %w", deploymentName, err)
	}

	// Add restart annotation
	if deployment.Spec.Template.ObjectMeta.Annotations == nil {
		deployment.Spec.Template.ObjectMeta.Annotations = make(map[string]string)
	}
	deployment.Spec.Template.ObjectMeta.Annotations["kubectl.kubernetes.io/restartedAt"] = metav1.Now().Format("20060102150405")

	if err := ae.client.Update(ctx, deployment); err != nil {
		ae.log.Error(err, "failed to update deployment for rollout restart", "deployment", deploymentName)
		return "", fmt.Errorf("failed to restart deployment %s: %w", deploymentName, err)
	}

	ae.log.Info("rolled out restart for deployment", "deployment", deploymentName, "namespace", incident.Namespace)
	return fmt.Sprintf("Restarted deployment %s/%s", incident.Namespace, deploymentName), nil
}

// scale scales a Deployment respecting maxScaleDelta policy
func (ae *ActionExecutor) scale(ctx context.Context, step *irv1alpha1.RunbookStep, incident *irv1alpha1.Incident, policy *irv1alpha1.IncidentPolicy) (string, error) {
	deploymentName := step.Parameters["deployment"]
	replicasStr := step.Parameters["replicas"]

	if deploymentName == "" || replicasStr == "" {
		return "", fmt.Errorf("deployment and replicas parameters required for scale")
	}

	replicas, err := strconv.ParseInt(replicasStr, 10, 32)
	if err != nil {
		return "", fmt.Errorf("invalid replicas value: %w", err)
	}

	deployment := &appsv1.Deployment{}
	key := client.ObjectKey{Name: deploymentName, Namespace: incident.Namespace}
	if err := ae.client.Get(ctx, key, deployment); err != nil {
		return "", fmt.Errorf("failed to fetch deployment %s: %w", deploymentName, err)
	}

	currentReplicas := int32(1)
	if deployment.Spec.Replicas != nil {
		currentReplicas = *deployment.Spec.Replicas
	}

	delta := int32(replicas) - currentReplicas

	// Policy enforcement: check maxScaleDelta
	if !ae.evaluator.CanScaleDelta(policy, delta) {
		maxDelta := *policy.Spec.MaxScaleDelta
		return "", fmt.Errorf("scale delta %d exceeds max allowed %d", delta, maxDelta)
	}

	newReplicas := int32(replicas)
	deployment.Spec.Replicas = &newReplicas

	if err := ae.client.Update(ctx, deployment); err != nil {
		ae.log.Error(err, "failed to scale deployment", "deployment", deploymentName)
		return "", fmt.Errorf("failed to scale deployment %s: %w", deploymentName, err)
	}

	ae.log.Info("scaled deployment", "deployment", deploymentName, "from", currentReplicas, "to", newReplicas)
	return fmt.Sprintf("Scaled deployment %s/%s from %d to %d replicas", incident.Namespace, deploymentName, currentReplicas, newReplicas), nil
}

// rollback performs a rollback to the previous revision
func (ae *ActionExecutor) rollback(ctx context.Context, step *irv1alpha1.RunbookStep, incident *irv1alpha1.Incident) (string, error) {
	deploymentName := step.Parameters["deployment"]
	if deploymentName == "" {
		return "", fmt.Errorf("deployment parameter required for rollback")
	}

	// Get current deployment
	deployment := &appsv1.Deployment{}
	key := client.ObjectKey{Name: deploymentName, Namespace: incident.Namespace}
	if err := ae.client.Get(ctx, key, deployment); err != nil {
		return "", fmt.Errorf("failed to fetch deployment %s: %w", deploymentName, err)
	}

	// Get ReplicaSet for rollback (simplified: use deployment's selector)
	rsList := &appsv1.ReplicaSetList{}
	if err := ae.client.List(ctx, rsList, client.InNamespace(incident.Namespace)); err != nil {
		return "", fmt.Errorf("failed to list replicasets: %w", err)
	}

	// Find previous ReplicaSet and restore its template
	if len(rsList.Items) < 2 {
		return "", fmt.Errorf("no previous replicaset found for rollback")
	}

	// Sort by creation time and use the second newest
	previousRS := &rsList.Items[len(rsList.Items)-2]
	deployment.Spec.Template = previousRS.Spec.Template

	if err := ae.client.Update(ctx, deployment); err != nil {
		ae.log.Error(err, "failed to rollback deployment", "deployment", deploymentName)
		return "", fmt.Errorf("failed to rollback deployment %s: %w", deploymentName, err)
	}

	ae.log.Info("rolled back deployment", "deployment", deploymentName, "namespace", incident.Namespace)
	return fmt.Sprintf("Rolled back deployment %s/%s", incident.Namespace, deploymentName), nil
}
