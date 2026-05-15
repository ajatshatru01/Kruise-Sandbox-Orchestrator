# Installation Guide - Kruise Sandbox Orchestrator

This guide provides comprehensive installation instructions for the Kruise Sandbox Orchestrator operator.

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Installation Methods](#installation-methods)
3. [Verification](#verification)
4. [Uninstallation](#uninstallation)
5. [Troubleshooting](#troubleshooting)

## Prerequisites

Before installing, ensure you have:

### Required Tools

- **kubectl** (v1.24+) - Kubernetes CLI
- **Helm 3** (v3.10+) - Package manager for Kubernetes
- **Kubernetes Cluster** (v1.24+) with admin access

### Required Kubernetes Components

- **OpenKruise 1.4+** - Must be installed before this operator
- **kubebuilder** (optional) - Only needed for development

### System Requirements

- Minimum 2 CPU cores, 2GB RAM for cluster
- Minimum 500m CPU, 256Mi RAM for operator pod
- Write access to create namespaces and custom resources

## Installation Methods

### Method 1: Using Helm (Recommended)

This method installs OpenKruise as a dependency and then deploys the Sandbox Orchestrator.

#### Step 1: Add Helm Repositories

```bash
# Add OpenKruise chart repository
helm repo add openkruise https://openkruise.io/charts
helm repo update

# Add Sandbox Orchestrator chart repository (when published)
helm repo add sandbox-orchestrator https://openkruise.io/charts/sandbox-orchestrator
helm repo update
```

#### Step 2: Install OpenKruise (if not already installed)

```bash
# Create namespace for OpenKruise
kubectl create namespace openkruise-system

# Install OpenKruise
helm install openkruise openkruise/openkruise \
  -n openkruise-system \
  --wait \
  --timeout 10m

# Verify OpenKruise is running
kubectl get deployment -n openkruise-system
kubectl get crd | grep kruise.io
```

**Expected Output:**
```
NAME                                  READY   UP-TO-DATE   AVAILABLE
openkruise-controller-manager         1/1     1            1

NAME                               CREATED AT
clonesets.apps.kruise.io           2026-05-15T10:00:00Z
sidecarsets.apps.kruise.io         2026-05-15T10:00:00Z
broadcastjobs.apps.kruise.io       2026-05-15T10:00:00Z
```

#### Step 3: Install Kruise Sandbox Orchestrator

```bash
# Create namespace for Sandbox Orchestrator
kubectl create namespace kruise-sandbox-system

# Install the operator
helm install kruise-sandbox-orchestrator \
  sandbox-orchestrator/kruise-sandbox-orchestrator \
  -n kruise-sandbox-system \
  --wait \
  --timeout 10m
```

**Optional: Customize installation**

```bash
# Install with custom values
helm install kruise-sandbox-orchestrator \
  sandbox-orchestrator/kruise-sandbox-orchestrator \
  -n kruise-sandbox-system \
  --values custom-values.yaml \
  --wait

# Or use --set for individual values
helm install kruise-sandbox-orchestrator \
  sandbox-orchestrator/kruise-sandbox-orchestrator \
  -n kruise-sandbox-system \
  --set image.tag=v0.2.0 \
  --set resources.requests.memory=512Mi \
  --wait
```

### Method 2: Using Kustomize (For GitOps)

For GitOps workflows, use Kustomize to manage deployments.

#### Step 1: Clone the repository

```bash
git clone https://github.com/openkruise/sandbox-orchestrator.git
cd sandbox-orchestrator
```

#### Step 2: Install OpenKruise

```bash
# Using the provided Kustomize configuration
kubectl apply -k config/manager

# Wait for OpenKruise to be ready
kubectl wait --for=condition=ready pod \
  -l app=openkruise-controller-manager \
  -n openkruise-system \
  --timeout=300s
```

#### Step 3: Install Sandbox Orchestrator

```bash
# Apply Kustomize configuration
kubectl apply -k config/default

# Wait for operator to be ready
kubectl wait --for=condition=ready pod \
  -l app=kruise-sandbox-orchestrator \
  -n kruise-sandbox-system \
  --timeout=300s
```

### Method 3: Manual Installation (Development/Testing)

For development or testing without Helm/Kustomize:

#### Step 1: Build operator image (optional)

```bash
# Build Docker image
docker build -t sandbox-orchestrator:latest .

# Push to registry (if using remote registry)
docker push <registry>/sandbox-orchestrator:latest
```

#### Step 2: Apply manifests manually

```bash
# Create namespaces
kubectl create namespace openkruise-system
kubectl create namespace kruise-sandbox-system

# Apply OpenKruise CRDs
kubectl apply -f config/crd/bases/apps.kruise.io_*.yaml

# Apply RBAC
kubectl apply -f config/rbac/role.yaml
kubectl apply -f config/rbac/rolebinding.yaml

# Apply Sandbox CRD
kubectl apply -f config/crd/bases/sandbox.io_*.yaml

# Apply deployment
kubectl apply -f config/manager/manager.yaml
```

## Verification

After installation, verify all components are running:

### Check Operator Deployment

```bash
# List operator pods
kubectl get pods -n kruise-sandbox-system
kubectl get deployment -n kruise-sandbox-system

# Expected output: Deployment should have 1 ready replica
NAME                                    READY   UP-TO-DATE   AVAILABLE
kruise-sandbox-orchestrator             1/1     1            1
```

### Check Custom Resource Definitions

```bash
# Verify all required CRDs are installed
kubectl get crd | grep -E "(sandbox.io|kruise.io)"

# Expected output:
# broadcastjobs.apps.kruise.io
# clonesets.apps.kruise.io
# sidecarsets.apps.kruise.io
# sandboxes.sandbox.io
```

### Check Services

```bash
# List services
kubectl get svc -n kruise-sandbox-system

# Expected services: webhook, metrics, health
```

### Create a Test Sandbox

```bash
# Apply test sandbox
kubectl apply -f - <<EOF
apiVersion: sandbox.io/v1alpha1
kind: Sandbox
metadata:
  name: test-sandbox
  namespace: default
spec:
  image: busybox:1.36
  cpu: 100m
  memory: 128Mi
  ttl: 3600
EOF

# Monitor sandbox status
kubectl get sandbox test-sandbox -w
kubectl describe sandbox test-sandbox

# Check the underlying CloneSet
kubectl get cloneset -A

# View logs
kubectl logs -n default deployment/test-sandbox-cs -f
```

### Check Metrics

```bash
# Port-forward to metrics service
kubectl port-forward -n kruise-sandbox-system \
  svc/kruise-sandbox-orchestrator 8080:8080

# In another terminal, fetch metrics
curl http://localhost:8080/metrics

# Expected metrics:
# sandbox_operations_total{operation="create"} ...
# sandbox_status_gauge{status="running"} ...
```

## Upgrade

To upgrade the operator to a new version:

### Using Helm

```bash
# Update Helm repositories
helm repo update

# Upgrade the release
helm upgrade kruise-sandbox-orchestrator \
  sandbox-orchestrator/kruise-sandbox-orchestrator \
  -n kruise-sandbox-system \
  --wait

# Verify upgrade
kubectl rollout status deployment/kruise-sandbox-orchestrator \
  -n kruise-sandbox-system
```

### Check Upgrade Status

```bash
# View release history
helm history kruise-sandbox-orchestrator -n kruise-sandbox-system

# Rollback if needed
helm rollback kruise-sandbox-orchestrator -n kruise-sandbox-system
```

## Uninstallation

To remove the Kruise Sandbox Orchestrator:

### Using Helm

```bash
# Uninstall the release
helm uninstall kruise-sandbox-orchestrator \
  -n kruise-sandbox-system

# Delete CRDs (if desired)
kubectl delete crd sandboxes.sandbox.io

# Delete namespace (optional)
kubectl delete namespace kruise-sandbox-system
```

### Manual Cleanup

```bash
# Delete deployments
kubectl delete deployment -n kruise-sandbox-system --all

# Delete RBAC
kubectl delete sa -n kruise-sandbox-system --all
kubectl delete role -n kruise-sandbox-system --all
kubectl delete rolebinding -n kruise-sandbox-system --all

# Delete CRDs
kubectl delete crd sandboxes.sandbox.io

# Delete namespace
kubectl delete namespace kruise-sandbox-system
```

## Troubleshooting

### Operator pod not starting

**Symptoms:** Pod stuck in Pending, CrashLoopBackOff, or other error states

**Diagnosis:**
```bash
# Check pod status
kubectl get pods -n kruise-sandbox-system
kubectl describe pod -n kruise-sandbox-system <pod-name>
kubectl logs -n kruise-sandbox-system <pod-name>
```

**Solutions:**
1. Verify resource availability on nodes
2. Check RBAC permissions: `kubectl auth can-i --list -n kruise-sandbox-system`
3. Ensure all CRDs are installed: `kubectl get crd | grep sandbox`
4. Check for sufficient disk space and memory

### OpenKruise not installed

**Symptoms:** CloneSet creation fails, "CloneSet is not registered" errors

**Diagnosis:**
```bash
kubectl get deployment -n openkruise-system
kubectl get crd | grep kruise.io
```

**Solution:** Install OpenKruise before Sandbox Orchestrator
```bash
helm install openkruise openkruise/openkruise -n openkruise-system --create-namespace
```

### Webhook validation failures

**Symptoms:** Sandbox creation fails with webhook error

**Diagnosis:**
```bash
kubectl get validatingwebhookconfigurations
kubectl get pods -n kruise-sandbox-system -l app=kruise-sandbox-orchestrator
kubectl logs -n kruise-sandbox-system -l app=kruise-sandbox-orchestrator | grep webhook
```

**Solutions:**
1. Check webhook certificate is valid
2. Ensure webhook service is accessible: `kubectl get svc -n kruise-sandbox-system`
3. Verify webhook rules in validatingwebhookconfigurations

### Sandbox status not updating

**Symptoms:** Sandbox shows Pending status indefinitely

**Diagnosis:**
```bash
kubectl describe sandbox <name>
kubectl get events -n <namespace> --sort-by=.metadata.creationTimestamp
kubectl logs -n kruise-sandbox-system -l app=kruise-sandbox-orchestrator
```

**Solutions:**
1. Verify CloneSet is created: `kubectl get cloneset`
2. Check CloneSet status: `kubectl describe cloneset <name>`
3. Review operator logs for errors
4. Ensure sufficient cluster resources

### Image pull errors

**Symptoms:** Sandbox pod shows ImagePullBackOff

**Diagnosis:**
```bash
kubectl describe pod <pod-name>
kubectl get events -n <namespace>
```

**Solutions:**
1. Verify image name is correct
2. Add imagePullSecret if using private registry
3. Check container runtime can reach registry

## Advanced Configuration

For advanced deployment scenarios, see [Configuration Guide](charts/kruise-sandbox-orchestrator/README.md#advanced-configuration).

## Getting Help

- **Documentation:** See [README.md](README.md)
- **Helm Values:** See [values.yaml](charts/kruise-sandbox-orchestrator/values.yaml)
- **Issues:** https://github.com/openkruise/sandbox-orchestrator/issues
- **Discussions:** https://github.com/openkruise/sandbox-orchestrator/discussions

## Next Steps

After successful installation:

1. Read the [README.md](README.md) for operator overview
2. Review Helm chart configuration in [values.yaml](charts/kruise-sandbox-orchestrator/values.yaml)
3. Explore example Sandbox resources in [config/samples](config/samples)
4. Set up monitoring with Prometheus
5. Create custom Sandbox configurations for your workloads
