//go:build e2e

package suite

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func TestGitOpsPinParity(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	bundleDir := os.Getenv("BUNDLE_DIR")
	if bundleDir == "" {
		bundleDir = filepath.Join(filepath.Dir(file), "..", "..", "..", "..", "..", "7K-Inari-inari-release-bundle")
	}
	opsDir := filepath.Join(bundleDir, "gitops", "operators")
	for _, tc := range []struct {
		name string
		file string
		want []string
	}{
		{"cert-manager", "cert-manager.yaml", []string{certManagerChartVersion}},
		{"external-dns", "external-dns.yaml", []string{externalDNSChartVersion, externalDNSAppVersion}},
		{"external-secrets", "eso.yaml", []string{esoChartVersion}},
		{"crossplane", "crossplane.yaml", []string{crossplaneChartVersion}},
		{"kro", "kro.yaml", []string{kroChartVersion}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := targetRevisions(t, filepath.Join(opsDir, tc.file))
			if len(got) != len(tc.want) {
				t.Fatalf("%s: got targetRevisions %v, want %v", tc.file, got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("%s: targetRevision[%d] = %q, want %q (pin constant in pins.go)", tc.file, i, got[i], tc.want[i])
				}
			}
		})
	}
	t.Run("provider-keycloak", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join(opsDir, "crossplane-provider-keycloak", "provider.yaml"))
		if err != nil {
			t.Fatalf("reading provider.yaml: %v", err)
		}
		want := "package: " + providerKeycloakPackage + ":" + providerKeycloakVersion
		if !strings.Contains(string(raw), want) {
			t.Fatalf("provider.yaml missing %q", want)
		}
	})
	t.Run("function-go-templating", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join(opsDir, "crossplane-provider-keycloak", "function.yaml"))
		if err != nil {
			t.Fatalf("reading function.yaml: %v", err)
		}
		want := "package: " + functionGoTemplatingPackage + ":" + functionGoTemplatingVersion
		if !strings.Contains(string(raw), want) {
			t.Fatalf("function.yaml missing %q", want)
		}
	})
}

func targetRevisions(t *testing.T, path string) []string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	re := regexp.MustCompile(`targetRevision:\s*([^\s"']+)`)
	var out []string
	for _, m := range re.FindAllStringSubmatch(string(raw), -1) {
		out = append(out, m[1])
	}
	return out
}
