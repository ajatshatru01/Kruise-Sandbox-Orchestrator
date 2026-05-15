# Security Model

## Overview

The Kruise Sandbox Orchestrator implements a multi-layered security model for sandboxes.

## Isolation Levels

### Level 1: Namespace Isolation
- Each sandbox in its own namespace (optional)
- Network policies restrict traffic
- Resource quotas limit resource consumption

### Level 2: Pod Security Context
- Run as non-root user
- Read-only root filesystem
- Drop unnecessary capabilities
- Seccomp profiles

### Level 3: Advanced Runtimes
- **gVisor**: User-space kernel, stronger isolation
- **Kata Containers**: Lightweight VMs for maximum isolation

### Level 4: Multi-Tenant Isolation
- Separate ServiceAccounts per sandbox
- RBAC policies limit permissions
- Pod anti-affinity prevents co-location

## Security Features

### 1. NetworkPolicy
```yaml
Deny all ingress by default
├─ Allow DNS (port 53)
├─ Allow API server (port 443)
└─ Allow external egress only
```

### 2. RBAC
```yaml
Minimal permissions:
├─ Read only: pods, configmaps
├─ Write: own pod data
└─ No cluster admin access
```

### 3. Pod Security Standards
```yaml
Restricted level:
├─ No privileged containers
├─ No privilege escalation
├─ No host networking
├─ No host paths
└─ Read-only root filesystem
```

### 4. Resource Quotas
```yaml
Per sandbox:
├─ CPU limits
├─ Memory limits
├─ Storage limits
├─ Pod count limits
└─ Prevents resource exhaustion
```

## Implementation

### SecurityContext Example
```yaml
apiVersion: sandbox.io/v1alpha1
kind: Sandbox
metadata:
  name: secure-sandbox
spec:
  image: python:3.12
  securityContext:
    runAsNonRoot: true
    runAsUser: 1000
    readOnlyRootFilesystem: true
    allowPrivilegeEscalation: false
    capabilities:
      drop:
      - ALL
      add:
      - NET_BIND_SERVICE
```

### NetworkPolicy Example
```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: sandbox-isolation
spec:
  podSelector:
    matchLabels:
      sandbox: my-sandbox
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          name: sandbox-system
  egress:
  - to:
    - namespaceSelector: {}
    ports:
    - protocol: TCP
      port: 53
    - protocol: UDP
      port: 53
  - to:
    - namespaceSelector: {}
    ports:
    - protocol: TCP
      port: 443
```

## Authentication & Authorization

### Webhook Validation
- Validate sandbox configuration
- Check resource availability
- Prevent invalid states

### RBAC Integration
- ServiceAccount per sandbox
- Limited cluster permissions
- Audit logging

## Threat Model

### Protected Against
- Container escape (with gVisor/Kata)
- Resource exhaustion
- Network sniffing
- Privilege escalation
- Unauthorized API access

### Assumptions
- Kubernetes node security
- Container image integrity
- Credential management

## Best Practices

1. **Always use security contexts**
   - Run as non-root
   - Set resource limits
   - Use read-only filesystem

2. **Enable NetworkPolicies**
   - Default deny
   - Explicit allow rules
   - Regular audits

3. **Use advanced runtimes**
   - gVisor for user code
   - Kata for untrusted workloads
   - Standard for trusted environments

4. **Monitor and audit**
   - Enable audit logging
   - Monitor resource usage
   - Track policy violations

5. **Regular updates**
   - Update base images
   - Keep Kubernetes current
   - Monitor CVEs

## Compliance

Aligns with:
- Kubernetes Security Hardening
- NIST Container Security
- CIS Benchmarks
- PCI DSS for container workloads
