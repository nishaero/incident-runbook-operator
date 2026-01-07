package controller

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	irv1alpha1 "incident-runbook-operator/api/v1alpha1"
	"incident-runbook-operator/internal/engine"
	"incident-runbook-operator/internal/engine/audit"
	"incident-runbook-operator/internal/engine/steps"
	"incident-runbook-operator/internal/security"
)

// IncidentReconciler reconciles a Incident object
type IncidentReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=ir.k8s.dev,resources=incidents,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=ir.k8s.dev,resources=incidents/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=ir.k8s.dev,resources=incidents/finalizers,verbs=update
// +kubebuilder:rbac:groups=ir.k8s.dev,resources=incidentpolicies,verbs=get;list;watch
// +kubebuilder:rbac:groups=ir.k8s.dev,resources=runbooks,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=events,verbs=get;list;watch
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=apps,resources=replicasets,verbs=get;list;watch

// Reconcile implements the reconciliation loop
func (r *IncidentReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	incident := &irv1alpha1.Incident{}
	if err := r.Get(ctx, req.NamespacedName, incident); err != nil {
		log.Error(err, "unable to fetch Incident")
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	log.Info("reconciling Incident", "name", incident.Name, "phase", incident.Status.Phase)

	// Initialize audit entries if empty
	if len(incident.Status.AuditEntries) == 0 {
		incident.Status.AuditEntries = []irv1alpha1.AuditEntry{
			{
				Timestamp: ctrl.Now(),
				Actor:     "system",
				Action:    "created",
				Result:    "success",
			},
		}
	}

	// Ensure LastUpdate is set
	if incident.Status.LastUpdate.IsZero() {
		incident.Status.LastUpdate = ctrl.Now()
	}

	// Ensure Phase is set
	if incident.Status.Phase == "" {
		incident.Status.Phase = irv1alpha1.IncidentPhaseOpen
	}

	auditLogger := audit.NewAuditLogger(log)

	// Run diagnostics if not yet executed
	if !audit.HasAuditEntry(incident, "execute_diagnostics", "success") {
		execEngine := engine.NewExecutionEngine(r.Client, log)
		log.Info("executing incident diagnostics", "incident", incident.Name)
		if err := execEngine.ReconcileIncident(ctx, incident); err != nil {
			log.Error(err, "failed to reconcile incident diagnostics")
			auditLogger.LogError(incident, "execute_diagnostics", err.Error())
		}
	} else {
		log.V(1).Info("diagnostics already executed, skipping", "incident", incident.Name)
	}

	// Execute write actions if approved and not yet done
	if !audit.HasAuditEntry(incident, "execute_actions", "success") &&
		!audit.HasAuditEntry(incident, "execute_actions", "error") {
		log.Info("executing incident actions", "incident", incident.Name, "approved", incident.Spec.Approved)
		if err := r.executeActions(ctx, incident, auditLogger); err != nil {
			log.Error(err, "failed to execute incident actions")
		}
	}

	// Update status with LastUpdate
	incident.Status.LastUpdate = ctrl.Now()

	// Prune old audit entries to prevent unbounded growth
	audit.PruneAuditEntries(incident, 100)

	// Update incident status
	if err := r.Status().Update(ctx, incident); err != nil {
		log.Error(err, "failed to update incident status")
		return ctrl.Result{}, err
	}

	log.Info("incident reconciliation completed", "name", incident.Name)
	return ctrl.Result{}, nil
}

// executeActions executes write actions with policy enforcement
func (r *IncidentReconciler) executeActions(ctx context.Context, incident *irv1alpha1.Incident, auditLogger *audit.AuditLogger) error {
	log := log.FromContext(ctx)

	// Get policy if referenced
	var policy *irv1alpha1.IncidentPolicy
	if incident.Spec.PolicyRef != "" {
		policy = &irv1alpha1.IncidentPolicy{}
		key := client.ObjectKey{Name: incident.Spec.PolicyRef, Namespace: incident.Namespace}
		if err := r.Get(ctx, key, policy); err != nil {
			log.Error(err, "failed to fetch incident policy", "ref", incident.Spec.PolicyRef)
			auditLogger.LogError(incident, "fetch_policy", err.Error())
			return err
		}
	}

	// Get runbook if referenced
	var runbook *irv1alpha1.Runbook
	if incident.Spec.RunbookRef != "" {
		runbook = &irv1alpha1.Runbook{}
		key := client.ObjectKey{Name: incident.Spec.RunbookRef, Namespace: incident.Namespace}
		if err := r.Get(ctx, key, runbook); err != nil {
			log.Error(err, "failed to fetch runbook", "ref", incident.Spec.RunbookRef)
			auditLogger.LogError(incident, "fetch_runbook", err.Error())
			return err
		}
	}

	if runbook == nil {
		log.V(1).Info("no runbook to execute", "incident", incident.Name)
		return nil
	}

	// Policy enforcement
	if policy != nil {
		evaluator := security.NewPolicyEvaluator()

		// Check approval requirement
		if policy.Spec.RequireApprovalForWrites && !incident.Spec.Approved {
			incident.Status.Phase = "PendingApproval"
			incident.Status.Message = "Incident pending approval for action execution"
			auditLogger.LogError(incident, "execute_actions", "pending approval")
			return nil
		}

		// Validate policy against runbook
		if err := evaluator.ValidateRunbook(policy, runbook); err != nil {
			log.Error(err, "runbook violates policy")
			auditLogger.LogError(incident, "validate_policy", err.Error())
			return err
		}
	}

	// Execute write actions
	actionExecutor := steps.NewActionExecutor(r.Client, log, security.NewPolicyEvaluator())
	var actionResults []string

	for _, step := range runbook.Spec.Steps {
		if step.Type != irv1alpha1.StepTypeK8sAction {
			log.V(1).Info("skipping non-action step", "step", step.Name, "type", step.Type)
			continue
		}

		log.Info("executing action step", "step", step.Name)
		result, err := actionExecutor.ExecuteAction(ctx, &step, incident, policy)
		if err != nil {
			log.Error(err, "action step failed", "step", step.Name)
			auditLogger.LogError(incident, "execute_actions", err.Error())
			return err
		}

		actionResults = append(actionResults, result)
		log.Info("action step completed", "step", step.Name, "result", result)
	}

	if len(actionResults) > 0 {
		auditLogger.LogActions(incident, runbook.Name, actionResults)
	}

	return nil
}

// SetupWithManager sets up the controller with the Manager
func (r *IncidentReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&irv1alpha1.Incident{}).
		Complete(r)
}
