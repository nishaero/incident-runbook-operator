# Threat Model

This document outlines identified threats and mitigation strategies for the Incident Runbook Operator.

## Threat Overview

### High-Level Assets

1. **Incident CRs**: Contains incident details and approval status
2. **Runbook CRs**: Contains automation steps and parameters
3. **IncidentPolicy CRs**: Contains enforcement rules
4. **Operator Controller**: Executes incident responses
5. **Kubernetes Cluster**: Target for automated actions

### Threat Categories

- **T1**: Unauthorized Runbook Execution
- **T2**: Malicious Runbook Injection
- **T3**: Credential/Secret Exposure
- **T4**: Audit Log Tampering
- **T5**: Policy Bypass
- **T6**: Escalation of Privileges

---

## Identified Threats & Mitigations

### T1: Unauthorized Runbook Execution

**Severity**: High  
**Likelihood**: Medium  
**Impact**: Unauthorized system changes, service disruption

**Description**:
An attacker with Kubernetes RBAC access could create or modify Incidents to execute unauthorized runbooks.

**Threat Scenarios**:
- Compromise RBAC credentials to create Incidents
- Modify incident.spec.approved to bypass approval gates
- Execute runbooks in unauthorized namespaces

**Mitigation Controls**:

```yaml
# 1. RBAC: Limit incident creation/approval
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: incident-operator
rules:
  - apiGroups: ["ir.k8s.dev"]
    resources: ["incidents"]
    verbs: ["get", "list", "watch", "patch"]  # NOT create
  - apiGroups: ["ir.k8s.dev"]
    resources: ["incidents/status"]
    verbs: ["get", "update", "patch"]
```

```yaml
# 2. OPA Gatekeeper: Enforce approval requirement
apiVersion: templates.gatekeeper.sh/v1
kind: ConstraintTemplate
metadata:
  name: k8srequiredincidentapproval
spec:
  crd:
    spec:
      names:
        kind: K8sRequiredIncidentApproval
  targets:
    - target: admission.k8s.gatekeeper.sh
      rego: |
        package k8srequiredincidentapproval
        
        violation[{"msg": msg}] {
          input.review.object.spec.severity in ["critical", "high"]
          input.review.object.spec.approved == false
          msg := sprintf("Incident %s requires approval", [input.review.object.metadata.name])
        }
```

```yaml
# 3. Policy: Enforce namespace restrictions
apiVersion: ir.k8s.dev/v1alpha1
kind: IncidentPolicy
metadata:
  name: production-policy
spec:
  allowedNamespaces: ["prod", "staging"]  # Whitelist only
  requireApprovalForWrites: true
```

**Residual Risk**: Medium  
**Controls**: RBAC + OPA Gatekeeper + IncidentPolicy + Audit Logging

---

### T2: Malicious Runbook Injection

**Severity**: Critical  
**Likelihood**: Medium  
**Impact**: Complete cluster compromise

**Description**:
An attacker could inject malicious runbook steps that execute arbitrary actions on the cluster.

**Threat Scenarios**:
- Create runbook with privileged actions (e.g., `scale` to 1000 replicas)
- Execute actions outside allowedNamespaces
- Exceed maxScaleDelta limits
- Execute rollback on wrong deployment

**Mitigation Controls**:

```yaml
# 1. Code Review: Require human review of runbooks
# All runbooks must be reviewed before merge into repo

# 2. Runbook Validation: Schema validation
apiVersion: templates.gatekeeper.sh/v1
kind: ConstraintTemplate
metadata:
  name: k8srunbookvalidation
spec:
  targets:
    - target: admission.k8s.gatekeeper.sh
      rego: |
        package k8srunbookvalidation
        
        violation[{"msg": msg}] {
          runbook := input.review.object
          step := runbook.spec.steps[_]
          step.type == "K8sAction"
          not step.action in ["scale", "rollout-restart", "rollback"]
          msg := sprintf("Action %s not allowed", [step.action])
        }
```

```yaml
# 3. Policy Enforcement: Actions limited by policy
apiVersion: ir.k8s.dev/v1alpha1
kind: IncidentPolicy
metadata:
  name: safe-runbooks
spec:
  allowedActions:
    - rollout-restart  # Only safe actions
    - scale           # with constraints
  maxScaleDelta: 30
  allowRollback: false  # Disable risky actions
```

```yaml
# 4. Matcher Constraints: Runbooks only execute for matching incidents
apiVersion: ir.k8s.dev/v1alpha1
kind: Runbook
metadata:
  name: scale-web
spec:
  matchers:
    matchLabels:
      app: "web"
      severity: "high"  # Only for high severity
  steps:
    - name: scale
      type: K8sAction
      action: scale
      parameters:
        deployment: "web"
        replicas: "3"  # Fixed, no parameters
```

**Residual Risk**: Medium  
**Controls**: Code Review + Schema Validation + Policy Enforcement + Matcher Constraints

---

### T3: Credential/Secret Exposure

**Severity**: Critical  
**Likelihood**: Low  
**Impact**: Unauthorized access to secrets

**Description**:
Sensitive credentials could be exposed in runbooks, incident logs, or audit trails.

**Threat Scenarios**:
- Hardcoded API keys in runbook steps
- Secrets in incident.spec.labels or parameters
- Logs leaking credentials
- RBAC tokens in configuration

**Mitigation Controls**:

```yaml
# 1. No Hardcoding: Use Kubernetes Secrets
# BAD:
apiVersion: ir.k8s.dev/v1alpha1
kind: Runbook
metadata:
  name: bad-runbook
spec:
  steps:
    - name: deploy
      parameters:
        apiKey: "sk-12345..."  # EXPOSED!

# GOOD:
apiVersion: ir.k8s.dev/v1alpha1
kind: Runbook
metadata:
  name: good-runbook
spec:
  steps:
    - name: deploy
      parameters:
        secretRef: "api-credentials"  # References Secret
```

```yaml
# 2. Secret Scanning: TruffleHog on every commit
# GitHub Actions workflow scans for secrets

# 3. Audit Trail: Don't log secrets
# Operator filters sensitive data from audit entries
```

```bash
# 4. Runtime: Use RBAC to limit Secret access
kubectl create rolebinding incident-operator-secrets \
  --clusterrole=incident-runbook-operator \
  --serviceaccount=incident-runbook-operator-system:incident-runbook-operator \
  --namespace=prod
# Operator only sees Secrets in specific namespaces
```

**Residual Risk**: Low  
**Controls**: Secret Management + Secret Scanning + Audit Filtering + RBAC

---

### T4: Audit Log Tampering

**Severity**: High  
**Likelihood**: Low  
**Impact**: Loss of compliance evidence

**Description**:
Attacker could delete or modify audit entries to hide malicious actions.

**Threat Scenarios**:
- Delete incident.status.auditEntries
- Modify auditEntries to hide actions
- Tamper with external audit logs

**Mitigation Controls**:

```yaml
# 1. Immutable Entries: Store audit in immutable format
# Audit entries appended only, never modified/deleted
# - Kubernetes finalizers prevent deletion
# - Status subresource isolation

# 2. External Audit: Forward logs to external system
apiVersion: v1
kind: ConfigMap
metadata:
  name: audit-config
data:
  log-sink: "siem.example.com:514"  # Syslog endpoint
```

```yaml
# 3. OPA Gatekeeper: Prevent audit deletion
apiVersion: templates.gatekeeper.sh/v1
kind: ConstraintTemplate
metadata:
  name: k8sauditimmutable
spec:
  targets:
    - target: admission.k8s.gatekeeper.sh
      rego: |
        package k8sauditimmutable
        
        violation[{"msg": msg}] {
          input.review.operation == "PATCH"
          input.review.object.status.auditEntries
          msg := "Cannot modify audit entries"
        }
```

**Residual Risk**: Low  
**Controls**: Immutable Storage + External Audit Sink + OPA Gatekeeper

---

### T5: Policy Bypass

**Severity**: High  
**Likelihood**: Medium  
**Impact**: Unauthorized cluster modifications

**Description**:
Attacker could bypass IncidentPolicy constraints.

**Threat Scenarios**:
- Create incident without policyRef to avoid constraints
- Modify policy to allow unauthorized actions
- Create runbook that ignores policy limits

**Mitigation Controls**:

```yaml
# 1. OPA Gatekeeper: Mandate policy reference
apiVersion: templates.gatekeeper.sh/v1
kind: ConstraintTemplate
metadata:
  name: k8srequiredpolicyref
spec:
  targets:
    - target: admission.k8s.gatekeeper.sh
      rego: |
        package k8srequiredpolicyref
        
        violation[{"msg": msg}] {
          incident := input.review.object
          incident.spec.severity in ["critical", "high"]
          not incident.spec.policyRef
          msg := "High-severity incidents require policyRef"
        }
```

```yaml
# 2. Policy Validation: Enforce allowed actions
# Operator validates runbook against policy before execution
# Policy.spec.allowedActions is authoritative

# 3. RBAC: Limit policy modification
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: policy-admin
rules:
  - apiGroups: ["ir.k8s.dev"]
    resources: ["incidentpolicies"]
    verbs: ["get", "list"]
    # NOT create, update, delete
```

**Residual Risk**: Low  
**Controls**: OPA Gatekeeper + Engine Validation + RBAC

---

### T6: Escalation of Privileges

**Severity**: Critical  
**Likelihood**: Low  
**Impact**: Complete cluster compromise

**Description**:
Operator could be exploited to gain elevated privileges.

**Threat Scenarios**:
- Exploit operator to modify RBAC roles
- Operator runs as root (code injection)
- Use operator to access secrets in other namespaces

**Mitigation Controls**:

```yaml
# 1. Non-Root User: Operator runs as UID 65532
securityContext:
  runAsNonRoot: true
  runAsUser: 65532
  allowPrivilegeEscalation: false
  capabilities:
    drop:
      - ALL
```

```yaml
# 2. Read-Only Filesystem: Prevent code injection
securityContext:
  readOnlyRootFilesystem: true
# Only /tmp, /var/run are writable (ephemeral)
```

```yaml
# 3. Namespace Scoping: Limited to specific namespaces
# Operator only creates incidents in designated namespaces
apiVersion: ir.k8s.dev/v1alpha1
kind: IncidentPolicy
metadata:
  name: namespace-boundaries
spec:
  allowedNamespaces:
    - "prod"
    - "staging"
  # NOT "*" or other namespaces
```

```yaml
# 4. Pod Security Standards: Enforce restricted policy
apiVersion: policy/v1beta1
kind: PodSecurityPolicy
metadata:
  name: incident-operator-psp
spec:
  privileged: false
  allowPrivilegeEscalation: false
  requiredDropCapabilities:
    - ALL
  volumes:
    - 'configMap'
    - 'emptyDir'
    - 'projected'
    - 'secret'
    - 'downwardAPI'
    - 'persistentVolumeClaim'
  hostNetwork: false
  hostPID: false
  runAsUser:
    rule: 'MustRunAsNonRoot'
```

**Residual Risk**: Very Low  
**Controls**: Non-Root User + Read-Only FS + Namespace Scoping + PSS

---

## Attack Vectors & Defenses

| Attack Vector | Threat | Detection | Prevention |
|---|---|---|---|
| Compromised RBAC | T1, T5, T6 | Audit logs | RBAC least-privilege + OPA |
| Malicious CRD | T2 | Code review | Admission validation |
| Exposed secrets | T3 | Secret scanning | Secret management |
| Audit deletion | T4 | Immutable storage | External audit sink |
| Privilege escalation | T6 | Runtime monitoring | PSS + non-root |
| Policy bypass | T5 | Admission webhooks | OPA Gatekeeper |

---

## Compliance & Standards

- **CIS Kubernetes Benchmark**: Implements Level 2 controls
- **NIST Cybersecurity Framework**: Identify, Protect, Detect, Respond
- **Pod Security Standards**: Restricted policy for operator
- **RBAC Security**: Least-privilege access

---

## Risk Summary

| Threat | Severity | Likelihood | Residual Risk | Status |
|---|---|---|---|---|
| T1: Unauthorized Execution | High | Medium | Medium | Mitigated |
| T2: Malicious Injection | Critical | Medium | Medium | Mitigated |
| T3: Secret Exposure | Critical | Low | Low | Mitigated |
| T4: Audit Tampering | High | Low | Low | Mitigated |
| T5: Policy Bypass | High | Medium | Low | Mitigated |
| T6: Privilege Escalation | Critical | Low | Very Low | Mitigated |

---

## Future Enhancements

- [ ] Network policies for operator isolation
- [ ] mTLS for webhook communication
- [ ] Encryption at rest for audit trails
- [ ] Advanced threat detection (ML-based anomalies)
- [ ] Zero-trust admission control
- [ ] Hardware-based key management

## References

- [OWASP Kubernetes Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Kubernetes_Security_Cheat_Sheet.html)
- [CIS Kubernetes Benchmark](https://www.cisecurity.org/benchmark/kubernetes)
- [NIST Cybersecurity Framework](https://www.nist.gov/cyberframework)
- [OPA/Gatekeeper Security](https://open-policy-agent.org/docs/kubernetes-introduction/)
- [Kubernetes Pod Security Standards](https://kubernetes.io/docs/concepts/security/pod-security-standards/)
