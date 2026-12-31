//go:build e2e

package suite

import (
	"testing"

	"7k-inari/inari-tests/scripts/e2e/stack/internal/inariapi"
)

func TestNativeGrantForTeam(t *testing.T) {
	teams := []inariapi.Team{{ID: "team-viewers", Name: "viewers"}}
	grants := []inariapi.ClusterAccessGrant{
		{ID: "grant-other-cluster", ClusterID: "cluster-other", TeamID: "team-viewers", State: "proposed"},
		{ID: "grant-old", ClusterID: "cluster-self", TeamID: "team-viewers", State: "deactivated"},
		{ID: "grant-current", ClusterID: "cluster-self", TeamID: "team-viewers", State: "proposed"},
	}
	grant, err := nativeGrantForTeam(grants, teams, "cluster-self", "viewers")
	if err != nil || grant.ID != "grant-current" {
		t.Fatalf("nativeGrantForTeam = %+v, %v", grant, err)
	}
}

func TestNativeGrantForTeamRejectsMissingOrDuplicate(t *testing.T) {
	teams := []inariapi.Team{{ID: "team-viewers", Name: "viewers"}}
	if _, err := nativeGrantForTeam(nil, teams, "cluster-self", "viewers"); err == nil {
		t.Fatal("missing grant accepted")
	}
	grants := []inariapi.ClusterAccessGrant{
		{ID: "grant-a", ClusterID: "cluster-self", TeamID: "team-viewers", State: "proposed"},
		{ID: "grant-b", ClusterID: "cluster-self", TeamID: "team-viewers", State: "confirmed"},
	}
	if _, err := nativeGrantForTeam(grants, teams, "cluster-self", "viewers"); err == nil {
		t.Fatal("duplicate active grants accepted")
	}
	if _, err := nativeGrantForTeam(grants, nil, "cluster-self", "viewers"); err == nil {
		t.Fatal("missing team accepted")
	}
}
