//go:build e2e

package stack_test

import (
	. "github.com/onsi/ginkgo/v2"

	"7k-inari/inari-tests/scripts/e2e/stack/suite"
)

// Tenant phase: platform group sync → org_creator tuple, /me/permissions,
// creator auto-membership via outbox, PostgreSQL outbox delivery-worker completion,
// cache-layer metrics.
var _ = Describe("Tenant", Label(suite.LabelSmoke), Label(suite.LabelTenants), func() {
	It("HA(c) companion: converges on a single OpenFGA store", func() {
		if !env.HA {
			Skip("E2E_HA != 1: single-store assertion runs on the HA leg only")
		}
		suite.AssertFGASingleStore(GinkgoT(), env)
	})
	It("syncs the org_creator tuple to OpenFGA and /me/permissions", func() {
		suite.AssertOrgCreatorSync(GinkgoT(), env)
	})
	It("materializes creator tenant membership via the outbox", func() {
		suite.AssertTenantMembership(GinkgoT(), env)
	})
	It("drains the outbox through PostgreSQL delivery workers", func() {
		suite.AssertOutboxDrained(GinkgoT(), env)
	})
	It("exposes the cache-layer metrics series", func() {
		suite.AssertCacheMetrics(GinkgoT(), env)
	})
})
