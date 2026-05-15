#!/usr/bin/env bash
# deploy.sh — Build the operator and deploy it to the cluster.
set -euo pipefail

REPO_ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$REPO_ROOT"

IMG="${IMG:-sandbox-orchestrator:latest}"
NAMESPACE="${NAMESPACE:-kruise-sandbox-system}"

echo "Building Docker image ${IMG}..."
docker build -t "${IMG}" .

# If using kind, load the image directly (no registry needed)
if command -v kind &>/dev/null; then
  CLUSTER="${CLUSTER:-sandbox-dev}"
  echo "Loading image into kind cluster '${CLUSTER}'..."
  kind load docker-image "${IMG}" --name "${CLUSTER}"
fi

echo "Installing CRDs..."
kubectl apply -f config/crd/bases/

echo "Deploying operator to namespace ${NAMESPACE}..."
kubectl apply -k config/default

echo "Waiting for operator to become ready..."
kubectl wait --for=condition=available deployment/kruise-sandbox-orchestrator \
  -n "${NAMESPACE}" --timeout=120s

echo "Operator deployed successfully."
kubectl get pods -n "${NAMESPACE}"
