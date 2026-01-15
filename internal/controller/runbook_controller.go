package controller

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	irv1alpha1 "incident-runbook-operator/api/v1alpha1"
)

// RunbookReconciler reconciles a Runbook object
type RunbookReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=ir.k8s.dev,resources=runbooks,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=ir.k8s.dev,resources=runbooks/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=ir.k8s.dev,resources=runbooks/finalizers,verbs=update

// Reconcile implements the reconciliation loop
func (r *RunbookReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	runbook := &irv1alpha1.Runbook{}
	if err := r.Get(ctx, req.NamespacedName, runbook); err != nil {
		log.Error(err, "unable to fetch Runbook")
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	log.Info("reconciling Runbook", "name", runbook.Name)

	// TODO: Add reconciliation logic

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager
func (r *RunbookReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&irv1alpha1.Runbook{}).
		Complete(r)
}
