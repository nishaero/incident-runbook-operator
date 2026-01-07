package controller

import (
	"path/filepath"
	"testing"

	"github.com/go-logr/zapr"
	"go.uber.org/zap"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	irv1alpha1 "incident-runbook-operator/api/v1alpha1"
)

// These tests use envtest to run a local Kubernetes API server
// See: https://pkg.go.dev/sigs.k8s.io/controller-runtime/pkg/envtest

var (
	cfg     *rest.Config
	k8sClient client.Client
	testEnv *envtest.Environment
)

func TestControllers(t *testing.T) {
	setupTest(t)
	defer teardownTest()

	// Run all controller tests
	t.Run("IncidentReconciler", runIncidentReconcilerTests)
	t.Run("RunbookReconciler", runRunbookReconcilerTests)
	t.Run("IncidentPolicyReconciler", runIncidentPolicyReconcilerTests)
}

func setupTest(t *testing.T) {
	// Setup logging for tests
	opts := zap.Options{
		Development: true,
	}
	logf.SetLogger(zapr.NewLogger(zap.Must(opts.Build())))

	// Setup envtest
	testEnv = &envtest.Environment{
		CRDDirectoryPaths: []string{
			filepath.Join("..", "..", "config", "crd", "bases"),
		},
		ErrorIfCRDPathMissing: true,
	}

	var err error
	cfg, err = testEnv.Start()
	if err != nil {
		t.Fatalf("failed to start envtest: %v", err)
	}

	if cfg == nil {
		t.Fatal("envtest returned nil config")
	}

	// Setup scheme
	if err := irv1alpha1.AddToScheme(scheme.Scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	// Create client
	k8sClient, err = client.New(cfg, client.Options{Scheme: scheme.Scheme})
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
}

func teardownTest() {
	if testEnv != nil {
		if err := testEnv.Stop(); err != nil {
			logf.Log.Error(err, "failed to stop envtest")
		}
	}
}

func runIncidentReconcilerTests(t *testing.T) {
	t.Run("should create incident from webhook", func(t *testing.T) {
		t.Skip("implementation in progress")
	})

	t.Run("should execute diagnostics steps", func(t *testing.T) {
		t.Skip("implementation in progress")
	})

	t.Run("should enforce policy on actions", func(t *testing.T) {
		t.Skip("implementation in progress")
	})
}

func runRunbookReconcilerTests(t *testing.T) {
	t.Run("should validate runbook schema", func(t *testing.T) {
		t.Skip("implementation in progress")
	})

	t.Run("should match incident to runbook", func(t *testing.T) {
		t.Skip("implementation in progress")
	})
}

func runIncidentPolicyReconcilerTests(t *testing.T) {
	t.Run("should enforce allowed namespaces", func(t *testing.T) {
		t.Skip("implementation in progress")
	})

	t.Run("should enforce allowed actions", func(t *testing.T) {
		t.Skip("implementation in progress")
	})

	t.Run("should enforce maxScaleDelta", func(t *testing.T) {
		t.Skip("implementation in progress")
	})
}
