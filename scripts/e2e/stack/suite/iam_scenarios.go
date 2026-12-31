//go:build e2e

package suite

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/stretchr/testify/require"

	"7k-inari/inari-tests/scripts/e2e/stack/internal/kube"
)

// IAMState carries only run-scoped documents and persona clients across the
// ordered live acceptance phases.
type IAMState struct {
	admin, viewer, operator, member            *iamClient
	orgID, orgBID, orgIRN, clusterIRN          string
	exactPolicy, exactRole, exactBinding       string
	dynamicPolicy, dynamicRole, dynamicBinding string
	delegatedRole, delegatedBinding            string
	sensitiveRole, sensitiveBinding            string
	teamRole, teamBinding                      string
	adminBinding                               string
}

func NewIAMState(t TB, e *Env) *IAMState {
	t.Helper()
	s := &IAMState{
		admin: newIAMClient(t, e, "dev-admin"), viewer: newIAMClient(t, e, "e2e-viewer"), operator: newIAMClient(t, e, "e2e-operator"), member: newIAMClient(t, e, "e2e-member"),
		exactPolicy: iamRunName(e, "exact-policy"), exactRole: iamRunName(e, "exact-role"), exactBinding: iamRunName(e, "exact-binding"),
		dynamicPolicy: iamRunName(e, "dynamic-policy"), dynamicRole: iamRunName(e, "dynamic-role"), dynamicBinding: iamRunName(e, "dynamic-binding"),
		delegatedRole: iamRunName(e, "catalog-role"), delegatedBinding: iamRunName(e, "catalog-binding"),
		sensitiveRole: iamRunName(e, "sensitive-role"), sensitiveBinding: iamRunName(e, "sensitive-binding"),
		teamRole: iamRunName(e, "team-role"), teamBinding: iamRunName(e, "team-binding"), adminBinding: iamRunName(e, "approver-binding"),
	}
	s.orgID = iamOrgID(t, s.admin)
	s.orgBID = iamOrgID(t, s.admin.tenant(e.TenantB))
	s.orgIRN = iamIRN(s.orgID, "organization", s.orgID)
	s.clusterIRN = iamIRN(s.orgID, "cluster", e.ClusterID)
	return s
}

// IAMSurface proves the deployed contract before any matrix mutation.
func (s *IAMState) IAMSurface(t TB, e *Env) {
	t.Helper()
	for _, path := range []string{"roles", "rbac/mappings", "catalog-visibility"} {
		code, _, err := s.admin.api.DoRaw("GET", "/tenants/"+e.Tenant+"/"+path, nil)
		require.NoError(t, err)
		require.Equal(t, 404, code, "retired path %s remains available", path)
	}
	for _, path := range []string{"iam/policies", "iam/roles", "iam/role-bindings", "iam/resource-policies", "clusters/" + e.ClusterID + "/access-grants"} {
		code, _, err := s.admin.api.DoRaw("GET", "/tenants/"+e.Tenant+"/"+path, nil)
		require.NoError(t, err)
		require.Equal(t, 200, code, "required ModelV2 path %s is unavailable", path)
	}
	iamWaitConverged(t, s.admin)
}

// IAMConditionsRejected proves arbitrary condition payloads never reach desired state.
func (s *IAMState) IAMConditionsRejected(t TB, e *Env) {
	t.Helper()
	policy := iamPolicy(s.orgID, iamRunName(e, "condition-policy"), []map[string]any{iamStatement("Allow", "clusters.kubectl", s.clusterIRN)})
	policy["statements"].([]map[string]any)[0]["conditions"] = map[string]any{"equals": map[string]string{"unsafe": "runtime-expression"}}
	code, raw, err := iamPlanRaw(s.admin, -1, map[string]any{"policies": []map[string]any{policy}})
	require.NoError(t, err)
	require.Equal(t, 422, code, "arbitrary conditions were accepted: %s", raw)
}

// IAMRawObjectsRejected proves organization wildcards and raw OpenFGA objects are not IRNs.
func (s *IAMState) IAMRawObjectsRejected(t TB, e *Env) {
	t.Helper()
	for _, test := range []struct {
		name     string
		resource string
	}{
		{name: "organization-wildcard", resource: "*"},
		{name: "raw-openfga-object", resource: "cluster:" + strings.TrimPrefix(e.ClusterID, "cluster:")},
	} {
		policy := iamPolicy(s.orgID, iamRunName(e, test.name), []map[string]any{iamStatement("Allow", "clusters.kubectl", test.resource)})
		code, raw, err := iamPlanRaw(s.admin, -1, map[string]any{"policies": []map[string]any{policy}})
		require.NoError(t, err)
		require.Equal(t, 422, code, "%s was accepted: %s", test.name, raw)
	}
}

// IAMExactGrant covers Policy→Role→RoleBinding plan/apply for a team-less user.
func (s *IAMState) IAMExactGrant(t TB, e *Env) {
	t.Helper()
	code, before := iamSimulate(t, s.member, s.orgID, s.member.userID, "clusters.kubectl", s.clusterIRN)
	require.Equal(t, 403, code, "team-less self simulation requires an IAM read grant before the fixture")
	// Grant iam.self.read independently so the team-less fixture can use the
	// non-disclosing simulation API without gaining any resource access.
	readPolicy := iamRunName(e, "member-self-read-policy")
	readRole := iamRunName(e, "member-self-read-role")
	readBinding := iamRunName(e, "member-self-read-binding")
	iamApplyAndWait(t, s.admin, map[string]any{
		"policies":     []map[string]any{iamPolicy(s.orgID, readPolicy, []map[string]any{iamStatement("Allow", "iam.self.read", s.orgIRN)})},
		"roles":        []map[string]any{iamRole(s.orgID, readRole, []string{readPolicy})},
		"roleBindings": []map[string]any{iamBinding(s.orgID, readBinding, readRole, []map[string]any{iamUserSubject(s.member.userID)})},
	}, readBinding+"-apply")
	code, before = iamSimulate(t, s.member, s.orgID, s.member.userID, "clusters.kubectl", s.clusterIRN)
	require.Equal(t, 200, code)
	require.False(t, before.Allowed, "team-less member unexpectedly has kubectl before the exact grant")
	bundle := map[string]any{
		"policies":     []map[string]any{iamPolicy(s.orgID, s.exactPolicy, []map[string]any{iamStatement("Allow", "clusters.kubectl", s.clusterIRN)})},
		"roles":        []map[string]any{iamRole(s.orgID, s.exactRole, []string{s.exactPolicy})},
		"roleBindings": []map[string]any{iamBinding(s.orgID, s.exactBinding, s.exactRole, []map[string]any{iamUserSubject(s.member.userID)})},
	}
	iamApplyAndWait(t, s.admin, bundle, s.exactBinding+"-apply")
	code, after := iamSimulate(t, s.member, s.orgID, s.member.userID, "clusters.kubectl", s.clusterIRN)
	require.Equal(t, 200, code)
	require.True(t, after.Allowed, "exact direct-user grant did not allow kubectl")
}

// IAMWholeType covers whole-type access for a subject with no default Role.
func (s *IAMState) IAMWholeType(t TB, e *Env) {
	t.Helper()
	whole := iamIRN(s.orgID, "cluster", "*")
	bundle := map[string]any{
		"policies":     []map[string]any{iamPolicy(s.orgID, s.dynamicPolicy, []map[string]any{iamStatement("Allow", "clusters.clusters.read", whole)})},
		"roles":        []map[string]any{iamRole(s.orgID, s.dynamicRole, []string{s.dynamicPolicy})},
		"roleBindings": []map[string]any{iamBinding(s.orgID, s.dynamicBinding, s.dynamicRole, []map[string]any{iamUserSubject(s.member.userID)})},
	}
	iamApplyAndWait(t, s.admin, bundle, s.dynamicBinding+"-whole")
	code, explanation := iamSimulate(t, s.member, s.orgID, s.member.userID, "clusters.clusters.read", s.clusterIRN)
	require.Equal(t, 200, code)
	require.True(t, explanation.Allowed, "whole-type cluster grant did not match the exact cluster")
}

// IAMDynamicSelector covers typed live-inventory selection for the same member.
func (s *IAMState) IAMDynamicSelector(t TB, e *Env) {
	t.Helper()
	selector := map[string]any{"resourceType": "cluster", "clusterId": e.ClusterID}
	iamApplyAndWait(t, s.admin, map[string]any{
		"policies": []map[string]any{iamPolicy(s.orgID, s.dynamicPolicy, []map[string]any{iamSelectorStatement("Allow", "clusters.clusters.read", selector)})},
	}, s.dynamicBinding+"-selector")
	code, explanation := iamSimulate(t, s.member, s.orgID, s.member.userID, "clusters.clusters.read", s.clusterIRN)
	require.Equal(t, 200, code)
	require.True(t, explanation.Allowed, "typed cluster selector did not match the exact cluster")
}

// IAMExplicitDeny proves deny wins over the complete allow union.
func (s *IAMState) IAMExplicitDeny(t TB, e *Env) {
	t.Helper()
	selector := map[string]any{"resourceType": "cluster", "clusterId": e.ClusterID}
	iamApplyAndWait(t, s.admin, map[string]any{
		"policies": []map[string]any{iamPolicy(s.orgID, s.dynamicPolicy, []map[string]any{
			iamSelectorStatement("Allow", "clusters.clusters.read", selector), iamStatement("Deny", "clusters.clusters.read", s.clusterIRN),
		})},
	}, s.dynamicBinding+"-deny")
	code, explanation := iamSimulate(t, s.member, s.orgID, s.member.userID, "clusters.clusters.read", s.clusterIRN)
	require.Equal(t, 200, code)
	require.False(t, explanation.Allowed, "explicit deny did not win")
	require.Equal(t, "explicit_deny", explanation.Reason)
}

// IAMOrganizationIsolation covers cross-org rejection and non-disclosing reads.
func (s *IAMState) IAMOrganizationIsolation(t TB, e *Env) {
	t.Helper()
	crossPolicy := iamPolicy(s.orgID, iamRunName(e, "cross-policy"), []map[string]any{iamStatement("Allow", "clusters.kubectl", iamIRN(s.orgBID, "cluster", e.ClusterID))})
	code, raw, err := iamPlanRaw(s.admin, -1, map[string]any{"policies": []map[string]any{crossPolicy}})
	require.NoError(t, err)
	require.Equal(t, 422, code, "cross-organization resource was accepted: %s", raw)

	other := s.admin.tenant(e.TenantB)
	code, _, err = other.api.DoRaw("GET", "/tenants/"+e.TenantB+"/iam/policies/"+s.dynamicPolicy, nil)
	require.NoError(t, err)
	require.Equal(t, 404, code, "organization B disclosed organization A's document")
	code, explanation := iamSimulate(t, s.viewer.tenant(e.TenantB), s.orgBID, s.viewer.userID, "clusters.kubectl", s.clusterIRN)
	require.Equal(t, 404, code, "cross-organization simulation disclosed the source resource: %+v", explanation)
}

// IAMVersionHistory proves updates follow active heads while old content stays immutable.
func (s *IAMState) IAMVersionHistory(t TB, e *Env) {
	t.Helper()
	base := "/tenants/" + e.Tenant + "/iam/policies/" + s.dynamicPolicy
	var detail struct {
		Policy struct {
			ActiveVersion int64  `json:"activeVersion"`
			ContentHash   string `json:"contentHash"`
		} `json:"policy"`
	}
	require.NoError(t, s.admin.api.GetJSON(base, &detail))
	require.Equal(t, int64(3), detail.Policy.ActiveVersion)
	var page struct {
		Versions []struct {
			Version     int64  `json:"version"`
			ContentHash string `json:"contentHash"`
		} `json:"versions"`
	}
	require.NoError(t, s.admin.api.GetJSON(base+"/versions?limit=10", &page))
	require.Len(t, page.Versions, 3)
	hashes := map[int64]string{}
	for _, version := range page.Versions {
		hashes[version.Version] = version.ContentHash
	}
	require.Len(t, hashes, 3)
	require.NotEmpty(t, hashes[1])
	require.NotEmpty(t, hashes[2])
	require.NotEmpty(t, hashes[3])
	require.NotEqual(t, hashes[1], hashes[2])
	require.NotEqual(t, hashes[2], hashes[3])

	var first struct {
		Policy struct {
			Statements []struct {
				Effect           string         `json:"effect"`
				Resources        []string       `json:"resources"`
				ResourceSelector map[string]any `json:"resourceSelector"`
			} `json:"statements"`
		} `json:"policy"`
		Metadata struct {
			Version     int64  `json:"version"`
			ContentHash string `json:"contentHash"`
		} `json:"metadata"`
	}
	require.NoError(t, s.admin.api.GetJSON(base+"/versions/1", &first))
	require.Equal(t, int64(1), first.Metadata.Version)
	require.Equal(t, hashes[1], first.Metadata.ContentHash)
	require.Len(t, first.Policy.Statements, 1)
	require.Equal(t, "Allow", first.Policy.Statements[0].Effect)
	require.Equal(t, []string{iamIRN(s.orgID, "cluster", "*")}, first.Policy.Statements[0].Resources)
	require.Nil(t, first.Policy.Statements[0].ResourceSelector)
}

// IAMVersionRollback applies immutable v1 content as a new reviewed head.
func (s *IAMState) IAMVersionRollback(t TB, e *Env) {
	t.Helper()
	base := "/tenants/" + e.Tenant + "/iam/policies/" + s.dynamicPolicy
	var first struct {
		Policy   map[string]any `json:"policy"`
		Metadata struct {
			ContentHash string `json:"contentHash"`
		} `json:"metadata"`
	}
	require.NoError(t, s.admin.api.GetJSON(base+"/versions/1", &first))
	originalHash := first.Metadata.ContentHash
	iamApplyAndWait(t, s.admin, map[string]any{"policies": []map[string]any{first.Policy}}, s.dynamicPolicy+"-rollback-v1")
	var detail struct {
		Policy struct {
			ActiveVersion int64 `json:"activeVersion"`
		} `json:"policy"`
	}
	require.NoError(t, s.admin.api.GetJSON(base, &detail))
	require.Equal(t, int64(4), detail.Policy.ActiveVersion)
	code, explanation := iamSimulate(t, s.member, s.orgID, s.member.userID, "clusters.clusters.read", s.clusterIRN)
	require.Equal(t, 200, code)
	require.True(t, explanation.Allowed, "rolling back to whole-type v1 did not restore access")
	require.NoError(t, s.admin.api.GetJSON(base+"/versions/1", &first))
	require.Equal(t, originalHash, first.Metadata.ContentHash, "rollback mutated immutable v1")
}

// IAMDelegatedPublication covers catalog-scoped ResourcePolicy authoring.
func (s *IAMState) IAMDelegatedPublication(t TB, e *Env) {
	t.Helper()
	iamApplyAndWait(t, s.admin, map[string]any{
		"roles":        []map[string]any{iamRole(s.orgID, s.delegatedRole, []string{"catalog-admin", "iam-read"})},
		"roleBindings": []map[string]any{iamBinding(s.orgID, s.delegatedBinding, s.delegatedRole, []map[string]any{iamUserSubject(s.viewer.userID)})},
	}, s.delegatedBinding+"-apply")

	catalogPolicy := iamDocument(s.orgID, iamRunName(e, "catalog-publication"), map[string]any{"statements": []map[string]any{{
		"sid": "PublishWholeType", "effect": "Allow", "action": "catalog.items.publish", "resources": []string{iamIRN(s.orgID, "catalog_item", "*")},
	}}})
	plan := iamPlan(t, s.viewer, -1, map[string]any{"resourcePolicies": []map[string]any{catalogPolicy}})
	code, outcome := iamApply(t, s.viewer, plan, s.delegatedBinding+"-publication")
	require.Equal(t, 200, code, "catalog-delegated publication was rejected: %+v", outcome)
	iamWaitConverged(t, s.admin)
}

// IAMDelegatedTemplateDenied proves catalog authority cannot cross domains.
func (s *IAMState) IAMDelegatedTemplateDenied(t TB, e *Env) {
	t.Helper()
	templatePolicy := iamDocument(s.orgID, iamRunName(e, "template-publication"), map[string]any{"statements": []map[string]any{{
		"sid": "PublishWholeType", "effect": "Allow", "action": "templates.templates.publish", "resources": []string{iamIRN(s.orgID, "template", "*")},
	}}})
	code, raw, err := iamPlanRaw(s.viewer, -1, map[string]any{"resourcePolicies": []map[string]any{templatePolicy}})
	require.NoError(t, err)
	require.Equal(t, 403, code, "catalog-only authority crossed into templates: %s", raw)
}

// IAMDelegatedIdentityDenied proves publication authority cannot smuggle identity IAM.
func (s *IAMState) IAMDelegatedIdentityDenied(t TB, e *Env) {
	t.Helper()
	code, raw, err := iamPlanRaw(s.viewer, -1, map[string]any{"policies": []map[string]any{iamPolicy(s.orgID, iamRunName(e, "identity-smuggle"), []map[string]any{iamStatement("Allow", "organization.read", s.orgIRN)})}})
	require.NoError(t, err)
	require.Equal(t, 403, code, "delegated publication authority crossed into identity IAM: %s", raw)
}

// IAMSelfInspection covers current effective-access self read.
func (s *IAMState) IAMSelfInspection(t TB, e *Env) {
	t.Helper()
	code, _, err := s.viewer.api.DoRaw("GET", "/tenants/"+e.Tenant+"/iam/effective?subjectUserId="+url.QueryEscape(s.viewer.userID)+"&limit=1", nil)
	require.NoError(t, err)
	require.Equal(t, 200, code, "self effective-access inspection failed")
}

// IAMOtherInspectionDenied proves self read cannot inspect another user.
func (s *IAMState) IAMOtherInspectionDenied(t TB, e *Env) {
	t.Helper()
	code, _, err := s.viewer.api.DoRaw("GET", "/tenants/"+e.Tenant+"/iam/effective?subjectUserId="+url.QueryEscape(s.admin.userID)+"&limit=1", nil)
	require.NoError(t, err)
	require.Equal(t, 403, code, "viewer inspected another user's effective access")
}

// IAMSecurityInspection proves the operator default Role is a security reader.
func (s *IAMState) IAMSecurityInspection(t TB, e *Env) {
	t.Helper()
	code, _, err := s.operator.api.DoRaw("GET", "/tenants/"+e.Tenant+"/iam/effective?subjectUserId="+url.QueryEscape(s.viewer.userID)+"&limit=1", nil)
	require.NoError(t, err)
	require.Equal(t, 200, code, "security reader could not inspect effective access")
}

// IAMSensitiveRevocation covers fresh sensitive checks before and after revocation.
func (s *IAMState) IAMSensitiveRevocation(t TB, e *Env) {
	t.Helper()
	sensitivePolicy := iamRunName(e, "sensitive-policy")
	iamApplyAndWait(t, s.admin, map[string]any{
		"policies":     []map[string]any{iamPolicy(s.orgID, sensitivePolicy, []map[string]any{iamStatement("Allow", "approvals.policies.manage", s.orgIRN)})},
		"roles":        []map[string]any{iamRole(s.orgID, s.sensitiveRole, []string{sensitivePolicy})},
		"roleBindings": []map[string]any{iamBinding(s.orgID, s.sensitiveBinding, s.sensitiveRole, []map[string]any{iamUserSubject(s.viewer.userID)})},
	}, s.sensitiveBinding+"-apply")
	config := iamConfig(t, s.admin)
	code, raw, err := iamPutConfig(s.viewer, config)
	require.NoError(t, err)
	require.Equal(t, 200, code, "fresh sensitive grant did not permit config update: %s", raw)
	iamDeleteDocumentAndWait(t, s.admin, "RoleBinding", s.sensitiveBinding, s.sensitiveBinding+"-revoke")
	code, raw, err = iamPutConfig(s.viewer, config)
	require.NoError(t, err)
	require.Equal(t, 403, code, "revoked sensitive grant remained usable: %s", raw)
}

// IAMTeamAndDirectRevocation covers team composition and direct/team retraction.
func (s *IAMState) IAMTeamAndDirectRevocation(t TB, e *Env) {
	t.Helper()
	teamPolicy := iamRunName(e, "team-policy")
	iamApplyAndWait(t, s.admin, map[string]any{
		"policies":     []map[string]any{iamPolicy(s.orgID, teamPolicy, []map[string]any{iamStatement("Allow", "clusters.kubectl", s.clusterIRN)})},
		"roles":        []map[string]any{iamRole(s.orgID, s.teamRole, []string{teamPolicy})},
		"roleBindings": []map[string]any{iamBinding(s.orgID, s.teamBinding, s.teamRole, []map[string]any{iamTeamSubject("viewers")})},
	}, s.teamBinding+"-apply")
	code, explanation := iamSimulate(t, s.viewer, s.orgID, s.viewer.userID, "clusters.kubectl", s.clusterIRN)
	require.Equal(t, 200, code)
	require.True(t, explanation.Allowed)
	iamDeleteDocumentAndWait(t, s.admin, "RoleBinding", s.teamBinding, s.teamBinding+"-revoke")
	code, explanation = iamSimulate(t, s.viewer, s.orgID, s.viewer.userID, "clusters.kubectl", s.clusterIRN)
	require.Equal(t, 200, code)
	require.False(t, explanation.Allowed, "team revocation left kubectl allowed")

	iamDeleteDocumentAndWait(t, s.admin, "RoleBinding", s.exactBinding, s.exactBinding+"-revoke")
	code, explanation = iamSimulate(t, s.member, s.orgID, s.member.userID, "clusters.kubectl", s.clusterIRN)
	require.Equal(t, 200, code)
	require.False(t, explanation.Allowed, "direct-user revocation left kubectl allowed")
	iamDeleteDocumentAndWait(t, s.admin, "RoleBinding", s.dynamicBinding, s.dynamicBinding+"-revoke")

	config := iamConfig(t, s.admin)
	code, raw, err := iamPutConfig(s.viewer.tenant(e.TenantB), config)
	require.NoError(t, err)
	require.Equal(t, 403, code, "organization A's revocation/cache changed organization B authorization: %s", raw)
}

// IAMDefaultReadOnly proves seeded documents cannot be deleted through custom bundles.
func (s *IAMState) IAMDefaultReadOnly(t TB, e *Env) {
	t.Helper()
	binding := iamBinding(s.orgID, "default-admin-org-admins", "admin", []map[string]any{iamTeamSubject("org-admins")})
	code, raw, err := iamPlanRaw(s.admin, -1, map[string]any{"roleBindings": []map[string]any{binding}})
	require.NoError(t, err)
	require.Equal(t, 409, code, "default RoleBinding update was accepted: %s", raw)
	code, raw, err = iamPlanRaw(s.admin, -1, map[string]any{"deletes": []map[string]any{{"kind": "RoleBinding", "name": "default-admin-org-admins"}}})
	require.NoError(t, err)
	require.Equal(t, 409, code, "default RoleBinding deletion was accepted: %s", raw)
}

// IAMLastAdminGuardrail rejects team removal before any Keycloak mutation.
func (s *IAMState) IAMLastAdminGuardrail(t TB, e *Env) {
	t.Helper()
	path := "/tenants/" + e.Tenant + "/teams/org-admins/members/" + url.PathEscape(s.admin.userID)
	code, raw, err := s.admin.api.DoRaw("DELETE", path, nil)
	require.NoError(t, err)
	require.Equal(t, 409, code, "last-effective-admin team removal was accepted: %s", raw)
	var members struct {
		Members []struct {
			UserID string `json:"userId"`
		} `json:"members"`
	}
	require.NoError(t, s.admin.api.GetJSON(path, &members))
	found := false
	for _, member := range members.Members {
		if member.UserID == s.admin.userID {
			found = true
			break
		}
	}
	require.True(t, found, "rejected last-admin removal still changed team membership")
}

// IAMFourEyes covers disabled, parked, self-denied and independent approval paths.
func (s *IAMState) IAMFourEyes(t TB, e *Env) {
	t.Helper()
	iamApplyAndWait(t, s.admin, map[string]any{
		"roleBindings": []map[string]any{iamBinding(s.orgID, s.adminBinding, "admin", []map[string]any{iamUserSubject(s.operator.userID)})},
	}, s.adminBinding+"-apply")
	original := iamConfig(t, s.admin)
	enabled := map[string]any{}
	for key, value := range original {
		enabled[key] = value
	}
	enabled["iamFourEyes"] = true
	code, raw, err := iamPutConfig(s.admin, enabled)
	require.NoError(t, err)
	require.Equal(t, 200, code, "enable four-eyes failed: %s", raw)

	highRiskPolicy := iamRunName(e, "high-risk-policy")
	highRiskRole := iamRunName(e, "high-risk-role")
	highRiskBinding := iamRunName(e, "high-risk-binding")
	before := iamReconciliation(t, s.admin)
	bundle := map[string]any{
		"policies":     []map[string]any{iamPolicy(s.orgID, highRiskPolicy, []map[string]any{iamStatement("Allow", "clusters.clusters.decommission", iamIRN(s.orgID, "cluster", "*"))})},
		"roles":        []map[string]any{iamRole(s.orgID, highRiskRole, []string{highRiskPolicy})},
		"roleBindings": []map[string]any{iamBinding(s.orgID, highRiskBinding, highRiskRole, []map[string]any{iamUserSubject(s.viewer.userID)})},
	}
	plan := iamPlan(t, s.admin, before.DesiredPolicyRevision, bundle)
	require.Equal(t, true, plan["approvalRequired"], "high-risk wildcard was not classified")
	code, outcome := iamApply(t, s.admin, plan, highRiskBinding+"-approval")
	require.Equal(t, 200, code)
	require.Equal(t, "pending_approval", outcome["projectionState"], "high-risk apply was not parked: %+v", outcome)
	approvalID, ok := outcome["approvalId"].(string)
	require.True(t, ok && approvalID != "", "pending approval ID missing: %+v", outcome)
	code, _, err = s.admin.api.DoRaw("GET", "/tenants/"+e.Tenant+"/iam/policies/"+highRiskPolicy, nil)
	require.NoError(t, err)
	require.Equal(t, 404, code, "parked high-risk document was written before approval")
	code, raw, err = iamDecide(s.admin, approvalID, true)
	require.NoError(t, err)
	require.Equal(t, 403, code, "requester self-approved: %s", raw)
	code, raw, err = iamDecide(s.operator, approvalID, true)
	require.NoError(t, err)
	require.Equal(t, 200, code, "independent approver failed: %s", raw)
	iamWaitRevision(t, s.admin, before.DesiredPolicyRevision+1)
	code, _, err = s.admin.api.DoRaw("GET", "/tenants/"+e.Tenant+"/iam/policies/"+highRiskPolicy, nil)
	require.NoError(t, err)
	require.Equal(t, 200, code, "approved high-risk document did not apply")

	code, raw, err = iamPutConfig(s.admin, original)
	require.NoError(t, err)
	require.Equal(t, 200, code, "restore approval config failed: %s", raw)
	disabledPolicy := iamRunName(e, "disabled-policy")
	disabledRole := iamRunName(e, "disabled-role")
	disabledBinding := iamRunName(e, "disabled-binding")
	iamApplyAndWait(t, s.admin, map[string]any{
		"policies":     []map[string]any{iamPolicy(s.orgID, disabledPolicy, []map[string]any{iamStatement("Allow", "clusters.clusters.decommission", iamIRN(s.orgID, "cluster", "*"))})},
		"roles":        []map[string]any{iamRole(s.orgID, disabledRole, []string{disabledPolicy})},
		"roleBindings": []map[string]any{iamBinding(s.orgID, disabledBinding, disabledRole, []map[string]any{iamUserSubject(s.viewer.userID)})},
	}, disabledBinding+"-apply")
}

// IAMNativeDiscovery proves a confirmed native profile covers a future CRD.
func (s *IAMState) IAMNativeDiscovery(t TB, e *Env) {
	t.Helper()
	id := strings.TrimPrefix(e.Tenant, "e2e-")
	if len(id) > 12 {
		id = id[:12]
	}
	group := "acceptance." + id + ".inari.io"
	crd := "livewidgets." + group
	manifest := fmt.Sprintf(`apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: %s
spec:
  group: %s
  names:
    kind: LiveWidget
    listKind: LiveWidgetList
    plural: livewidgets
    singular: livewidget
  scope: Namespaced
  versions:
    - name: v1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          x-kubernetes-preserve-unknown-fields: true
`, crd, group)
	_, err := kube.ApplyStdin(manifest)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = kube.Kubectl("delete", "crd", crd, "--ignore-not-found") })
	require.NoError(t, kube.WaitCondition("", "condition=Established", "90s", "crd/"+crd))

	ConfirmNativeGrant(t, e, "platform-team", "operator")
	SyncRBAC(t, e)
	operatorGroup := []string{"/tenant-" + e.Tenant + "/platform-team"}
	allowed, err := kube.AuthCanI("oidc:e2e-operator", operatorGroup, "get", "livewidgets."+group)
	require.NoError(t, err)
	require.True(t, allowed, "operator native profile did not cover the future CRD")
	allowed, err = kube.AuthCanI("oidc:rbac-viewer", viewerGroup(e), "get", "livewidgets."+group)
	require.NoError(t, err)
	require.False(t, allowed, "ungranted viewer gained future CRD access")
	DeactivateNativeGrant(t, e, "platform-team", "operator")
	SyncRBAC(t, e)
	allowed, err = kube.AuthCanI("oidc:e2e-operator", operatorGroup, "get", "livewidgets."+group)
	require.NoError(t, err)
	require.False(t, allowed, "deactivated native grant retained future CRD access")
}

// IAMProjectionHealth proves desired/applied convergence without destructive recovery.
func (s *IAMState) IAMProjectionHealth(t TB, e *Env) {
	t.Helper()
	status := iamWaitConverged(t, s.admin)
	require.Empty(t, status.LastError)
	AssertOutboxDrained(t, e)
	AssertCacheMetrics(t, e)
}
