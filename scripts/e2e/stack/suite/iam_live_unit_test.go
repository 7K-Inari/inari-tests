//go:build e2e

package suite

import (
	"strings"
	"testing"
)

func TestIAMIRN(t *testing.T) {
	for _, test := range []struct{ orgID, kind, id, want string }{
		{"org:abc", "organization", "abc", "irn:inari:tenancy:abc:organization/abc"},
		{"org:abc", "organization", "org:abc", "irn:inari:tenancy:abc:organization/abc"},
		{"org:abc", "cluster", "cluster:clu-1", "irn:inari:clusters:abc:cluster/clu-1"},
		{"org:abc", "catalog_item", "core/postgres", "irn:inari:catalog:abc:catalog_item/core/postgres"},
		{"org:abc", "template", "e2e/go-service", "irn:inari:templates:abc:template/e2e/go-service"},
	} {
		if got := iamIRN(test.orgID, test.kind, test.id); got != test.want {
			t.Errorf("iamIRN(%s,%s,%s) = %q, want %q", test.orgID, test.kind, test.id, got, test.want)
		}
	}
}

func TestIAMStatementSIDs(t *testing.T) {
	statement := iamStatement("Allow", "clusters.kubectl", "irn:inari:clusters:abc:cluster/clu-1")
	if got, want := statement["sid"], "Allow-clusters-kubectl"; got != want {
		t.Fatalf("statement SID = %q, want %q", got, want)
	}
	selector := iamSelectorStatement("Deny", "clusters.clusters.read", map[string]any{"resourceType": "cluster"})
	if got, want := selector["sid"], "Deny-clusters-clusters-read-selector"; got != want {
		t.Fatalf("selector SID = %q, want %q", got, want)
	}
}

func TestIAMRunNameAndDocuments(t *testing.T) {
	e := &Env{Handoff: Handoff{Tenant: "e2e-12345678-aaaa-bbbb-cccc-1234567890ab"}}
	name := iamRunName(e, "reader")
	if name != "live-12345678-reader" {
		t.Fatalf("run name = %q", name)
	}
	policy := iamPolicy("org:abc", name, []map[string]any{iamStatement("Allow", "clusters.kubectl", iamIRN("org:abc", "cluster", "cluster:clu-1"))})
	if policy["orgId"] != "org:abc" || policy["name"] != name {
		t.Fatalf("policy = %+v", policy)
	}
	encoded := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(strings.Join([]string{
		iamUserSubject("alice")["kind"].(string), iamTeamSubject("viewers")["kind"].(string),
	}, ","), " ", "")))
	if encoded != "user,team" {
		t.Fatalf("subject kinds = %q", encoded)
	}
}
