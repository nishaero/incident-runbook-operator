# Supply Chain Security

This document outlines the security practices and controls for the Incident Runbook Operator project.

## Overview

Supply chain security covers the entire development and deployment lifecycle, from source code through build artifacts to runtime execution.

## Dependency Management

### Go Dependencies

- **Locked Versions**: All Go dependencies are pinned to specific versions in `go.mod`
- **Vulnerability Scanning**: Automated `govulncheck` runs on every pull request
- **Regular Updates**: Dependencies are updated on a regular schedule with security patches prioritized
- **Minimal Dependencies**: We minimize external dependencies to reduce attack surface

### Checking for Vulnerabilities

```bash
# Local vulnerability check
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...

# GitHub Actions runs this automatically on every PR
```

### Dependency Audit

```bash
# Check for known vulnerabilities in dependencies
go list -json -m all | nancy sleuth
```

## Source Code Security

### Code Review

- All changes require pull request review
- At least one approval required before merge
- Security reviewers check for:
  - Hardcoded credentials
  - Unsafe crypto operations
  - SQL injection vulnerabilities
  - Authorization bypass risks
  - Information disclosure

### Secrets Detection

- TruffleHog scans all PRs for accidentally committed secrets
- No passwords, API keys, or tokens should be in code
- Use environment variables or mounted secrets in production

### SAST (Static Application Security Testing)

- **golangci-lint**: Lints code for security issues
- **Trivy**: Scans filesystem and codebase for vulnerabilities
- **Hadolint**: Validates Dockerfile security best practices

## Build Security

### Container Images

- **Base Images**: Use distroless/minimal base images
- **Vulnerability Scanning**: Trivy scans image layers before and after push
- **No Root User**: Operator runs as non-root user (UID 65532)
- **Read-Only Filesystem**: Root filesystem is read-only where possible
- **Capability Dropping**: All unnecessary Linux capabilities are dropped

Example Dockerfile hardening:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /workspace
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o incident-runbook-operator cmd/manager/main.go

FROM gcr.io/distroless/static:nonroot
COPY --from=builder /workspace/incident-runbook-operator /
USER nonroot:nonroot
ENTRYPOINT ["/incident-runbook-operator"]
```

### Binary Artifacts

- Builds are reproducible
- Build artifacts are signed with cosign
- Build logs are retained for audit trails

## Artifact Security

### Container Registry

- **Registry**: GitHub Container Registry (GHCR)
- **Authentication**: Requires GitHub token to push
- **Access Control**: Private repo images require authentication
- **Image Scanning**: Trivy scans before and after push
- **Image Signing**: All images signed with keyless cosign

Images are pushed with multiple tags:

- `latest`: Always points to the latest stable release
- `semver`: Specific semantic version tags (e.g., `v1.0.0`)
- `commit`: Short Git commit hash for exact versioning

## Kubernetes Security

### RBAC

Operator has minimal required permissions:

```yaml
rules:
  # Read-only for CRDs
  - apiGroups: ["ir.k8s.dev"]
    resources: ["incidents", "runbooks", "incidentpolicies"]
    verbs: ["get", "list", "watch"]
  
  # Status updates only
  - apiGroups: ["ir.k8s.dev"]
    resources: ["incidents/status"]
    verbs: ["get", "update", "patch"]
  
  # Read pods and events
  - apiGroups: [""]
    resources: ["pods", "events"]
    verbs: ["get", "list", "watch"]
  
  # Update deployments (for actions)
  - apiGroups: ["apps"]
    resources: ["deployments"]
    verbs: ["get", "list", "watch", "update", "patch"]
```

### Pod Security

All containers run with hardened security context:

```yaml
securityContext:
  allowPrivilegeEscalation: false
  capabilities:
    drop:
      - ALL
  readOnlyRootFilesystem: true
  runAsNonRoot: true
  runAsUser: 65532
```

### Network Policy

Optional network policies restrict traffic:
- Ingress: Accept from Alertmanager, same namespace
- Egress: Allow to API server, Prometheus, DNS

## Incident Response

### Vulnerability Reporting

**Please do NOT open public issues for security vulnerabilities.**

Report security issues to: **security@incident.io**

Include:
- Description of vulnerability
- Affected versions
- Steps to reproduce
- Suggested mitigation

**Response time**: We aim to respond within 48 hours.

### Security Updates

- Critical vulnerabilities: hotfix releases within 24 hours
- High severity: patched in next release
- Medium/Low: included in regular releases
- Security advisories published for all vulnerability patches

## Compliance

### Standards and Frameworks

- **CIS Kubernetes Benchmark**: Deployment aligns with CIS guidelines
- **NIST Cybersecurity Framework**: Follows NIST CSF practices
- **OWASP Top 10**: Mitigates OWASP identified risks

### Audit and Logging

- All actions logged with audit entries in Incident status
- Operator logs include actor, action, timestamp
- Audit trails retained for 90 days (configurable)

## Continuous Monitoring

### Automated Scans

GitHub Actions runs security scans on every PR:

1. **Trivy Filesystem Scan**: Detects known vulnerabilities
2. **Dependency Check**: Govulncheck for Go vulnerabilities
3. **Dockerfile Analysis**: Hadolint validates build file
4. **Secret Detection**: TruffleHog finds committed secrets
5. **Helm Chart Scan**: Validates Helm security configs
6. **SBOM Generation**: Produces Software Bill of Materials

### Results Dashboard

Security scan results available at:
- GitHub Security tab: [Code scanning alerts](https://github.com/nishaero/incident-runbook-operator/security/code-scanning)
- Actions tab: Individual workflow runs

## Best Practices for Users

### Deploying the Operator

1. **Use Official Images**: Only use images from `ghcr.io/nishaero/incident-runbook-operator`
2. **Pin Versions**: Don't use `latest` tag in production
3. **Scan Images**: Run Trivy on images in your registry
4. **Network Policies**: Implement network policies to restrict operator traffic
5. **RBAC**: Customize RBAC to match your namespace strategy

### Writing Runbooks

1. **Avoid Hardcoded Secrets**: Use ConfigMaps/Secrets for sensitive data
2. **Limit Scope**: Use allowedNamespaces in policies
3. **Require Approval**: Set requireApprovalForWrites for sensitive actions
4. **Audit Regularly**: Review audit entries for unexpected actions
5. **Test Changes**: Test runbooks in staging before production

### Monitoring

1. **Watch Audit Entries**: Monitor Incident.status.auditEntries
2. **Alert on Failures**: Alert when action steps fail
3. **Review Logs**: Regularly review operator logs
4. **Check Metrics**: Monitor operator performance metrics
5. **Validate Gates**: Ensure Prometheus gates work correctly

## Security Roadmap

Planned enhancements:

- [ ] Image signing with cosign
- [ ] Release attestations (SLSA provenance)
- [ ] Supply chain integrity checks
- [ ] Enhanced audit trail encryption
- [ ] Secrets management integration (Vault, AWS Secrets Manager)
- [ ] Fine-grained RBAC for incident approval
- [ ] Policy-as-code framework (OPA/Rego)

## References

- [CNCF Security Best Practices](https://www.cncf.io/blog/2019/12/13/kubernetes-security-best-practices/)
- [Kubernetes Security](https://kubernetes.io/docs/concepts/security/)
- [OWASP Top 10](https://owasp.org/www-project-top-ten/)
- [NIST Cybersecurity Framework](https://www.nist.gov/cyberframework)
