//go:build e2e

// Package suite holds the cross-component smoke helpers. The suite attaches
// to an existing persistent environment; it never creates or converges a cluster.
package suite

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"7k-inari/inari-tests/scripts/e2e/stack/internal/fga"
	"7k-inari/inari-tests/scripts/e2e/stack/internal/inariapi"
	"7k-inari/inari-tests/scripts/e2e/stack/internal/kc"
	"7k-inari/inari-tests/scripts/e2e/stack/internal/kube"
)

// GAP markers ported from golden-path.sh: each names an imperative
// workaround that maps to a tracked upstream fix. The constants exist so the
// upstream-fix tracking survives the port; remove a marker when its fix
// lands upstream.
const (
	// GapKCPlatformGroup: dev-admin is joined to the platform-admins
	// Keycloak group imperatively (by the suite's seed.go) because org_creator
	// tuple sync is driven by platform group membership; the upstream fix
	// automates this seeding in the realm/platform chart.
	GapKCPlatformGroup = "kc-platform-group"
	// GapKCAudienceMapper: the audience-inari-server protocol mapper is
	// ensured imperatively because the server validates aud=inari-server
	// and realm import does not yet create it.
	GapKCAudienceMapper = "aud-mapper"
	// GapRBACE2EArgoCD: the suite applies the materialized baseline/rbac/
	// bundle from the host, standing in for the tenant-local ArgoCD that
	// the e2e platform stack does not install.
	GapRBACE2EArgoCD = "rbac-e2e-argocd"
)

// Handoff is the contract the seed writes after
// bring-up; a later suite run attaching via E2E_HANDOFF_PATH consumes it
// read-only. Field renames must land in both writer and reader. On the live
// e2e environment the same fields arrive via the e2e-handoff ConfigMap
// (E2E_HANDOFF_CONFIGMAP) — same key names as the JSON fields.
type Handoff struct {
	Namespace     string `json:"namespace"`
	Toolbox       string `json:"toolbox"`
	Tenant        string `json:"tenant"`
	TenantB       string `json:"tenant_b"`   // second run-scoped organization for isolation cases
	KCUID         string `json:"kc_uid"`     // dev-admin Keycloak user id
	OrgKCID       string `json:"org_kc_id"`  // tenant org's Keycloak organization id
	ClusterID     string `json:"cluster_id"` // registered e2e-self cluster id
	OrgID         string `json:"org_id"`     // cluster orgId (agent tenant id)
	GitHostDir    string `json:"git_host_dir"`
	AgentChartDir string `json:"agent_chart_dir"`
	// AgentNamespace is where the e2e agent chart (and its ESO-projected
	// OIDC client secret) lives: inari-system on kind, inari-e2e-agent on
	// the live env (INARI_ESO_SECRET_NAMESPACE). Published by the seed as
	// the agent_namespace ConfigMap key; optional on the reader side —
	// normalizeHandoff defaults it to inari-system.
	AgentNamespace string `json:"agent_namespace"`
}

// Env carries the handoff plus ready clients and the HA selection.
type Env struct {
	Handoff
	HA bool
	// GitURL is the in-cluster git service base (E2E_GIT_URL, e.g.
	// git://git-service.inari-e2e.svc:9418) — the live-env replacement for
	// the kind hostPath git root. Empty on the kind path.
	GitURL string
	// stateClone is the lazily-initialized local clone of the live env's
	// tenant state repo (showStateFile); "" until the first successful read.
	stateClone string
	KC         *kc.Client
	API        *inariapi.Client
	FGA        *fga.Client
}

// Load attaches to an existing environment through E2E_HANDOFF_PATH or
// E2E_HANDOFF_CONFIGMAP. A missing handoff is a setup error, not a reason to
// provision a replacement cluster.
func Load(t TB) *Env {
	t.Helper()
	if path := os.Getenv("E2E_HANDOFF_PATH"); path != "" {
		if raw, err := os.ReadFile(path); err == nil {
			return loadHandoffFile(t, path, raw)
		}
	}
	if ref := os.Getenv("E2E_HANDOFF_CONFIGMAP"); ref != "" {
		return loadHandoffConfigMap(t, ref)
	}
	t.Fatal("no usable handoff: set E2E_HANDOFF_PATH or E2E_HANDOFF_CONFIGMAP; the suite never provisions clusters")
	return nil
}

// loadHandoffFile attaches to a previously provisioned stack (read-only).
// File handoffs always come from a full kind-era provisioning, so every
// field is required.
func loadHandoffFile(t TB, path string, raw []byte) *Env {
	t.Helper()
	var h Handoff
	if err := json.Unmarshal(raw, &h); err != nil {
		t.Fatalf("parsing handoff %s: %v", path, err)
	}
	requireHandoffFields(t, "handoff "+path, h, true)
	e := newEnv(h)
	fmt.Printf("[e2e] handoff loaded from %s: ns=%s tenant=%s cluster=%s ha=%v\n",
		path, h.Namespace, h.Tenant, h.ClusterID, e.HA)
	return e
}

// loadHandoffConfigMap attaches to a persistent e2e environment whose seed
// step wrote the resolved handoff values to a ConfigMap (env contract §1.1).
// ref is "namespace/name". git_host_dir and agent_chart_dir are kind-era
// fields with no meaning on the live env and are optional here.
func loadHandoffConfigMap(t TB, ref string) *Env {
	t.Helper()
	ns, name, ok := strings.Cut(ref, "/")
	if !ok || ns == "" || name == "" {
		t.Fatalf("E2E_HANDOFF_CONFIGMAP must be \"namespace/name\", got %q", ref)
	}
	raw, err := kube.Kubectl("-n", ns, "get", "configmap", name, "-o", "json")
	if err != nil {
		t.Fatalf("reading handoff ConfigMap %s: %v", ref, err)
	}
	var cm struct {
		Data map[string]string `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &cm); err != nil {
		t.Fatalf("parsing handoff ConfigMap %s: %v", ref, err)
	}
	h := Handoff{
		Namespace:      cm.Data["namespace"],
		Toolbox:        cm.Data["toolbox"],
		Tenant:         cm.Data["tenant"],
		TenantB:        cm.Data["tenant_b"],
		KCUID:          cm.Data["kc_uid"],
		OrgKCID:        cm.Data["org_kc_id"],
		ClusterID:      cm.Data["cluster_id"],
		OrgID:          cm.Data["org_id"],
		GitHostDir:     cm.Data["git_host_dir"],
		AgentChartDir:  cm.Data["agent_chart_dir"],
		AgentNamespace: cm.Data["agent_namespace"],
	}
	requireHandoffFields(t, "handoff ConfigMap "+ref, h, false)
	e := newEnv(h)
	fmt.Printf("[e2e] handoff loaded from ConfigMap %s: ns=%s tenant=%s cluster=%s ha=%v\n",
		ref, h.Namespace, h.Tenant, h.ClusterID, e.HA)
	return e
}

// requireHandoffFields fails fast on an incomplete handoff. The kind-era
// fields (git_host_dir, agent_chart_dir) are required only for file
// handoffs; ConfigMap handoffs from a live env legitimately omit them.
func requireHandoffFields(t TB, source string, h Handoff, kindFields bool) {
	t.Helper()
	fields := map[string]string{
		"namespace": h.Namespace, "toolbox": h.Toolbox, "tenant": h.Tenant,
		"kc_uid": h.KCUID, "org_kc_id": h.OrgKCID, "cluster_id": h.ClusterID,
		"org_id": h.OrgID,
	}
	if kindFields {
		fields["git_host_dir"] = h.GitHostDir
		fields["agent_chart_dir"] = h.AgentChartDir
	}
	for field, v := range fields {
		if v == "" {
			t.Fatalf("%s: field %q is empty (stale handoff? re-run the provisioning/seed step)", source, field)
		}
	}
}

// normalizeHandoff applies the reader-side defaults: agent_namespace is
// optional in the handoff contract (absent in kind file handoffs and in
// ConfigMaps written before the seed published it) and defaults to the
// kind-era agent namespace.
func normalizeHandoff(h Handoff) Handoff {
	if h.AgentNamespace == "" {
		h.AgentNamespace = "inari-system"
	}
	return h
}

// haEnabled accepts both the documented local form (E2E_HA=1) and Argo's
// stringified workflow boolean (E2E_HA=true). Treating the latter as false
// silently skipped every HA-only assertion on release candidates.
func haEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("E2E_HA"))) {
	case "1", "true":
		return true
	default:
		return false
	}
}

// newEnv builds the Env (clients + HA selection) around a handoff.
func newEnv(h Handoff) *Env {
	h = normalizeHandoff(h)
	e := &Env{
		Handoff: h,
		HA:      haEnabled(),
		GitURL:  strings.TrimRight(os.Getenv("E2E_GIT_URL"), "/"),
	}
	e.KC = &kc.Client{NS: h.Namespace, Toolbox: h.Toolbox}
	e.FGA = &fga.Client{NS: h.Namespace, Toolbox: h.Toolbox}
	e.API = &inariapi.Client{
		NS: h.Namespace, Toolbox: h.Toolbox, Tenant: h.Tenant,
		Token: e.KC.UserToken,
	}
	return e
}
