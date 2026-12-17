BUNDLE_DIR ?= $(abspath ../7K-Inari-inari-release-bundle)
BUNDLE_REF ?= $(shell git -C $(BUNDLE_DIR) rev-parse HEAD)
CHANNEL ?= rc
export BUNDLE_DIR

.PHONY: test test-release-helpers test-charts test-split-parity preflight release-doctor

test: test-release-helpers test-charts test-split-parity

test-release-helpers:
	./release-tests/publish-chart_test.sh
	./release-tests/release-doctor_test.sh
	./release-tests/preflight_test.sh
	./release-tests/release-workflow_test.sh
	./release-tests/chart-sync-bump_test.sh
	./release-tests/resolve-edge-version_test.sh
	./release-tests/release-please-prerelease_test.sh
	./release-tests/bootstrap-smoke_test.sh
	node --test release-tests/release-resolve.test.mjs
	./release-tests/targeted-contract_test.sh
	./release-tests/debug-contract_test.sh
	node --test release-tests/debug-component.test.mjs
	./release-tests/chart-runner_test.sh
	./release-tests/verify-contract_test.sh

test-charts:
	./scripts/run-chart-tests.sh --bundle-dir "$(BUNDLE_DIR)" --test-dir "$(CURDIR)/chart-tests"

test-split-parity:
	./release-tests/split-parity_test.sh

preflight: test-release-helpers
	./scripts/preflight.sh --bundle-dir "$(BUNDLE_DIR)" --bundle-ref "$(BUNDLE_REF)" --channel "$(CHANNEL)"

release-doctor:
	./scripts/release-doctor.sh $(ARGS)
