package audit

import (
	"fmt"

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	irv1alpha1 "incident-runbook-operator/api/v1alpha1"
)

// AuditLogger logs audit entries for incidents
type AuditLogger struct {
	log logr.Logger
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger(log logr.Logger) *AuditLogger {
	return &AuditLogger{log: log}
}

// LogError logs an error audit entry
func (al *AuditLogger) LogError(incident *irv1alpha1.Incident, action string, message string) {
	incident.Status.AuditEntries = append(incident.Status.AuditEntries, irv1alpha1.AuditEntry{
		Timestamp: metav1.Now(),
		Actor:     "execution-engine",
		Action:    action,
		Message:   message,
		Result:    "error",
	})
	al.log.Error(nil, message, "action", action, "incident", incident.Name)
}

// LogDiagnostics logs successful diagnostics execution
func (al *AuditLogger) LogDiagnostics(incident *irv1alpha1.Incident, runbookName string, results []string) {
	summary := fmt.Sprintf("Executed diagnostics from runbook %s. Collected %d results.", runbookName, len(results))

	incident.Status.AuditEntries = append(incident.Status.AuditEntries, irv1alpha1.AuditEntry{
		Timestamp: metav1.Now(),
		Actor:     "execution-engine",
		Action:    "execute_diagnostics",
		Message:   summary,
		Result:    "success",
	})

	al.log.Info("diagnostics completed", "incident", incident.Name, "runbook", runbookName, "results", len(results))
}

// LogActions logs successful action execution
func (al *AuditLogger) LogActions(incident *irv1alpha1.Incident, runbookName string, results []string) {
	summary := fmt.Sprintf("Executed %d actions from runbook %s.", len(results), runbookName)
	for i, result := range results {
		summary += fmt.Sprintf(" [%d] %s.", i+1, result)
	}

	incident.Status.AuditEntries = append(incident.Status.AuditEntries, irv1alpha1.AuditEntry{
		Timestamp: metav1.Now(),
		Actor:     "execution-engine",
		Action:    "execute_actions",
		Message:   summary,
		Result:    "success",
	})

	al.log.Info("actions completed", "incident", incident.Name, "runbook", runbookName, "count", len(results))
}

// HasAuditEntry checks if an audit entry with given action and result exists
func HasAuditEntry(incident *irv1alpha1.Incident, action string, result string) bool {
	for _, entry := range incident.Status.AuditEntries {
		if entry.Action == action && entry.Result == result {
			return true
		}
	}
	return false
}

// GetLastAuditEntry returns the most recent audit entry matching the action
func GetLastAuditEntry(incident *irv1alpha1.Incident, action string) *irv1alpha1.AuditEntry {
	for i := len(incident.Status.AuditEntries) - 1; i >= 0; i-- {
		if incident.Status.AuditEntries[i].Action == action {
			return &incident.Status.AuditEntries[i]
		}
	}
	return nil
}

// PruneAuditEntries removes old audit entries beyond a threshold
func PruneAuditEntries(incident *irv1alpha1.Incident, maxEntries int) {
	if len(incident.Status.AuditEntries) > maxEntries {
		incident.Status.AuditEntries = incident.Status.AuditEntries[len(incident.Status.AuditEntries)-maxEntries:]
	}
}
