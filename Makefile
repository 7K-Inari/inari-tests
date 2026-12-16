BUNDLE_DIR ?= $(abspath ../7K-Inari-inari-release-bundle)
BUNDLE_REF ?= $(shell git -C $(BUNDLE_DIR) rev-parse HEAD)
CHANNEL ?= rc
export BUNDLE_DIR

.PHONY: test test-release-helpers preflight release-doctor

test: test-release-helpers

test-release-helpers:
	./release-tests/publish-chart_test.sh
	./release-tests/release-doctor_test.sh
	./release-tests/preflight_test.sh
	./release-tests/release-workflow_test.sh

preflight: test-release-helpers
	./scripts/preflight.sh --bundle-dir "$(BUNDLE_DIR)" --bundle-ref "$(BUNDLE_REF)" --channel "$(CHANNEL)"

release-doctor:
	./scripts/release-doctor.sh $(ARGS)
