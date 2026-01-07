package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// AllowedAction represents allowed actions in an incident policy
// +kubebuilder:validation:Enum=scale;rollback;restart;drain;cordon;drain-and-cordon;reboot
type AllowedAction string

const (
	ActionScale           AllowedAction = "scale"
	ActionRollback        AllowedAction = "rollback"
	ActionRestart         AllowedAction = "restart"
	ActionDrain           AllowedAction = "drain"
	ActionCordon          AllowedAction = "cordon"
	ActionDrainAndCordon  AllowedAction = "drain-and-cordon"
	ActionReboot          AllowedAction = "reboot"
)

// IncidentPolicySpec defines the desired state of IncidentPolicy
type IncidentPolicySpec struct {
	// Description of the incident policy
	// +kubebuilder:validation:Optional
	Description string `json:"description,omitempty"`

	// AllowedNamespaces specifies which namespaces this policy applies to
	// +kubebuilder:validation:MinItems=1
	AllowedNamespaces []string `json:"allowedNamespaces"`

	// AllowedActions specifies which actions are permitted
	// +kubebuilder:validation:MinItems=1
	AllowedActions []AllowedAction `json:"allowedActions"`

	// MaxScaleDelta is the maximum percentage change for scaling actions
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	// +kubebuilder:validation:Optional
	MaxScaleDelta *int32 `json:"maxScaleDelta,omitempty"`

	// AllowRollback indicates if rollback actions are allowed
	// +kubebuilder:validation:Optional
	AllowRollback bool `json:"allowRollback,omitempty"`

	// RequireApprovalForWrites requires approval before write operations
	// +kubebuilder:validation:Optional
	RequireApprovalForWrites bool `json:"requireApprovalForWrites,omitempty"`

	// Severity level: critical, high, medium, low
	// +kubebuilder:validation:Optional
	Severity string `json:"severity,omitempty"`

	// RunbookRef references the associated Runbook
	// +kubebuilder:validation:Optional
	RunbookRef string `json:"runbookRef,omitempty"`

	// AutoResolve indicates if incidents matching this policy auto-resolve
	// +kubebuilder:validation:Optional
	AutoResolve bool `json:"autoResolve,omitempty"`

	// EscalationTimeoutSeconds time before escalating
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Optional
	EscalationTimeoutSeconds *int32 `json:"escalationTimeoutSeconds,omitempty"`
}

// IncidentPolicyStatus defines the observed state of IncidentPolicy
type IncidentPolicyStatus struct {
	// Phase of the policy: Active, Inactive
	// +kubebuilder:validation:Enum=Active;Inactive
	Phase string `json:"phase,omitempty"`

	// ActiveIncidents count of incidents using this policy
	// +kubebuilder:validation:Minimum=0
	ActiveIncidents int32 `json:"activeIncidents,omitempty"`

	// LastUpdated timestamp
	LastUpdated metav1.Time `json:"lastUpdated,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=ipol;ipols

// IncidentPolicy is the Schema for the incidentpolicies API
type IncidentPolicy struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   IncidentPolicySpec   `json:"spec,omitempty"`
	Status IncidentPolicyStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// IncidentPolicyList contains a list of IncidentPolicy
type IncidentPolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []IncidentPolicy `json:"items"`
}

func init() {
	SchemeBuilder.Register(&IncidentPolicy{}, &IncidentPolicyList{})
}
