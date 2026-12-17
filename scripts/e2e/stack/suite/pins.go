package suite

// Hub prerequisite pins must equal the targetRevisions of the corresponding
// gitops Applications. TestGitOpsPinParity guards both install paths without
// retaining the retired kind provisioner.
const (
	certManagerChartVersion = "v1.21.3"
	externalDNSChartVersion = "1.23.0"
	externalDNSAppVersion   = "v0.24.0"
	esoChartVersion         = "2.14.0"
	crossplaneChartVersion  = "2.4.3"
	kroChartVersion         = "0.9.4"
	providerKeycloakVersion = "v3.2.3"
	providerKeycloakPackage = "xpkg.crossplane.io/crossplane-contrib/provider-keycloak"

	functionGoTemplatingVersion = "v0.13.2"
	functionGoTemplatingPackage = "xpkg.crossplane.io/crossplane-contrib/function-go-templating"
)
