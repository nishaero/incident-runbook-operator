# Quick Start

[![Go CI](https://github.com/nishaero/incident-runbook-operator/actions/workflows/go-ci.yml/badge.svg)](https://github.com/nishaero/incident-runbook-operator/actions/workflows/go-ci.yml)
[![golangci-lint](https://github.com/nishaero/incident-runbook-operator/actions/workflows/golangci-lint.yml/badge.svg)](https://github.com/nishaero/incident-runbook-operator/actions/workflows/golangci-lint.yml)
[![Helm Chart Test](https://github.com/nishaero/incident-runbook-operator/actions/workflows/helm-chart-test.yml/badge.svg)](https://github.com/nishaero/incident-runbook-operator/actions/workflows/helm-chart-test.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/nishaero/incident-runbook-operator)](https://goreportcard.com/report/github.com/nishaero/incident-runbook-operator)

## Installation

### Prerequisites

- Kubernetes 1.24+
- Helm 3.0+
- (Optional) Prometheus for gate steps
- (Optional) Alertmanager for webhook integration

### Install via Helm

1. Add the Helm repository (or use local chart):

```bash
# For local installation
cd charts
helm install incident-runbook-operator ./incident-runbook-operator \
  --create-namespace \
  --namespace incident-runbook-operator-system
```

2. Verify installation:

```bash
kubectl get deployment -n incident-runbook-operator-system
kubectl get pods -n incident-runbook-operator-system
```

3. Check operator logs:

```bash
kubectl logs -n incident-runbook-operator-system \
  -l app.kubernetes.io/name=incident-runbook-operator -f
```

### Custom Configuration

Install with custom values:

```bash
helm install incident-runbook-operator ./incident-runbook-operator \
  --create-namespace \
  --namespace incident-runbook-operator-system \
  --values custom-values.yaml
```

Example `custom-values.yaml`:

```yaml
operator:
  incidentNamespace: "incidents"
  leaderElection: true
  prometheus:
    enabled: true
    baseURL: "http://prometheus.monitoring:9090"

image:
  repository: ghcr.io/nishaero/incident-runbook-operator
  tag: "v0.2.0"

resources:
  requests:
    memory: "256Mi"
    cpu: "250m"
  limits:
    memory: "512Mi"
    cpu: "500m"

podSecurityContext:
  runAsNonRoot: true
  runAsUser: 65532
```

## Helm Chart Testing

The Helm chart is automatically tested on every push and pull request using:

- **Chart Linting**: Validates chart structure and values schema using `helm lint`
- **Chart Testing**: Uses [Helm Chart Testing](https://github.com/helm/chart-testing) to verify:
  - YAML syntax and structure
  - Values validation
  - Manifest rendering
- **Installation Testing**: Spins up a KinD cluster and performs actual Helm installations
- **Security Scanning**: Runs Trivy to scan Helm chart for vulnerabilities

Test results are available in the GitHub Actions workflow: [Helm Chart Test](https://github.com/nishaero/incident-runbook-operator/actions/workflows/helm-chart-test.yml)

### Local Chart Testing

To test the Helm chart locally:

```bash
# Install chart-testing tools
brew install chart-testing

# Lint the chart
ct lint --config ct.yaml

# Create a local KinD cluster for testing
kind create cluster --config kind-config.yaml

# Apply CRDs
kubectl apply -f config/crd/bases/

# Install and test the chart
ct install --config ct.yaml
```

## Create Your First Runbook

1. Create a simple diagnostics-only runbook:

```bash
kubectl apply -f - <<EOF
apiVersion: ir.k8s.dev/v1alpha1
kind: Runbook
metadata:
  name: pod-diagnostics
  namespace: incident-runbook-operator-system
spec:
  title: Pod Diagnostics
  description: Collect pod status and events
  owner: platform-team@example.com
  tags:
    - pod
    - diagnostics
  
  matchers:
    matchLabels:
      app: "web"
  
  steps:
    - name: "collect-status"
      type: "Diagnostics"
      description: "Get pod status"
      action: "collect-pod-status"
      timeoutSeconds: 30

    - name: "collect-events"
      type: "Diagnostics"
      description: "Get pod events"
      action: "collect-pod-events"
      timeoutSeconds: 30
      parameters:
        label-selector: "app=web"
EOF
```

2. Verify runbook was created:

```bash
kubectl get runbook -n incident-runbook-operator-system
kubectl describe runbook pod-diagnostics -n incident-runbook-operator-system
```

## Create Your First Incident

1. Create a test incident:

```bash
kubectl apply -f - <<EOF
apiVersion: ir.k8s.dev/v1alpha1
kind: Incident
metadata:
  name: test-incident-$(date +%s)
  namespace: incident-runbook-operator-system
spec:
  title: "Test Pod Issue"
  description: "Testing incident detection"
  source: "manual"
  severity: medium
  labels:
    app: "web"
    environment: "test"
  runbookRef: "pod-diagnostics"
EOF
```

2. Check incident status:

```bash
kubectl get incidents -n incident-runbook-operator-system
kubectl describe incident <incident-name> -n incident-runbook-operator-system
```

3. View audit trail:

```bash
kubectl get incident <incident-name> -n incident-runbook-operator-system -o yaml | grep -A 50 "auditEntries"
```

## Configure Alertmanager Integration

1. Get the webhook service endpoint:

```bash
kubectl get svc -n incident-runbook-operator-system incident-runbook-operator
```

2. Update Alertmanager configuration:

```yaml
# alertmanager.yml
global:
  resolve_timeout: 5m

route:
  receiver: incident-ops
  routes:
    - match_re:
        severity: critical|high
      receiver: incident-ops

receivers:
  - name: incident-ops
    webhook_configs:
      - url: 'http://incident-runbook-operator.incident-runbook-operator-system:80/webhook/alertmanager'
        send_resolved: true
```

3. Reload Alertmanager:

```bash
amtool config routes
# OR
curl -X POST http://alertmanager:9093/-/reload
```

## Configure Prometheus Integration (for Gate Steps)

1. Update values to enable Prometheus:

```bash
helm upgrade incident-runbook-operator ./incident-runbook-operator \
  --namespace incident-runbook-operator-system \
  --set operator.prometheus.enabled=true \
  --set operator.prometheus.baseURL="http://prometheus.monitoring:9090"
```

2. Create a runbook with gate step:

```bash
kubectl apply -f - <<EOF
apiVersion: ir.k8s.dev/v1alpha1
kind: Runbook
metadata:
  name: scale-down-if-stable
  namespace: incident-runbook-operator-system
spec:
  title: Scale Down If Stable
  description: Wait for metrics to stabilize before scaling  
  steps:
    - name: "wait-for-stability"
      type: "PrometheusGate"
      description: "Wait for error rate to drop below 1%"
      action: "prometheus-gate"
      parameters:
        query: "rate(http_requests_total{status=~'5..'}[5m]) < 0.01"
        poll-interval-seconds: "10"
      timeoutSeconds: 600

    - name: "scale-down"
      type: "K8sAction"
      description: "Scale deployment to 1 replica"
      action: "scale"
      parameters:
        deployment: "web-app"
        replicas: "1"
EOF
```

## Create an Incident Policy

1. Define enforcement rules:

```bash
kubectl apply -f - <<EOF
apiVersion: ir.k8s.dev/v1alpha1
kind: IncidentPolicy
metadata:
  name: safe-operations
  namespace: incident-runbook-operator-system
spec:
  description: "Safe operational policies"
  allowedNamespaces:
    - "prod"
    - "staging"
  allowedActions:
    - scale
    - rollout-restart
  maxScaleDelta: 50
  requireApprovalForWrites: true
EOF
```

2. Reference policy in incident:

```bash
kubectl apply -f - <<EOF
apiVersion: ir.k8s.dev/v1alpha1
kind: Incident
metadata:
  name: prod-scaling
  namespace: incident-runbook-operator-system
spec:
  title: "High Load in Prod"
  policyRef: "safe-operations"
  approved: false  # Requires approval before action
  severity: high
  labels:
    app: "web"
    environment: "prod"
EOF
```

3. Approve for action:

```bash
kubectl patch incident prod-scaling \
  -n incident-runbook-operator-system \
  -p '{"spec":{"approved":true}}' \
  --type merge
```

## Example Workflows

### Workflow 1: Automatic Diagnostics on Alert

Alertmanager sends alert → Incident created → Runbook diagnostics execute automatically

```bash
# Simulate alert
curl -X POST http://localhost:8082/webhook/alertmanager \
  -H "Content-Type: application/json" \
  -d @alert-payload.json
```

### Workflow 2: Manual Incident with Approval

1. Create incident with `approved: false`
2. Review audit trail and diagnostics
3. Approve: `kubectl patch incident ... --type merge -p '{"spec":{"approved":true}}'`
4. Action steps execute automatically

### Workflow 3: Conditional Actions with Gates

Runbook executes diagnostic steps → Gate waits for Prometheus condition → Action executes if gate passes

## Monitoring and Observability

1. Check operator metrics:

```bash
kubectl port-forward -n incident-runbook-operator-system \
  svc/incident-runbook-operator 8080:8080

# Query metrics
curl http://localhost:8080/metrics
```

2. Monitor incidents in real-time:

```bash
kubectl get incidents -n incident-runbook-operator-system --watch
```

3. Stream logs:

```bash
kubectl logs -n incident-runbook-operator-system \
  -l app.kubernetes.io/name=incident-runbook-operator \
  -f --all-containers=true
```

## Troubleshooting

### Operator not starting

```bash
# Check deployment status
kubectl describe deployment -n incident-runbook-operator-system

# Check pod events
kubectl describe pod -n incident-runbook-operator-system -l app.kubernetes.io/name=incident-runbook-operator

# View operator logs
kubectl logs -n incident-runbook-operator-system -l app.kubernetes.io/name=incident-runbook-operator
```

### Incident not executing runbook

```bash
# Check incident status
kubectl describe incident <name> -n incident-runbook-operator-system

# Verify runbook exists
kubectl get runbook -n incident-runbook-operator-system

# Check if matchers match
kubectl get incident <name> -n incident-runbook-operator-system -o jsonpath='{.spec.labels}'
```

### Gate step timing out

```bash
# Verify Prometheus connectivity
kubectl exec -it <operator-pod> -n incident-runbook-operator-system -- \
  curl http://prometheus.monitoring:9090/-/healthy

# Check gate query manually
# Curl Prometheus API with the gate query
curl 'http://prometheus.monitoring:9090/api/v1/query?query=<query>'
```

## Next Steps

- Review [Architecture](./architecture.md) to understand execution flow
- Check [RBAC Configuration](./rbac.md) for permission setup
- See [examples/](./examples/) for complete runbook samples
- Review [Security Policy](../SECURITY.md) and [Threat Model](./threat-model.md)
