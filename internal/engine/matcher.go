package engine

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"

	irv1alpha1 "incident-runbook-operator/api/v1alpha1"
)

// Matcher matches incidents to runbooks based on label selectors
type Matcher struct{}

// NewMatcher creates a new incident-runbook matcher
func NewMatcher() *Matcher {
	return &Matcher{}
}

// Matches checks if a runbook matches an incident
func (m *Matcher) Matches(runbook *irv1alpha1.Runbook, incident *irv1alpha1.Incident) bool {
	if runbook.Spec.Matchers == nil {
		return false
	}

	// Match MatchLabels exactly
	for key, value := range runbook.Spec.Matchers.MatchLabels {
		incidentValue, exists := incident.Spec.Labels[key]
		if !exists || incidentValue != value {
			return false
		}
	}

	// Match MatchExpressions using label selector
	if len(runbook.Spec.Matchers.MatchExpressions) > 0 {
		selector := &metav1.LabelSelector{
			MatchLabels:      runbook.Spec.Matchers.MatchLabels,
			MatchExpressions: runbook.Spec.Matchers.MatchExpressions,
		}

		labelSelector, err := metav1.LabelSelectorAsSelector(selector)
		if err != nil {
			return false
		}

		return labelSelector.Matches(labels.Set(incident.Spec.Labels))
	}

	return len(runbook.Spec.Matchers.MatchLabels) > 0
}
