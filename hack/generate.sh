#!/usr/bin/env bash
# generate.sh — Re-generate DeepCopy methods and CRD / RBAC / webhook manifests.
# Run this whenever you add or modify types in api/v1alpha1/.
set -euo pipefail

REPO_ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$REPO_ROOT"

CONTROLLER_GEN="${CONTROLLER_GEN:-$(go env GOPATH)/bin/controller-gen}"

if ! command -v "$CONTROLLER_GEN" &>/dev/null; then
  echo "Installing controller-gen..."
  GOBIN="$(go env GOPATH)/bin" go install sigs.k8s.io/controller-tools/cmd/controller-gen@latest
fi

echo "Generating DeepCopy methods..."
"$CONTROLLER_GEN" object:headerFile="hack/boilerplate.go.txt" paths="./..."

echo "Generating CRD manifests..."
"$CONTROLLER_GEN" crd paths="./..." output:crd:artifacts:config=config/crd/bases

echo "Generating RBAC manifests..."
"$CONTROLLER_GEN" rbac:roleName=sandbox-manager-role paths="./..." output:rbac:artifacts:config=config/rbac

echo "Generating webhook manifests..."
"$CONTROLLER_GEN" webhook paths="./..." output:webhook:artifacts:config=config/webhook

echo "Done."
