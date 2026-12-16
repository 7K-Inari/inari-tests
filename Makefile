BUNDLE_DIR ?= $(abspath ../7K-Inari-inari-release-bundle)
export BUNDLE_DIR

.PHONY: test test-release-helpers release-doctor

test: test-release-helpers

test-release-helpers:
	./release-tests/publish-chart_test.sh
	./release-tests/release-doctor_test.sh

release-doctor:
	./scripts/release-doctor.sh $(ARGS)
