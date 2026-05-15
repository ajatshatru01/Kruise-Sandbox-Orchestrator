#!/usr/bin/env bash
# create-kind-cluster.sh — Create a kind cluster suitable for local development.
set -euo pipefail

CLUSTER_NAME="${CLUSTER_NAME:-sandbox-dev}"

if ! command -v kind &>/dev/null; then
  echo "kind is not installed. Install from: https://kind.sigs.k8s.io/docs/user/quick-start/#installation"
  exit 1
fi

if kind get clusters 2>/dev/null | grep -q "^${CLUSTER_NAME}$"; then
  echo "Cluster '${CLUSTER_NAME}' already exists. Skipping creation."
else
  echo "Creating kind cluster '${CLUSTER_NAME}'..."
  kind create cluster --name "${CLUSTER_NAME}"
fi

kubectl cluster-info --context "kind-${CLUSTER_NAME}"
echo "Cluster ready. Context: kind-${CLUSTER_NAME}"
