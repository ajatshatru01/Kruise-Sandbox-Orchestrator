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

package controllers

import (
	"github.com/prometheus/client_golang/prometheus"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

var (
	// SandboxCount is the total number of sandboxes
	SandboxCount = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "sandbox_total",
			Help: "Total number of sandboxes",
		},
		[]string{"phase"},
	)

	// SandboxCreationDuration is the time taken to create a sandbox
	SandboxCreationDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "sandbox_creation_duration_seconds",
			Help:    "Time taken to create a sandbox",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"image"},
	)

	// SandboxDeletionDuration is the time taken to delete a sandbox
	SandboxDeletionDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "sandbox_deletion_duration_seconds",
			Help:    "Time taken to delete a sandbox",
			Buckets: prometheus.DefBuckets,
		},
		[]string{},
	)

	// ReconciliationDuration is the time taken for a reconciliation loop
	ReconciliationDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "sandbox_reconciliation_duration_seconds",
			Help:    "Time taken for a reconciliation loop",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"resource"},
	)

	// ReconciliationErrors is the number of reconciliation errors
	ReconciliationErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "sandbox_reconciliation_errors_total",
			Help: "Total number of reconciliation errors",
		},
		[]string{"resource", "error_type"},
	)

	// ActiveSessions is the number of active sandbox sessions
	ActiveSessions = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "sandbox_active_sessions",
			Help: "Number of active sandbox sessions",
		},
	)

	// ResourceUsage tracks CPU and memory usage of sandboxes
	ResourceUsage = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "sandbox_resource_usage",
			Help: "Resource usage of sandboxes",
		},
		[]string{"sandbox", "resource_type"},
	)

	// ExpiredSandboxes is the count of expired sandboxes
	ExpiredSandboxes = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "sandbox_expired_total",
			Help: "Total number of expired sandboxes",
		},
	)
)

func init() {
	// Register all metrics
	metrics.Registry.MustRegister(SandboxCount)
	metrics.Registry.MustRegister(SandboxCreationDuration)
	metrics.Registry.MustRegister(SandboxDeletionDuration)
	metrics.Registry.MustRegister(ReconciliationDuration)
	metrics.Registry.MustRegister(ReconciliationErrors)
	metrics.Registry.MustRegister(ActiveSessions)
	metrics.Registry.MustRegister(ResourceUsage)
	metrics.Registry.MustRegister(ExpiredSandboxes)
}
