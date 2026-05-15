# Reconciliation Flow

## Overview

The reconciliation loop is the core of the Sandbox Orchestrator. This document explains the process flow.

## Reconciliation Lifecycle

### 1. Watch Phase
- Controller watches for Sandbox resource changes
- Events: CREATE, UPDATE, DELETE
- Triggered by: Resource changes or periodic sync

### 2. Fetch Phase
- Retrieve the current Sandbox resource
- Check for deletion timestamp
- Load related resources (Pods, PVCs, etc.)

### 3. Finalization Check
- If deleting: Handle finalization logic
- Add finalizer if not present
- Return if deletion in progress

### 4. Reconciliation Steps

#### Step 1: Reconcile CloneSet
```
Reconcile CloneSet
├─ Get/Create CloneSet
├─ Update spec based on Sandbox spec
├─ Set owner references
├─ Wait for ready replicas
└─ Update status.podName
```

#### Step 2: Reconcile PVC
```
Reconcile PVC
├─ Check if storage needed
├─ Get/Create PVC
├─ Monitor binding status
└─ Update status.storageStatus
```

#### Step 3: Reconcile Metrics
```
Reconcile Metrics
├─ Expose metrics endpoint
├─ Create ServiceMonitor
└─ Configure Prometheus scraping
```

#### Step 4: Reconcile Security
```
Reconcile Security
├─ Create NetworkPolicy
├─ Create ServiceAccount + RBAC
├─ Inject security sidecars
└─ Validate SecurityContext
```

#### Step 5: Check TTL & Cleanup
```
Check TTL
├─ Calculate expiration time
├─ If expired:
│  ├─ Mark as Terminating
│  ├─ Delete related resources
│  └─ Update status
└─ Update next requeue time
```

### 5. Status Update Phase
- Update sandbox status based on pod state
- Set phase: Pending → Running → Succeeded/Failed
- Record timestamps and resource usage
- Update conditions

### 6. Requeue Phase
- Calculate next reconciliation time
- Based on TTL or default interval (5 minutes)
- Handle errors with exponential backoff

## State Transitions

```
Created
  ↓
Pending (waiting for pod)
  ↓
Running (pod is ready)
  ├─ Update (configuration changed)
  └─ Normal operation
  ↓
[TTL expires or delete requested]
  ↓
Terminating (cleaning up resources)
  ↓
Succeeded/Failed (final state)
```

## Error Handling

### Retryable Errors
- Pod not ready yet
- Storage binding pending
- Service not responding
- **Action**: Requeue with backoff

### Non-retryable Errors
- Invalid image
- Invalid configuration
- Permission denied
- **Action**: Update status as Failed, stop reconciliation

## Reconciliation Metrics

Key metrics tracked:

```
sandbox_reconciliation_duration_seconds - Time to complete reconciliation
sandbox_reconciliation_errors_total - Number of errors
sandbox_creation_duration_seconds - Time from create to ready
sandbox_deletion_duration_seconds - Time to delete
```

## Example Reconciliation Trace

```
1. [T=0] Sandbox created
2. [T=100ms] Fetch Sandbox, add finalizer
3. [T=150ms] Create CloneSet
4. [T=200ms] Create PVC
5. [T=250ms] Create NetworkPolicy
6. [T=300ms] Wait for pod ready
7. [T=500ms] Pod ready, phase = Running
8. [T=1s] Update metrics
9. [T=1.1s] Status updated, requeue at T=301s
... (normal operation)
10. [T=1801s] TTL expires (30 minutes)
11. [T=1801.1s] Phase = Terminating
12. [T=1801.2s] Delete CloneSet
13. [T=1801.3s] Delete PVC
14. [T=1801.4s] Delete NetworkPolicy
15. [T=1801.5s] Remove finalizer
16. [T=1801.6s] Sandbox deleted
```

## Performance Considerations

- **Parallel Reconciliation**: Multiple sandboxes reconciled in parallel
- **Caching**: K8s client caches reduce API calls
- **Indexing**: Field indexing for efficient queries
- **Batch Updates**: Group status updates when possible
