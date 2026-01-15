package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// StepType represents the type of runbook step
// +kubebuilder:validation:Enum=Diagnostics;K8sAction;PrometheusGate
type StepType string

const (
	StepTypeDiagnostics   StepType = "Diagnostics"
	StepTypeK8sAction     StepType = "K8sAction"
	StepTypePrometheusGate StepType = "PrometheusGate"
)

// RetryPolicy defines retry behavior
type RetryPolicy struct {
	// MaxRetries count
	// +kubebuilder:validation:Minimum=0
	MaxRetries int32 `json:"maxRetries,omitempty"`

	// BackoffSeconds between retries
	// +kubebuilder:validation:Minimum=1
	BackoffSeconds int32 `json:"backoffSeconds,omitempty"`
}

// RunbookStep defines a single step in a runbook
type RunbookStep struct {
	// Name of the step
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// Type of step: Diagnostics, K8sAction, PrometheusGate
	Type StepType `json:"type"`

	// Description of what this step does
	// +kubebuilder:validation:Optional
	Description string `json:"description,omitempty"`

	// Action to execute
	// +kubebuilder:validation:MinLength=1
	Action string `json:"action"`

	// Parameters for the action
	// +kubebuilder:validation:Optional
	Parameters map[string]string `json:"parameters,omitempty"`

	// Timeout in seconds
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Optional
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty"`

	// RetryPolicy for this step
	// +kubebuilder:validation:Optional
	RetryPolicy *RetryPolicy `json:"retryPolicy,omitempty"`
}

// LabelMatcher defines label matching criteria
type LabelMatcher struct {
	// MatchLabels exact label matching
	// +kubebuilder:validation:Optional
	MatchLabels map[string]string `json:"matchLabels,omitempty"`

	// MatchExpressions for advanced label matching
	// +kubebuilder:validation:Optional
	MatchExpressions []metav1.LabelSelectorRequirement `json:"matchExpressions,omitempty"`
}

// RunbookSpec defines the desired state of Runbook
type RunbookSpec struct {
	// Title of the runbook
	// +kubebuilder:validation:MinLength=1
	Title string `json:"title"`

	// Description of the runbook
	// +kubebuilder:validation:Optional
	Description string `json:"description,omitempty"`

	// Matchers defines label-selector-like matching criteria
	// +kubebuilder:validation:Optional
	Matchers *LabelMatcher `json:"matchers,omitempty"`

	// Steps in the runbook
	// +kubebuilder:validation:MinItems=1
	Steps []RunbookStep `json:"steps"`

	// Owner email or identifier
	// +kubebuilder:validation:Optional
	Owner string `json:"owner,omitempty"`

	// Tags for categorization
	// +kubebuilder:validation:Optional
	Tags []string `json:"tags,omitempty"`
}

// RunbookStatus defines the observed state of Runbook
type RunbookStatus struct {
	// Phase: Ready, Disabled
	// +kubebuilder:validation:Enum=Ready;Disabled
	Phase string `json:"phase,omitempty"`

	// ExecutionCount of this runbook
	// +kubebuilder:validation:Minimum=0
	ExecutionCount int32 `json:"executionCount,omitempty"`

	// LastExecuted timestamp
	// +kubebuilder:validation:Optional
	LastExecuted metav1.Time `json:"lastExecuted,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=rb;rbs

// Runbook is the Schema for the runbooks API
type Runbook struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   RunbookSpec   `json:"spec,omitempty"`
	Status RunbookStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// RunbookList contains a list of Runbook
type RunbookList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Runbook `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Runbook{}, &RunbookList{})
}
