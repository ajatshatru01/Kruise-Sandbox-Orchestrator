# Kruise Sandbox Orchestrator - Architecture

## Overview

The Kruise Sandbox Orchestrator is a Kubernetes operator built on Kubebuilder that manages isolated execution environments (sandboxes) using OpenKruise primitives. This document describes the system architecture.

## Core Components

### 1. Sandbox CRD (Custom Resource Definition)
- Defines the Sandbox resource that users interact with
- Specifies resource requirements, environment variables, volumes
- Includes TTL for automatic cleanup
- Supports security context, affinity, and tolerations

### 2. Controller Manager
- Runs the main reconciliation loop
- Manages the lifecycle of Sandbox resources
- Handles creation, update, and deletion of sandboxes

### 3. OpenKruise Integration
- **CloneSet**: Replaces standard Deployments for in-place updates
- **SidecarSet**: Injects logging, telemetry, and security agents
- **BroadcastJob**: Runs node-wide cleanup and maintenance jobs

### 4. Storage Management
- **PVC Manager**: Provisions and manages PersistentVolumeClaims
- **MinIO Integration**: Object storage for sandbox data
- **Ceph CSI**: Distributed storage backend support

### 5. Security Layer
- **NetworkPolicy Manager**: Enforces network isolation
- **RBAC Manager**: Manages role-based access control
- **PodSecurity Manager**: Enforces pod security standards
- **Isolation Manager**: Handles multiple isolation mechanisms

### 6. Observability Stack
- **Prometheus**: Metrics collection and alerting
- **Grafana**: Dashboards and visualization
- **Loki**: Log aggregation
- **Tracing**: Distributed tracing support

## Data Flow

```
User Request
    ↓
Sandbox CRD (API)
    ↓
Webhook Validation/Mutation
    ↓
Controller Reconciliation
    ├─ CloneSet Manager
    ├─ PVC Manager
    ├─ Security Manager
    ├─ Observability Manager
    └─ Scheduler Manager
    ↓
OpenKruise Resources
    ↓
Kubernetes Pods & Infrastructure
```

## Deployment Architecture

```
Kubernetes Cluster
├─ sandbox-system namespace
│  ├─ sandbox-orchestrator deployment
│  ├─ sandbox-orchestrator webhook
│  ├─ Prometheus ServiceMonitor
│  └─ RBAC resources
├─ monitoring namespace
│  ├─ Prometheus stack
│  ├─ Grafana
│  └─ Loki
└─ User sandboxes
   ├─ Namespace per sandbox (optional)
   ├─ CloneSet
   ├─ PVCs
   ├─ NetworkPolicies
   ├─ ServiceAccount + RBAC
   └─ Sidecars
```

## Key Design Decisions

1. **Operator Pattern**: Uses Kubebuilder for standard Kubernetes operator development
2. **CRD-based**: All configuration through Kubernetes resources, no external APIs
3. **OpenKruise**: Leverages advanced Kubernetes workload management
4. **Composable**: Modular design allowing selective feature activation
5. **Observable**: Built-in metrics and logging for production deployments
6. **Multi-tenant**: Supports secure multi-tenant workloads with isolation

## Reconciliation Strategy

The controller uses a state-based reconciliation approach:

1. Watch Sandbox resources
2. For each change:
   - Validate using webhooks
   - Reconcile CloneSet (workload)
   - Reconcile PVC (storage)
   - Reconcile Security (policies, RBAC)
   - Reconcile Metrics (instrumentation)
   - Check TTL and cleanup if expired
3. Update status with current state

## Future Enhancements

- Horizontal Pod Autoscaler integration
- Cost optimization and resource scheduling
- Advanced multi-cloud support
- Performance profiling integration
- Advanced networking (service mesh)
