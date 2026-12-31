//go:build e2e

package suite

import (
	"strings"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"7k-inari/inari-tests/scripts/e2e/stack/internal/kube"
	"7k-inari/inari-tests/scripts/e2e/stack/internal/poll"
)

// Tenant phase helpers (golden path): the script created the tenant during
// provisioning; these are the observations that prove the wiring — platform
// group sync → org_creator tuple, /me/permissions, creator auto-membership
// via outbox, PostgreSQL outbox delivery-worker completion, and the cache-layer
// metrics series. The Ginkgo specs at the module root compose them.

// AssertFGASingleStore is the HA(c) companion: the replicas' FGA store
// bootstrap must have converged on exactly ONE store named "inari" — a
// duplicate means the bootstrap lease (authz-fga-bootstrap) failed and each
// replica pinned its own store (split-brain authz).
func AssertFGASingleStore(t TB, e *Env) {
	t.Helper()
	n, err := e.FGA.CountStores("inari")
	require.NoError(t, err)
	require.Equal(t, 1, n,
		"HA(c): OpenFGA stores named 'inari' (store bootstrap race — replicas would split-brain)")
}

// AssertOrgCreatorSync: the org_creator tuple lands via
// GAP(kc-platform-group) membership → platform group sync reconciler →
// outbox → tuple writer. Poll, never assert immediately (no k8s condition
// exists for it); /me/permissions must then reflect the tuple.
func AssertOrgCreatorSync(t TB, e *Env) {
	t.Helper()
	storeID := resolveOpenFGAStoreID(t, 90*time.Second, 5*time.Second, e.FGA.StoreID)

	poll.Eventually(t, 90*time.Second, 5*time.Second, func() (bool, error) {
		ok, err := e.FGA.Check(storeID, "user:"+e.KCUID, "org_creator", "platform:inari")
		if err != nil {
			return false, nil // transient (OpenFGA/toolbox warm-up): keep polling, like the script's `|| echo false`
		}
		return ok, nil
	}, "org_creator tuple for dev-admin on platform:inari")

	perms, err := e.API.MePermissions()
	require.NoError(t, err)
	assert.True(t, perms.CanCreateOrganizations,
		"/me/permissions must reflect the org_creator tuple")
}

// AssertTenantMembership verifies pure creator membership and the concrete
// ModelV2 default documents seeded during organization bootstrap. It never
// probes a legacy role tuple or permission evaluator.
func AssertTenantMembership(t TB, e *Env) {
	t.Helper()
	poll.Eventually(t, 90*time.Second, 5*time.Second, func() (bool, error) {
		var out struct {
			Members []struct {
				UserID string   `json:"userId"`
				Teams  []string `json:"teams"`
			} `json:"members"`
		}
		if err := e.API.GetJSON("/tenants/"+e.Tenant+"/members", &out); err != nil {
			return false, nil
		}
		for _, member := range out.Members {
			if member.UserID == e.KCUID {
				return assert.Contains(t, member.Teams, "org-admins") && assert.Contains(t, member.Teams, "platform-team"), nil
			}
		}
		return false, nil
	}, "creator pure organization and team membership")

	var roles struct {
		Roles []struct {
			Role struct {
				Name string `json:"name"`
			} `json:"role"`
		} `json:"roles"`
	}
	require.NoError(t, e.API.GetJSON("/tenants/"+e.Tenant+"/iam/roles", &roles))
	roleNames := make([]string, 0, len(roles.Roles))
	for _, role := range roles.Roles {
		roleNames = append(roleNames, role.Role.Name)
	}
	assert.ElementsMatch(t, []string{"admin", "operator", "editor", "viewer"}, roleNames)

	var bindings struct {
		RoleBindings []struct {
			Binding struct {
				Name string `json:"name"`
			} `json:"binding"`
		} `json:"roleBindings"`
	}
	require.NoError(t, e.API.GetJSON("/tenants/"+e.Tenant+"/iam/role-bindings", &bindings))
	bindingNames := make([]string, 0, len(bindings.RoleBindings))
	for _, binding := range bindings.RoleBindings {
		bindingNames = append(bindingNames, binding.Binding.Name)
	}
	assert.ElementsMatch(t, []string{"default-admin-org-admins", "default-operator-platform-team", "default-editor-developers", "default-viewer-viewers"}, bindingNames)
}

// AssertOutboxDrained: tenant creation emitted several events. PostgreSQL
// per-handler workers must deliver at least one row, with no outstanding or
// dead-letter deliveries. This proves outbox → worker → terminal delivery
// end-to-end (ADR-0020) and never treats an empty result as a healthy drain.
func AssertOutboxDrained(t TB, e *Env) {
	t.Helper()
	poll.Eventually(t, 120*time.Second, 5*time.Second, func() (bool, error) {
		result, err := kube.PSQLInari(e.Namespace, outboxDrainQuery)
		if err != nil {
			return false, nil // transient (primary failover / exec hiccup): keep polling, like the script's retry loop
		}
		return outboxDrainComplete(result)
	}, "outbox drained through PostgreSQL delivery workers")
}

// AssertCacheMetrics: /metrics must expose the cache-layer series. Tenant
// creation already drove org lookups + FGA checks through the caches, so the
// series exist. HA: the Service hits a RANDOM replica and OTel counters
// export only after a pod's first observation — scrape every server pod IP
// directly and require the series on at least one.
func AssertCacheMetrics(t TB, e *Env) {
	t.Helper()
	var body string
	if e.HA {
		ips, err := kube.Kubectl("-n", e.Namespace, "get", "pods",
			"-l", "app.kubernetes.io/name=inari-server",
			"-o", "jsonpath={.items[*].status.podIP}")
		require.NoError(t, err)
		for _, ip := range strings.Fields(ips) {
			b, err := e.API.Metrics(ip + ":8080")
			if err == nil {
				body += b
			}
		}
	} else {
		var err error
		body, err = e.API.Metrics("inari-server:8080")
		require.NoError(t, err)
	}
	assert.Contains(t, body, "inari_cache_operations_total")
	assert.Contains(t, body, "inari_fga_check_duration_seconds")
}
