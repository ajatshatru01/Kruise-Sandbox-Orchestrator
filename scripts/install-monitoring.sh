#!/usr/bin/env bash
# install-monitoring.sh — Install kube-prometheus-stack + Loki into the cluster.
set -euo pipefail

MONITORING_NS="${MONITORING_NS:-monitoring}"

echo "Adding Prometheus community Helm repo..."
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts 2>/dev/null || true
helm repo add grafana https://grafana.github.io/helm-charts 2>/dev/null || true
helm repo update

echo "Installing kube-prometheus-stack in namespace ${MONITORING_NS}..."
helm upgrade --install kube-prometheus-stack prometheus-community/kube-prometheus-stack \
  -n "${MONITORING_NS}" \
  --create-namespace \
  --wait \
  --timeout 10m \
  --set grafana.enabled=true \
  --set prometheus.prometheusSpec.serviceMonitorSelectorNilUsesHelmValues=false

echo "Installing Loki in namespace ${MONITORING_NS}..."
helm upgrade --install loki grafana/loki-stack \
  -n "${MONITORING_NS}" \
  --wait \
  --timeout 5m

echo "Monitoring stack installed."
echo "Access Grafana: kubectl port-forward -n ${MONITORING_NS} svc/kube-prometheus-stack-grafana 3000:80"
echo "Default credentials: admin / prom-operator"
