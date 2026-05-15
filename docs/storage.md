# Storage Configuration

## Overview

The Kruise Sandbox Orchestrator supports multiple storage backends for persistent sandbox data.

## Storage Options

### 1. Local Storage (Default)
**Use Case**: Development, testing
**Configuration**:
```yaml
spec:
  volumes:
  - name: data
    emptyDir:
      sizeLimit: 5Gi
```

### 2. PersistentVolumes
**Use Case**: Production, data persistence
**Configuration**:
```yaml
spec:
  volumes:
  - name: data
    persistentVolumeClaim:
      claimName: sandbox-pvc
```

### 3. MinIO (S3-compatible)
**Use Case**: Object storage, archival
**Setup**:
```bash
helm install minio bitnami/minio -n sandbox-system
kubectl port-forward svc/minio 9000:9000
```

**Configuration**:
```yaml
minIOBucket: sandbox-data
minIOEndpoint: minio:9000
minIOCredentials: minio-credentials
```

### 4. Ceph (Distributed Storage)
**Use Case**: Production, high availability
**Prerequisites**:
```bash
helm install rook-ceph rook-release/rook-ceph -n rook-ceph
```

**Configuration**:
```yaml
storage:
  backend: ceph
  poolName: sandbox-pool
  replicationFactor: 3
```

### 5. NFS
**Use Case**: Shared storage, multiple nodes
**Configuration**:
```yaml
spec:
  volumes:
  - name: shared-data
    nfs:
      server: nfs-server.example.com
      path: "/sandbox-data"
```

## Storage Classes

### Fast Storage (SSD)
```yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: fast-storage
provisioner: kubernetes.io/gce-pd
parameters:
  type: pd-ssd
  replication-type: regional-pd
```

### Standard Storage
```yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: standard-storage
provisioner: kubernetes.io/gce-pd
parameters:
  type: pd-standard
```

## PVC Configuration

### Example PVC
```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: sandbox-data-pvc
spec:
  accessModes:
  - ReadWriteOnce
  storageClassName: standard-storage
  resources:
    requests:
      storage: 10Gi
```

## RWX (Read-Write-Many)

For shared storage between sandboxes:

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: shared-data-pvc
spec:
  accessModes:
  - ReadWriteMany
  storageClassName: nfs-storage
  resources:
    requests:
      storage: 100Gi
```

## Snapshots

### Create Snapshot
```yaml
apiVersion: snapshot.storage.k8s.io/v1
kind: VolumeSnapshot
metadata:
  name: sandbox-snapshot
spec:
  volumeSnapshotClassName: csi-snapshotter
  source:
    persistentVolumeClaimName: sandbox-pvc
```

### Restore from Snapshot
```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: restored-pvc
spec:
  accessModes:
  - ReadWriteOnce
  resources:
    requests:
      storage: 10Gi
  dataSource:
    name: sandbox-snapshot
    kind: VolumeSnapshot
    apiGroup: snapshot.storage.k8s.io
```

## Backup Strategy

### Daily Backups
```bash
0 2 * * * /bin/backup-sandboxes.sh
```

### Incremental Backups
```yaml
backup:
  schedule: "0 * * * *"  # Every hour
  retention: 72h
  type: incremental
```

## Storage Quotas

### Namespace Quota
```yaml
apiVersion: v1
kind: ResourceQuota
metadata:
  name: sandbox-quota
spec:
  hard:
    requests.storage: 1Ti
  scopeSelector:
    matchExpressions:
    - operator: In
      scopeName: PriorityClass
      values: ["high"]
```

## Performance Optimization

### ReadOnly Mounts
```yaml
volumeMounts:
- name: config
  mountPath: /config
  readOnly: true
```

### Size Limits
```yaml
emptyDir:
  sizeLimit: 5Gi
```

## Troubleshooting

### PVC Stuck in Pending
```bash
kubectl describe pvc sandbox-pvc
kubectl get events -n default
```

### Storage Full
```bash
kubectl top pvc
kubectl get pvc --sort-by='.spec.resources.requests.storage'
```

### Slow Performance
- Check I/O metrics
- Verify storage backend health
- Consider faster storage class
- Enable caching layers

## Migration

### Between Storage Classes
1. Create new PVC with target class
2. Copy data using pod
3. Update sandbox to use new PVC
4. Delete old PVC
