#!/usr/bin/env bash
# install-openkruise.sh — Install OpenKruise into the current cluster.
set -euo pipefail

NAMESPACE="${NAMESPACE:-openkruise-system}"
VERSION="${VERSION:-1.7.2}"

echo "Adding OpenKruise Helm repo..."
helm repo add openkruise https://openkruise.io/charts 2>/dev/null || true
helm repo update

echo "Installing OpenKruise ${VERSION} in namespace ${NAMESPACE}..."
helm upgrade --install openkruise openkruise/openkruise \
  --version "${VERSION}" \
  -n "${NAMESPACE}" \
  --create-namespace \
  --wait \
  --timeout 10m

echo "Verifying OpenKruise CRDs..."
kubectl get crd | grep -E "kruise.io"

echo "OpenKruise installed successfully."
