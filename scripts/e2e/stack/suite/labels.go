// Canonical labels for the attach-only smoke suite. Release and targeted runs
// select smoke; diagnostics may select a surface such as cluster or tenants.
// No priority or quarantine taxonomy is maintained.
package suite

const (
	LabelSmoke = "smoke"

	LabelTenants = "tenants"
	LabelCluster = "cluster"
	LabelRBAC    = "rbac"
	LabelPolicy  = "policy"
	LabelIAM     = "iam"
)
