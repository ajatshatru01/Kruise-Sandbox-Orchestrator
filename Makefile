# Build the manager binary.
BINARY ?= manager
IMG ?= sandbox-orchestrator:latest
ENVTEST_K8S_VERSION ?= 1.29.0

# Get the currently used golang install path (in GOPATH/bin, unless GOBIN is set)
ifeq (,$(shell go env GOBIN))
GOBIN=$(shell go env GOPATH)/bin
else
GOBIN=$(shell go env GOBIN)
endif

SHELL = /usr/bin/env bash -o pipefail
.SHELLFLAGS = -ec

.PHONY: all
all: build

##@ General

.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

.PHONY: fmt
fmt: ## Run go fmt against code.
	go fmt ./...

.PHONY: vet
vet: ## Run go vet against code.
	go vet ./...

.PHONY: test
test: fmt vet envtest ## Run tests.
	KUBEBUILDER_ASSETS="$(shell $(ENVTEST) use $(ENVTEST_K8S_VERSION) --bin-path $(LOCALBIN) -p path)" \
		go test ./... -coverprofile cover.out

.PHONY: test-unit
test-unit: fmt vet ## Run unit tests only (no envtest needed).
	go test ./internal/... ./api/... -coverprofile cover.out

.PHONY: lint
lint: golangci-lint ## Run linter.
	$(GOLANGCI_LINT) run ./...

##@ Build

.PHONY: build
build: fmt vet ## Build manager binary.
	go build -o bin/$(BINARY) ./cmd/manager

.PHONY: run
run: fmt vet ## Run manager locally against the currently configured cluster.
	go run ./cmd/manager \
		--metrics-bind-address :8080 \
		--health-probe-bind-address :8081 \
		--leader-elect=false

.PHONY: docker-build
docker-build: ## Build docker image.
	docker build -t $(IMG) .

.PHONY: docker-push
docker-push: ## Push docker image.
	docker push $(IMG)

##@ Deployment

.PHONY: install
install: ## Install CRDs into the cluster.
	kubectl apply -f config/crd/bases/

.PHONY: uninstall
uninstall: ## Remove CRDs from the cluster.
	kubectl delete --ignore-not-found -f config/crd/bases/

.PHONY: deploy
deploy: ## Deploy the operator to the cluster.
	kubectl apply -k config/default

.PHONY: undeploy
undeploy: ## Undeploy the operator from the cluster.
	kubectl delete --ignore-not-found -k config/default

##@ Code Generation

.PHONY: generate
generate: controller-gen ## Re-generate DeepCopy methods and CRD manifests.
	$(CONTROLLER_GEN) object:headerFile="hack/boilerplate.go.txt" paths="./..."
	$(CONTROLLER_GEN) crd paths="./..." output:crd:artifacts:config=config/crd/bases
	$(CONTROLLER_GEN) rbac:roleName=sandbox-manager-role paths="./..." output:rbac:artifacts:config=config/rbac
	$(CONTROLLER_GEN) webhook paths="./..." output:webhook:artifacts:config=config/webhook

##@ Build Dependencies

LOCALBIN ?= $(shell pwd)/bin
$(LOCALBIN):
	mkdir -p $(LOCALBIN)

CONTROLLER_GEN ?= $(LOCALBIN)/controller-gen
ENVTEST ?= $(LOCALBIN)/setup-envtest
GOLANGCI_LINT ?= $(LOCALBIN)/golangci-lint

.PHONY: controller-gen
controller-gen: $(CONTROLLER_GEN) ## Download controller-gen if needed.
$(CONTROLLER_GEN): $(LOCALBIN)
	GOBIN=$(LOCALBIN) go install sigs.k8s.io/controller-tools/cmd/controller-gen@latest

.PHONY: envtest
envtest: $(ENVTEST) ## Download envtest if needed.
$(ENVTEST): $(LOCALBIN)
	GOBIN=$(LOCALBIN) go install sigs.k8s.io/controller-runtime/tools/setup-envtest@latest

.PHONY: golangci-lint
golangci-lint: $(GOLANGCI_LINT) ## Download golangci-lint if needed.
$(GOLANGCI_LINT): $(LOCALBIN)
	GOBIN=$(LOCALBIN) go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

.PHONY: clean
clean: ## Remove build artifacts.
	rm -rf bin/ cover.out
