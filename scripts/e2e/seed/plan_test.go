// Unit tests for the pure decision logic. HTTP/Kubernetes side effects are
// covered by httptest-driven client tests and the live-env run.
package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestPersonas(t *testing.T) {
	want := []Persona{
		{Username: "e2e-operator", Team: "platform-team"},
		{Username: "e2e-editor", Team: "developers"},
		{Username: "e2e-viewer", Team: "viewers"},
		{Username: "e2e-member", Team: ""},
	}
	if !reflect.DeepEqual(Personas, want) {
		t.Fatalf("Personas = %+v, want %+v", Personas, want)
	}
}

func TestResolveTenantSlug(t *testing.T) {
	if got := resolveTenantSlug("e2e-org", ""); got != "e2e-org" {
		t.Fatalf("local tenant = %q", got)
	}
	if got := resolveTenantSlug("e2e-org", "12345678-1234-1234-1234-1234567890ab"); got != "e2e-12345678-1234-1234-1234-1234567890ab" {
		t.Fatalf("workflow tenant = %q", got)
	}
}

func TestMergeClientRedirects(t *testing.T) {
	const origin = "http://127.0.0.1:8080"

	t.Run("adds the browser origin to a client that lacks it", func(t *testing.T) {
		client := map[string]any{
			"redirectUris": []any{"http://localhost/*"},
			"webOrigins":   []any{"+"},
		}
		body, changed := mergeClientRedirects(client, origin)
		if !changed {
			t.Fatal("changed = false, want true")
		}
		if got := body["redirectUris"]; !reflect.DeepEqual(got, []string{"http://localhost/*", origin + "/*"}) {
			t.Fatalf("redirectUris = %v", got)
		}
		if got := body["webOrigins"]; !reflect.DeepEqual(got, []string{"+", origin}) {
			t.Fatalf("webOrigins = %v", got)
		}
	})

	t.Run("no-op when the origin is already present (idempotent rerun)", func(t *testing.T) {
		client := map[string]any{
			"redirectUris": []string{origin + "/*"},
			"webOrigins":   []string{origin},
		}
		body, changed := mergeClientRedirects(client, origin)
		if changed {
			t.Fatal("changed = true, want false")
		}
		if got := body["redirectUris"]; !reflect.DeepEqual(got, []string{origin + "/*"}) {
			t.Fatalf("redirectUris = %v", got)
		}
	})

	t.Run("tolerates missing arrays on the client representation", func(t *testing.T) {
		body, changed := mergeClientRedirects(map[string]any{}, origin)
		if !changed {
			t.Fatal("changed = false, want true")
		}
		if got := body["redirectUris"]; !reflect.DeepEqual(got, []string{origin + "/*"}) {
			t.Fatalf("redirectUris = %v", got)
		}
		if got := body["webOrigins"]; !reflect.DeepEqual(got, []string{origin}) {
			t.Fatalf("webOrigins = %v", got)
		}
	})
}

func TestRequireDefaultTeams(t *testing.T) {
	teams := []Team{{Name: "org-admins"}, {Name: "platform-team"}, {Name: "developers"}, {Name: "viewers"}, {Name: "custom"}}
	if err := requireDefaultTeams(teams); err != nil {
		t.Fatal(err)
	}
	if err := requireDefaultTeams(teams[:2]); err == nil || !strings.Contains(err.Error(), "developers") {
		t.Fatalf("missing default team error = %v", err)
	}
}

func TestPlanTeamAssignments(t *testing.T) {
	ids := map[string]string{
		"e2e-operator": "u-op", "e2e-editor": "u-ed",
		"e2e-viewer": "u-vi", "e2e-member": "u-me",
	}

	t.Run("invites only members missing their pure team", func(t *testing.T) {
		members := []Member{
			{UserID: "u-op", Teams: []string{"platform-team"}},
			{UserID: "u-ed", Teams: nil},
			{UserID: "u-me", Teams: nil},
		}
		plan := planTeamAssignments(Personas, ids, members)
		want := []Assignment{
			{Username: "e2e-editor", UserID: "u-ed", Team: "developers"},
			{Username: "e2e-viewer", UserID: "u-vi", Team: "viewers"},
		}
		if !reflect.DeepEqual(plan.Assignments, want) {
			t.Fatalf("Assignments = %+v, want %+v", plan.Assignments, want)
		}
		if !reflect.DeepEqual(plan.Skipped, []string{"e2e-operator"}) {
			t.Fatalf("Skipped = %v", plan.Skipped)
		}
		if plan.MemberLeak != nil {
			t.Fatalf("MemberLeak = %v, want nil", plan.MemberLeak)
		}
	})

	t.Run("flags a team on e2e-member as a spec leak", func(t *testing.T) {
		members := []Member{{UserID: "u-me", Teams: []string{"viewers"}}}
		plan := planTeamAssignments(Personas, ids, members)
		if len(plan.Assignments) != 3 {
			t.Fatalf("Assignments = %d, want 3", len(plan.Assignments))
		}
		if !reflect.DeepEqual(plan.MemberLeak, []string{"viewers"}) {
			t.Fatalf("MemberLeak = %v", plan.MemberLeak)
		}
	})
}
