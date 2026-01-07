package controller

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	irv1alpha1 "incident-runbook-operator/api/v1alpha1"
)

// IncidentPolicyReconciler reconciles a IncidentPolicy object
type IncidentPolicyReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=ir.k8s.dev,resources=incidentpolicies,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=ir.k8s.dev,resources=incidentpolicies/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=ir.k8s.dev,resources=incidentpolicies/finalizers,verbs=update

// Reconcile implements the reconciliation loop
func (r *IncidentPolicyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	policy := &irv1alpha1.IncidentPolicy{}
	if err := r.Get(ctx, req.NamespacedName, policy); err != nil {
		log.Error(err, "unable to fetch IncidentPolicy")
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	log.Info("reconciling IncidentPolicy", "name", policy.Name)

	// TODO: Add reconciliation logic

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager
func (r *IncidentPolicyReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&irv1alpha1.IncidentPolicy{}).
		Complete(r)
}
