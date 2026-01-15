# Architecture

## Overview

The Incident Runbook Operator is a Kubernetes controller that manages incident response runbooks and automation.

## Components

- **Controller**: Main reconciliation loop managing runbook resources
- **API**: Custom Resource Definitions (CRDs) for runbook management
- **Execution Engine**: Selects runbooks and orchestrates step execution
- **Integrations**: External systems (Alertmanager, Prometheus)
- **Diagnostics**: Collects bounded evidence (events, pod statuses, logs)
- **Gating**: Evaluates conditions before allowing actions
- **Actions**: Executes bounded write operations (scale, rollback, restart)
- **Audit**: Records all actions for compliance

## Design Principles

- GitOps-friendly configuration
- Event-driven automation
- Audit trail for compliance
- Extensible webhook system
- Safe-by-default (diagnostics-first, approval gates)

## Execution Flow

### Step 1: Incident Creation
Incidents are created from Alertmanager webhooks or manually.


### Step 2: Runbook Selection
Engine matches incident labels/severity to runbook matchers.

### Step 3: Diagnostics Execution
Diagnostic steps collect bounded evidence about the issue.

## Diagnostics Steps:

- collect-pod-status: Pod restart counts, phase
- collect-pod-events: Recent Kubernetes events
- collect-pod-logs: Last N lines from pod logs


Results are appended to `Incident.status.auditEntries`.

### Step 4: Gate Evaluation
Gate steps evaluate conditions before proceeding to actions.

## Gate Steps:

- prometheus-gate: Polls PromQL query until success or timeout
- Waits for condition to be satisfied
- Respects timeout and poll interval
- Prevents action execution if condition fails


### Step 5: Action Execution (if approved)
Write actions execute with policy enforcement:
- `requireApprovalForWrites`: Incident must have `.spec.approved=true`
- `allowedNamespaces`: Action limited to listed namespaces
- `allowedActions`: Policy lists allowed actions (scale, rollback, restart)
- `maxScaleDelta`: Limits scale magnitude

## Action Steps:

- rollout-restart: Bounces Deployment pods
- scale: Adjusts Deployment replicas (respects maxScaleDelta)
- rollback: Restores previous Deployment revision (if allowRollback=true)


## Kubernetes Integration

### RBAC
- Operator ServiceAccount has minimal RBAC (read CRDs, read pods, write deployments)
- User RBAC controls incident approval and runbook creation
- Audit trail tracks all actors and actions

### API Resources

**Incident**: Instance of detected problem
- `.spec.severity`: critical, high, medium, low
- `.spec.approved`: True if approved for action
- `.status.phase`: Open, InProgress, Resolved, Closed
- `.status.auditEntries`: Complete action audit trail

**Runbook**: Playbook for incident type
- `.spec.matchers`: Label selectors to match incidents
- `.spec.steps`: Array of diagnostic, gate, or action steps

**IncidentPolicy**: Enforcement and guardrails
- `.spec.allowedNamespaces`: Scope restriction
- `.spec.allowedActions`: Permitted actions
- `.spec.requireApprovalForWrites`: Approval requirement
- `.spec.maxScaleDelta`: Maximum scale change %

## Bounded Execution

All operations are bounded to prevent cascading failures:

- **Diagnostics**: Collects max 50 events, 5 pod summaries, bounded log lines
- **Gates**: Retry with configurable poll interval and overall timeout
- **Actions**: Respect namespace, action type, and scale delta limits
- **Audit**: Maintains max 100 entries per incident (circular buffer)

## Gate Concept

Gates are conditional steps that must succeed before proceeding:

1. **Prometheus Gates**: Evaluate PromQL conditions
   - Query must return non-empty result set to pass
   - Polls at configurable interval (default: 10s)
   - Respects step timeout (default: 5 minutes)
   - Common use: Wait for metric to stabilize before scaling down

2. **Example Gate Sequence**:
   ```yaml
   steps:
     - name: "wait-for-recovery"
       type: "PrometheusGate"
       action: "prometheus-gate"
       parameters:
         query: "rate(http_errors_total[5m]) < 0.01"
         poll-interval-seconds: "10"
       timeoutSeconds: 600
     
     - name: "scale-down-if-stable"
       type: "K8sAction"
       action: "scale"
       parameters:
         deployment: "web"
         replicas: "2"

## Security Model

- Authentication: Kubernetes service accounts + RBAC
- Authorization: Policy-based action enforcement
- Approval: Manual approval for sensitive operations
- Audit: Immutable audit trail in Incident status
- Containment: Namespace and action scoping via policy
