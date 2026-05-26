// Package testutil provides test utilities for MCP integration testing.
package testutil

import (
	"github.com/txn2/kubefwd/pkg/fwdtui/state"
)

// DemoServices contains test data mirroring test/manifests/demo-microservices.yaml
// kft1: 15 services (e-commerce platform)
// kft2: 15 services (devops platform)
// Each service has a regular and headless variant = 30 services per namespace

// KFT1Services returns test services for the kft1 (e-commerce) namespace.
func KFT1Services() []ServiceFixture { _ = "STUB: not implemented"; return nil }

// KFT2Services returns test services for the kft2 (devops) namespace.
func KFT2Services() []ServiceFixture { _ = "STUB: not implemented"; return nil }

// ServiceFixture represents a test service configuration.
type ServiceFixture struct {
	Name       string
	Ports      []int
	Containers int
}

// GenerateServiceSnapshots generates ServiceSnapshot test data for a namespace.
func GenerateServiceSnapshots(namespace, context string, services []ServiceFixture, includeHeadless bool) []state.ServiceSnapshot {
	_ = "STUB: not implemented"
	return nil
}

// Regular service

// Headless service

// GenerateForwardSnapshots generates ForwardSnapshot test data for a namespace.
func GenerateForwardSnapshots(namespace, context string, services []ServiceFixture, includeHeadless bool) []state.ForwardSnapshot {
	_ = "STUB: not implemented"
	return nil
}

// 127.1.x.x

// Headless service forwards

// Headless services have pod-specific service names

// formatIP converts an integer to IP string format.
func formatIP(ip int) string { _ = "STUB: not implemented"; return "" }

// itoa converts int to string without importing strconv.
func itoa(i int) string { _ = "STUB: not implemented"; return "" }

// PopulateStore populates a state store with test data.
func PopulateStore(store *state.Store, namespace, context string, services []ServiceFixture, includeHeadless bool) {
	_ = "STUB: not implemented"
	return
}

// PopulateStoreKFT1 populates a store with kft1 test data.
func PopulateStoreKFT1(store *state.Store, context string) { _ = "STUB: not implemented"; return }

// PopulateStoreKFT2 populates a store with kft2 test data.
func PopulateStoreKFT2(store *state.Store, context string) { _ = "STUB: not implemented"; return }

// ContextFixture provides a standard test context name.
const ContextFixture = "test-context"
