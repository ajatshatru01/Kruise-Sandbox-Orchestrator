# API Reference

## Sandbox Resource

### API Version
```
apiVersion: sandbox.io/v1alpha1
kind: Sandbox
```

### Spec

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| image | string | Yes | Container image to run in the sandbox |
| cpu | string | No | CPU resource request (default: 500m) |
| memory | string | No | Memory resource request (default: 512Mi) |
| ttl | Duration | No | Time to live before sandbox expires |
| env | []EnvVar | No | Environment variables |
| volumeMounts | []VolumeMount | No | Volume mount points |
| volumes | []Volume | No | Volumes available to the sandbox |
| runtimeClassName | string | No | Runtime class (gvisor, kata, etc.) |
| securityContext | SecurityContext | No | Pod security context |
| nodeSelector | map[string]string | No | Node selection constraints |
| affinity | Affinity | No | Pod affinity/anti-affinity rules |
| tolerations | []Toleration | No | Node tolerations |
| labels | map[string]string | No | Custom labels |
| annotations | map[string]string | No | Custom annotations |

### Status

| Field | Type | Description |
|-------|------|-------------|
| phase | string | Current phase (Pending, Running, Succeeded, Failed, Terminating) |
| message | string | Detailed status message |
| podName | string | Name of the created pod |
| creationTime | Time | When the sandbox was created |
| expirationTime | Time | When the sandbox will expire |
| resourceUsage | ResourceUsage | Current resource usage |
| conditions | []Condition | Status conditions |

## Example Usage

### Basic Sandbox
```yaml
apiVersion: sandbox.io/v1alpha1
kind: Sandbox
metadata:
  name: my-sandbox
spec:
  image: python:3.12
  cpu: "500m"
  memory: "512Mi"
  ttl: "30m"
```

### Advanced Sandbox
```yaml
apiVersion: sandbox.io/v1alpha1
kind: Sandbox
metadata:
  name: advanced-sandbox
spec:
  image: python:3.12
  cpu: "1000m"
  memory: "1Gi"
  ttl: "1h"
  runtimeClassName: gvisor
  env:
  - name: DEBUG
    value: "true"
  volumeMounts:
  - name: data
    mountPath: /data
  volumes:
  - name: data
    emptyDir:
      sizeLimit: 10Gi
  securityContext:
    runAsNonRoot: true
    readOnlyRootFilesystem: true
  affinity:
    nodeAffinity:
      requiredDuringSchedulingIgnoredDuringExecution:
        nodeSelectorTerms:
        - matchExpressions:
          - key: workload
            operator: In
            values:
            - compute
```

## Webhook Endpoints

### Validating Webhook
- **Path**: `/validate-sandbox-io-v1alpha1-sandbox`
- **Operations**: CREATE, UPDATE
- **Validation**: Image required, immutable fields

### Mutating Webhook
- **Path**: `/mutate-sandbox-io-v1alpha1-sandbox`
- **Operations**: CREATE, UPDATE
- **Mutations**: Default TTL (30m), default resources
