# RBAC Configuration

## Least-Privilege Principles

Follow these Kubernetes RBAC best practices:

- Grant minimal required permissions per role
- Use namespace-scoped roles when possible
- Regularly audit and review permissions
- Implement separation of duties

## Operator Permissions

The operator requires the following minimum permissions:

```yaml
# Core incident runbook resources (read-only)
- apiGroups: ["ir.k8s.dev"]
  resources: ["incidents", "runbooks", "incidentpolicies"]
  verbs: ["get", "list", "watch"]

# Incident status updates
- apiGroups: ["ir.k8s.dev"]
  resources: ["incidents/status"]
  verbs: ["get", "update", "patch"]

# Pod diagnostics
- apiGroups: [""]
  resources: ["pods", "events"]
  verbs: ["get", "list", "watch"]

# Deployment write actions (for scale, restart, rollback)
- apiGroups: ["apps"]
  resources: ["deployments", "replicasets"]
  verbs: ["get", "list", "watch", "update", "patch"]
```

## Complete RBAC Role

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: incident-runbook-operator
rules:
  # Incident Runbook API resources
  - apiGroups: ["ir.k8s.dev"]
    resources: ["incidents"]
    verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
  - apiGroups: ["ir.k8s.dev"]
    resources: ["incidents/status"]
    verbs: ["get", "update", "patch"]
  - apiGroups: ["ir.k8s.dev"]
    resources: ["incidents/finalizers"]
    verbs: ["update"]

  - apiGroups: ["ir.k8s.dev"]
    resources: ["runbooks"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["ir.k8s.dev"]
    resources: ["incidentpolicies"]
    verbs: ["get", "list", "watch"]

  # Kubernetes core diagnostics
  - apiGroups: [""]
    resources: ["pods"]
    verbs: ["get", "list", "watch"]
  - apiGroups: [""]
    resources: ["events"]
    verbs: ["get", "list", "watch"]

  # Kubernetes write actions
  - apiGroups: ["apps"]
    resources: ["deployments"]
    verbs: ["get", "list", "watch", "update", "patch"]
  - apiGroups: ["apps"]
    resources: ["replicasets"]
    verbs: ["get", "list", "watch"]
```

## User Roles

Define custom roles for different teams:

### Incident Authors
Create and manage runbooks and policies:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: incident-author
rules:
  - apiGroups: ["ir.k8s.dev"]
    resources: ["runbooks", "incidentpolicies"]
    verbs: ["get", "list", "create", "update", "patch", "delete"]
```

### Incident Operators / On-Call
Execute incidents and approve actions:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: incident-operator
rules:
  - apiGroups: ["ir.k8s.dev"]
    resources: ["incidents"]
    verbs: ["get", "list", "watch", "patch"]
  - apiGroups: ["ir.k8s.dev"]
    resources: ["incidents/status"]
    verbs: ["get", "update", "patch"]
  - apiGroups: ["ir.k8s.dev"]
    resources: ["runbooks"]
    verbs: ["get", "list", "watch"]
```

### Auditors
Read-only access for compliance:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: incident-auditor
rules:
  - apiGroups: ["ir.k8s.dev"]
    resources: ["incidents", "runbooks", "incidentpolicies"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["ir.k8s.dev"]
    resources: ["incidents/status"]
    verbs: ["get"]
```

## Policy Enforcement via RBAC

Policies can enforce write action restrictions:

- **requireApprovalForWrites**: Operator must explicitly set `incident.spec.approved=true` before write actions execute
- **allowedActions**: Policy limits which actions are permitted (e.g., only `scale`, not `rollback`)
- **maxScaleDelta**: Policy limits scale magnitude (e.g., ±30%)
- **allowedNamespaces**: Policy restricts execution scope (e.g., only `prod`, `staging`)

## OPA Gatekeeper Integration

[OPA Gatekeeper](https://open-policy-agent.org/docs/kubernetes-primer/) can enforce additional policy constraints on the Incident Runbook Operator's operations.

### Constraint Templates

Define reusable policy templates for common security patterns:

```yaml
apiVersion: templates.gatekeeper.sh/v1
kind: ConstraintTemplate
metadata:
  name: k8srequiredincidentapproval
spec:
  crd:
    spec:
      names:
        kind: K8sRequiredIncidentApproval
      validation:
        openAPIV3Schema:
          properties:
            severity:
              type: array
              items:
                type: string
  targets:
    - target: admission.k8s.gatekeeper.sh
      rego: |
        package k8srequiredincidentapproval
        
        violation[{"msg": msg}] {
          # Incidents with critical/high severity must be approved
          input.review.object.spec.severity in ["critical", "high"]
          input.review.object.spec.approved == false
          msg := sprintf("Incident %s with severity %s must be approved before execution",
            [input.review.object.metadata.name, input.review.object.spec.severity])
        }
```

### Constraint Examples

#### Require Approval for High-Severity Incidents

```yaml
apiVersion: constraints.gatekeeper.sh/v1beta1
kind: K8sRequiredIncidentApproval
metadata:
  name: incidents-require-approval
spec:
  match:
    kinds:
      - apiGroups: ["ir.k8s.dev"]
        kinds: ["Incident"]
  parameters:
    severity:
      - critical
      - high
```

#### Enforce Allowed Namespaces in Policies

```yaml
apiVersion: templates.gatekeeper.sh/v1
kind: ConstraintTemplate
metadata:
  name: k8spolicyallowednamespaces
spec:
  crd:
    spec:
      names:
        kind: K8sPolicyAllowedNamespaces
      validation:
        openAPIV3Schema:
          properties:
            allowedNamespaces:
              type: array
              items:
                type: string
  targets:
    - target: admission.k8s.gatekeeper.sh
      rego: |
        package k8spolicyallowednamespaces
        
        violation[{"msg": msg}] {
          # Policies must restrict to allowed namespaces
          policy := input.review.object
          policy.spec.allowedNamespaces == []
          msg := "IncidentPolicy must specify allowedNamespaces"
        }
```

#### Enforce Runbook Validation

```yaml
apiVersion: templates.gatekeeper.sh/v1
kind: ConstraintTemplate
metadata:
  name: k8srunbookrequiredfields
spec:
  crd:
    spec:
      names:
        kind: K8sRunbookRequiredFields
  targets:
    - target: admission.k8s.gatekeeper.sh
      rego: |
        package k8srunbookrequiredfields
        
        violation[{"msg": msg}] {
          runbook := input.review.object
          not runbook.spec.title
          msg := "Runbook must have spec.title"
        }
        
        violation[{"msg": msg}] {
          runbook := input.review.object
          not runbook.spec.steps
          msg := "Runbook must have spec.steps"
        }
        
        violation[{"msg": msg}] {
          runbook := input.review.object
          count(runbook.spec.steps) == 0
          msg := "Runbook must have at least one step"
        }
```

### Installation

Install OPA Gatekeeper:

```bash
# Install Gatekeeper
kubectl apply -f https://raw.githubusercontent.com/open-policy-agent/gatekeeper/release-3.13/deploy/gatekeeper.yaml

# Wait for deployment
kubectl wait --for=condition=Ready pod -l control-plane=controller-manager -n gatekeeper-system --timeout=300s

# Apply constraint templates and constraints
kubectl apply -f gatekeeper/
```

### Audit Mode

Test policies without blocking operations:

```yaml
apiVersion: constraints.gatekeeper.sh/v1beta1
kind: K8sRequiredIncidentApproval
metadata:
  name: incidents-require-approval
spec:
  match:
    kinds:
      - apiGroups: ["ir.k8s.dev"]
        kinds: ["Incident"]
  enforcementAction: audit  # Don't block, just audit
```

### Monitoring Violations

Check for policy violations:

```bash
# View constraint violations
kubectl get constraints

# Describe specific constraint
kubectl describe k8srequiredincidentapproval incidents-require-approval

# View audit logs
kubectl logs -n gatekeeper-system -l control-plane=audit-deployment
```

## References

- [Kubernetes RBAC Documentation](https://kubernetes.io/docs/reference/access-authn-authz/rbac/)
- [Kubernetes Security Best Practices](https://kubernetes.io/docs/concepts/security/rbac-good-practices/)
- [OPA Gatekeeper](https://open-policy-agent.org/docs/kubernetes-primer/)
- [OPA Constraint Framework](https://open-policy-agent.org/docs/latest/kubernetes-introduction/)
- [Gatekeeper Policy Library](https://github.com/open-policy-agent/gatekeeper-library)
