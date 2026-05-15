#!/usr/bin/env bash
# cleanup.sh — Remove all operator resources from the cluster.
set -euo pipefail

NAMESPACE="${NAMESPACE:-kruise-sandbox-system}"

echo "Deleting all Sandbox resources..."
kubectl delete sandbox --all -A --ignore-not-found

echo "Undeploying operator..."
kubectl delete --ignore-not-found -k config/default 2>/dev/null || true

echo "Removing CRDs..."
kubectl delete --ignore-not-found -f config/crd/bases/

echo "Deleting namespace ${NAMESPACE}..."
kubectl delete namespace "${NAMESPACE}" --ignore-not-found

echo "Cleanup complete."
