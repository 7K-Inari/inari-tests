# IAM permission/publication acceptance checklist

> **Definition status:** the W1 registry inventory is complete. W2 default-policy acceptance is pending.
> Every runtime box below is unchecked: these are scenario definitions, not executed integration,
> E2E, recovery, design, or load evidence. Canonical completeness remains false until every listed
> DEFAULT-* assignment is proposed by W2 and accepted by the parent coordinator.

Canonical data: `acceptance_matrix.json`. Structural contract: `acceptance_matrix.schema.json`.
Action/resource authority: reviewed model-spec section “Initial W1 action/resource catalog” plus recorded parent adjudications.
Identity, publication, non-IAM safety, and native Kubernetes decisions are separate fields.
Publication-filtered domain candidates precede bounded identity Check/BatchCheck.

## Default-confirmation-pending inventory

| Gap | Domain | Sign-off owner | Required surfaces |
|---|---|---|---|
| `DEFAULT-POLICY-PACKS` | policy packs | W2 clean-schema/default-library child; parent acceptance required | policy-pack read/list/manage and distribution administration |
| `DEFAULT-TENANT-ZONES` | tenant zones | W2 clean-schema/default-library child; parent acceptance required | tenant-zone read/list/vend/close administration |
| `DEFAULT-AUDIT` | audit | W2 clean-schema/default-library child; parent acceptance required | audit-event read/list and export; ingestion remains service-only |
| `DEFAULT-TENANCY-ADMIN` | organization | W2 clean-schema/default-library child; parent acceptance required | member/team/identity administration; reads use organization.read and /me/permissions uses iam.self.read |
| `DEFAULT-NOTIFICATIONS` | notifications | W2 clean-schema/default-library child; parent acceptance required | notification-endpoint read/list and administration |
| `DEFAULT-SECRET-STORES` | secret_stores | W2 clean-schema/default-library child; parent acceptance required | secret-store read/list and administration |
| `DEFAULT-CLUSTER-FEATURE-FLAGS` | cluster_feature_flags | W2 clean-schema/default-library child; parent acceptance required | exact-cluster feature-flag read and management; platform break-glass/flag controls remain separate |
| `DEFAULT-ADDONS` | addons | W2 clean-schema/default-library child; parent acceptance required | addon read/list, sensitive/high-risk management, and cluster-scoped adoption |
| `DEFAULT-VERIFICATION` | verification | W2 clean-schema/default-library child; parent acceptance required | Organization-scoped verification.suites.read lists admitted suite releases; Sensitive/high-risk verification.suites.manage covers cryptographic preview and exact suite import; Existing resource_targets.read/manage and resource_instances.read/create/update verification reuse remains approved; No verification_suite object, catalog.items.manage action, or catalog-item target is permitted |

## Scenario execution checklist

Each item records its intended automated evidence owner in the JSON. Checking an item requires
a linked passing result from that owner; definition-only validation never checks these boxes.

### IAM-APPROVAL

- [ ] `IAM-APPROVAL-001` — High-risk change applies without four-eyes when disabled. **Expected:** pending_projection.
- [ ] `IAM-APPROVAL-002` — Enabled four-eyes parks high-risk apply before projection. **Expected:** pending_approval.
- [ ] `IAM-APPROVAL-003` — Requester cannot self-approve. **Expected:** reject.
- [ ] `IAM-APPROVAL-004` — Expired approval cannot authorize apply. **Expected:** reject.
- [ ] `IAM-APPROVAL-005` — Independent eligible approver releases pending projection. **Expected:** pending_projection.
- [ ] `IAM-APPROVAL-006` — Ordinary low-risk change is not misclassified. **Expected:** pending_projection.
### IAM-AUDIT-INGEST

- [ ] `IAM-AUDIT-INGEST-001` — Audit ingestion remains service-only and has no identity action. **Expected:** reject.
### IAM-CACHE

- [ ] `IAM-CACHE-001` — Org-a revocation does not flush org-b cache entries. **Expected:** deny.
- [ ] `IAM-CACHE-002` — Sensitive actions always use fresh checks. **Expected:** allow.
- [ ] `IAM-CACHE-003` — Cache failure falls back to direct OpenFGA without inventing allow. **Expected:** allow.
### IAM-COMP

- [ ] `IAM-COMP-001` — Team RoleBinding expands the complete identity chain. **Expected:** allow.
- [ ] `IAM-COMP-002` — Direct-user RoleBinding grants without team membership. **Expected:** allow.
- [ ] `IAM-COMP-003` — Multiple bindings and policyRefs union allows. **Expected:** allow.
- [ ] `IAM-COMP-004` — Active Role and Policy versions are followed. **Expected:** dependency_diff.
- [ ] `IAM-COMP-005` — Explicit version rollback restores reviewed composition. **Expected:** pending_projection.
- [ ] `IAM-COMP-006` — Cloning defaults does not mutate shared consumers. **Expected:** cloned.
- [ ] `IAM-COMP-007` — Referenced document deletion requires dependency resolution. **Expected:** reject.
- [ ] `IAM-COMP-008` — Nested Roles are rejected. **Expected:** reject.
- [ ] `IAM-COMP-009` — Direct PolicyBindings are rejected. **Expected:** reject.
- [ ] `IAM-COMP-010` — Arbitrary conditions are rejected. **Expected:** reject.
- [ ] `IAM-COMP-011` — Service-account principals are deferred. **Expected:** reject.
- [ ] `IAM-COMP-012` — Cross-tenant guest subjects are deferred. **Expected:** reject.
- [ ] `IAM-COMP-013` — Per-CRD custom Kubernetes verbs are rejected. **Expected:** reject.
- [ ] `IAM-COMP-014` — Unapproved glob grammar is rejected. **Expected:** reject.
- [ ] `IAM-COMP-015` — Bounded wildcards expand only applicable identity actions. **Expected:** expanded.
- [ ] `IAM-COMP-016` — Inherited and direct denies subtract the union of all allows. **Expected:** deny.
- [ ] `IAM-COMP-017` — Carrier-only relations are not domain PEP actions. **Expected:** reject.
- [ ] `IAM-COMP-018` — SetMemberRole remains excluded. **Expected:** reject.
### IAM-COMP-PUB

- [ ] `IAM-COMP-PUB-001` — Compiler-only publication action is rejected in identity-Policy. **Expected:** reject.
- [ ] `IAM-COMP-PUB-002` — Compiler-only publication action is rejected in identity-wildcard. **Expected:** reject.
- [ ] `IAM-COMP-PUB-003` — Compiler-only publication action is rejected in BatchCheck. **Expected:** reject.
### IAM-COMP-TYPE

- [ ] `IAM-COMP-TYPE-001` — Whole-type catalog.items.read grant covers present and future catalog_item resources. **Expected:** allow.
- [ ] `IAM-COMP-TYPE-002` — Whole-type templates.templates.read grant covers present and future template resources. **Expected:** allow.
- [ ] `IAM-COMP-TYPE-003` — Whole-type templates.runs.read grant covers present and future scaffold_run resources. **Expected:** allow.
- [ ] `IAM-COMP-TYPE-004` — Whole-type clusters.clusters.read grant covers present and future cluster resources. **Expected:** allow.
- [ ] `IAM-COMP-TYPE-005` — Whole-type resource_instances.read grant covers present and future resource_instance resources. **Expected:** allow.
- [ ] `IAM-COMP-TYPE-006` — Whole-type resource_instances.create grant covers present and future resource_target resources. **Expected:** allow.
- [ ] `IAM-COMP-TYPE-007` — Whole-type cloud_accounts.read grant covers present and future cloud_account resources. **Expected:** allow.
- [ ] `IAM-COMP-TYPE-008` — Whole-type fleet.cluster_sets.read grant covers present and future cluster_set resources. **Expected:** allow.
- [ ] `IAM-COMP-TYPE-009` — Whole-type extensions.extensions.read grant covers present and future extension resources. **Expected:** allow.
- [ ] `IAM-COMP-TYPE-010` — Whole-type fleet.rollouts.read grant covers present and future rollout resources. **Expected:** allow.
- [ ] `IAM-COMP-TYPE-011` — Whole-type fleet.drift.read grant covers present and future drift_event resources. **Expected:** allow.
- [ ] `IAM-COMP-TYPE-012` — Whole-type approvals.requests.read grant covers present and future approval_request resources. **Expected:** allow.
- [ ] `IAM-COMP-TYPE-013` — Whole-type policy_pack behavior awaits default-policy confirmation. **Expected:** default_confirmation_pending.
- [ ] `IAM-COMP-TYPE-014` — Whole-type tenant_zone behavior awaits default-policy confirmation. **Expected:** default_confirmation_pending.
- [ ] `IAM-COMP-TYPE-015` — Whole-type audit_event behavior awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-COMP-TYPE-016` — Whole-type notification_endpoint behavior awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-COMP-TYPE-017` — Whole-type secret_store behavior awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-COMP-TYPE-018` — Whole-type addon behavior awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
### IAM-CURATOR

- [ ] `IAM-CURATOR-001` — Dedicated curator mutates platform ResourcePolicy with fresh audit. **Expected:** pending_projection.
- [ ] `IAM-CURATOR-002` — org-admin cannot impersonate platform curator. **Expected:** deny.
- [ ] `IAM-CURATOR-003` — operator cannot impersonate platform curator. **Expected:** deny.
- [ ] `IAM-CURATOR-004` — break-glass cannot impersonate platform curator. **Expected:** deny.
### IAM-DELEG

- [ ] `IAM-DELEG-001` — Org admin mutates identity IAM documents. **Expected:** pending_projection.
- [ ] `IAM-DELEG-002` — Catalog operator applies organization catalog ResourcePolicy. **Expected:** pending_projection.
- [ ] `IAM-DELEG-003` — Template operator applies organization template ResourcePolicy. **Expected:** pending_projection.
- [ ] `IAM-DELEG-004` — Catalog authority cannot mutate template ResourcePolicy. **Expected:** deny.
- [ ] `IAM-DELEG-005` — Template authority cannot mutate catalog ResourcePolicy. **Expected:** deny.
- [ ] `IAM-DELEG-006` — Scoped ResourcePolicy request cannot smuggle identity documents. **Expected:** deny.
- [ ] `IAM-DELEG-007` — Scoped ResourcePolicy request cannot mutate platform ownership. **Expected:** deny.
### IAM-DYN

- [ ] `IAM-DYN-001` — Source and sourceId select trusted templates. **Expected:** allow.
- [ ] `IAM-DYN-002` — CapabilityRef selects discovered CRD inventory. **Expected:** allow.
- [ ] `IAM-DYN-003` — Exact clusterId scopes dynamic discovery. **Expected:** allow.
- [ ] `IAM-DYN-004` — Category and trustTier use domain allowlists. **Expected:** allow.
- [ ] `IAM-DYN-005` — Future inventory matches trigger reprojection. **Expected:** converged.
- [ ] `IAM-DYN-006` — Snapshot absence and source generation are explicit. **Expected:** source_unavailable.
- [ ] `IAM-DYN-007` — Material selector change rejects a stale reviewed plan. **Expected:** reject.
- [ ] `IAM-DYN-008` — Selector match limits fail before partial persistence. **Expected:** quota_exceeded.
- [ ] `IAM-DYN-009` — Inventory removal retracts grants and publication. **Expected:** retracted.
- [ ] `IAM-DYN-010` — Discovery and document CRUD leave model bytes unchanged. **Expected:** byte_identical.
- [ ] `IAM-DYN-901` — Malicious discovery rejects action-injection. **Expected:** reject.
- [ ] `IAM-DYN-902` — Malicious discovery rejects relation-injection. **Expected:** reject.
- [ ] `IAM-DYN-903` — Malicious discovery rejects model-injection. **Expected:** reject.
- [ ] `IAM-DYN-904` — Malicious discovery rejects resource-policy-injection. **Expected:** reject.
- [ ] `IAM-DYN-905` — Malicious discovery rejects cross-org-resource. **Expected:** reject.
- [ ] `IAM-DYN-906` — Malicious discovery rejects malformed-capability-identifier. **Expected:** reject.
### IAM-DYN-TYPED

- [ ] `IAM-DYN-TYPED-001` — Typed selector resolves catalog.items.read on current catalog_item inventory. **Expected:** allow.
- [ ] `IAM-DYN-TYPED-002` — Typed selector resolves templates.templates.read on current template inventory. **Expected:** allow.
- [ ] `IAM-DYN-TYPED-003` — Typed selector resolves clusters.clusters.read on current cluster inventory. **Expected:** allow.
- [ ] `IAM-DYN-TYPED-004` — Typed selector resolves resource_instances.read on current resource_instance inventory. **Expected:** allow.
- [ ] `IAM-DYN-TYPED-005` — Typed selector resolves resource_instances.create on current resource_target inventory. **Expected:** allow.
- [ ] `IAM-DYN-TYPED-006` — Typed clusterId/sourceId selector resolves addons.addons.read on current addon inventory. **Expected:** allow.
- [ ] `IAM-DYN-TYPED-007` — Typed clusterId/sourceId selector resolves addons.addons.manage on current addon inventory. **Expected:** allow.
### IAM-EXCLUDE-GIT

- [ ] `IAM-EXCLUDE-GIT-001` — No Git-managed bundle schema API UI or delivery path exists in v1. **Expected:** pass.
### IAM-K8S

- [ ] `IAM-K8S-001` — Control-plane kubectl allow does not create native Kubernetes RBAC. **Expected:** deny.
- [ ] `IAM-K8S-002` — ClusterAccessGrant does not bypass fresh control-plane kubectl. **Expected:** deny.
- [ ] `IAM-K8S-003` — admin ClusterAccessGrant profile covers a newly discovered CRD. **Expected:** allow.
- [ ] `IAM-K8S-004` — operator ClusterAccessGrant profile covers a newly discovered CRD. **Expected:** allow.
- [ ] `IAM-K8S-005` — editor ClusterAccessGrant profile covers a newly discovered CRD. **Expected:** allow.
- [ ] `IAM-K8S-006` — viewer ClusterAccessGrant profile covers a newly discovered CRD. **Expected:** allow.
- [ ] `IAM-K8S-007` — Control-plane deploy and native CRD permission are independently verified. **Expected:** control_plane_allow_native_deny.
### IAM-K8S-REG

- [ ] `IAM-K8S-REG-001` — Registration creates proposals but no bindings. **Expected:** proposal_only.
- [ ] `IAM-K8S-REG-002` — Registering user without access admin cannot confirm grants. **Expected:** deny.
- [ ] `IAM-K8S-REG-003` — Authorized review adjusts and confirms grant proposals. **Expected:** converged.
- [ ] `IAM-K8S-REG-004` — High-privilege grant changes use optional approval and audit. **Expected:** pending_approval.
### IAM-LIFE

- [ ] `IAM-LIFE-001` — Empty admin team does not satisfy the active-admin guardrail. **Expected:** reject.
- [ ] `IAM-LIFE-002` — Active direct-user admin binding satisfies the guardrail. **Expected:** allow.
- [ ] `IAM-LIFE-003` — Last-admin mutation is rejected before Keycloak writes. **Expected:** reject.
- [ ] `IAM-LIFE-004` — Referenced team deletion returns conflict. **Expected:** reject.
- [ ] `IAM-LIFE-005` — Member removal deactivates direct-user bindings. **Expected:** deactivated.
- [ ] `IAM-LIFE-006` — Rejoining does not reactivate direct-user bindings. **Expected:** deny.
- [ ] `IAM-LIFE-007` — Authorized admin explicitly restores a deactivated binding. **Expected:** pending_projection.
- [ ] `IAM-LIFE-008` — Tenant deletion retracts the complete org projection. **Expected:** retracted.
### IAM-LIST-BATCH

- [ ] `IAM-LIST-BATCH-001` — Bounded BatchCheck preserves order at the 100/50 limit. **Expected:** allow.
- [ ] `IAM-LIST-BATCH-002` — Invalid or over-limit candidates fail before network I/O. **Expected:** reject.
- [ ] `IAM-LIST-BATCH-003` — Batch correlation and item errors return no partial subset. **Expected:** backend_error.
- [ ] `IAM-LIST-BATCH-004` — Empty and bounded pages agree with individual Check. **Expected:** allow.
### IAM-LIST-PUB

- [ ] `IAM-LIST-PUB-001` — Unpublished item is removed before identity evaluation. **Expected:** excluded_before_identity.
- [ ] `IAM-LIST-PUB-002` — Published candidate is excluded by identity deny. **Expected:** excluded_by_identity.
- [ ] `IAM-LIST-PUB-003` — Publication and identity allow both retain provenance. **Expected:** allow.
- [ ] `IAM-LIST-PUB-004` — Platform-global candidates require both ownership layers. **Expected:** excluded_before_identity.
- [ ] `IAM-LIST-PUB-005` — Exact-cluster publication cannot be borrowed by another query. **Expected:** excluded_before_identity.
### IAM-MODEL

- [ ] `IAM-MODEL-001` — Real OpenFGA accepts the exact content-pinned canonical model export. **Expected:** verified.
- [ ] `IAM-MODEL-002` — Every canonical identity action and publication edge is exercised. **Expected:** verified.
- [ ] `IAM-MODEL-003` — Team direct-user inheritance exclusion and multi-parent publication are verified. **Expected:** verified.
### IAM-ORG

- [ ] `IAM-ORG-001` — Every org-a operation leaves org-b unchanged. **Expected:** isolated.
- [ ] `IAM-ORG-002` — Cross-organization references are rejected. **Expected:** reject.
- [ ] `IAM-ORG-003` — Duplicate references are rejected deterministically. **Expected:** reject.
- [ ] `IAM-ORG-004` — Organization wildcards and raw object strings are rejected. **Expected:** reject.
- [ ] `IAM-ORG-005` — Non-members and empty teams receive default deny. **Expected:** deny.
### IAM-PEP-ADDON

- [ ] `IAM-PEP-ADDON-001` — addons.addons.read on exact addon as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ADDON-002` — addons.addons.read on exact addon as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ADDON-003` — addons.addons.read on exact addon as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ADDON-004` — addons.addons.read on exact addon as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ADDON-005` — addons.addons.manage on exact addon as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ADDON-006` — addons.addons.manage on exact addon as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ADDON-007` — addons.addons.manage on exact addon as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ADDON-008` — addons.addons.manage on exact addon as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ADDON-009` — addons.addons.adopt on exact cluster as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ADDON-010` — addons.addons.adopt on exact cluster as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ADDON-011` — addons.addons.adopt on exact cluster as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ADDON-012` — addons.addons.adopt on exact cluster as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
### IAM-PEP-APPROVAL

- [ ] `IAM-PEP-APPROVAL-001` — approvals.requests.read on exact approval_request as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-APPROVAL-002` — approvals.requests.read on exact approval_request as operator. **Expected:** allow.
- [ ] `IAM-PEP-APPROVAL-003` — approvals.requests.read on exact approval_request as editor. **Expected:** allow.
- [ ] `IAM-PEP-APPROVAL-004` — approvals.requests.read on exact approval_request as viewer. **Expected:** deny.
- [ ] `IAM-PEP-APPROVAL-005` — Explicit deny overrides default admin allow for approvals.requests.read on approval_request. **Expected:** deny.
- [ ] `IAM-PEP-APPROVAL-006` — approvals.requests.decide on exact approval_request as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-APPROVAL-007` — approvals.requests.decide on exact approval_request as operator. **Expected:** allow.
- [ ] `IAM-PEP-APPROVAL-008` — approvals.requests.decide on exact approval_request as editor. **Expected:** allow.
- [ ] `IAM-PEP-APPROVAL-009` — approvals.requests.decide on exact approval_request as viewer. **Expected:** deny.
- [ ] `IAM-PEP-APPROVAL-010` — Explicit deny overrides default admin allow for approvals.requests.decide on approval_request. **Expected:** deny.
### IAM-PEP-AUDIT

- [ ] `IAM-PEP-AUDIT-001` — audit.events.read on exact audit_event as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-AUDIT-002` — audit.events.read on exact audit_event as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-AUDIT-003` — audit.events.read on exact audit_event as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-AUDIT-004` — audit.events.read on exact audit_event as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-AUDIT-005` — audit.events.export on exact audit_event as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-AUDIT-006` — audit.events.export on exact audit_event as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-AUDIT-007` — audit.events.export on exact audit_event as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-AUDIT-008` — audit.events.export on exact audit_event as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
### IAM-PEP-CATALOG

- [ ] `IAM-PEP-CATALOG-001` — catalog.items.read on exact catalog_item as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-CATALOG-002` — catalog.items.read on exact catalog_item as operator. **Expected:** allow.
- [ ] `IAM-PEP-CATALOG-003` — catalog.items.read on exact catalog_item as editor. **Expected:** allow.
- [ ] `IAM-PEP-CATALOG-004` — catalog.items.read on exact catalog_item as viewer. **Expected:** allow.
- [ ] `IAM-PEP-CATALOG-005` — Explicit deny overrides default admin allow for catalog.items.read on catalog_item. **Expected:** deny.
- [ ] `IAM-PEP-CATALOG-006` — catalog.items.use on exact catalog_item as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-CATALOG-007` — catalog.items.use on exact catalog_item as operator. **Expected:** allow.
- [ ] `IAM-PEP-CATALOG-008` — catalog.items.use on exact catalog_item as editor. **Expected:** allow.
- [ ] `IAM-PEP-CATALOG-009` — catalog.items.use on exact catalog_item as viewer. **Expected:** deny.
- [ ] `IAM-PEP-CATALOG-010` — Explicit deny overrides default admin allow for catalog.items.use on catalog_item. **Expected:** deny.
- [ ] `IAM-PEP-CATALOG-011` — catalog.items.pin on exact catalog_item as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-CATALOG-012` — catalog.items.pin on exact catalog_item as operator. **Expected:** allow.
- [ ] `IAM-PEP-CATALOG-013` — catalog.items.pin on exact catalog_item as editor. **Expected:** deny.
- [ ] `IAM-PEP-CATALOG-014` — catalog.items.pin on exact catalog_item as viewer. **Expected:** deny.
- [ ] `IAM-PEP-CATALOG-015` — Explicit deny overrides default admin allow for catalog.items.pin on catalog_item. **Expected:** deny.
### IAM-PEP-CLOUD

- [ ] `IAM-PEP-CLOUD-001` — cloud_accounts.read on exact cloud_account as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-CLOUD-002` — cloud_accounts.read on exact cloud_account as operator. **Expected:** allow.
- [ ] `IAM-PEP-CLOUD-003` — cloud_accounts.read on exact cloud_account as editor. **Expected:** deny.
- [ ] `IAM-PEP-CLOUD-004` — cloud_accounts.read on exact cloud_account as viewer. **Expected:** deny.
- [ ] `IAM-PEP-CLOUD-005` — Explicit deny overrides default admin allow for cloud_accounts.read on cloud_account. **Expected:** deny.
- [ ] `IAM-PEP-CLOUD-006` — cloud_accounts.manage on exact cloud_account as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-CLOUD-007` — cloud_accounts.manage on exact cloud_account as operator. **Expected:** allow.
- [ ] `IAM-PEP-CLOUD-008` — cloud_accounts.manage on exact cloud_account as editor. **Expected:** deny.
- [ ] `IAM-PEP-CLOUD-009` — cloud_accounts.manage on exact cloud_account as viewer. **Expected:** deny.
- [ ] `IAM-PEP-CLOUD-010` — Explicit deny overrides default admin allow for cloud_accounts.manage on cloud_account. **Expected:** deny.
### IAM-PEP-CLUSTER

- [ ] `IAM-PEP-CLUSTER-001` — clusters.clusters.read on exact cluster as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-002` — clusters.clusters.read on exact cluster as operator. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-003` — clusters.clusters.read on exact cluster as editor. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-004` — clusters.clusters.read on exact cluster as viewer. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-005` — Explicit deny overrides default admin allow for clusters.clusters.read on cluster. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-006` — clusters.clusters.cordon on exact cluster as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-007` — clusters.clusters.cordon on exact cluster as operator. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-008` — clusters.clusters.cordon on exact cluster as editor. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-009` — clusters.clusters.cordon on exact cluster as viewer. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-010` — Explicit deny overrides default admin allow for clusters.clusters.cordon on cluster. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-011` — clusters.clusters.decommission on exact cluster as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-012` — clusters.clusters.decommission on exact cluster as operator. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-013` — clusters.clusters.decommission on exact cluster as editor. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-014` — clusters.clusters.decommission on exact cluster as viewer. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-015` — Explicit deny overrides default admin allow for clusters.clusters.decommission on cluster. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-016` — clusters.kubectl on exact cluster as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-017` — clusters.kubectl on exact cluster as operator. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-018` — clusters.kubectl on exact cluster as editor. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-019` — clusters.kubectl on exact cluster as viewer. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-020` — Explicit deny overrides default admin allow for clusters.kubectl on cluster. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-021` — clusters.access_grants.review on exact cluster as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-022` — clusters.access_grants.review on exact cluster as operator. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-023` — clusters.access_grants.review on exact cluster as editor. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-024` — clusters.access_grants.review on exact cluster as viewer. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-025` — Explicit deny overrides default admin allow for clusters.access_grants.review on cluster. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-026` — clusters.access_grants.confirm on exact cluster as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-027` — clusters.access_grants.confirm on exact cluster as operator. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-028` — clusters.access_grants.confirm on exact cluster as editor. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-029` — clusters.access_grants.confirm on exact cluster as viewer. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-030` — Explicit deny overrides default admin allow for clusters.access_grants.confirm on cluster. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-031` — clusters.access_grants.manage on exact cluster as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-032` — clusters.access_grants.manage on exact cluster as operator. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-033` — clusters.access_grants.manage on exact cluster as editor. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-034` — clusters.access_grants.manage on exact cluster as viewer. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-035` — Explicit deny overrides default admin allow for clusters.access_grants.manage on cluster. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-036` — resource_instances.create on exact cluster as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-037` — resource_instances.create on exact cluster as operator. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-038` — resource_instances.create on exact cluster as editor. **Expected:** allow.
- [ ] `IAM-PEP-CLUSTER-039` — resource_instances.create on exact cluster as viewer. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-040` — Explicit deny overrides default admin allow for resource_instances.create on cluster. **Expected:** deny.
- [ ] `IAM-PEP-CLUSTER-041` — clusters.feature_flags.read on exact cluster as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-CLUSTER-042` — clusters.feature_flags.read on exact cluster as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-CLUSTER-043` — clusters.feature_flags.read on exact cluster as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-CLUSTER-044` — clusters.feature_flags.read on exact cluster as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-CLUSTER-045` — clusters.feature_flags.manage on exact cluster as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-CLUSTER-046` — clusters.feature_flags.manage on exact cluster as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-CLUSTER-047` — clusters.feature_flags.manage on exact cluster as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-CLUSTER-048` — clusters.feature_flags.manage on exact cluster as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
### IAM-PEP-EXTENSION

- [ ] `IAM-PEP-EXTENSION-001` — extensions.extensions.read on exact extension as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-EXTENSION-002` — extensions.extensions.read on exact extension as operator. **Expected:** allow.
- [ ] `IAM-PEP-EXTENSION-003` — extensions.extensions.read on exact extension as editor. **Expected:** allow.
- [ ] `IAM-PEP-EXTENSION-004` — extensions.extensions.read on exact extension as viewer. **Expected:** deny.
- [ ] `IAM-PEP-EXTENSION-005` — Explicit deny overrides default admin allow for extensions.extensions.read on extension. **Expected:** deny.
- [ ] `IAM-PEP-EXTENSION-006` — extensions.extensions.invoke on exact extension as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-EXTENSION-007` — extensions.extensions.invoke on exact extension as operator. **Expected:** allow.
- [ ] `IAM-PEP-EXTENSION-008` — extensions.extensions.invoke on exact extension as editor. **Expected:** allow.
- [ ] `IAM-PEP-EXTENSION-009` — extensions.extensions.invoke on exact extension as viewer. **Expected:** deny.
- [ ] `IAM-PEP-EXTENSION-010` — Explicit deny overrides default admin allow for extensions.extensions.invoke on extension. **Expected:** deny.
- [ ] `IAM-PEP-EXTENSION-011` — extensions.extensions.manage on exact extension as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-EXTENSION-012` — extensions.extensions.manage on exact extension as operator. **Expected:** allow.
- [ ] `IAM-PEP-EXTENSION-013` — extensions.extensions.manage on exact extension as editor. **Expected:** deny.
- [ ] `IAM-PEP-EXTENSION-014` — extensions.extensions.manage on exact extension as viewer. **Expected:** deny.
- [ ] `IAM-PEP-EXTENSION-015` — Explicit deny overrides default admin allow for extensions.extensions.manage on extension. **Expected:** deny.
### IAM-PEP-FLEET

- [ ] `IAM-PEP-FLEET-001` — fleet.cluster_sets.read on exact cluster_set as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-FLEET-002` — fleet.cluster_sets.read on exact cluster_set as operator. **Expected:** allow.
- [ ] `IAM-PEP-FLEET-003` — fleet.cluster_sets.read on exact cluster_set as editor. **Expected:** deny.
- [ ] `IAM-PEP-FLEET-004` — fleet.cluster_sets.read on exact cluster_set as viewer. **Expected:** deny.
- [ ] `IAM-PEP-FLEET-005` — Explicit deny overrides default admin allow for fleet.cluster_sets.read on cluster_set. **Expected:** deny.
- [ ] `IAM-PEP-FLEET-006` — fleet.cluster_sets.manage on exact cluster_set as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-FLEET-007` — fleet.cluster_sets.manage on exact cluster_set as operator. **Expected:** allow.
- [ ] `IAM-PEP-FLEET-008` — fleet.cluster_sets.manage on exact cluster_set as editor. **Expected:** deny.
- [ ] `IAM-PEP-FLEET-009` — fleet.cluster_sets.manage on exact cluster_set as viewer. **Expected:** deny.
- [ ] `IAM-PEP-FLEET-010` — Explicit deny overrides default admin allow for fleet.cluster_sets.manage on cluster_set. **Expected:** deny.
- [ ] `IAM-PEP-FLEET-011` — fleet.rollouts.read on exact rollout as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-FLEET-012` — fleet.rollouts.read on exact rollout as operator. **Expected:** allow.
- [ ] `IAM-PEP-FLEET-013` — fleet.rollouts.read on exact rollout as editor. **Expected:** deny.
- [ ] `IAM-PEP-FLEET-014` — fleet.rollouts.read on exact rollout as viewer. **Expected:** deny.
- [ ] `IAM-PEP-FLEET-015` — Explicit deny overrides default admin allow for fleet.rollouts.read on rollout. **Expected:** deny.
- [ ] `IAM-PEP-FLEET-016` — fleet.rollouts.manage on exact rollout as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-FLEET-017` — fleet.rollouts.manage on exact rollout as operator. **Expected:** allow.
- [ ] `IAM-PEP-FLEET-018` — fleet.rollouts.manage on exact rollout as editor. **Expected:** deny.
- [ ] `IAM-PEP-FLEET-019` — fleet.rollouts.manage on exact rollout as viewer. **Expected:** deny.
- [ ] `IAM-PEP-FLEET-020` — Explicit deny overrides default admin allow for fleet.rollouts.manage on rollout. **Expected:** deny.
- [ ] `IAM-PEP-FLEET-021` — fleet.drift.read on exact drift_event as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-FLEET-022` — fleet.drift.read on exact drift_event as operator. **Expected:** allow.
- [ ] `IAM-PEP-FLEET-023` — fleet.drift.read on exact drift_event as editor. **Expected:** deny.
- [ ] `IAM-PEP-FLEET-024` — fleet.drift.read on exact drift_event as viewer. **Expected:** deny.
- [ ] `IAM-PEP-FLEET-025` — Explicit deny overrides default admin allow for fleet.drift.read on drift_event. **Expected:** deny.
### IAM-PEP-INSTANCE

- [ ] `IAM-PEP-INSTANCE-001` — resource_instances.read on exact resource_instance as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-002` — resource_instances.read on exact resource_instance as operator. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-003` — resource_instances.read on exact resource_instance as editor. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-004` — resource_instances.read on exact resource_instance as viewer. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-005` — Explicit deny overrides default admin allow for resource_instances.read on resource_instance. **Expected:** deny.
- [ ] `IAM-PEP-INSTANCE-006` — resource_instances.create on exact resource_instance as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-007` — resource_instances.create on exact resource_instance as operator. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-008` — resource_instances.create on exact resource_instance as editor. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-009` — resource_instances.create on exact resource_instance as viewer. **Expected:** deny.
- [ ] `IAM-PEP-INSTANCE-010` — Explicit deny overrides default admin allow for resource_instances.create on resource_instance. **Expected:** deny.
- [ ] `IAM-PEP-INSTANCE-011` — resource_instances.update on exact resource_instance as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-012` — resource_instances.update on exact resource_instance as operator. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-013` — resource_instances.update on exact resource_instance as editor. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-014` — resource_instances.update on exact resource_instance as viewer. **Expected:** deny.
- [ ] `IAM-PEP-INSTANCE-015` — Explicit deny overrides default admin allow for resource_instances.update on resource_instance. **Expected:** deny.
- [ ] `IAM-PEP-INSTANCE-016` — resource_instances.rollback on exact resource_instance as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-017` — resource_instances.rollback on exact resource_instance as operator. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-018` — resource_instances.rollback on exact resource_instance as editor. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-019` — resource_instances.rollback on exact resource_instance as viewer. **Expected:** deny.
- [ ] `IAM-PEP-INSTANCE-020` — Explicit deny overrides default admin allow for resource_instances.rollback on resource_instance. **Expected:** deny.
- [ ] `IAM-PEP-INSTANCE-021` — resource_instances.delete on exact resource_instance as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-022` — resource_instances.delete on exact resource_instance as operator. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-023` — resource_instances.delete on exact resource_instance as editor. **Expected:** allow.
- [ ] `IAM-PEP-INSTANCE-024` — resource_instances.delete on exact resource_instance as viewer. **Expected:** deny.
- [ ] `IAM-PEP-INSTANCE-025` — Explicit deny overrides default admin allow for resource_instances.delete on resource_instance. **Expected:** deny.
### IAM-PEP-NOTIFICATION

- [ ] `IAM-PEP-NOTIFICATION-001` — notifications.endpoints.read on exact notification_endpoint as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-NOTIFICATION-002` — notifications.endpoints.read on exact notification_endpoint as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-NOTIFICATION-003` — notifications.endpoints.read on exact notification_endpoint as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-NOTIFICATION-004` — notifications.endpoints.read on exact notification_endpoint as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-NOTIFICATION-005` — notifications.endpoints.manage on exact notification_endpoint as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-NOTIFICATION-006` — notifications.endpoints.manage on exact notification_endpoint as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-NOTIFICATION-007` — notifications.endpoints.manage on exact notification_endpoint as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-NOTIFICATION-008` — notifications.endpoints.manage on exact notification_endpoint as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
### IAM-PEP-ORG

- [ ] `IAM-PEP-ORG-001` — organization.read on exact organization as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-ORG-002` — organization.read on exact organization as operator. **Expected:** allow.
- [ ] `IAM-PEP-ORG-003` — organization.read on exact organization as editor. **Expected:** allow.
- [ ] `IAM-PEP-ORG-004` — organization.read on exact organization as viewer. **Expected:** allow.
- [ ] `IAM-PEP-ORG-005` — Explicit deny overrides default admin allow for organization.read on organization. **Expected:** deny.
- [ ] `IAM-PEP-ORG-006` — organization.settings.write on exact organization as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-ORG-007` — organization.settings.write on exact organization as operator. **Expected:** deny.
- [ ] `IAM-PEP-ORG-008` — organization.settings.write on exact organization as editor. **Expected:** deny.
- [ ] `IAM-PEP-ORG-009` — organization.settings.write on exact organization as viewer. **Expected:** deny.
- [ ] `IAM-PEP-ORG-010` — Explicit deny overrides default admin allow for organization.settings.write on organization. **Expected:** deny.
- [ ] `IAM-PEP-ORG-011` — organization.admin on exact organization as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-ORG-012` — organization.admin on exact organization as operator. **Expected:** deny.
- [ ] `IAM-PEP-ORG-013` — organization.admin on exact organization as editor. **Expected:** deny.
- [ ] `IAM-PEP-ORG-014` — organization.admin on exact organization as viewer. **Expected:** deny.
- [ ] `IAM-PEP-ORG-015` — Explicit deny overrides default admin allow for organization.admin on organization. **Expected:** deny.
- [ ] `IAM-PEP-ORG-016` — iam.self.read on exact organization as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-ORG-017` — iam.self.read on exact organization as operator. **Expected:** deny.
- [ ] `IAM-PEP-ORG-018` — iam.self.read on exact organization as editor. **Expected:** allow.
- [ ] `IAM-PEP-ORG-019` — iam.self.read on exact organization as viewer. **Expected:** allow.
- [ ] `IAM-PEP-ORG-020` — Explicit deny overrides default admin allow for iam.self.read on organization. **Expected:** deny.
- [ ] `IAM-PEP-ORG-021` — iam.read on exact organization as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-ORG-022` — iam.read on exact organization as operator. **Expected:** allow.
- [ ] `IAM-PEP-ORG-023` — iam.read on exact organization as editor. **Expected:** deny.
- [ ] `IAM-PEP-ORG-024` — iam.read on exact organization as viewer. **Expected:** deny.
- [ ] `IAM-PEP-ORG-025` — Explicit deny overrides default admin allow for iam.read on organization. **Expected:** deny.
- [ ] `IAM-PEP-ORG-026` — iam.apply on exact organization as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-ORG-027` — iam.apply on exact organization as operator. **Expected:** deny.
- [ ] `IAM-PEP-ORG-028` — iam.apply on exact organization as editor. **Expected:** deny.
- [ ] `IAM-PEP-ORG-029` — iam.apply on exact organization as viewer. **Expected:** deny.
- [ ] `IAM-PEP-ORG-030` — Explicit deny overrides default admin allow for iam.apply on organization. **Expected:** deny.
- [ ] `IAM-PEP-ORG-031` — catalog.sources.manage on exact organization as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-ORG-032` — catalog.sources.manage on exact organization as operator. **Expected:** allow.
- [ ] `IAM-PEP-ORG-033` — catalog.sources.manage on exact organization as editor. **Expected:** deny.
- [ ] `IAM-PEP-ORG-034` — catalog.sources.manage on exact organization as viewer. **Expected:** deny.
- [ ] `IAM-PEP-ORG-035` — Explicit deny overrides default admin allow for catalog.sources.manage on organization. **Expected:** deny.
- [ ] `IAM-PEP-ORG-036` — catalog.resource_policies.apply on exact organization as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-ORG-037` — catalog.resource_policies.apply on exact organization as operator. **Expected:** allow.
- [ ] `IAM-PEP-ORG-038` — catalog.resource_policies.apply on exact organization as editor. **Expected:** deny.
- [ ] `IAM-PEP-ORG-039` — catalog.resource_policies.apply on exact organization as viewer. **Expected:** deny.
- [ ] `IAM-PEP-ORG-040` — Explicit deny overrides default admin allow for catalog.resource_policies.apply on organization. **Expected:** deny.
- [ ] `IAM-PEP-ORG-041` — templates.sources.manage on exact organization as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-ORG-042` — templates.sources.manage on exact organization as operator. **Expected:** allow.
- [ ] `IAM-PEP-ORG-043` — templates.sources.manage on exact organization as editor. **Expected:** deny.
- [ ] `IAM-PEP-ORG-044` — templates.sources.manage on exact organization as viewer. **Expected:** deny.
- [ ] `IAM-PEP-ORG-045` — Explicit deny overrides default admin allow for templates.sources.manage on organization. **Expected:** deny.
- [ ] `IAM-PEP-ORG-046` — templates.resource_policies.apply on exact organization as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-ORG-047` — templates.resource_policies.apply on exact organization as operator. **Expected:** allow.
- [ ] `IAM-PEP-ORG-048` — templates.resource_policies.apply on exact organization as editor. **Expected:** deny.
- [ ] `IAM-PEP-ORG-049` — templates.resource_policies.apply on exact organization as viewer. **Expected:** deny.
- [ ] `IAM-PEP-ORG-050` — Explicit deny overrides default admin allow for templates.resource_policies.apply on organization. **Expected:** deny.
- [ ] `IAM-PEP-ORG-051` — clusters.register on exact organization as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-ORG-052` — clusters.register on exact organization as operator. **Expected:** allow.
- [ ] `IAM-PEP-ORG-053` — clusters.register on exact organization as editor. **Expected:** deny.
- [ ] `IAM-PEP-ORG-054` — clusters.register on exact organization as viewer. **Expected:** deny.
- [ ] `IAM-PEP-ORG-055` — Explicit deny overrides default admin allow for clusters.register on organization. **Expected:** deny.
- [ ] `IAM-PEP-ORG-056` — cloud_accounts.register on exact organization as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-ORG-057` — cloud_accounts.register on exact organization as operator. **Expected:** allow.
- [ ] `IAM-PEP-ORG-058` — cloud_accounts.register on exact organization as editor. **Expected:** deny.
- [ ] `IAM-PEP-ORG-059` — cloud_accounts.register on exact organization as viewer. **Expected:** deny.
- [ ] `IAM-PEP-ORG-060` — Explicit deny overrides default admin allow for cloud_accounts.register on organization. **Expected:** deny.
- [ ] `IAM-PEP-ORG-061` — extensions.extensions.register on exact organization as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-ORG-062` — extensions.extensions.register on exact organization as operator. **Expected:** allow.
- [ ] `IAM-PEP-ORG-063` — extensions.extensions.register on exact organization as editor. **Expected:** deny.
- [ ] `IAM-PEP-ORG-064` — extensions.extensions.register on exact organization as viewer. **Expected:** deny.
- [ ] `IAM-PEP-ORG-065` — Explicit deny overrides default admin allow for extensions.extensions.register on organization. **Expected:** deny.
- [ ] `IAM-PEP-ORG-066` — approvals.policies.manage on exact organization as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-ORG-067` — approvals.policies.manage on exact organization as operator. **Expected:** allow.
- [ ] `IAM-PEP-ORG-068` — approvals.policies.manage on exact organization as editor. **Expected:** allow.
- [ ] `IAM-PEP-ORG-069` — approvals.policies.manage on exact organization as viewer. **Expected:** deny.
- [ ] `IAM-PEP-ORG-070` — Explicit deny overrides default admin allow for approvals.policies.manage on organization. **Expected:** deny.
- [ ] `IAM-PEP-ORG-071` — organization.members.manage on exact organization as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ORG-072` — organization.members.manage on exact organization as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ORG-073` — organization.members.manage on exact organization as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ORG-074` — organization.members.manage on exact organization as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ORG-075` — organization.teams.manage on exact organization as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ORG-076` — organization.teams.manage on exact organization as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ORG-077` — organization.teams.manage on exact organization as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ORG-078` — organization.teams.manage on exact organization as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ORG-079` — organization.identity.manage on exact organization as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ORG-080` — organization.identity.manage on exact organization as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ORG-081` — organization.identity.manage on exact organization as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ORG-082` — organization.identity.manage on exact organization as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
### IAM-PEP-POLICY

- [ ] `IAM-PEP-POLICY-001` — policies.packs.read default-policy assignment awaits confirmation. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-POLICY-002` — policies.packs.manage default-policy assignment awaits confirmation. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-POLICY-003` — policies.packs.read on exact policy_pack as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-POLICY-004` — policies.packs.read on exact policy_pack as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-POLICY-005` — policies.packs.read on exact policy_pack as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-POLICY-006` — policies.packs.read on exact policy_pack as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-POLICY-007` — policies.packs.manage on exact policy_pack as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-POLICY-008` — policies.packs.manage on exact policy_pack as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-POLICY-009` — policies.packs.manage on exact policy_pack as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-POLICY-010` — policies.packs.manage on exact policy_pack as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
### IAM-PEP-RUN

- [ ] `IAM-PEP-RUN-001` — templates.runs.read on exact scaffold_run as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-RUN-002` — templates.runs.read on exact scaffold_run as operator. **Expected:** allow.
- [ ] `IAM-PEP-RUN-003` — templates.runs.read on exact scaffold_run as editor. **Expected:** allow.
- [ ] `IAM-PEP-RUN-004` — templates.runs.read on exact scaffold_run as viewer. **Expected:** deny.
- [ ] `IAM-PEP-RUN-005` — Explicit deny overrides default admin allow for templates.runs.read on scaffold_run. **Expected:** deny.
- [ ] `IAM-PEP-RUN-006` — templates.runs.cancel on exact scaffold_run as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-RUN-007` — templates.runs.cancel on exact scaffold_run as operator. **Expected:** allow.
- [ ] `IAM-PEP-RUN-008` — templates.runs.cancel on exact scaffold_run as editor. **Expected:** allow.
- [ ] `IAM-PEP-RUN-009` — templates.runs.cancel on exact scaffold_run as viewer. **Expected:** deny.
- [ ] `IAM-PEP-RUN-010` — Explicit deny overrides default admin allow for templates.runs.cancel on scaffold_run. **Expected:** deny.
- [ ] `IAM-PEP-RUN-011` — templates.runs.retry on exact scaffold_run as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-RUN-012` — templates.runs.retry on exact scaffold_run as operator. **Expected:** allow.
- [ ] `IAM-PEP-RUN-013` — templates.runs.retry on exact scaffold_run as editor. **Expected:** allow.
- [ ] `IAM-PEP-RUN-014` — templates.runs.retry on exact scaffold_run as viewer. **Expected:** deny.
- [ ] `IAM-PEP-RUN-015` — Explicit deny overrides default admin allow for templates.runs.retry on scaffold_run. **Expected:** deny.
### IAM-PEP-SECRET

- [ ] `IAM-PEP-SECRET-001` — secret_stores.read on exact secret_store as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-SECRET-002` — secret_stores.read on exact secret_store as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-SECRET-003` — secret_stores.read on exact secret_store as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-SECRET-004` — secret_stores.read on exact secret_store as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-SECRET-005` — secret_stores.manage on exact secret_store as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-SECRET-006` — secret_stores.manage on exact secret_store as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-SECRET-007` — secret_stores.manage on exact secret_store as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-SECRET-008` — secret_stores.manage on exact secret_store as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
### IAM-PEP-TARGET

- [ ] `IAM-PEP-TARGET-001` — resource_instances.create on exact resource_target as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-TARGET-002` — resource_instances.create on exact resource_target as operator. **Expected:** allow.
- [ ] `IAM-PEP-TARGET-003` — resource_instances.create on exact resource_target as editor. **Expected:** allow.
- [ ] `IAM-PEP-TARGET-004` — resource_instances.create on exact resource_target as viewer. **Expected:** deny.
- [ ] `IAM-PEP-TARGET-005` — Explicit deny overrides default admin allow for resource_instances.create on resource_target. **Expected:** deny.
- [ ] `IAM-PEP-TARGET-006` — resource_targets.read on exact resource_target as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-TARGET-007` — resource_targets.read on exact resource_target as operator. **Expected:** allow.
- [ ] `IAM-PEP-TARGET-008` — resource_targets.read on exact resource_target as editor. **Expected:** deny.
- [ ] `IAM-PEP-TARGET-009` — resource_targets.read on exact resource_target as viewer. **Expected:** allow.
- [ ] `IAM-PEP-TARGET-010` — Explicit deny overrides default admin allow for resource_targets.read on resource_target. **Expected:** deny.
- [ ] `IAM-PEP-TARGET-011` — resource_targets.use on exact resource_target as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-TARGET-012` — resource_targets.use on exact resource_target as operator. **Expected:** allow.
- [ ] `IAM-PEP-TARGET-013` — resource_targets.use on exact resource_target as editor. **Expected:** deny.
- [ ] `IAM-PEP-TARGET-014` — resource_targets.use on exact resource_target as viewer. **Expected:** deny.
- [ ] `IAM-PEP-TARGET-015` — Explicit deny overrides default admin allow for resource_targets.use on resource_target. **Expected:** deny.
- [ ] `IAM-PEP-TARGET-016` — resource_targets.manage on exact resource_target as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-TARGET-017` — resource_targets.manage on exact resource_target as operator. **Expected:** allow.
- [ ] `IAM-PEP-TARGET-018` — resource_targets.manage on exact resource_target as editor. **Expected:** deny.
- [ ] `IAM-PEP-TARGET-019` — resource_targets.manage on exact resource_target as viewer. **Expected:** deny.
- [ ] `IAM-PEP-TARGET-020` — Explicit deny overrides default admin allow for resource_targets.manage on resource_target. **Expected:** deny.
### IAM-PEP-TEMPLATE

- [ ] `IAM-PEP-TEMPLATE-001` — templates.templates.read on exact template as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-TEMPLATE-002` — templates.templates.read on exact template as operator. **Expected:** allow.
- [ ] `IAM-PEP-TEMPLATE-003` — templates.templates.read on exact template as editor. **Expected:** allow.
- [ ] `IAM-PEP-TEMPLATE-004` — templates.templates.read on exact template as viewer. **Expected:** allow.
- [ ] `IAM-PEP-TEMPLATE-005` — Explicit deny overrides default admin allow for templates.templates.read on template. **Expected:** deny.
- [ ] `IAM-PEP-TEMPLATE-006` — templates.runs.create on exact template as org-admin. **Expected:** allow.
- [ ] `IAM-PEP-TEMPLATE-007` — templates.runs.create on exact template as operator. **Expected:** allow.
- [ ] `IAM-PEP-TEMPLATE-008` — templates.runs.create on exact template as editor. **Expected:** allow.
- [ ] `IAM-PEP-TEMPLATE-009` — templates.runs.create on exact template as viewer. **Expected:** deny.
- [ ] `IAM-PEP-TEMPLATE-010` — Explicit deny overrides default admin allow for templates.runs.create on template. **Expected:** deny.
### IAM-PEP-VERIFICATION

- [ ] `IAM-PEP-VERIFICATION-001` — verification.suites.read as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-VERIFICATION-002` — verification.suites.read as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-VERIFICATION-003` — verification.suites.read as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-VERIFICATION-004` — verification.suites.read as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-VERIFICATION-005` — verification.suites.manage as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-VERIFICATION-006` — verification.suites.manage as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-VERIFICATION-007` — verification.suites.manage as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-VERIFICATION-008` — verification.suites.manage as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
### IAM-PEP-ZONE

- [ ] `IAM-PEP-ZONE-001` — zones.zones.read default-policy assignment awaits confirmation. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ZONE-002` — zones.zones.manage default-policy assignment awaits confirmation. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ZONE-003` — zones.zones.read on exact tenant_zone as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ZONE-004` — zones.zones.read on exact tenant_zone as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ZONE-005` — zones.zones.read on exact tenant_zone as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ZONE-006` — zones.zones.read on exact tenant_zone as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ZONE-007` — zones.zones.manage on exact tenant_zone as org-admin awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ZONE-008` — zones.zones.manage on exact tenant_zone as operator awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ZONE-009` — zones.zones.manage on exact tenant_zone as editor awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
- [ ] `IAM-PEP-ZONE-010` — zones.zones.manage on exact tenant_zone as viewer awaits W2 default-policy assignment. **Expected:** default_confirmation_pending.
### IAM-PROJ

- [ ] `IAM-PROJ-001` — Stale policy revision cannot resurrect grants or publication. **Expected:** converged.
- [ ] `IAM-PROJ-002` — Stale selector or publication hash aborts and retries projection. **Expected:** converged.
- [ ] `IAM-PROJ-003` — Repeated outbox delivery converges idempotently. **Expected:** converged.
- [ ] `IAM-PROJ-004` — Concurrent apply discovery rebuild uses org fencing and retract-before-grant. **Expected:** converged.
### IAM-PUB

- [ ] `IAM-PUB-001` — Organization-owned item follows organization publication. **Expected:** published.
- [ ] `IAM-PUB-002` — Organization-owned item defaults to unpublished. **Expected:** unpublished.
- [ ] `IAM-PUB-003` — Platform-global item requires platform allow. **Expected:** unpublished.
- [ ] `IAM-PUB-004` — Platform-global item requires organization allow. **Expected:** unpublished.
- [ ] `IAM-PUB-005` — Platform and organization allows publish jointly. **Expected:** published.
- [ ] `IAM-PUB-006` — Platform explicit deny wins over organization allow. **Expected:** unpublished.
- [ ] `IAM-PUB-007` — Organization explicit deny wins over platform allow. **Expected:** unpublished.
- [ ] `IAM-PUB-008` — Identity allow cannot create publication. **Expected:** unpublished.
- [ ] `IAM-PUB-009` — Publication does not grant identity access. **Expected:** published.
- [ ] `IAM-PUB-010` — Identity explicit deny survives publication allow. **Expected:** published.
- [ ] `IAM-PUB-011` — Exact cluster A publication does not include cluster B. **Expected:** unpublished.
- [ ] `IAM-PUB-012` — Multiple publication paths coexist and retract independently. **Expected:** published.
- [ ] `IAM-PUB-013` — Removing a required ownership allow retracts publication. **Expected:** unpublished.
- [ ] `IAM-PUB-014` — Platform-owned ResourcePolicy is read-only to tenant admins. **Expected:** deny.
- [ ] `IAM-PUB-015` — Publication changes audit selector and source generations. **Expected:** converged.
### IAM-QUOTA

- [ ] `IAM-QUOTA-001` — Multi-document bundle and Role expansion quotas are atomic. **Expected:** quota_exceeded.
- [ ] `IAM-QUOTA-002` — Simulation list and BatchCheck fan-out are bounded. **Expected:** quota_exceeded.
- [ ] `IAM-QUOTA-003` — Payload idempotency-key and selector sizes are capped. **Expected:** quota_exceeded.
- [ ] `IAM-QUOTA-004` — Per-org projection backlog and rate limits isolate abuse. **Expected:** quota_exceeded.
### IAM-READ

- [ ] `IAM-READ-001` — Member reads only their own current access. **Expected:** allow.
- [ ] `IAM-READ-002` — Self-read cannot inspect another user. **Expected:** deny.
- [ ] `IAM-READ-003` — Self-read cannot simulate a proposed bundle. **Expected:** deny.
- [ ] `IAM-READ-004` — Security reader inspects full IAM configuration. **Expected:** allow.
- [ ] `IAM-READ-005` — Security inspection does not leak resource existence. **Expected:** non_disclosing_denial.
- [ ] `IAM-READ-006` — Operator default Role includes security-reader inspection. **Expected:** allow.
### IAM-REBUILD

- [ ] `IAM-REBUILD-001` — Empty OpenFGA store rebuild restores exact current projection. **Expected:** verified.
- [ ] `IAM-REBUILD-002` — Per-org rebuild leaves the other organization exactly unchanged. **Expected:** verified.
- [ ] `IAM-REBUILD-003` — Rebuild verification detects every missing or extra managed relation. **Expected:** verified.
- [ ] `IAM-REBUILD-004` — Readiness waits for critical reconciliation. **Expected:** not_ready_until_verified.
### IAM-ROLLOUT

- [ ] `IAM-ROLLOUT-001` — Additive model retains every N relation during N+1 rollout. **Expected:** rolling_verified.
- [ ] `IAM-ROLLOUT-002` — Compatible projection writers deploy before PEP consumers. **Expected:** rolling_verified.
- [ ] `IAM-ROLLOUT-003` — Mixed N/N+1 failure stops rollout before advancement. **Expected:** rollout_stopped.
- [ ] `IAM-ROLLOUT-004` — Exact rebuild and canonical matrix gate model rollout. **Expected:** verified.
- [ ] `IAM-ROLLOUT-005` — Destructive relation removal requires separate reviewed maintenance. **Expected:** reject.
### IAM-SAFETY

- [ ] `IAM-SAFETY-001` — IAM allow does not bypass signature or trust verification. **Expected:** deny.
- [ ] `IAM-SAFETY-002` — Trusted signed content still requires publication. **Expected:** excluded_before_identity.
- [ ] `IAM-SAFETY-003` — Admission denial remains separate from IAM authorization. **Expected:** deny.
### IAM-SEED

- [ ] `IAM-SEED-001` — Fresh baseline excludes legacy schema and API surfaces. **Expected:** pass.
- [ ] `IAM-SEED-002` — Tenant creation seeds every default document independently. **Expected:** pass.
- [ ] `IAM-SEED-003` — Default documents are read-only and deletion-protected. **Expected:** reject.
- [ ] `IAM-SEED-004` — Default definition updates require explicit adoption. **Expected:** no_change.
- [ ] `IAM-SEED-005` — Default cluster grants remain inactive proposals. **Expected:** proposal_only.
### IAM-VERIFICATION

- [ ] `IAM-VERIFICATION-001` — Read target/environment/grant verification inputs. **Expected:** allow.
- [ ] `IAM-VERIFICATION-002` — Manage reviewed target/environment/grant verification. **Expected:** allow.
- [ ] `IAM-VERIFICATION-003` — Read instance verification and promotion state. **Expected:** allow.
- [ ] `IAM-VERIFICATION-004` — Create an approved instance verification run. **Expected:** allow.
- [ ] `IAM-VERIFICATION-005` — Update an approved instance verification or promotion run. **Expected:** allow.
- [ ] `IAM-VERIFICATION-006` — Catalog-item verification admission action and target are rejected. **Expected:** reject.
- [ ] `IAM-VERIFICATION-007` — Custom reader lists admitted verification suite releases. **Expected:** allow.
- [ ] `IAM-VERIFICATION-008` — Custom manager previews and imports an exact verification suite. **Expected:** pending_approval.
- [ ] `IAM-VERIFICATION-009` — Verification-suite object targeting is rejected. **Expected:** reject.
### IAM-WORKFLOW

- [ ] `IAM-WORKFLOW-001` — UI and CLI compose clone bind publish plan approval apply. **Expected:** converged.
- [ ] `IAM-WORKFLOW-002` — Simulation effective access rollback and stale failure states are actionable. **Expected:** verified.

## Parent acceptance traceability

Scenario counts are computed from the canonical JSON. Later W7 items are named evidence
dependencies and remain pending even when related scenario definitions exist.

| Parent bullet | Behavior | Defined scenarios | Later evidence |
|---|---|---:|---|
| `P16-01` | Fresh schema and source/API contain no legacy role, grant, or visibility surfaces | 2 | `W7-SOURCE-LEGACY` |
| `P16-02` | Tenant defaults and two-organization isolation | 9 | — |
| `P16-03` | Delegated ResourcePolicy authoring | 7 | — |
| `P16-04` | Self-read and security-reader inspection privacy | 6 | — |
| `P16-05` | Administrator and binding lifecycle guardrails | 8 | — |
| `P16-06` | Dedicated platform curator versus tenant and break-glass authority | 5 | — |
| `P16-07` | Compiler composition, refs, denies, inheritance, wildcards, quotas, and dependency impact | 95 | — |
| `P16-08` | ResourcePolicy ownership, publication, exact clusters, paths, and retraction | 22 | — |
| `P16-09` | Dynamic typed selectors and source/discovery revisions | 18 | — |
| `P16-10` | Malicious discovery cannot mutate authorization contracts or tenancy | 6 | — |
| `P16-11` | Real OpenFGA canonical model, actions, and publication edges | 5 | `W7-FGA-MODEL` |
| `P16-12` | All domain PEPs, personas, resources, and complete effective-access provenance | 309 | — |
| `P16-13` | Candidate-first publication filtering and bounded BatchCheck list behavior | 11 | — |
| `P16-14` | Concurrent projection/outbox/rebuild convergence and idempotence | 4 | `W7-CONCURRENCY-STRESS` |
| `P16-15` | Organization-scoped cache invalidation and fresh sensitive checks | 3 | `W7-CACHE-REPLICATION` |
| `P16-16` | Broad ClusterAccessGrant profiles cover new CRDs independently of control-plane IAM | 7 | — |
| `P16-17` | Cluster-registration grant proposals require authorized review and confirmation | 5 | — |
| `P16-18` | Post-GA additive N/N+1 model rollout and separate destructive maintenance | 5 | `W7-MODEL-ROLLOUT` |
| `P16-19` | Optional per-organization four-eyes approval behavior | 7 | — |
| `P16-20` | Quota, payload, fan-out, rate-limit, and backlog bounds | 7 | — |
| `P16-21` | Empty-store and per-organization exact rebuild and verification | 5 | `W7-RECOVERY-EXACT` |
| `P16-22` | Product and Access-design sign-off | 0 | `W7-DESIGN-SIGNOFF` |
| `P16-23` | UI and CLI end-to-end IAM workflows | 2 | `W7-UI-CLI-E2E` |
| `P16-24` | Representative SaaS load evidence | 0 | `W7-LOAD-SAAS` |
| `P16-25` | No Git-managed bundle implementation in v1 | 1 | `W7-SOURCE-NO-GIT` |

## Offline validation

Run from `scripts/e2e/stack`:

```sh
go test ./suite -run '^TestIAMAcceptance' -count=1
```

A passing command proves schema, semantics, coverage, and checklist parity only. It does not
accept pending default grants or execute any scenario against infrastructure.
