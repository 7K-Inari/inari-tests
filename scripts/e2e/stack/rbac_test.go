//go:build e2e

package stack_test

import (
	. "github.com/onsi/ginkgo/v2"

	"7k-inari/inari-tests/scripts/e2e/stack/suite"
)

// Native ClusterAccessGrant lifecycle: registration creates proposals only,
// authorized confirmation materializes native RBAC, and deactivation retracts
// it. Each workflow uses a fresh tenant, so no shared role mapping is restored.
var _ = Describe("Native ClusterAccessGrants", Label(suite.LabelSmoke), Label(suite.LabelRBAC), Ordered, func() {
	BeforeAll(func() {
		suite.WaitStateRepoMaterialized(GinkgoT(), env)
	})
	It("materializes profiles but keeps proposed grants inactive", func() {
		suite.AssertNativeGrantProposed(GinkgoT(), env, "viewers", "viewer")
	})
	It("confirms the viewer grant and makes native read access effective", func() {
		suite.ConfirmNativeGrant(GinkgoT(), env, "viewers", "viewer")
		suite.SyncRBAC(GinkgoT(), env)
		suite.AssertBaselineRBACEffective(GinkgoT(), env)
	})
	It("deactivates the grant and retracts native access", func() {
		suite.DeactivateNativeGrant(GinkgoT(), env, "viewers", "viewer")
		suite.AssertNativeGrantRevoked(GinkgoT(), env, "viewers", "viewer")
	})
})
