# Kruise Sandbox Orchestrator

Kruise Sandbox Orchestrator is a production-ready Kubernetes Operator built to seamlessly integrate OpenKruise's advanced workload capabilities with secure, isolated sandboxed environments. 

It abstracts away the complexity of provisioning OpenKruise `CloneSet`s, persistent volumes, NetworkPolicies, RBAC, and observability (Prometheus/Grafana) into a single, declarative `Sandbox` Custom Resource (CR).

## 🚀 Features

* **OpenKruise Native**: Uses `CloneSet` as the underlying workload API for advanced deployment features (e.g., in-place updates, maxSurge, maxUnavailable).
* **Automated Telemetry**: Automatically provisions OpenKruise `SidecarSet`s to inject logging and telemetry sidecars without cluttering pod specs.
* **Storage Orchestration**: Dynamically provisions and manages PersistentVolumeClaims (PVCs) for sandbox workloads automatically when `volumeMounts` are specified.
* **Hardened Security**:
  * Enforces Restricted Pod Security Standards out-of-the-box.
  * Auto-generates least-privilege `ServiceAccount` and `RoleBinding`s for each sandbox.
  * Auto-generates a default-deny `NetworkPolicy`, explicitly allowing only API Server egress unless overridden.
* **Observability Built-in**: Auto-generates `ServiceMonitor` and `PrometheusRule` configurations for alerting (e.g., Sandbox crashing, high CPU, TTL expiring).
* **Advanced Scheduling**: Supports `RuntimeClass` configurations (e.g., `kata`, `gvisor`) and intelligently places workloads based on node capacity and pod density.
* **Ephemeral Sandboxes**: Native TTL support (`spec.ttl`) to automatically garbage-collect temporary dev/test sandboxes after a specific duration.

## 🏗️ Architecture

The orchestrator follows the Controller-Runtime pattern. It watches for `Sandbox` CRDs and orchestrates several sub-managers:

1. **CloneSet Manager**: Maps the sandbox spec to an OpenKruise `CloneSet`.
2. **Storage Manager**: Idempotently creates and manages PVCs.
3. **Security Manager**: Manages NetworkPolicies, ServiceAccounts, Roles, and Pod Security Standards.
4. **Observability Manager**: Generates Prometheus telemetry rules and alerts.

## 📋 Prerequisites

Before you begin, ensure you have the following installed:

* Go 1.23+ (or 1.26+)
* Docker Desktop (or equivalent)
* `kubectl`, `kind`, and `helm`

## 🛠️ Quick Start (Local Development)

### 1. Create a Local Cluster
```bash
kind create cluster --name sandbox-dev
```

### 2. Install OpenKruise
OpenKruise provides the `CloneSet` and `SidecarSet` APIs we rely on.
```bash
helm repo add openkruise https://openkruise.github.io/charts/
helm repo update
helm install kruise openkruise/kruise \
  -n kruise-system \
  --create-namespace \
  --wait \
  --timeout 10m
```

### 3. Install the Sandbox CRD
```bash
kubectl apply -f config/crd/bases/sandbox.io_sandboxes.yaml
```

### 4. Run the Operator Locally
In a terminal, start the operator (it runs out-of-cluster but connects via your kubeconfig):
```bash
go build -o bin/manager.exe ./cmd/manager
./bin/manager.exe --leader-elect=false
```

### 5. Create a Sandbox
In another terminal, apply an example sandbox:
```bash
kubectl apply -f examples/python-sandbox.yaml
```

Watch the status:
```bash
kubectl get sandbox -w
```

Check the generated resources:
```bash
kubectl get cloneset
kubectl get networkpolicy
kubectl get sidecarset
kubectl get pvc
```

## 📄 Example Sandbox Spec

```yaml
apiVersion: sandbox.io/v1alpha1
kind: Sandbox
metadata:
  name: python-data-science
  namespace: default
spec:
  image: python:3.12-slim
  command: ["sleep", "infinity"] # Keep it running!
  cpu: "1000m"
  memory: "2Gi"
  ttl: "2h"
  env:
  - name: PYTHON_UNBUFFERED
    value: "1"
  volumeMounts:
  - name: workspace
    mountPath: /workspace
  volumes:
  - name: workspace
    emptyDir:
      sizeLimit: 10Gi
```

## 🧪 Testing

The project includes extensive tests spanning from standard unit tests to `envtest` integration tests.

```bash
# Run unit tests
go test ./api/... ./internal/... -v

# Run integration tests (requires envtest)
go install sigs.k8s.io/controller-runtime/tools/setup-envtest@latest
setup-envtest use 1.29.0 --bin-path ./bin
export KUBEBUILDER_ASSETS=$(pwd)/bin
go test ./test/integration/... -v
```

## 🧹 Cleanup

To tear down the local development environment:
```bash
kind delete cluster --name sandbox-dev
```

## 📜 License

Copyright 2024. Licensed under the Apache License, Version 2.0.