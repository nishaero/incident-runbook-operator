# Incident Runbook Operator

[![Go CI](https://github.com/nishaero/incident-runbook-operator/actions/workflows/go-ci.yml/badge.svg)](https://github.com/nishaero/incident-runbook-operator/actions/workflows/go-ci.yml)
[![golangci-lint](https://github.com/nishaero/incident-runbook-operator/actions/workflows/golangci-lint.yml/badge.svg)](https://github.com/nishaero/incident-runbook-operator/actions/workflows/golangci-lint.yml)
[![Helm Chart Test](https://github.com/nishaero/incident-runbook-operator/actions/workflows/helm-chart-test.yml/badge.svg)](https://github.com/nishaero/incident-runbook-operator/actions/workflows/helm-chart-test.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/nishaero/incident-runbook-operator)](https://goreportcard.com/report/github.com/nishaero/incident-runbook-operator)

A Kubernetes operator for automating incident response through runbooks, diagnostics, and policy-driven actions.

**DISCLAIMER** : Part of the Readme and other comments are added using Local AI, sometimes it can be misleading.

## Features

- 🚀 **Automated Incident Response**: Detect incidents via Alertmanager webhooks and automatically execute response runbooks
- 📊 **Diagnostics-First**: Collect bounded evidence (pod status, events, logs) before taking action
- ⚡ **Conditional Gates**: Use Prometheus queries to gate actions until conditions are met
- 🔒 **Policy Enforcement**: Define and enforce incident policies with RBAC and approval gates
- 📝 **Audit Trail**: Complete audit history of all incident actions
- 🔐 **Security**: Hardened containers, keyless image signing, SBOM generation

## Quick Start

### Prerequisites

- Kubernetes 1.24+
- Helm 3.0+

### Installation

```bash
# Add repository (future)
# helm repo add incident-runbook-operator https://charts.incident.io
# helm repo update

# Or install from local chart
helm install incident-runbook-operator ./charts/incident-runbook-operator \
  --create-namespace \
  --namespace incident-runbook-operator-system
```

### Verify Installation

```bash
kubectl get deployment -n incident-runbook-operator-system
kubectl logs -n incident-runbook-operator-system -l app.kubernetes.io/name=incident-runbook-operator
```

## Usage

### Create a Runbook

```bash
kubectl apply -f - <<EOF
apiVersion: ir.k8s.dev/v1alpha1
kind: Runbook
metadata:
  name: pod-diagnostics
  namespace: incident-runbook-operator-system
spec:
  title: Pod Diagnostics
  matchers:
    matchLabels:
      app: "web"
  steps:
    - name: "collect-status"
      type: "Diagnostics"
      action: "collect-pod-status"
      timeoutSeconds: 30
EOF
```

### Create an Incident

```bash
kubectl apply -f - <<EOF
apiVersion: ir.k8s.dev/v1alpha1
kind: Incident
metadata:
  name: test-incident
  namespace: incident-runbook-operator-system
spec:
  title: "Pod Issue"
  source: "manual"
  severity: medium
  labels:
    app: "web"
  runbookRef: "pod-diagnostics"
EOF
```

### View Results

```bash
kubectl describe incident test-incident -n incident-runbook-operator-system
```

## Container Images

All container images are:

- Built from distroless base images
- Scanned with Trivy before push
- Signed with keyless cosign
- Accompanied by SBOMs

### Image Registry

ghcr.io/nishaero/incident-runbook-operator:v0.2.0
ghcr.io/nishaero/incident-runbook-operator:latest

### Verify Image Signature

```bash
# Install cosign
# https://docs.sigstore.dev/cosign/installation/

# Verify image signature
cosign verify \
  --certificate-identity-regexp "https://github.com/nishaero/incident-runbook-operator" \
  --certificate-oidc-issuer "https://token.actions.githubusercontent.com" \
  ghcr.io/nishaero/incident-runbook-operator:v0.2.0

# Expected output: Verification successful! ✓
```

### Scan Image for Vulnerabilities

```bash
# Install Trivy
# https://aquasecurity.github.io/trivy/latest/

# Scan image
trivy image ghcr.io/nishaero/incident-runbook-operator:v0.2.0
```

### Verify SBOM

SBOMs are attached to each release in both CycloneDX and SPDX formats:

```bash
# Download from release
wget https://github.com/nishaero/incident-runbook-operator/releases/download/v0.2.0/sbom.json

# Inspect
jq . < sbom.json | head -50
```

## Documentation

- **Quick Start**: Installation and first steps
- Architecture: System design and execution flow
- **RBAC Configuration**: Kubernetes RBAC setup
- **Supply Chain Security**: Image signing and verification
- **Threat Model**: Security analysis
- **Security Policy**: Vulnerability reporting
- Examples: Sample runbooks and incidents

## Development

### Build from Source

```bash
# Clone repository
git clone https://github.com/nishaero/incident-runbook-operator
cd incident-runbook-operator

# Build binary
make build

# Run tests
make test

# Run linting
make lint

# Generate manifests
make manifests
```

### Local Testing

```bash
# Create kind cluster
kind create cluster --config kind-config.yaml

# Apply CRDs
kubectl apply -f config/crd/bases/

# Run operator locally (requires kubeconfig)
go run cmd/manager/main.go
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make changes and test
4. Run make fmt lint test
5. Submit a pull request

### All PRs require:

- Code review approval
- Passing CI checks (linting, tests, security scans)
- Updated documentation

## Security

Reporting Vulnerabilities
*Do NOT open public issues for security vulnerabilities.*

Report to: security@incident.io

See SECURITY.md for details.

Supported Versions

| Version | Status | Support | Until |
| ------- | ------ | ------- | ----- |
| 1.x | Active | 2025-12-31 |
| 0.x | EOL | 2024-06-30 |

## License

Apache License 2.0 - See LICENSE for details

## Acknowledgments

- Built with Kubebuilder
- Container security via distroless
- Image signing via cosign
- Vulnerability scanning via Trivy
- SBOM generation via Syft

## Support

- GitHub Issues: Report bugs
- Discussions: Ask questions
- Email: support@incident.io
