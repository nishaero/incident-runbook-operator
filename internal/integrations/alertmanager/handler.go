package alertmanager

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	irv1alpha1 "incident-runbook-operator/api/v1alpha1"
)

// Handler handles incoming Alertmanager webhooks
type Handler struct {
	client client.Client
	log    logr.Logger
}

// NewHandler creates a new Alertmanager webhook handler
func NewHandler(c client.Client, log logr.Logger) *Handler {
	return &Handler{
		client: c,
		log:    log,
	}
}

// HandleWebhook processes incoming webhook payloads
func (h *Handler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.log.Error(err, "failed to read request body")
		http.Error(w, "Failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var payload WebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		h.log.Error(err, "failed to unmarshal webhook payload")
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	h.log.Info("received alertmanager webhook", "receiver", payload.Receiver, "alerts", len(payload.Alerts))

	ctx := context.Background()
	for _, alert := range payload.Alerts {
		if err := h.processAlert(ctx, &payload, &alert); err != nil {
			h.log.Error(err, "failed to process alert", "fingerprint", alert.Fingerprint)
		}
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

// processAlert creates or updates an Incident CR based on an alert
func (h *Handler) processAlert(ctx context.Context, payload *WebhookPayload, alert *Alert) error {
	incidentName := h.generateIncidentName(alert)
	namespace := "default"

	existing := &irv1alpha1.Incident{}
	namespacedName := client.ObjectKey{Name: incidentName, Namespace: namespace}
	err := h.client.Get(ctx, namespacedName, existing)

	if err == nil {
		// Update existing incident
		return h.updateIncident(ctx, existing, payload, alert)
	}

	if !client.IgnoreNotFound(err) != nil {
		return err
	}

	// Create new incident
	return h.createIncident(ctx, incidentName, namespace, payload, alert)
}

// createIncident creates a new Incident CR
func (h *Handler) createIncident(ctx context.Context, name, namespace string, payload *WebhookPayload, alert *Alert) error {
	incident := &irv1alpha1.Incident{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			Labels: map[string]string{
				"alertmanager.io/receiver": payload.Receiver,
				"alertmanager.io/alertname": alert.Labels["alertname"],
				"alertmanager.io/fingerprint": alert.Fingerprint,
			},
			Annotations: map[string]string{
				"alertmanager.io/groupKey": payload.GroupKey,
			},
		},
		Spec: irv1alpha1.IncidentSpec{
			Title:       alert.Labels["alertname"],
			Description: alert.Annotations["description"],
			Source:      "alertmanager",
			Severity:    h.mapSeverity(alert.Labels["severity"]),
			Labels:      alert.Labels,
		},
		Status: irv1alpha1.IncidentStatus{
			Phase:      irv1alpha1.IncidentPhaseOpen,
			StartTime:  metav1.Now(),
			LastUpdate: metav1.Now(),
			Message:    "Created from Alertmanager webhook",
			AuditEntries: []irv1alpha1.AuditEntry{
				{
					Timestamp: metav1.Now(),
					Actor:     "alertmanager-webhook",
					Action:    "create",
					Message:   "Incident created from alert",
					Result:    "success",
				},
			},
		},
	}

	if err := h.client.Create(ctx, incident); err != nil {
		h.log.Error(err, "failed to create incident", "name", name, "namespace", namespace)
		return err
	}

	h.log.Info("created incident from alert", "incident", name, "alert", alert.Fingerprint)
	return nil
}

// updateIncident updates an existing Incident CR
func (h *Handler) updateIncident(ctx context.Context, incident *irv1alpha1.Incident, payload *WebhookPayload, alert *Alert) error {
	incident.Status.LastUpdate = metav1.Now()

	if alert.Status == "firing" && incident.Status.Phase != irv1alpha1.IncidentPhaseInProgress {
		incident.Status.Phase = irv1alpha1.IncidentPhaseInProgress
		incident.Status.Message = "Alert firing"
	} else if alert.Status == "resolved" && incident.Status.Phase != irv1alpha1.IncidentPhaseResolved {
		incident.Status.Phase = irv1alpha1.IncidentPhaseResolved
		incident.Status.ResolvedTime = metav1.Now()
		incident.Status.Message = "Alert resolved"
	}

	incident.Status.AuditEntries = append(incident.Status.AuditEntries, irv1alpha1.AuditEntry{
		Timestamp: metav1.Now(),
		Actor:     "alertmanager-webhook",
		Action:    "update",
		Message:   fmt.Sprintf("Alert status: %s", alert.Status),
		Result:    "success",
	})

	if len(incident.Status.AuditEntries) > 100 {
		incident.Status.AuditEntries = incident.Status.AuditEntries[len(incident.Status.AuditEntries)-100:]
	}

	if err := h.client.Update(ctx, incident); err != nil {
		h.log.Error(err, "failed to update incident", "name", incident.Name)
		return err
	}

	h.log.Info("updated incident from alert", "incident", incident.Name, "status", alert.Status)
	return nil
}

// generateIncidentName generates a deterministic incident name from alert
func (h *Handler) generateIncidentName(alert *Alert) string {
	return fmt.Sprintf("alert-%s", alert.Fingerprint[:12])
}

// mapSeverity maps Alertmanager severity to incident severity
func (h *Handler) mapSeverity(severity string) irv1alpha1.IncidentSeverity {
	switch strings.ToLower(severity) {
	case "critical":
		return irv1alpha1.SeverityCritical
	case "high":
		return irv1alpha1.SeverityHigh
	case "medium":
		return irv1alpha1.SeverityMedium
	case "low":
		return irv1alpha1.SeverityLow
	default:
		return irv1alpha1.SeverityMedium
	}
}
