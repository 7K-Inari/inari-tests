//go:build e2e

package stack_test

import (
	. "github.com/onsi/ginkgo/v2"

	"7k-inari/inari-tests/scripts/e2e/stack/suite"
)

var iam *suite.IAMState

// Live ModelV2 acceptance against the run-scoped seeded organizations. The
// shared store is never cleared; recovery is observed through normal projection.
var _ = Describe("Resource-oriented IAM live acceptance", Label(suite.LabelSmoke), Label(suite.LabelIAM), Ordered, func() {
	BeforeAll(func() {
		iam = suite.NewIAMState(GinkgoT(), env)
	})
	It("exposes ModelV2 and retires legacy authorization routes", func() {
		iam.IAMSurface(GinkgoT(), env)
	})
	It("IAM-COMP-010 rejects arbitrary conditions", func() {
		iam.IAMConditionsRejected(GinkgoT(), env)
	})
	It("IAM-ORG-004 rejects organization wildcards and raw OpenFGA objects", func() {
		iam.IAMRawObjectsRejected(GinkgoT(), env)
	})
	It("IAM-COMP-002 grants a team-less direct user through Policy Role RoleBinding", func() {
		iam.IAMExactGrant(GinkgoT(), env)
	})
	It("executes the CLI plan apply and simulate golden path", func() {
		iam.IAMCLIGoldenPath(GinkgoT(), env)
	})
	It("IAM-COMP-TYPE-004 current-cluster case follows a whole-type grant", func() {
		iam.IAMWholeType(GinkgoT(), env)
	})
	It("IAM-DYN-TYPED-003 resolves a typed selector on current cluster inventory", func() {
		iam.IAMDynamicSelector(GinkgoT(), env)
	})
	It("IAM-COMP-016 makes explicit deny win over the allow union", func() {
		iam.IAMExplicitDeny(GinkgoT(), env)
	})
	It("IAM-ORG-002 rejects cross-organization references without disclosure", func() {
		iam.IAMOrganizationIsolation(GinkgoT(), env)
	})
	It("preserves immutable Policy versions while following the active head", func() {
		iam.IAMVersionHistory(GinkgoT(), env)
	})
	It("IAM-COMP-005 applies immutable v1 content as an explicit rollback", func() {
		iam.IAMVersionRollback(GinkgoT(), env)
	})
	It("IAM-READ-001 reads the member's own current effective access", func() {
		iam.IAMSelfInspection(GinkgoT(), env)
	})
	It("IAM-READ-002 denies self-read inspection of another user", func() {
		iam.IAMOtherInspectionDenied(GinkgoT(), env)
	})
	It("IAM-READ-006 lets the default operator inspect effective access", func() {
		iam.IAMSecurityInspection(GinkgoT(), env)
	})
	It("IAM-DELEG-002 applies an organization catalog ResourcePolicy", func() {
		iam.IAMDelegatedPublication(GinkgoT(), env)
	})
	It("IAM-DELEG-004 denies catalog authority over template ResourcePolicies", func() {
		iam.IAMDelegatedTemplateDenied(GinkgoT(), env)
	})
	It("IAM-DELEG-006 denies publication-authority identity smuggling", func() {
		iam.IAMDelegatedIdentityDenied(GinkgoT(), env)
	})
	It("IAM-CACHE-002 uses fresh sensitive checks before and after revocation", func() {
		iam.IAMSensitiveRevocation(GinkgoT(), env)
	})
	It("IAM-COMP-001 expands and retracts team and direct-user bindings", func() {
		iam.IAMTeamAndDirectRevocation(GinkgoT(), env)
	})
	It("IAM-SEED-003 protects default documents from update and deletion", func() {
		iam.IAMDefaultReadOnly(GinkgoT(), env)
	})
	It("IAM-LIFE-003 rejects last-effective-admin removal before Keycloak writes", func() {
		iam.IAMLastAdminGuardrail(GinkgoT(), env)
	})
	It("IAM-APPROVAL-001/002/003/005 enforces optional independent four-eyes", func() {
		iam.IAMFourEyes(GinkgoT(), env)
	})
	It("IAM-K8S-004 covers a newly discovered CRD with the operator profile", func() {
		iam.IAMNativeDiscovery(GinkgoT(), env)
	})
	It("converges projection health without destructive recovery", func() {
		iam.IAMProjectionHealth(GinkgoT(), env)
	})
})
