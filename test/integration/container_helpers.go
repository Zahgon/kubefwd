//go:build integration
// +build integration

package integration

import (
	"context"
	"io"
	"testing"

	"github.com/testcontainers/testcontainers-go"
)

// ContainerTestRunner manages a privileged container for running kubefwd tests
type ContainerTestRunner struct {
	container testcontainers.Container
	ctx       context.Context
	t         *testing.T
}

// NewContainerTestRunner creates a new test runner that executes tests in a privileged container
func NewContainerTestRunner(t *testing.T, kindClusterName string) (*ContainerTestRunner, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Get absolute path to workspace (project root)

// Get KIND kubeconfig

// Create container request

// Connect to KIND network

// Keep container running for test execution

// Create and start container

// Copy kubeconfig into container

// Build kubefwd inside container

// writeKubeconfig writes the kubeconfig to the container
func (r *ContainerTestRunner) writeKubeconfig(kubeconfig string) error {
	_ = "STUB: not implemented"
	return nil
}

// buildKubefwd builds the kubefwd binary inside the container
func (r *ContainerTestRunner) buildKubefwd() error { _ = "STUB: not implemented"; return nil }

// RunTest executes a specific test inside the container
func (r *ContainerTestRunner) RunTest(testName string) error { _ = "STUB: not implemented"; return nil }

// Run the specific test

// Stream output to test log

// RunTestSuite executes all tests in a test file
func (r *ContainerTestRunner) RunTestSuite(suiteName string) error {
	_ = "STUB: not implemented"
	return nil
}

// Terminate stops and removes the test container
func (r *ContainerTestRunner) Terminate() error { _ = "STUB: not implemented"; return nil }

// Give container time to cleanup

// getKindKubeconfig retrieves the kubeconfig for a KIND cluster
func getKindKubeconfig(clusterName string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// This runs on the host, not in a container

// executeHostCommand executes a command on the host machine
func executeHostCommand(cmd string) (string, error) {
	_ = "STUB: not implemented"
	// This is a helper that would execute on the host
	// For now, we'll read from the default kubeconfig location
	// In practice, this should use exec.Command
	return "", nil
}

// Read kubeconfig from default KIND location

// readOutput reads the output from a container exec
func readOutput(reader io.Reader) string { _ = "STUB: not implemented"; return "" }

// RequiresKindCluster checks if a KIND cluster is available
func RequiresKindCluster(t *testing.T, clusterName string) {
	_ = "STUB: not implemented"

	// Check if KIND cluster exists
	return
}

// Try to create a simple container to test Docker connectivity

// Check if KIND network exists
// This is a simple check - in production, we'd verify the actual cluster
