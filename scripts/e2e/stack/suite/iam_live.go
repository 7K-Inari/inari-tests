//go:build e2e

package suite

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/stretchr/testify/require"

	"7k-inari/inari-tests/scripts/e2e/stack/internal/inariapi"
	"7k-inari/inari-tests/scripts/e2e/stack/internal/kc"
	"7k-inari/inari-tests/scripts/e2e/stack/internal/poll"
)

// iamClient binds one persona to the deployed REST surface. Tokens are minted
// fresh per request, while userID is resolved from a real token claim.
type iamClient struct {
	api    *inariapi.Client
	userID string
}

func newIAMClient(t TB, e *Env, username string) *iamClient {
	t.Helper()
	token := e.KC.UserToken
	if username != "dev-admin" {
		token = func() (string, error) {
			return e.KC.PasswordToken(username, kc.PersonaPassword(username), "openid organization:*")
		}
	}
	raw, err := token()
	require.NoError(t, err)
	claims, err := kc.Claims(raw)
	require.NoError(t, err)
	subject, ok := claims["sub"].(string)
	require.True(t, ok && subject != "", "token subject is missing for %s", username)
	return &iamClient{api: &inariapi.Client{NS: e.Namespace, Toolbox: e.Toolbox, Tenant: e.Tenant, Token: token}, userID: subject}
}

func (c *iamClient) tenant(slug string) *iamClient {
	clone := *c.api
	clone.Tenant = slug
	return &iamClient{api: &clone, userID: c.userID}
}

type iamProjection struct {
	OrgID                  string `json:"orgId"`
	DesiredPolicyRevision  int64  `json:"desiredPolicyRevision"`
	AppliedPolicyRevision  int64  `json:"appliedPolicyRevision"`
	DesiredDocumentHash    string `json:"desiredDocumentHash"`
	AppliedDocumentHash    string `json:"appliedDocumentHash"`
	DesiredSelectorHash    string `json:"desiredSelectorHash"`
	AppliedSelectorHash    string `json:"appliedSelectorHash"`
	DesiredPublicationHash string `json:"desiredPublicationHash"`
	AppliedPublicationHash string `json:"appliedPublicationHash"`
	State                  string `json:"state"`
	LastError              string `json:"lastError"`
}

func iamReconciliation(t TB, c *iamClient) iamProjection {
	t.Helper()
	var status iamProjection
	require.NoError(t, c.api.GetJSON("/tenants/"+c.api.Tenant+"/iam/reconciliation", &status))
	return status
}

func iamOrgID(t TB, c *iamClient) string {
	t.Helper()
	status := iamReconciliation(t, c)
	require.NotEmpty(t, status.OrgID)
	return status.OrgID
}

var iamServices = map[string]string{
	"organization":      "tenancy",
	"cluster":           "clusters",
	"catalog_item":      "catalog",
	"template":          "templates",
	"resource_instance": "resources",
	"resource_target":   "resourcetargets",
}

func iamIRN(orgID, kind, id string) string {
	organization := strings.TrimPrefix(orgID, "org:")
	resourceID := strings.TrimPrefix(id, kind+":")
	if kind == "organization" {
		resourceID = strings.TrimPrefix(resourceID, "org:")
	}
	return "irn:inari:" + iamServices[kind] + ":" + organization + ":" + kind + "/" + resourceID
}

func iamRunName(e *Env, suffix string) string {
	id := strings.TrimPrefix(e.Tenant, "e2e-")
	if len(id) > 8 {
		id = id[:8]
	}
	return "live-" + id + "-" + suffix
}

func iamDocument(orgID, name string, fields map[string]any) map[string]any {
	document := map[string]any{"orgId": orgID, "name": name, "displayName": name}
	for key, value := range fields {
		document[key] = value
	}
	return document
}

func iamPolicy(orgID, name string, statements []map[string]any) map[string]any {
	return iamDocument(orgID, name, map[string]any{"statements": statements})
}

func iamRole(orgID, name string, policyRefs []string) map[string]any {
	return iamDocument(orgID, name, map[string]any{"policyRefs": policyRefs})
}

func iamBinding(orgID, name, roleRef string, subjects []map[string]any) map[string]any {
	return iamDocument(orgID, name, map[string]any{"roleRef": roleRef, "subjects": subjects})
}

func iamUserSubject(userID string) map[string]any {
	return map[string]any{"kind": "User", "name": userID}
}
func iamTeamSubject(team string) map[string]any { return map[string]any{"kind": "Team", "name": team} }

func iamStatementSID(effect, action string) string {
	return strings.ReplaceAll(effect+"-"+action, ".", "-")
}

func iamStatement(effect, action, resource string) map[string]any {
	return map[string]any{"sid": iamStatementSID(effect, action), "effect": effect, "actions": []string{action}, "resources": []string{resource}}
}

func iamSelectorStatement(effect, action string, selector map[string]any) map[string]any {
	return map[string]any{"sid": iamStatementSID(effect, action) + "-selector", "effect": effect, "actions": []string{action}, "resourceSelector": selector}
}

func iamPlan(t TB, c *iamClient, expectedRevision int64, bundle map[string]any) map[string]any {
	t.Helper()
	request := map[string]any{"bundle": bundle}
	if expectedRevision >= 0 {
		request["expectedRevision"] = expectedRevision
	}
	var plan map[string]any
	require.NoError(t, c.api.PostJSON("/tenants/"+c.api.Tenant+"/iam/plan", request, &plan))
	return plan
}

func iamPlanRaw(c *iamClient, expectedRevision int64, bundle map[string]any) (int, string, error) {
	request := map[string]any{"bundle": bundle}
	if expectedRevision >= 0 {
		request["expectedRevision"] = expectedRevision
	}
	return c.api.DoRaw("POST", "/tenants/"+c.api.Tenant+"/iam/plan", request)
}

func iamApply(t TB, c *iamClient, plan map[string]any, key string) (int, map[string]any) {
	t.Helper()
	code, raw, err := c.api.DoRaw("POST", "/tenants/"+c.api.Tenant+"/iam/apply", map[string]any{"plan": plan, "idempotencyKey": key})
	require.NoError(t, err)
	var outcome map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &outcome))
	return code, outcome
}

func iamApplyAndWait(t TB, c *iamClient, bundle map[string]any, key string) map[string]any {
	t.Helper()
	before := iamReconciliation(t, c)
	plan := iamPlan(t, c, before.DesiredPolicyRevision, bundle)
	code, outcome := iamApply(t, c, plan, key)
	require.Equal(t, 200, code, "IAM apply failed: %+v", outcome)
	require.NotEqual(t, "pending_approval", outcome["projectionState"], "unexpected approval gate: %+v", outcome)
	iamWaitConverged(t, c)
	return outcome
}

func iamWaitRevision(t TB, c *iamClient, revision int64) iamProjection {
	t.Helper()
	var current iamProjection
	poll.Eventually(t, 240*time.Second, 3*time.Second, func() (bool, error) {
		status := iamReconciliation(t, c)
		current = status
		return status.State == "converged" &&
			status.DesiredPolicyRevision >= revision && status.AppliedPolicyRevision >= revision &&
			status.DesiredPolicyRevision == status.AppliedPolicyRevision &&
			status.DesiredDocumentHash == status.AppliedDocumentHash &&
			status.DesiredSelectorHash == status.AppliedSelectorHash &&
			status.DesiredPublicationHash == status.AppliedPublicationHash, nil
	}, "approved ModelV2 projection convergence")
	return current
}

func iamWaitConverged(t TB, c *iamClient) iamProjection {
	t.Helper()
	var current iamProjection
	poll.Eventually(t, 180*time.Second, 3*time.Second, func() (bool, error) {
		status := iamReconciliation(t, c)
		current = status
		return status.State == "converged" &&
			status.DesiredPolicyRevision == status.AppliedPolicyRevision &&
			status.DesiredDocumentHash == status.AppliedDocumentHash &&
			status.DesiredSelectorHash == status.AppliedSelectorHash &&
			status.DesiredPublicationHash == status.AppliedPublicationHash, nil
	}, "ModelV2 projection convergence")
	return current
}

type iamExplanation struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
}

func iamSimulate(t TB, c *iamClient, orgID, subject, action, resourceIRN string) (int, iamExplanation) {
	t.Helper()
	body := map[string]any{"orgId": orgID, "subjectUserId": subject, "action": action, "resourceIrn": resourceIRN}
	code, raw, err := c.api.DoRaw("POST", "/tenants/"+c.api.Tenant+"/iam/simulate", body)
	require.NoError(t, err)
	var explanation iamExplanation
	if code == 200 {
		require.NoError(t, json.Unmarshal([]byte(raw), &explanation))
	}
	return code, explanation
}

func iamDeleteDocumentAndWait(t TB, c *iamClient, kind, name, key string) {
	t.Helper()
	bundle := map[string]any{"deletes": []map[string]any{{"kind": kind, "name": name}}}
	iamApplyAndWait(t, c, bundle, key)
}

func iamConfig(t TB, c *iamClient) map[string]any {
	t.Helper()
	var output struct {
		Config map[string]any `json:"config"`
	}
	require.NoError(t, c.api.GetJSON("/tenants/"+c.api.Tenant+"/approval-config", &output))
	return output.Config
}

func iamPutConfig(c *iamClient, config map[string]any) (int, string, error) {
	return c.api.DoRaw("PUT", "/tenants/"+c.api.Tenant+"/approval-config", map[string]any{"config": config})
}

func iamDecide(c *iamClient, approvalID string, approve bool) (int, string, error) {
	return c.api.DoRaw("POST", "/tenants/"+c.api.Tenant+"/approvals/"+approvalID+"/decide", map[string]any{"approve": approve, "reason": "ModelV2 live acceptance"})
}

func iamStatusError(prefix string, code int, raw string) error {
	if len(raw) > 600 {
		raw = raw[:600]
	}
	return fmt.Errorf("%s: HTTP %d: %s", prefix, code, raw)
}
