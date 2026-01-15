package alertmanager

import "time"

// Alert represents a single alert in the Alertmanager payload
type Alert struct {
	Status       string            `json:"status"`
	Labels       map[string]string `json:"labels"`
	Annotations  map[string]string `json:"annotations"`
	StartsAt     time.Time         `json:"startsAt"`
	EndsAt       time.Time         `json:"endsAt"`
	GeneratorURL string            `json:"generatorURL"`
	Fingerprint  string            `json:"fingerprint"`
}

// GroupLabels represents the group labels for a batch of alerts
type GroupLabels struct {
	AlertName string `json:"alertname"`
	Severity  string `json:"severity"`
}

// WebhookPayload represents the incoming Alertmanager webhook payload
type WebhookPayload struct {
	Status      string      `json:"status"`
	Alerts      []Alert     `json:"alerts"`
	GroupLabels GroupLabels `json:"groupLabels"`
	GroupKey    string      `json:"groupKey"`
	ExternalURL string      `json:"externalURL"`
	Version     string      `json:"version"`
	Receiver    string      `json:"receiver"`
}

// AlertKey generates a deterministic key for deduplication
func (a *Alert) Key() string {
	return a.Fingerprint
}

// GroupKey generates a deterministic key for the alert group
func (wp *WebhookPayload) GroupKey() string {
	return wp.GroupKey
}
