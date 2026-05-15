/*
Copyright 2024.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package observability

import (
	"context"

	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	intstrutil "k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/apimachinery/pkg/types"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// PrometheusManager handles Prometheus configuration for sandboxes.
type PrometheusManager struct {
	Client ctrlclient.Client
}

// NewPrometheusManager creates a PrometheusManager backed by the given client.
func NewPrometheusManager(c ctrlclient.Client) *PrometheusManager {
	return &PrometheusManager{Client: c}
}

// CreateServiceMonitor creates (or updates) a ServiceMonitor for a sandbox namespace.
// This requires the Prometheus Operator CRDs to be installed in the cluster.
func (pm *PrometheusManager) CreateServiceMonitor(ctx context.Context, namespace, name string) error {
	log := log.FromContext(ctx)

	desired := pm.CreateServiceMonitorSpec(namespace, name, name+"-metrics")

	existing := &monitoringv1.ServiceMonitor{}
	err := pm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, existing)
	if err == nil {
		existing.Spec = desired.Spec
		log.V(1).Info("updating ServiceMonitor", "namespace", namespace, "name", name)
		return pm.Client.Update(ctx, existing)
	}

	log.Info("creating ServiceMonitor", "namespace", namespace, "name", name)
	return pm.Client.Create(ctx, desired)
}

// DeleteServiceMonitor deletes a ServiceMonitor. NotFound is silently ignored.
func (pm *PrometheusManager) DeleteServiceMonitor(ctx context.Context, namespace, name string) error {
	log := log.FromContext(ctx)
	log.Info("deleting ServiceMonitor", "namespace", namespace, "name", name)

	sm := &monitoringv1.ServiceMonitor{}
	if err := pm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, sm); err != nil {
		return ctrlclient.IgnoreNotFound(err)
	}
	return pm.Client.Delete(ctx, sm)
}

// CreateServiceMonitorSpec builds and returns a ServiceMonitor spec for a sandbox.
func (pm *PrometheusManager) CreateServiceMonitorSpec(namespace, name, serviceName string) *monitoringv1.ServiceMonitor {
	return &monitoringv1.ServiceMonitor{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by": "kruise-sandbox-orchestrator",
				"sandbox.io/name":              name,
			},
		},
		Spec: monitoringv1.ServiceMonitorSpec{
			Selector: metav1.LabelSelector{
				MatchLabels: map[string]string{
					"sandbox.io/name": name,
				},
			},
			Endpoints: []monitoringv1.Endpoint{
				{
					Port:     "metrics",
					Interval: "30s",
					Path:     "/metrics",
				},
			},
			NamespaceSelector: monitoringv1.NamespaceSelector{
				MatchNames: []string{namespace},
			},
		},
	}
}

// CreatePrometheusRule creates (or updates) a PrometheusRule with alerting rules for sandboxes.
func (pm *PrometheusManager) CreatePrometheusRule(ctx context.Context, namespace, name string) error {
	log := log.FromContext(ctx)

	desired := &monitoringv1.PrometheusRule{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name + "-alerts",
			Namespace: namespace,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by": "kruise-sandbox-orchestrator",
				"prometheus":                   "kube-prometheus",
				"role":                         "alert-rules",
			},
		},
		Spec: monitoringv1.PrometheusRuleSpec{
			Groups: []monitoringv1.RuleGroup{
				{
					Name: "sandbox.rules",
					Rules: []monitoringv1.Rule{
						{
							Alert: "SandboxHighCPU",
							Expr:  promExpr("sandbox_cpu_usage_cores > 0.9"),
							For:   durationPtr("5m"),
							Labels: map[string]string{
								"severity": "warning",
							},
							Annotations: map[string]string{
								"summary":     "Sandbox {{ $labels.sandbox }} CPU usage is high",
								"description": "Sandbox {{ $labels.sandbox }} in {{ $labels.namespace }} is using > 90% CPU for 5m.",
							},
						},
						{
							Alert: "SandboxFailed",
							Expr:  promExpr(`sandbox_phase{phase="Failed"} > 0`),
							Labels: map[string]string{
								"severity": "critical",
							},
							Annotations: map[string]string{
								"summary":     "Sandbox {{ $labels.sandbox }} is in Failed phase",
								"description": "Sandbox {{ $labels.sandbox }} in {{ $labels.namespace }} has failed.",
							},
						},
						{
							Alert: "SandboxExpiringIn30m",
							Expr:  promExpr("sandbox_ttl_remaining_seconds > 0 and sandbox_ttl_remaining_seconds < 1800"),
							Labels: map[string]string{
								"severity": "info",
							},
							Annotations: map[string]string{
								"summary":     "Sandbox {{ $labels.sandbox }} expiring soon",
								"description": "Sandbox {{ $labels.sandbox }} will expire in less than 30 minutes.",
							},
						},
						{
							Alert: "SandboxReconcileErrors",
							Expr:  promExpr("increase(sandbox_reconcile_errors_total[5m]) > 5"),
							Labels: map[string]string{
								"severity": "warning",
							},
							Annotations: map[string]string{
								"summary":     "Sandbox controller reconcile errors",
								"description": "The sandbox controller has experienced > 5 reconcile errors in 5 minutes.",
							},
						},
					},
				},
			},
		},
	}

	existing := &monitoringv1.PrometheusRule{}
	err := pm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name + "-alerts"}, existing)
	if err == nil {
		existing.Spec = desired.Spec
		log.V(1).Info("updating PrometheusRule", "namespace", namespace, "name", name)
		return pm.Client.Update(ctx, existing)
	}

	log.Info("creating PrometheusRule", "namespace", namespace, "name", name)
	return pm.Client.Create(ctx, desired)
}

// ExposeMetrics is a no-op — controller-runtime's metrics server is started by
// the manager on the address specified in --metrics-bind-address.
func (pm *PrometheusManager) ExposeMetrics(ctx context.Context, port string) error {
	log := log.FromContext(ctx)
	log.V(1).Info("metrics endpoint managed by controller-runtime manager", "port", port)
	return nil
}

// promExpr wraps a PromQL expression string for use in PrometheusRule.
func promExpr(s string) intstrutil.IntOrString {
	return intstrutil.FromString(s)
}

// durationPtr wraps a duration string pointer for PrometheusRule For field.
func durationPtr(d string) *monitoringv1.Duration {
	dur := monitoringv1.Duration(d)
	return &dur
}
