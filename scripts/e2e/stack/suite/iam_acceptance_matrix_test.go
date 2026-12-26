package suite

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	iamMatrixPath    = "testdata/iam/acceptance_matrix.json"
	iamSchemaPath    = "testdata/iam/acceptance_matrix.schema.json"
	iamChecklistPath = "testdata/iam/checklist.md"
)

type iamAcceptanceMatrix struct {
	SchemaVersion string            `json:"schema_version"`
	Status        iamStatus         `json:"status"`
	Authority     iamAuthority      `json:"authority"`
	ResourceTypes []iamResourceType `json:"resource_types"`
	Actions       []iamAction       `json:"action_contracts"`
	Defaults      iamDefaultLibrary `json:"default_library"`
	Personas      []iamPersona      `json:"personas"`
	Fixtures      []iamFixture      `json:"fixtures"`
	LegacyPEPs    []iamLegacyPEP    `json:"legacy_pep_inventory"`
	RegistryGaps  []iamRegistryGap  `json:"registry_gaps"`
	Scenarios     []iamScenario     `json:"scenarios"`
	Traceability  []iamTraceability `json:"traceability"`
}

type iamStatus struct {
	State                     string `json:"state"`
	RegistryInventoryComplete bool   `json:"registry_inventory_complete"`
	CanonicalComplete         bool   `json:"canonical_complete"`
	Summary                   string `json:"summary"`
}

type iamAuthority struct {
	ParentTask      string   `json:"parent_task"`
	ParentPlan      string   `json:"parent_plan"`
	ParentSections  []string `json:"parent_sections"`
	RegistryTask    string   `json:"registry_task"`
	RegistrySpec    string   `json:"registry_spec"`
	RegistrySection string   `json:"registry_section"`
}

type iamResourceType struct {
	Kind           string      `json:"kind"`
	OpenFGAType    string      `json:"openfga_type"`
	Parents        []iamParent `json:"parents"`
	WholeType      bool        `json:"whole_type"`
	SelectorFields []string    `json:"selector_fields"`
}

type iamParent struct {
	Kind    string `json:"kind"`
	Purpose string `json:"purpose"`
}

type iamAction struct {
	ID               string   `json:"id"`
	Domain           string   `json:"domain"`
	Class            string   `json:"class"`
	Resources        []string `json:"resources"`
	Sensitive        bool     `json:"sensitive"`
	HighRiskEligible bool     `json:"high_risk_eligible"`
	DefaultPolicy    *string  `json:"default_policy"`
	RegistryStatus   string   `json:"registry_status"`
	SourceRef        string   `json:"source_ref"`
}

type iamDefaultLibrary struct {
	Policies         []iamDefaultPolicy         `json:"policies"`
	Roles            []iamDefaultRole           `json:"roles"`
	RoleBindings     []iamDefaultRoleBinding    `json:"role_bindings"`
	ResourcePolicies []iamDefaultResourcePolicy `json:"resource_policies"`
	GrantProposals   []iamGrantProposal         `json:"cluster_access_grant_proposals"`
}

type iamDefaultPolicy struct {
	Name                     string   `json:"name"`
	Origin                   string   `json:"origin"`
	DefaultDefinitionVersion int      `json:"default_definition_version"`
	Actions                  []string `json:"actions"`
}

type iamDefaultRole struct {
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name"`
	PolicyRefs  []string `json:"policy_refs"`
}

type iamDefaultRoleBinding struct {
	Name    string `json:"name"`
	RoleRef string `json:"role_ref"`
	Team    string `json:"team"`
}

type iamDefaultResourcePolicy struct {
	Name         string `json:"name"`
	Ownership    string `json:"ownership"`
	Action       string `json:"action"`
	ResourceKind string `json:"resource_kind"`
}

type iamGrantProposal struct {
	Team            string `json:"team"`
	Profile         string `json:"profile"`
	InitiallyActive bool   `json:"initially_active"`
}

type iamPersona struct {
	ID             string   `json:"id"`
	Subject        string   `json:"subject"`
	Organization   string   `json:"organization"`
	Teams          []string `json:"teams"`
	DefaultRole    *string  `json:"default_role"`
	Authentication string   `json:"authentication"`
}

type iamFixture struct {
	ID          string         `json:"id"`
	Kind        string         `json:"kind"`
	Description string         `json:"description"`
	Attributes  map[string]any `json:"attributes"`
}

type iamLegacyPEP struct {
	ID               string   `json:"id"`
	CurrentSlug      string   `json:"current_slug"`
	CurrentSurfaces  []string `json:"current_surfaces"`
	CanonicalActions []string `json:"canonical_actions"`
	PendingRefs      []string `json:"pending_refs"`
	Status           string   `json:"status"`
	Source           string   `json:"source"`
}

type iamRegistryGap struct {
	ID               string   `json:"id"`
	Domain           string   `json:"domain"`
	CurrentSlugs     []string `json:"current_slugs"`
	RequiredSurfaces []string `json:"required_surfaces"`
	CanonicalActions []string `json:"canonical_actions"`
	Status           string   `json:"status"`
	ParentRefs       []string `json:"parent_refs"`
	ScenarioIDs      []string `json:"scenario_ids"`
	Owner            string   `json:"owner"`
}

type iamScenario struct {
	ID              string              `json:"id"`
	Title           string              `json:"title"`
	ParentRefs      []string            `json:"parent_refs"`
	RegistryGapRefs []string            `json:"registry_gap_refs"`
	Setup           iamSetup            `json:"setup"`
	Actor           iamActor            `json:"actor"`
	Operation       string              `json:"operation"`
	Action          iamScenarioAction   `json:"action"`
	Resource        iamScenarioResource `json:"resource"`
	Expected        iamExpected         `json:"expected"`
	Provenance      iamProvenance       `json:"provenance"`
	Evidence        []iamEvidence       `json:"evidence"`
}

type iamSetup struct {
	Summary   string   `json:"summary"`
	Fixtures  []string `json:"fixtures"`
	Mutations []string `json:"mutations"`
}

type iamActor struct {
	Persona      string   `json:"persona"`
	Organization string   `json:"organization"`
	Subject      string   `json:"subject"`
	Teams        []string `json:"teams"`
}

type iamScenarioAction struct {
	ID            string `json:"id"`
	Class         string `json:"class"`
	PendingRef    string `json:"pending_ref"`
	OperationName string `json:"operation_name"`
}

type iamScenarioResource struct {
	LogicalKind string         `json:"logical_kind"`
	Selection   string         `json:"selection"`
	Fixture     string         `json:"fixture"`
	IRN         string         `json:"irn"`
	Selector    map[string]any `json:"selector"`
	ClusterID   string         `json:"cluster_id"`
}

type iamExpected struct {
	Identity         string `json:"identity_decision"`
	Publication      string `json:"publication_decision"`
	ControlPlane     string `json:"control_plane_decision"`
	NativeKubernetes string `json:"native_kubernetes_decision"`
	NonIAMSafety     string `json:"non_iam_safety_decision"`
	OperationOutcome string `json:"operation_outcome"`
	Freshness        string `json:"freshness"`
	Approval         string `json:"approval"`
	ErrorCode        string `json:"error_code"`
	HTTPStatus       int    `json:"http_status"`
}

type iamProvenance struct {
	IdentityChains                []string `json:"identity_chains"`
	DenyChains                    []string `json:"deny_chains"`
	PlatformPublicationChains     []string `json:"platform_publication_chains"`
	OrganizationPublicationChains []string `json:"organization_publication_chains"`
	SourceRevision                string   `json:"source_revision"`
	Rationale                     string   `json:"rationale"`
}

type iamEvidence struct {
	Owner string `json:"owner"`
	Wave  string `json:"wave"`
	Kind  string `json:"kind"`
}

type iamTraceability struct {
	ParentID      string             `json:"parent_id"`
	Summary       string             `json:"summary"`
	ScenarioIDs   []string           `json:"scenario_ids"`
	LaterEvidence []iamLaterEvidence `json:"later_evidence"`
}

type iamLaterEvidence struct {
	ID          string `json:"id"`
	Owner       string `json:"owner"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func TestIAMAcceptanceMatrixSchema(t *testing.T) {
	compiler := jsonschema.NewCompiler()
	schema, err := compiler.Compile(iamSchemaPath)
	if err != nil {
		t.Fatalf("compile IAM matrix schema: %v", err)
	}
	data, err := os.ReadFile(iamMatrixPath)
	if err != nil {
		t.Fatalf("canonical IAM acceptance matrix is required: %v", err)
	}
	var document any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("decode canonical IAM acceptance matrix: %v", err)
	}
	if err := schema.Validate(document); err != nil {
		t.Fatalf("IAM acceptance matrix does not satisfy its schema: %v", err)
	}
}

func TestIAMAcceptanceMatrixSemantics(t *testing.T) {
	matrix := loadIAMAcceptanceMatrix(t)
	if err := validateIAMAcceptanceMatrix(matrix); err != nil {
		t.Fatalf("invalid IAM acceptance matrix: %v", err)
	}
}

func TestIAMAcceptanceMatrixRejectsInvalidContracts(t *testing.T) {
	valid := loadIAMAcceptanceMatrix(t)
	tests := []struct {
		name    string
		mutate  func(*iamAcceptanceMatrix)
		wantErr string
	}{
		{
			name: "duplicate scenario ID",
			mutate: func(m *iamAcceptanceMatrix) {
				m.Scenarios = append(m.Scenarios, m.Scenarios[0])
			},
			wantErr: "duplicate scenario ID",
		},
		{
			name: "unknown action",
			mutate: func(m *iamAcceptanceMatrix) {
				scenario := firstIAMScenario(t, m, func(s iamScenario) bool { return s.Action.Class == "identity" && s.Action.PendingRef == "" })
				scenario.Action.ID = "unknown.action"
			},
			wantErr: "unknown action",
		},
		{
			name: "publication action in identity context",
			mutate: func(m *iamAcceptanceMatrix) {
				scenario := firstIAMScenario(t, m, func(s iamScenario) bool { return s.Action.Class == "identity" && s.Action.ID != "" })
				scenario.Action.ID = "catalog.items.publish"
				scenario.Resource.LogicalKind = "catalog_item"
			},
			wantErr: "class mismatch",
		},
		{
			name: "unknown selector field",
			mutate: func(m *iamAcceptanceMatrix) {
				scenario := firstIAMScenario(t, m, func(s iamScenario) bool { return s.Resource.Selection == "typed" })
				scenario.Resource.Selector = map[string]any{"labels": "untrusted"}
			},
			wantErr: "unsupported selector field",
		},
		{
			name: "missing provenance",
			mutate: func(m *iamAcceptanceMatrix) {
				m.Scenarios[0].Provenance.Rationale = ""
			},
			wantErr: "missing provenance rationale",
		},
		{
			name: "missing parent acceptance row",
			mutate: func(m *iamAcceptanceMatrix) {
				m.Traceability = m.Traceability[:len(m.Traceability)-1]
			},
			wantErr: "traceability must contain exactly P16-01 through P16-25",
		},
		{
			name: "false canonical completeness claim",
			mutate: func(m *iamAcceptanceMatrix) {
				m.Status.CanonicalComplete = true
				m.Status.State = "canonical"
			},
			wantErr: "registry gaps forbid canonical completeness",
		},
		{
			name: "dangling traceability scenario",
			mutate: func(m *iamAcceptanceMatrix) {
				m.Traceability[0].ScenarioIDs = append(m.Traceability[0].ScenarioIDs, "IAM-MISSING-999")
			},
			wantErr: "unknown scenario",
		},
		{
			name: "unknown default role policy",
			mutate: func(m *iamAcceptanceMatrix) {
				m.Defaults.Roles[0].PolicyRefs[0] = "missing-policy"
			},
			wantErr: "unknown default Policy",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clone := cloneIAMAcceptanceMatrix(t, valid)
			test.mutate(clone)
			err := validateIAMAcceptanceMatrix(clone)
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("validation error = %v, want substring %q", err, test.wantErr)
			}
		})
	}
}

func TestIAMAcceptanceChecklistParity(t *testing.T) {
	matrix := loadIAMAcceptanceMatrix(t)
	if err := validateIAMAcceptanceMatrix(matrix); err != nil {
		t.Fatalf("invalid IAM acceptance matrix: %v", err)
	}
	data, err := os.ReadFile(iamChecklistPath)
	if err != nil {
		t.Fatalf("IAM checklist is required: %v", err)
	}
	checklist := string(data)
	expected := map[string]bool{}
	for _, scenario := range matrix.Scenarios {
		expected[scenario.ID] = true
	}
	for _, gap := range matrix.RegistryGaps {
		expected[gap.ID] = true
	}
	for _, trace := range matrix.Traceability {
		expected[trace.ParentID] = true
		for _, evidence := range trace.LaterEvidence {
			expected[evidence.ID] = true
		}
	}
	for id := range expected {
		if count := strings.Count(checklist, "`"+id+"`"); count != 1 {
			t.Errorf("checklist contains %s %d times, want exactly once", id, count)
		}
	}
	tokenPattern := regexp.MustCompile("`((?:IAM|P16|W7|REGISTRY|DEFAULT)-[A-Z0-9-]+)`")
	for _, match := range tokenPattern.FindAllStringSubmatch(checklist, -1) {
		if !expected[match[1]] {
			t.Errorf("checklist contains unknown or non-canonical ID %s", match[1])
		}
	}
}

func loadIAMAcceptanceMatrix(t *testing.T) *iamAcceptanceMatrix {
	t.Helper()
	data, err := os.ReadFile(iamMatrixPath)
	if err != nil {
		t.Fatalf("canonical IAM acceptance matrix is required: %v", err)
	}
	var matrix iamAcceptanceMatrix
	if err := json.Unmarshal(data, &matrix); err != nil {
		t.Fatalf("decode canonical IAM acceptance matrix: %v", err)
	}
	return &matrix
}

func cloneIAMAcceptanceMatrix(t *testing.T, matrix *iamAcceptanceMatrix) *iamAcceptanceMatrix {
	t.Helper()
	data, err := json.Marshal(matrix)
	if err != nil {
		t.Fatalf("clone IAM matrix: %v", err)
	}
	var clone iamAcceptanceMatrix
	if err := json.Unmarshal(data, &clone); err != nil {
		t.Fatalf("clone IAM matrix: %v", err)
	}
	return &clone
}

func firstIAMScenario(t *testing.T, matrix *iamAcceptanceMatrix, match func(iamScenario) bool) *iamScenario {
	t.Helper()
	for i := range matrix.Scenarios {
		if match(matrix.Scenarios[i]) {
			return &matrix.Scenarios[i]
		}
	}
	t.Fatal("test precondition: matching IAM scenario not found")
	return nil
}

func validateIAMAcceptanceMatrix(matrix *iamAcceptanceMatrix) error {
	if matrix.SchemaVersion != "inari.iam-acceptance/v1" {
		return fmt.Errorf("unsupported schema_version %q", matrix.SchemaVersion)
	}
	resources := map[string]iamResourceType{}
	for _, resource := range matrix.ResourceTypes {
		if _, exists := resources[resource.Kind]; exists {
			return fmt.Errorf("duplicate resource kind %s", resource.Kind)
		}
		resources[resource.Kind] = resource
	}
	actions := map[string]iamAction{}
	for _, action := range matrix.Actions {
		if _, exists := actions[action.ID]; exists {
			return fmt.Errorf("duplicate action ID %s", action.ID)
		}
		for _, kind := range action.Resources {
			if _, ok := resources[kind]; !ok {
				return fmt.Errorf("action %s references unknown resource %s", action.ID, kind)
			}
		}
		actions[action.ID] = action
	}
	for _, required := range []string{"clusters.kubectl", "clusters.register"} {
		if _, ok := actions[required]; !ok {
			return fmt.Errorf("parent canonical action %s is required", required)
		}
	}
	for _, superseded := range []string{"clusters.clusters.kubectl", "clusters.clusters.register"} {
		if _, ok := actions[superseded]; ok {
			return fmt.Errorf("superseded model action %s must not be retained as an alias", superseded)
		}
	}
	for _, required := range []string{
		"audit.events.read", "audit.events.export",
		"organization.members.manage", "organization.teams.manage", "organization.identity.manage",
		"notifications.endpoints.read", "notifications.endpoints.manage",
		"secret_stores.read", "secret_stores.manage",
		"clusters.feature_flags.read", "clusters.feature_flags.manage",
		"addons.addons.read", "addons.addons.manage", "addons.addons.adopt",
		"verification.suites.read", "verification.suites.manage",
	} {
		if _, ok := actions[required]; !ok {
			return fmt.Errorf("parent-approved action %s is required", required)
		}
	}
	for _, required := range []string{"audit_event", "notification_endpoint", "secret_store", "addon"} {
		if _, ok := resources[required]; !ok {
			return fmt.Errorf("parent-approved resource %s is required", required)
		}
	}
	for _, addonAction := range []string{"addons.addons.manage", "addons.addons.adopt"} {
		if !actions[addonAction].Sensitive || !actions[addonAction].HighRiskEligible {
			return fmt.Errorf("addon action %s must be sensitive and high-risk eligible", addonAction)
		}
	}
	if got := actions["addons.addons.adopt"].Resources; len(got) != 1 || got[0] != "cluster" {
		return fmt.Errorf("addons.addons.adopt must be cluster-scoped, got %v", got)
	}
	if got := actions["verification.suites.manage"]; !got.Sensitive || !got.HighRiskEligible || len(got.Resources) != 1 || got.Resources[0] != "organization" {
		return fmt.Errorf("verification.suites.manage must be a sensitive/high-risk organization action")
	}
	if got := actions["verification.suites.read"].Resources; len(got) != 1 || got[0] != "organization" {
		return fmt.Errorf("verification.suites.read must be organization-scoped, got %v", got)
	}
	if _, rejected := resources["verification_suite"]; rejected {
		return fmt.Errorf("verification_suite is not a canonical resource type")
	}
	if _, rejected := actions["catalog.items.manage"]; rejected {
		return fmt.Errorf("catalog.items.manage is rejected for organization-scoped verification admission")
	}
	if actions["catalog.items.publish"].Class != "publication" || actions["templates.templates.publish"].Class != "publication" {
		return fmt.Errorf("publication actions must remain compiler-only")
	}
	policies := map[string]iamDefaultPolicy{}
	for _, policy := range matrix.Defaults.Policies {
		if _, exists := policies[policy.Name]; exists {
			return fmt.Errorf("duplicate default Policy %s", policy.Name)
		}
		for _, actionID := range policy.Actions {
			action, ok := actions[actionID]
			if !ok {
				return fmt.Errorf("default Policy %s references unknown action %s", policy.Name, actionID)
			}
			if action.DefaultPolicy == nil || *action.DefaultPolicy != policy.Name {
				return fmt.Errorf("action %s does not point back to default Policy %s", actionID, policy.Name)
			}
		}
		policies[policy.Name] = policy
	}
	for _, action := range actions {
		if action.DefaultPolicy != nil {
			if _, ok := policies[*action.DefaultPolicy]; !ok {
				return fmt.Errorf("action %s references unknown default Policy %s", action.ID, *action.DefaultPolicy)
			}
		}
	}
	roles := map[string]iamDefaultRole{}
	for _, role := range matrix.Defaults.Roles {
		roles[role.Name] = role
		for _, policyRef := range role.PolicyRefs {
			if _, ok := policies[policyRef]; !ok {
				return fmt.Errorf("default Role %s references unknown default Policy %s", role.Name, policyRef)
			}
		}
	}
	if len(roles) != 4 {
		return fmt.Errorf("default Role count = %d, want 4", len(roles))
	}
	for _, binding := range matrix.Defaults.RoleBindings {
		if _, ok := roles[binding.RoleRef]; !ok {
			return fmt.Errorf("default RoleBinding %s references unknown Role %s", binding.Name, binding.RoleRef)
		}
	}
	for _, grant := range matrix.Defaults.GrantProposals {
		if grant.InitiallyActive {
			return fmt.Errorf("default ClusterAccessGrant proposal %s/%s is active before review", grant.Team, grant.Profile)
		}
	}
	personas := map[string]iamPersona{}
	for _, persona := range matrix.Personas {
		personas[persona.ID] = persona
	}
	fixtures := map[string]iamFixture{}
	for _, fixture := range matrix.Fixtures {
		if _, exists := fixtures[fixture.ID]; exists {
			return fmt.Errorf("duplicate fixture ID %s", fixture.ID)
		}
		fixtures[fixture.ID] = fixture
	}
	gaps := map[string]iamRegistryGap{}
	for _, gap := range matrix.RegistryGaps {
		gaps[gap.ID] = gap
		switch {
		case strings.HasPrefix(gap.ID, "DEFAULT-") && gap.Owner != "inari-server W2 clean-schema/default-library child":
			return fmt.Errorf("default-library gap %s has incorrect W2 owner %q", gap.ID, gap.Owner)
		case strings.HasPrefix(gap.ID, "REGISTRY-") && gap.Owner != "parent coordinator and model child":
			return fmt.Errorf("registry gap %s has incorrect coordinator owner %q", gap.ID, gap.Owner)
		}
		for _, actionID := range gap.CanonicalActions {
			if _, ok := actions[actionID]; !ok {
				return fmt.Errorf("registry gap %s references unknown action %s", gap.ID, actionID)
			}
		}
	}
	for _, resolved := range []string{
		"REGISTRY-AUDIT", "REGISTRY-TENANCY-MEMBERS", "REGISTRY-TENANCY-TEAMS",
		"REGISTRY-TENANCY-IDENTITY", "REGISTRY-NOTIFICATIONS", "REGISTRY-SECRET-STORES",
		"REGISTRY-CLUSTER-FEATURE-FLAGS", "REGISTRY-ADDONS",
	} {
		if _, stillPending := gaps[resolved]; stillPending {
			return fmt.Errorf("parent-approved mapping %s must no longer be registry-pending", resolved)
		}
	}
	if _, stillPending := gaps["REGISTRY-VERIFICATION"]; stillPending {
		return fmt.Errorf("REGISTRY-VERIFICATION is resolved by organization-scoped verification.suites actions")
	}
	verificationDefaults, ok := gaps["DEFAULT-VERIFICATION"]
	if !ok {
		return fmt.Errorf("DEFAULT-VERIFICATION must remain a W2 default-mapping dependency")
	}
	for _, required := range []string{"verification.suites.read", "verification.suites.manage"} {
		if !containsString(verificationDefaults.CanonicalActions, required) {
			return fmt.Errorf("DEFAULT-VERIFICATION omits %s", required)
		}
	}
	for _, required := range []string{
		"DEFAULT-AUDIT", "DEFAULT-TENANCY-ADMIN", "DEFAULT-NOTIFICATIONS",
		"DEFAULT-SECRET-STORES", "DEFAULT-CLUSTER-FEATURE-FLAGS", "DEFAULT-ADDONS",
	} {
		if _, ok := gaps[required]; !ok {
			return fmt.Errorf("expanded registry requires W2 default-mapping dependency %s", required)
		}
	}
	hasRegistryGap := false
	for gapID := range gaps {
		hasRegistryGap = hasRegistryGap || strings.HasPrefix(gapID, "REGISTRY-")
	}
	if len(gaps) > 0 {
		expectedState := "default_confirmation_pending"
		if hasRegistryGap {
			expectedState = "registry_confirmation_pending"
		}
		if matrix.Status.CanonicalComplete || matrix.Status.State != expectedState {
			return fmt.Errorf("registry gaps forbid canonical completeness")
		}
	}
	if matrix.Status.RegistryInventoryComplete == hasRegistryGap {
		return fmt.Errorf("registry inventory completion must be true only when no REGISTRY-* gap remains")
	}
	legacySlugs := map[string]bool{}
	for _, pep := range matrix.LegacyPEPs {
		legacySlugs[pep.CurrentSlug] = true
		for _, actionID := range pep.CanonicalActions {
			if _, ok := actions[actionID]; !ok {
				return fmt.Errorf("legacy PEP %s references unknown action %s", pep.ID, actionID)
			}
		}
		for _, gapID := range pep.PendingRefs {
			if _, ok := gaps[gapID]; !ok {
				return fmt.Errorf("legacy PEP %s references unknown registry gap %s", pep.ID, gapID)
			}
		}
		if len(pep.PendingRefs) > 0 && pep.Status == "confirmed" {
			return fmt.Errorf("legacy PEP %s claims confirmed mapping despite pending refs", pep.ID)
		}
	}
	for _, slug := range []string{
		"tenant.read", "tenant.settings.write", "tenant.members.manage", "tenant.teams.manage",
		"tenant.rbac.manage", "tenant.identity.manage", "tenant.notifications.manage", "tenant.admin",
		"clusters.register", "clusters.kubectl", "cloudaccounts.manage", "zones.manage", "fleet.manage",
		"policies.manage", "secretstores.manage", "extensions.manage", "extensions.invoke", "catalog.manage",
		"deployments.create", "approvals.manage", "resourcetargets.manage",
	} {
		if !legacySlugs[slug] {
			return fmt.Errorf("legacy PEP inventory omits %s", slug)
		}
	}
	scenarios := map[string]iamScenario{}
	exactCoverage := map[string]bool{}
	pendingDefaultCoverage := map[string]bool{}
	denyCoverage := map[string]bool{}
	wholeTypeCoverage := map[string]bool{}
	typedCoverage := map[string]bool{}
	for _, scenario := range matrix.Scenarios {
		if _, exists := scenarios[scenario.ID]; exists {
			return fmt.Errorf("duplicate scenario ID %s", scenario.ID)
		}
		scenarios[scenario.ID] = scenario
		if scenario.Provenance.Rationale == "" {
			return fmt.Errorf("scenario %s has missing provenance rationale", scenario.ID)
		}
		persona, ok := personas[scenario.Actor.Persona]
		if !ok {
			return fmt.Errorf("scenario %s references unknown persona %s", scenario.ID, scenario.Actor.Persona)
		}
		if scenario.Actor.Subject != persona.Subject || scenario.Actor.Organization != persona.Organization {
			return fmt.Errorf("scenario %s actor does not match persona %s", scenario.ID, persona.ID)
		}
		for _, fixtureID := range scenario.Setup.Fixtures {
			if _, ok := fixtures[fixtureID]; !ok {
				return fmt.Errorf("scenario %s references unknown fixture %s", scenario.ID, fixtureID)
			}
		}
		for _, gapID := range scenario.RegistryGapRefs {
			if _, ok := gaps[gapID]; !ok {
				return fmt.Errorf("scenario %s references unknown registry gap %s", scenario.ID, gapID)
			}
		}
		resource, ok := resources[scenario.Resource.LogicalKind]
		if !ok {
			return fmt.Errorf("scenario %s references unknown resource kind %s", scenario.ID, scenario.Resource.LogicalKind)
		}
		if scenario.Action.PendingRef != "" {
			if _, ok := gaps[scenario.Action.PendingRef]; !ok {
				return fmt.Errorf("scenario %s references unknown pending action %s", scenario.ID, scenario.Action.PendingRef)
			}
		} else if scenario.Action.ID != "" {
			action, ok := actions[scenario.Action.ID]
			if !ok {
				return fmt.Errorf("scenario %s references unknown action %s", scenario.ID, scenario.Action.ID)
			}
			if scenario.Action.Class != action.Class {
				return fmt.Errorf("scenario %s action class mismatch for %s", scenario.ID, action.ID)
			}
			if !containsString(action.Resources, resource.Kind) {
				return fmt.Errorf("scenario %s action %s is not applicable to %s", scenario.ID, action.ID, resource.Kind)
			}
			if scenario.Expected.Identity == "pending" && scenario.Resource.Selection == "exact" {
				for _, gapID := range scenario.RegistryGapRefs {
					pendingDefaultCoverage[action.ID+"|"+resource.Kind+"|"+scenario.Actor.Persona+"|"+gapID] = true
				}
			}
			if action.DefaultPolicy != nil && len(scenario.RegistryGapRefs) == 0 {
				if containsString(scenario.ParentRefs, "P16-12") {
					for _, personaID := range []string{"org-admin", "operator", "editor", "viewer"} {
						exactCoverage[scenario.Action.ID+"|"+resource.Kind+"|"+personaID] = exactCoverage[scenario.Action.ID+"|"+resource.Kind+"|"+personaID] || scenario.Actor.Persona == personaID && scenario.Resource.Selection == "exact"
					}
				}
				if containsString(scenario.Setup.Mutations, "explicit-deny") {
					denyCoverage[scenario.Action.ID+"|"+resource.Kind] = true
				}
			}
			if scenario.Expected.Identity == "allow" && scenario.Action.Class == "identity" && len(scenario.Provenance.IdentityChains) == 0 {
				return fmt.Errorf("scenario %s allows identity access without complete composition provenance", scenario.ID)
			}
		} else if scenario.Action.Class != "not_applicable" || scenario.Action.OperationName == "" {
			return fmt.Errorf("scenario %s must reference an action, pending registry gap, or named non-IAM operation", scenario.ID)
		}
		switch scenario.Resource.Selection {
		case "exact":
			if scenario.Resource.IRN == "" || !strings.HasPrefix(scenario.Resource.IRN, "irn:inari:") || strings.ContainsAny(scenario.Resource.IRN, " \t\n#") {
				return fmt.Errorf("scenario %s has invalid exact IRN %q", scenario.ID, scenario.Resource.IRN)
			}
			fixture, ok := fixtures[scenario.Resource.Fixture]
			if !ok || fixture.Kind != resource.Kind {
				return fmt.Errorf("scenario %s exact resource fixture does not match %s", scenario.ID, resource.Kind)
			}
		case "whole_type":
			if !resource.WholeType || !strings.HasSuffix(scenario.Resource.IRN, "/*") {
				return fmt.Errorf("scenario %s has invalid whole-type selection for %s", scenario.ID, resource.Kind)
			}
			wholeTypeCoverage[resource.Kind] = true
		case "typed":
			if len(scenario.Resource.Selector) == 0 {
				return fmt.Errorf("scenario %s has an empty typed selector", scenario.ID)
			}
			for field := range scenario.Resource.Selector {
				if !containsString(resource.SelectorFields, field) {
					return fmt.Errorf("scenario %s uses unsupported selector field %s for %s", scenario.ID, field, resource.Kind)
				}
			}
			typedCoverage[resource.Kind] = true
		}
		if len(scenario.Evidence) == 0 {
			return fmt.Errorf("scenario %s has no automated evidence owner", scenario.ID)
		}
	}
	for _, gapID := range []string{
		"DEFAULT-AUDIT", "DEFAULT-TENANCY-ADMIN", "DEFAULT-NOTIFICATIONS",
		"DEFAULT-SECRET-STORES", "DEFAULT-CLUSTER-FEATURE-FLAGS", "DEFAULT-ADDONS", "DEFAULT-VERIFICATION",
	} {
		gap := gaps[gapID]
		for _, actionID := range gap.CanonicalActions {
			for _, kind := range actions[actionID].Resources {
				for _, personaID := range []string{"org-admin", "operator", "editor", "viewer"} {
					if !pendingDefaultCoverage[actionID+"|"+kind+"|"+personaID+"|"+gapID] {
						return fmt.Errorf("missing pending default-persona scenario for %s on %s as %s under %s", actionID, kind, personaID, gapID)
					}
				}
			}
		}
	}
	for _, action := range actions {
		if action.DefaultPolicy == nil {
			if action.Class == "identity" && !actionCoveredByGap(matrix.RegistryGaps, action.ID) {
				return fmt.Errorf("identity action %s lacks both a default Policy and a registry-pending mapping", action.ID)
			}
			continue
		}
		for _, kind := range action.Resources {
			for _, personaID := range []string{"org-admin", "operator", "editor", "viewer"} {
				if !exactCoverage[action.ID+"|"+kind+"|"+personaID] {
					return fmt.Errorf("missing exact default-persona scenario for %s on %s as %s", action.ID, kind, personaID)
				}
			}
			if !denyCoverage[action.ID+"|"+kind] {
				return fmt.Errorf("missing explicit-deny scenario for %s on %s", action.ID, kind)
			}
		}
	}
	for kind, resource := range resources {
		if resource.WholeType && !wholeTypeCoverage[kind] {
			return fmt.Errorf("resource %s lacks whole-type coverage", kind)
		}
		if len(resource.SelectorFields) > 0 && !typedCoverage[kind] {
			return fmt.Errorf("resource %s lacks typed-selector coverage", kind)
		}
	}
	traces := map[string]iamTraceability{}
	for _, trace := range matrix.Traceability {
		traces[trace.ParentID] = trace
		if len(trace.ScenarioIDs) == 0 && len(trace.LaterEvidence) == 0 {
			return fmt.Errorf("%s has neither matrix scenarios nor later W7 evidence", trace.ParentID)
		}
		for _, scenarioID := range trace.ScenarioIDs {
			scenario, ok := scenarios[scenarioID]
			if !ok {
				return fmt.Errorf("%s references unknown scenario %s", trace.ParentID, scenarioID)
			}
			if !containsString(scenario.ParentRefs, trace.ParentID) {
				return fmt.Errorf("%s trace to %s is not bidirectional", trace.ParentID, scenarioID)
			}
		}
	}
	if len(traces) != 25 {
		return fmt.Errorf("traceability must contain exactly P16-01 through P16-25")
	}
	for i := 1; i <= 25; i++ {
		if _, ok := traces[fmt.Sprintf("P16-%02d", i)]; !ok {
			return fmt.Errorf("traceability must contain exactly P16-01 through P16-25")
		}
	}
	for _, scenario := range scenarios {
		for _, parentRef := range scenario.ParentRefs {
			trace, ok := traces[parentRef]
			if !ok || !containsString(trace.ScenarioIDs, scenario.ID) {
				return fmt.Errorf("scenario %s parent reference %s is not traced", scenario.ID, parentRef)
			}
		}
	}
	for _, gap := range matrix.RegistryGaps {
		for _, scenarioID := range gap.ScenarioIDs {
			scenario, ok := scenarios[scenarioID]
			if !ok || !containsString(scenario.RegistryGapRefs, gap.ID) {
				return fmt.Errorf("registry gap %s scenario %s is not bidirectional", gap.ID, scenarioID)
			}
		}
	}
	return nil
}

func actionCoveredByGap(gaps []iamRegistryGap, actionID string) bool {
	for _, gap := range gaps {
		if containsString(gap.CanonicalActions, actionID) {
			return true
		}
	}
	return false
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
