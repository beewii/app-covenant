SHELL := /bin/bash
GOCACHE ?= $(CURDIR)/.tmp/go-build
GO := env GOCACHE=$(GOCACHE) go
VENV := .tmp/validators

.PHONY: setup validate fmt-check vet test build verify
setup: $(VENV)/.installed
$(VENV)/.installed: scripts/requirements.txt
	python3 -m venv $(VENV)
	$(VENV)/bin/pip install -r scripts/requirements.txt
	touch $@
validate: setup
	$(VENV)/bin/python scripts/validate.py
fmt-check:
	@test -z "$$(gofmt -l cmd internal)" || { gofmt -l cmd internal; exit 1; }
vet:
	$(GO) vet ./...
test:
	$(GO) test -race ./...
build:
	mkdir -p bin
	$(GO) build -trimpath -o bin/provisioning-conformance ./cmd/provisioning-conformance
verify: validate fmt-check vet test build
