//go:build e2e

package stack_test

import (
	. "github.com/onsi/ginkgo/v2"

	"7k-inari/inari-tests/scripts/e2e/stack/suite"
)

// RBAC materialization phase (plan §7.1): the state repo gains
// baseline/rbac/*, group membership maps to real RBAC, and a mapping flip
// converges (new binding, stale pruned). Ordered: each step builds on the
// previous one's state.
var _ = Describe("RBAC materialization", Label(suite.LabelSmoke), Label(suite.LabelRBAC), Ordered, func() {
	BeforeAll(func() {
		suite.WaitStateRepoMaterialized(GinkgoT(), env)
		// A prior flip or aborted run may leave viewers→editor behind. Restore
		// and prove the baseline before any dependent assertion is allowed.
		suite.ConvergeRBACBaseline(GinkgoT(), env)
	})
	It("materializes baseline/rbac into the tenant state repo", func() {
		suite.WaitStateRepoMaterialized(GinkgoT(), env)
	})
	It("maps group membership to effective RBAC", func() {
		suite.SyncRBAC(GinkgoT(), env)
		suite.AssertBaselineRBACEffective(GinkgoT(), env)
	})
	It("converges a viewers→editor mapping flip (new binding, stale pruned)", func() {
		suite.FlipRBACMapping(GinkgoT(), env, "viewers", "editor")
		suite.SyncRBAC(GinkgoT(), env)
		suite.AssertMappingFlipConverged(GinkgoT(), env, "viewers", "editor")
	})
	// Self-restore rule (invariant 1, scripts/e2e/ui/README.md persona
	// discipline): the flip spec above leaves viewers→editor behind, which
	// poisons the persistent live env for the next run's baseline spec
	// (spec 2 expects viewers→viewer). AfterAll runs even on a
	// mid-container failure (DeferCleanup is illegal at container level —
	// Ginkgo panics at suite construction, live-verified 2026-11-07); the
	// restore stays require-loud so a leaked flip fails the run and forces
	// human eyes.
	AfterAll(func() {
		// Restoration is complete only after the viewer binding exists and the
		// editor binding is actually pruned; repo output alone is insufficient.
		suite.ConvergeRBACBaseline(GinkgoT(), env)
	})
})
