//go:build e2e

package suite

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/stretchr/testify/require"
)

const iamCLICommit = "ab5caf3d0a214a3e355eefd4377dbedfb7de3cac"

// IAMCLIGoldenPath builds the merged CLI once and drives its actual plan,
// apply and simulation commands with a short-lived run-local token cache.
func (s *IAMState) IAMCLIGoldenPath(t TB, e *Env) {
	t.Helper()
	dir, err := os.MkdirTemp("", "inari-cli-live-*")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	binDir := filepath.Join(dir, "bin")
	require.NoError(t, os.MkdirAll(binDir, 0o700))
	install := exec.Command("go", "install", "github.com/7K-Inari/inari-cli@"+iamCLICommit)
	install.Env = append(os.Environ(), "GOBIN="+binDir, "GOPATH="+filepath.Join(dir, "gopath"))
	if output, err := install.CombinedOutput(); err != nil {
		t.Fatalf("go install inari-cli@%s: %v\n%s", iamCLICommit, err, output)
	}

	token, err := s.admin.api.Token()
	require.NoError(t, err)
	configDir := filepath.Join(dir, "config")
	require.NoError(t, os.MkdirAll(filepath.Join(configDir, "tokens"), 0o700))
	config := fmt.Sprintf("current-context: default\ncontexts:\n  default:\n    server: http://inari-server:8080\n    issuer: %s\n    tenant: %s\n", os.Getenv("E2E_KC_URL"), e.Tenant)
	require.NoError(t, os.WriteFile(filepath.Join(configDir, "config.yaml"), []byte(config), 0o600))
	cached, err := json.Marshal(map[string]any{"access_token": token, "expires_at": time.Now().Add(15 * time.Minute).UTC()})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(configDir, "tokens", "default.json"), cached, 0o600))

	policyName := iamRunName(e, "cli-policy")
	roleName := iamRunName(e, "cli-role")
	bindingName := iamRunName(e, "cli-binding")
	bundle := map[string]any{"bundle": map[string]any{
		"policies":     []map[string]any{iamPolicy(s.orgID, policyName, []map[string]any{iamStatement("Allow", "clusters.kubectl", s.clusterIRN)})},
		"roles":        []map[string]any{iamRole(s.orgID, roleName, []string{policyName})},
		"roleBindings": []map[string]any{iamBinding(s.orgID, bindingName, roleName, []map[string]any{iamUserSubject(s.viewer.userID)})},
	}}
	bundleRaw, err := json.Marshal(bundle)
	require.NoError(t, err)
	bundlePath := filepath.Join(dir, "bundle.json")
	require.NoError(t, os.WriteFile(bundlePath, bundleRaw, 0o600))
	binary := filepath.Join(binDir, "inari")
	run := func(args ...string) map[string]any {
		cmd := exec.Command(binary, args...)
		cmd.Env = append(os.Environ(), "INARI_CONFIG_DIR="+configDir)
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "inari %v failed: %s", args, output)
		var decoded map[string]any
		require.NoError(t, json.Unmarshal(output, &decoded), "inari %v returned non-JSON output: %s", args, output)
		return decoded
	}

	plan := run("iam", "plan", "--file", bundlePath, "-o", "json")
	require.Equal(t, s.orgID, plan["orgId"])
	planPath := filepath.Join(dir, "plan.json")
	planRaw, err := json.Marshal(plan)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(planPath, planRaw, 0o600))
	outcome := run("iam", "apply", "--file", planPath, "--idempotency-key", bindingName+"-apply", "-o", "json")
	require.NotEqual(t, "pending_approval", outcome["projectionState"])
	iamWaitConverged(t, s.admin)
	explanation := run("iam", "simulate", "--action", "clusters.kubectl", "--resource-irn", s.clusterIRN, "--subject-user-id", s.viewer.userID, "-o", "json")
	require.Equal(t, true, explanation["allowed"], "CLI simulation denied the applied grant: %+v", explanation)
	// Keep the later direct/team revocation scenario independent from this grant.
	iamDeleteDocumentAndWait(t, s.admin, "RoleBinding", bindingName, bindingName+"-revoke")
}
