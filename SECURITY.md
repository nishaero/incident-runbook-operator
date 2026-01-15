# Security Policy

## Reporting Vulnerabilities

**Please do NOT open public issues for security vulnerabilities.**

If you discover a security vulnerability, please report it privately to:

📧 **security@incident.io**

Include the following information:

- **Description**: Clear description of the vulnerability
- **Location**: Affected file(s) and line numbers if applicable
- **Steps to Reproduce**: How to reproduce the issue
- **Impact**: What could an attacker do with this vulnerability?
- **Affected Versions**: Which versions are affected?
- **Suggested Fix**: Optional mitigation or fix suggestions

### Response Timeline

- **24 hours**: Initial acknowledgment
- **48 hours**: Initial assessment and response
- **7 days**: Target for patch release or public disclosure decision
- **30 days**: Final status update

## Supported Versions

| Version | Status         | Support Until | Security Updates |
|---------|----------------|---------------|-----------------|
| 1.x     | Active         | 2025-12-31    | ✅ Yes         |
| 0.x     | End of Life    | 2024-06-30    | ❌ No          |

## Security Best Practices

### For Operators

1. **Keep Updated**: Always run the latest stable version
2. **Use RBAC**: Implement least-privilege Kubernetes RBAC
3. **Enable Audit**: Enable Kubernetes audit logging
4. **Network Policies**: Implement network policies to restrict traffic
5. **Secret Management**: Use Kubernetes Secrets or external secret managers
6. **Monitor Logs**: Regularly review operator logs for anomalies
7. **Regular Backups**: Backup Incident CRs and configurations

### For Runbook Authors

1. **Avoid Hardcoding**: Never hardcode credentials or secrets
2. **Use ConfigMaps**: Store non-sensitive config in ConfigMaps
3. **Use Secrets**: Store sensitive data in Kubernetes Secrets
4. **Require Approval**: Use `requireApprovalForWrites` for sensitive operations
5. **Scope Correctly**: Limit `allowedNamespaces` to necessary namespaces
6. **Test Thoroughly**: Test runbooks in non-production environments
7. **Audit Changes**: Review audit entries regularly
8. **Document Actions**: Document what each runbook does and why

## Known Security Considerations

### Design Decisions

1. **Non-Root User**: Operator runs as UID 65532 (distroless `nonroot` user)
2. **Read-Only Filesystem**: Root filesystem is read-only; only `/tmp` and `/var/run` are writable
3. **Dropped Capabilities**: All Linux capabilities are dropped
4. **Pod Security Standards**: Follows restricted PSS

### Limitations

1. **Webhook Validation**: Basic validation only; assumes Alertmanager sends valid data
2. **Prometheus Integration**: Trusts Prometheus query results; no result validation
3. **Deployment Updates**: Direct Deployment patches; no revision control/git-ops
4. **Secret Access**: Operator can read all Secrets in allowed namespaces

## Compliance

### Standards and Frameworks

- ✅ **CIS Kubernetes Benchmark**: Compliant with Level 2 recommendations
- ✅ **NIST Cybersecurity Framework**: Implements Identify, Protect, Detect controls
- ✅ **Kubernetes Pod Security Standards**: Follows `restricted` policy

### Audit and Logging

- Every action logged in `Incident.status.auditEntries`
- Audit entries include: timestamp, actor, action, result
- Audit trail retained up to 100 entries per incident (circular buffer)
- Can integrate with external logging systems (ELK, Splunk, etc.)

## Security Scanning

### Automated Checks

The project uses multiple automated security tools:

1. **Trivy**: Scans for known vulnerabilities in dependencies
2. **Govulncheck**: Checks Go dependencies against vulnerability database
3. **Hadolint**: Validates Dockerfile security practices
4. **TruffleHog**: Detects accidentally committed secrets
5. **golangci-lint**: Lints code for security issues

### Continuous Integration

- All PRs undergo security scanning
- Security scan results available in GitHub Security tab
- Failed security checks block merging
- No automatic pushing or signing in PR workflows

## Secure Development

### Code Review

- All changes require review
- Security reviewers check for:
  - Hardcoded secrets
  - Unsafe operations
  - Authorization issues
  - Information disclosure risks

### Testing

- Unit tests for all controllers
- Integration tests using envtest
- Security-focused test cases
- No credentials in test fixtures

## Incident Response

### If You Experience a Security Issue

1. **Immediately Stop**: Stop using the affected version
2. **Upgrade**: Upgrade to the latest patched version
3. **Audit**: Review audit logs for unauthorized access
4. **Report**: Report the incident to your security team
5. **Contact Us**: Report to security@incident.io if necessary

### Vulnerability Disclosure Policy

We follow **Coordinated Vulnerability Disclosure**:

1. Reporter submits vulnerability privately
2. We acknowledge within 24 hours
3. We develop and test a fix
4. We release patched version
5. We publish security advisory
6. Reporter gets credit (if desired)

Public disclosure timeline:
- 90 days if patch is available
- 30 days for critical vulnerabilities
- Sooner with reporter's consent

## Security Updates

### Patch Release Criteria

- **Critical (CVSS 9.0+)**: Hotfix within 24 hours
- **High (CVSS 7.0-8.9)**: Patch in next release
- **Medium (CVSS 4.0-6.9)**: Included in regular release
- **Low (CVSS 0.1-3.9)**: Included in regular release

### Upgrade Path

```bash
# Check for updates
helm search repo incident-runbook-operator

# Upgrade with security patches
helm upgrade incident-runbook-operator incident-runbook-operator/incident-runbook-operator
```

## Additional Resources

- [Security Policy Changelog](./docs/SECURITY_CHANGELOG.md)
- [Supply Chain Security](./docs/supply-chain.md)
- [Threat Model](./docs/threat-model.md)
- [RBAC Configuration](./docs/rbac.md)
- [Architecture](./docs/architecture.md)

## Contact

For security inquiries:

- **Email**: security@incident.io
- **GitHub Issues**: Please do NOT use for security issues
- **PGP Key**: Available upon request

---

**Last Updated**: 2024-01-15  
**Version**: 0.2.0  
**Status**: Active
