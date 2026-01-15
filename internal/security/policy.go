package security

import (
	"fmt"

	irv1alpha1 "incident-runbook-operator/api/v1alpha1"
)

// PolicyEvaluator evaluates incident policies against incidents
type PolicyEvaluator struct{}

// NewPolicyEvaluator creates a new policy evaluator
func NewPolicyEvaluator() *PolicyEvaluator {
	return &PolicyEvaluator{}
}

// CanExecuteAction checks if an action is allowed by the policy
func (pe *PolicyEvaluator) CanExecuteAction(policy *irv1alpha1.IncidentPolicy, action irv1alpha1.AllowedAction) bool {
	for _, allowed := range policy.Spec.AllowedActions {
		if allowed == action {
			return true
		}
	}
	return false
}

// CanScaleDelta checks if a scale operation respects the policy's maxScaleDelta
func (pe *PolicyEvaluator) CanScaleDelta(policy *irv1alpha1.IncidentPolicy, delta int32) bool {
	if policy.Spec.MaxScaleDelta == nil {
		return true
	}
	if delta < 0 {
		delta = -delta
	}
	return delta <= *policy.Spec.MaxScaleDelta
}

// RequiresApproval checks if the policy requires approval for write operations
func (pe *PolicyEvaluator) RequiresApproval(policy *irv1alpha1.IncidentPolicy) bool {
	return policy.Spec.RequireApprovalForWrites
}

// IsNamespaceAllowed checks if a namespace is allowed by the policy
func (pe *PolicyEvaluator) IsNamespaceAllowed(policy *irv1alpha1.IncidentPolicy, namespace string) bool {
	for _, allowed := range policy.Spec.AllowedNamespaces {
		if allowed == "*" || allowed == namespace {
			return true
		}
	}
	return false
}

// EvaluateIncidentForAction checks if an incident is approved for actions if policy requires it
func (pe *PolicyEvaluator) EvaluateIncidentForAction(policy *irv1alpha1.IncidentPolicy, incident *irv1alpha1.Incident) error {
	if policy.Spec.RequireApprovalForWrites && !incident.Spec.Approved {
		return fmt.Errorf("action requires approval: policy requires approval for writes and incident is not approved")
	}
	return nil
}

// EvaluateIncident evaluates an incident against a policy
func (pe *PolicyEvaluator) EvaluateIncident(policy *irv1alpha1.IncidentPolicy, incident *irv1alpha1.Incident) error {
	return pe.EvaluateIncidentForAction(policy, incident)
}

// ValidateRunbook validates a runbook against a policy
func (pe *PolicyEvaluator) ValidateRunbook(policy *irv1alpha1.IncidentPolicy, runbook *irv1alpha1.Runbook) error {
	for _, step := range runbook.Spec.Steps {
		// Only validate write actions
		if step.Type == irv1alpha1.StepTypeK8sAction {
			action := irv1alpha1.AllowedAction(step.Action)
			if !pe.CanExecuteAction(policy, action) {
				return fmt.Errorf("action %s not allowed by policy", step.Action)
			}
		}
	}
	return nil
}

// EvaluateMatchers checks if a runbook's matchers apply to an incident
func (pe *PolicyEvaluator) EvaluateMatchers(runbook *irv1alpha1.Runbook, incident *irv1alpha1.Incident) bool {
	if runbook.Spec.Matchers == nil {
		return true
	}

	// Check MatchLabels
	for key, value := range runbook.Spec.Matchers.MatchLabels {
		if incident.Spec.Labels[key] != value {
			return false
		}
	}

	// MatchExpressions evaluation could be added here
	// For now, we support basic MatchLabels

	return true
}
