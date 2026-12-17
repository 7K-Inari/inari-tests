.PHONY: test-static

test-static:
	npm ci --include=dev --ignore-scripts --no-audit --no-fund
	npm run test:helpers
	npm run lint
	npx playwright test --config playwright.config.ci.ts --list
