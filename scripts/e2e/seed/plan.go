// Pure decision logic for the persona seed. Side-effecting phases live in
// main.go; everything here is unit-tested.
package main

import (
	"fmt"
	"slices"
	"strings"
)

// Persona is one fixed identity joined to the run-scoped Keycloak organization.
// Team is a pure membership assignment through the inari-server API; IAM
// RoleBindings remain the independently seeded default documents.
var Personas = []Persona{
	{Username: "e2e-operator", Team: "platform-team"},
	{Username: "e2e-editor", Team: "developers"},
	{Username: "e2e-viewer", Team: "viewers"},
	{Username: "e2e-member", Team: ""}, // organization member with no team
}

// Persona rules: specs must not mutate fixed team assignments. e2e-member is
// the only intentionally team-less persona; a leaked team is reported, not
// silently repaired by the seed.
type Persona struct {
	Username string
	Team     string
}

// Team is the pure membership container returned by GET /tenants/{org}/teams.
type Team struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Member is the pure organization/team projection returned by /members.
type Member struct {
	UserID string   `json:"userId"`
	Teams  []string `json:"teams"`
}

// Assignment is one pending pure team invitation.
type Assignment struct {
	Username string
	UserID   string
	Team     string
}

// TeamPlan is the outcome of planTeamAssignments.
type TeamPlan struct {
	Assignments []Assignment
	Skipped     []string
	MemberLeak  []string
}

var defaultTeams = []string{"org-admins", "platform-team", "developers", "viewers"}

// resolveTenantSlug isolates workflow state from the retained pre-ModelV2
// e2e-org and from other runs. Local seed runs without E2E_RUN_ID retain the
// explicit configured slug for backwards compatibility.
func resolveTenantSlug(configured, runID string) string {
	if runID == "" {
		return configured
	}
	return "e2e-" + runID
}

// requireDefaultTeams proves organization bootstrap created the pure default
// membership containers before personas are invited into them.
func requireDefaultTeams(teams []Team) error {
	byName := make(map[string]bool, len(teams))
	names := make([]string, 0, len(teams))
	for _, team := range teams {
		byName[team.Name] = true
		names = append(names, team.Name)
	}
	for _, name := range defaultTeams {
		if !byName[name] {
			return fmt.Errorf("default team %q missing from GET /tenants/{org}/teams (got: %s) — tenant bootstrap is broken", name, strings.Join(names, ", "))
		}
	}
	return nil
}

// planTeamAssignments invites only personas missing their desired team. A
// persona not yet projected into the server is planned for invitation; the
// caller retries a 404 while the organization projection catches up.
func planTeamAssignments(personas []Persona, userIDs map[string]string, members []Member) TeamPlan {
	byUserID := make(map[string][]string, len(members))
	for _, member := range members {
		byUserID[member.UserID] = member.Teams
	}
	plan := TeamPlan{}
	for _, persona := range personas {
		held := byUserID[userIDs[persona.Username]]
		if persona.Team == "" {
			if len(held) > 0 {
				plan.MemberLeak = held
			}
			continue
		}
		if slices.Contains(held, persona.Team) {
			plan.Skipped = append(plan.Skipped, persona.Username)
		} else {
			plan.Assignments = append(plan.Assignments, Assignment{
				Username: persona.Username, UserID: userIDs[persona.Username], Team: persona.Team,
			})
		}
	}
	return plan
}

// mergeClientRedirects merges the browser origin into a KC client
// representation for the inari-ui redirect whitelist. Returns the full
// client object to PUT back (all other fields preserved) and whether
// anything changed.
func mergeClientRedirects(client map[string]any, origin string) (map[string]any, bool) {
	merged := make(map[string]any, len(client))
	for k, v := range client {
		merged[k] = v
	}
	changed := false

	redirects := stringSlice(client["redirectUris"])
	if !slices.Contains(redirects, origin+"/*") {
		redirects = append(redirects, origin+"/*")
		changed = true
	}
	origins := stringSlice(client["webOrigins"])
	if !slices.Contains(origins, origin) {
		origins = append(origins, origin)
		changed = true
	}
	merged["redirectUris"] = redirects
	merged["webOrigins"] = origins
	return merged, changed
}

// stringSlice coerces a decoded JSON array ([]any), an already-typed
// []string, or nil to []string.
func stringSlice(v any) []string {
	switch items := v.(type) {
	case []string:
		return append([]string(nil), items...)
	case []any:
		out := make([]string, 0, len(items))
		for _, it := range items {
			if s, ok := it.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}
