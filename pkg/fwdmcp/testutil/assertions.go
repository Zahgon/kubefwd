package testutil

import (
	"testing"

	"github.com/txn2/kubefwd/pkg/fwdtui/state"
)

// AssertStoreEmpty verifies the store has no forwards or services.
func AssertStoreEmpty(t *testing.T, store *state.Store) { _ = "STUB: not implemented"; return }

// AssertStoreForwardCount verifies the store has the expected number of forwards.
func AssertStoreForwardCount(t *testing.T, store *state.Store, expected int) {
	_ = "STUB: not implemented"
	return
}

// AssertStoreServiceCount verifies the store has the expected number of services.
func AssertStoreServiceCount(t *testing.T, store *state.Store, expected int) {
	_ = "STUB: not implemented"
	return
}

// AssertNoForwardsForNamespace verifies no forwards exist for a namespace.
func AssertNoForwardsForNamespace(t *testing.T, store *state.Store, namespace, context string) {
	_ = "STUB: not implemented"
	return
}

// AssertNoServicesForNamespace verifies no services exist for a namespace.
func AssertNoServicesForNamespace(t *testing.T, store *state.Store, namespace, context string) {
	_ = "STUB: not implemented"
	return
}

// AssertForwardsExistForNamespace verifies forwards exist for a namespace.
func AssertForwardsExistForNamespace(t *testing.T, store *state.Store, namespace, context string, minimum int) {
	_ = "STUB: not implemented"
	return
}

// AssertForwardExists verifies a specific forward exists.
func AssertForwardExists(t *testing.T, store *state.Store, key string) {
	_ = "STUB: not implemented"
	return
}

// AssertForwardNotExists verifies a specific forward does NOT exist.
func AssertForwardNotExists(t *testing.T, store *state.Store, key string) {
	_ = "STUB: not implemented"
	return
}

// AssertServiceExists verifies a specific service exists.
func AssertServiceExists(t *testing.T, store *state.Store, key string) {
	_ = "STUB: not implemented"
	return
}

// AssertServiceNotExists verifies a specific service does NOT exist.
func AssertServiceNotExists(t *testing.T, store *state.Store, key string) {
	_ = "STUB: not implemented"
	return
}

// CountForwardsForNamespace counts forwards for a namespace.
func CountForwardsForNamespace(store *state.Store, namespace, context string) int {
	_ = "STUB: not implemented"
	return 0
}

// CountServicesForNamespace counts services for a namespace.
func CountServicesForNamespace(store *state.Store, namespace, context string) int {
	_ = "STUB: not implemented"
	return 0
}
