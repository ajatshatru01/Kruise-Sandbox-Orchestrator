# Kruise Sandbox Orchestrator

A Kubernetes operator for managing isolated sandbox environments using [OpenKruise](https://openkruise.io/).

## Overview

The Kruise Sandbox Orchestrator provides:
- **Sandbox Resource** - A custom resource definition (CRD) for declaring isolated sandbox environments
- **CloneSet Integration** - Leverages OpenKruise CloneSet for efficient pod replication and in-place updates
- **SidecarSet Support** - Optional sidecar injection for monitoring and security
- **Resource Management** - Automatic lifecycle management with TTL-based expiration
- **Metrics** - Prometheus integration for monitoring sandbox workloads

## Prerequisites

1. **Kubernetes 1.24+**
2. **OpenKruise 1.4+** - Must be installed before deploying this operator
   - Install OpenKruise: [https://openkruise.io/docs/getting-started/](https://openkruise.io/docs/getting-started/)

## Installation

### 1. Install OpenKruise (if not already installed)

```bash
helm repo add openkruise https://openkruise.io/charts
helm repo update
helm install openkruise openkruise/openkruise -n openkruise-system --create-namespace
```

### 2. Install Kruise Sandbox Orchestrator

```bash
helm repo add sandbox-orchestrator https://openkruise.io/charts/sandbox-orchestrator
helm repo update
helm install kruise-sandbox-orchestrator sandbox-orchestrator/kruise-sandbox-orchestrator \
  -n kruise-sandbox-system \
  --create-namespace
```

### 3. Verify Installation

```bash
# Check operator deployment
kubectl get deployment -n kruise-sandbox-system

# Verify CRDs are installed
kubectl get crd | grep sandbox
kubectl get crd | grep kruise.io

# Check OpenKruise is running
kubectl get deployment -n openkruise-system
```

## Quick Start

Create a sandbox environment:

```yaml
apiVersion: sandbox.io/v1alpha1
kind: Sandbox
metadata:
  name: my-sandbox
  namespace: default
spec:
  image: ubuntu:22.04
  cpu: 500m
  memory: 512Mi
  ttl: 3600  # 1 hour
  env:
    - name: DEBUG
      value: "true"
  labels:
    team: platform
  annotations:
    description: "Development sandbox for testing"
```

Apply and monitor:

```bash
kubectl apply -f sandbox.yaml
kubectl get sandbox my-sandbox
kubectl logs -n default deployment/my-sandbox-cs -f
```

## Configuration

### Image Configuration

Specify the container image for sandboxes:

```yaml
image:
  repository: sandbox-orchestrator
  pullPolicy: IfNotPresent
  tag: "latest"
```

### Resource Limits

Set resource requests and limits for the operator:

```yaml
resources:
  limits:
    cpu: 500m
    memory: 512Mi
  requests:
    cpu: 250m
    memory: 256Mi
```

### Webhook Configuration

Validation webhooks protect against invalid Sandbox configurations:

```yaml
webhook:
  enabled: true
  port: 9443
```

### Metrics Configuration

Prometheus metrics are available at `:8080/metrics`:

```yaml
metrics:
  enabled: true
  port: 8080
  interval: 30s

prometheus:
  enabled: true
  operator:
    enabled: true  # Creates ServiceMonitor for Prometheus Operator
```

### Security Context

The operator runs with restricted security context by default:

```yaml
podSecurityContext:
  runAsNonRoot: true

securityContext:
  allowPrivilegeEscalation: false
  readOnlyRootFilesystem: true
  runAsNonRoot: true
```

## Values Reference

See [values.yaml](values.yaml) for complete configuration options.

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `replicaCount` | int | `1` | Number of operator replicas |
| `image.repository` | string | `sandbox-orchestrator` | Container image repository |
| `image.tag` | string | `Chart.appVersion` | Container image tag |
| `image.pullPolicy` | string | `IfNotPresent` | Image pull policy |
| `webhook.enabled` | bool | `true` | Enable validation webhooks |
| `webhook.port` | int | `9443` | Webhook port |
| `metrics.enabled` | bool | `true` | Enable metrics collection |
| `metrics.port` | int | `8080` | Metrics port |
| `prometheus.enabled` | bool | `true` | Create Prometheus ServiceMonitor |
| `resources.requests.cpu` | string | `250m` | Operator CPU request |
| `resources.requests.memory` | string | `256Mi` | Operator memory request |
| `resources.limits.cpu` | string | `500m` | Operator CPU limit |
| `resources.limits.memory` | string | `512Mi` | Operator memory limit |

## Sandbox Resource Specification

### SandboxSpec Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `image` | string | Yes | Container image for sandbox pods |
| `cpu` | string | No | CPU request/limit (e.g., "500m") |
| `memory` | string | No | Memory request/limit (e.g., "512Mi") |
| `ttl` | int | No | Time-to-live in seconds; sandbox auto-deletes after TTL |
| `env` | []EnvVar | No | Environment variables for the sandbox |
| `volumeMounts` | []VolumeMount | No | Volume mounts for the sandbox |
| `labels` | map[string]string | No | Kubernetes labels for the sandbox |
| `annotations` | map[string]string | No | Kubernetes annotations for the sandbox |
| `securityContext` | SecurityContext | No | Container security context |

### SandboxStatus Fields

| Field | Type | Description |
|-------|------|-------------|
| `phase` | string | Current phase: Pending, Running, Succeeded, Failed, Terminating |
| `message` | string | Status message or error description |
| `podName` | string | Name of the underlying pod |
| `creationTime` | timestamp | When the sandbox was created |
| `expirationTime` | timestamp | When the sandbox will expire (if TTL set) |
| `conditions` | []Condition | Status conditions (e.g., Ready, Scheduled) |

## Monitoring

### Prometheus Metrics

The operator exposes metrics at `http://<pod-ip>:8080/metrics`:

- `sandbox_operations_total` - Total sandbox operations
- `sandbox_status_gauge` - Current sandbox status
- `controller_reconcile_duration_seconds` - Reconciliation duration

### ServiceMonitor

When `prometheus.operator.enabled: true`, a ServiceMonitor is created for automatic scraping:

```bash
kubectl get servicemonitor -n kruise-sandbox-system
```

## Troubleshooting

### Pods not starting

1. Check operator logs:
   ```bash
   kubectl logs -n kruise-sandbox-system deployment/kruise-sandbox-orchestrator
   ```

2. Verify OpenKruise is running:
   ```bash
   kubectl get pods -n openkruise-system
   ```

3. Check Sandbox status:
   ```bash
   kubectl describe sandbox <sandbox-name>
   ```

### Webhook failures

1. Check webhook service:
   ```bash
   kubectl get svc -n kruise-sandbox-system
   kubectl get validatingwebhookconfigurations
   ```

2. Review webhook logs:
   ```bash
   kubectl logs -n kruise-sandbox-system deployment/kruise-sandbox-orchestrator | grep webhook
   ```

### Metrics not appearing

1. Verify metrics port is accessible:
   ```bash
   kubectl port-forward -n kruise-sandbox-system svc/kruise-sandbox-orchestrator 8080:8080
   curl http://localhost:8080/metrics
   ```

## Advanced Configuration

### Custom Registry

For air-gapped environments, specify a custom image registry:

```bash
helm install kruise-sandbox-orchestrator sandbox-orchestrator/kruise-sandbox-orchestrator \
  --set image.repository=internal-registry.company.com/sandbox-orchestrator
```

### High Availability

Deploy multiple replicas with pod anti-affinity:

```bash
helm install kruise-sandbox-orchestrator sandbox-orchestrator/kruise-sandbox-orchestrator \
  --set replicaCount=3 \
  --set affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution[0].podAffinityTerm.topologyKey=kubernetes.io/hostname
```

## Support

- GitHub Issues: [https://github.com/openkruise/sandbox-orchestrator/issues](https://github.com/openkruise/sandbox-orchestrator/issues)
- Discussions: [https://github.com/openkruise/sandbox-orchestrator/discussions](https://github.com/openkruise/sandbox-orchestrator/discussions)

## License

Apache License 2.0
