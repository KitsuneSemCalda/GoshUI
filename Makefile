# Tasks of GoshUI. The tools come from mise (mise.toml): run "mise install"
# once. Use "make RUN= <target>" to take them from PATH instead.
RUN ?= mise exec --

.DEFAULT_GOAL := help
.PHONY: help test test-integration e2e-install test-e2e example-css example test-examples test-all docs-screenshots

help: ## List the targets
	@grep -E '^[a-z0-9-]+:.*## ' $(MAKEFILE_LIST) | sed 's/:.*## /\t/' | expand -t 20

test: ## Unit tests
	$(RUN) go test -race ./...

test-integration: ## Integration tests: HTTP and CSS build
	cd test && $(RUN) go test -race -count=1 ./integration/...

e2e-install: ## Download the Playwright driver and Chromium
	cd test && $(RUN) go run github.com/mxschmitt/playwright-go/cmd/playwright install chromium

test-e2e: ## End-to-end tests; GOSHUI_BROWSER picks the browser
	cd test && $(RUN) go test -count=1 -tags e2e ./e2e/...

example-css: ## Build the stylesheet of the example application
	cd examples && $(RUN) tailwindcss -i app.css -o static/app.css --minify

example: example-css ## Run the example application on http://127.0.0.1:8080
	cd examples && $(RUN) go run .

test-examples: ## Tests of the example application
	cd examples && $(RUN) go test -race ./...

test-all: test test-integration test-e2e test-examples ## Unit, integration, end-to-end and example tests

docs-screenshots: ## Retake the pictures of docs/
	cd test && $(RUN) go run ./screenshots
