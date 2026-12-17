//go:build e2e

// Cross-component smoke against an existing persistent environment. The suite
// never creates a kind cluster or converges infrastructure. Argo owns candidate
// convergence and seeding; this package attaches through a handoff file or the
// e2e-handoff ConfigMap and runs only labeled smoke assertions.
package stack_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"

	"7k-inari/inari-tests/scripts/e2e/stack/suite"
)

var env *suite.Env

func TestGoldenPath(t *testing.T) {
	RunSpecs(t, "Cross-Component Smoke Suite")
}

var _ = BeforeSuite(func() {
	env = suite.Load(GinkgoT())
})
