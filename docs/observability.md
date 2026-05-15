# Observability Guide

## Metrics

### Sandbox Metrics

```
sandbox_total{phase="Running"} 5
sandbox_total{phase="Pending"} 2
sandbox_total{phase="Failed"} 1
```

- **sandbox_creation_duration_seconds**: Time to create and ready
- **sandbox_deletion_duration_seconds**: Time to delete
- **sandbox_active_sessions**: Number of running sandboxes
- **sandbox_resource_usage**: CPU and memory consumption
- **sandbox_expired_total**: Sandboxes cleaned up

### Reconciliation Metrics

```
sandbox_reconciliation_duration_seconds{resource="sandbox"} 0.45
sandbox_reconciliation_errors_total{resource="pod"} 2
sandbox_reconciliation_errors_total{error_type="timeout"} 1
```

## Prometheus Queries

### Active Sandboxes
```promql
sandbox_total{phase="Running"}
```

### Resource Usage
```promql
sum(sandbox_resource_usage{resource_type="cpu"}) by (instance)
sum(sandbox_resource_usage{resource_type="memory"}) by (instance)
```

### Reconciliation Performance
```promql
rate(sandbox_reconciliation_duration_seconds[5m])
rate(sandbox_reconciliation_errors_total[5m])
```

### Error Rate
```promql
rate(sandbox_reconciliation_errors_total[1m]) / rate(sandbox_total[1m])
```

## Grafana Dashboards

### Sandbox Overview Dashboard
- Total sandboxes by phase
- Creation rate
- Resource consumption
- Error rate

### Reconciliation Dashboard
- Reconciliation duration
- Error breakdown
- Queue depth
- Success rate

### Resource Dashboard
- CPU usage per sandbox
- Memory usage per sandbox
- Storage I/O
- Network traffic

## Logging

### Log Levels

**DEBUG (V=1)**
```
Detailed reconciliation steps
```

**INFO (V=0)**
```
Sandbox created
Sandbox updated
Sandbox deleted
TTL expired
```

**ERROR**
```
Pod creation failed
Storage binding failed
Network policy creation failed
```

### Log Query Examples

#### Errors in last hour
```
kubectl logs -n sandbox-system deployment/sandbox-orchestrator | grep ERROR
```

#### Sandbox creation logs
```
kubectl logs -n sandbox-system deployment/sandbox-orchestrator | grep "sandbox.*created"
```

## Distributed Tracing

### Span Types

**Sandbox Lifecycle**
- CreateSandbox
- UpdateSandbox
- DeleteSandbox

**Reconciliation Steps**
- ReconcileCloneSet
- ReconcilePVC
- ReconcileSecurity
- ReconcileMetrics

### Trace Context

```
TraceID: 4bf92f3577b34da6a3ce929d0e0e4736
SpanID: 00f067aa0ba902b7
```

## Alerts

### Critical Alerts

```yaml
- alert: SandboxReconciliationErrors
  expr: rate(sandbox_reconciliation_errors_total[5m]) > 0.1
  
- alert: SandboxCreationLatency
  expr: sandbox_creation_duration_seconds > 30
  
- alert: ControllerCrashed
  expr: up{job="sandbox-controller"} == 0
```

### Warning Alerts

```yaml
- alert: HighResourceUsage
  expr: sandbox_resource_usage > 0.8
  
- alert: LowAvailableStorage
  expr: kubelet_volume_stats_available_bytes < 1Gi
```

## Health Checks

### Liveness Probe
```
GET /healthz
```

### Readiness Probe
```
GET /readyz
```

## Troubleshooting

### Sandbox stuck in Pending
1. Check pod status: `kubectl describe pod <pod-name>`
2. Check controller logs: `kubectl logs -f deployment/sandbox-orchestrator`
3. Check resource quotas: `kubectl describe quota`
4. Check events: `kubectl get events --sort-by='.lastTimestamp'`

### High memory usage
1. Check sandbox resource requests
2. Monitor pod memory: `kubectl top pod`
3. Check for memory leaks in application

### Network connectivity issues
1. Verify NetworkPolicy
2. Test DNS: `nslookup kubernetes.default`
3. Test egress: `curl https://example.com`

## Performance Tuning

### Metrics Server
```yaml
cpu: 100m
memory: 200Mi
```

### Prometheus Scraping
```yaml
scrape_interval: 30s
evaluation_interval: 30s
```

### Log Retention
```yaml
retention: 7d
max_size: 10Gi
```
