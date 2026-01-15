package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// IncidentPhase represents the phase of an incident
// +kubebuilder:validation:Enum=Open;InProgress;Resolved;Closed
type IncidentPhase string

const (
	IncidentPhaseOpen       IncidentPhase = "Open"
	IncidentPhaseInProgress IncidentPhase = "InProgress"
	IncidentPhaseResolved   IncidentPhase = "Resolved"
	IncidentPhaseClosed     IncidentPhase = "Closed"
)

// IncidentSeverity represents incident severity levels
// +kubebuilder:validation:Enum=critical;high;medium;low
type IncidentSeverity string

const (
	SeverityCritical IncidentSeverity = "critical"
	SeverityHigh     IncidentSeverity = "high"
	SeverityMedium   IncidentSeverity = "medium"
	SeverityLow      IncidentSeverity = "low"
)

// AuditEntry tracks audit log entries for an incident
type AuditEntry struct {
	// Timestamp of the audit event
	Timestamp metav1.Time `json:"timestamp"`

	// Actor performing the action
	// +kubebuilder:validation:MinLength=1
	Actor string `json:"actor"`

	// Action performed
	// +kubebuilder:validation:MinLength=1
	Action string `json:"action"`

	// Message describing the action
	// +kubebuilder:validation:Optional
	Message string `json:"message,omitempty"`

	// Result of the action
	// +kubebuilder:validation:Optional
	Result string `json:"result,omitempty"`
}

// IncidentSpec defines the desired state of Incident
type IncidentSpec struct {
	// Title of the incident
	// +kubebuilder:validation:MinLength=1
	Title string `json:"title"`

	// Description of the incident
	// +kubebuilder:validation:Optional
	Description string `json:"description,omitempty"`

	// Source of the incident (e.g., alert, manual, webhook)
	// +kubebuilder:validation:Optional
	Source string `json:"source,omitempty"`

	// Labels for categorization and filtering
	// +kubebuilder:validation:Optional
	Labels map[string]string `json:"labels,omitempty"`

	// Severity: critical, high, medium, low
	// +kubebuilder:validation:Required
	Severity IncidentSeverity `json:"severity"`

	// PolicyRef references the IncidentPolicy
	// +kubebuilder:validation:Optional
	PolicyRef string `json:"policyRef,omitempty"`

	// RunbookRef references the Runbook to execute
	// +kubebuilder:validation:Optional
	RunbookRef string `json:"runbookRef,omitempty"`

	// Assignee of the incident
	// +kubebuilder:validation:Optional
	Assignee string `json:"assignee,omitempty"`

	// NotificationChannels where alerts are sent
	// +kubebuilder:validation:Optional
	NotificationChannels []string `json:"notificationChannels,omitempty"`

	// Approved indicates if the incident has been approved for action
	// +kubebuilder:validation:Optional
	Approved bool `json:"approved,omitempty"`
}

// IncidentStatus defines the observed state of Incident
type IncidentStatus struct {
	// Phase: Open, InProgress, Resolved, Closed
	Phase IncidentPhase `json:"phase,omitempty"`

	// StartTime of the incident
	// +kubebuilder:validation:Optional
	StartTime metav1.Time `json:"startTime,omitempty"`

	// ResolvedTime when incident was resolved
	// +kubebuilder:validation:Optional
	ResolvedTime metav1.Time `json:"resolvedTime,omitempty"`

	// LastUpdate timestamp
	// +kubebuilder:validation:Optional
	LastUpdate metav1.Time `json:"lastUpdate,omitempty"`

	// RunbookStatus tracks runbook execution
	// +kubebuilder:validation:Optional
	RunbookStatus string `json:"runbookStatus,omitempty"`

	// Message about current status
	// +kubebuilder:validation:Optional
	Message string `json:"message,omitempty"`

	// AuditEntries tracks all actions taken on this incident
	// +kubebuilder:validation:Optional
	AuditEntries []AuditEntry `json:"auditEntries,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=inc;incs

// Incident is the Schema for the incidents API
type Incident struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   IncidentSpec   `json:"spec,omitempty"`
	Status IncidentStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// IncidentList contains a list of Incident
type IncidentList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Incident `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Incident{}, &IncidentList{})
}
