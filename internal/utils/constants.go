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

package utils

// Constants for the Kruise Sandbox Orchestrator
const (
	// Sandbox group and version
	SandboxGroup   = "sandbox.io"
	SandboxVersion = "v1alpha1"

	// Finalizer names
	SandboxFinalizerName = "sandbox.io/cleanup"

	// Label keys
	LabelSandboxName      = "sandbox.io/name"
	LabelSandboxNamespace = "sandbox.io/namespace"
	LabelManagedBy        = "app.kubernetes.io/managed-by"

	// Annotation keys
	AnnotationCreatedAt = "sandbox.io/created-at"
	AnnotationTTL       = "sandbox.io/ttl"

	// Default values
	DefaultCPURequest    = "500m"
	DefaultMemoryRequest = "512Mi"
	DefaultTTL           = "30m"

	// Container runtime classes
	RuntimeClassGVisor = "gvisor"
	RuntimeClassKata   = "kata"

	// Status phases
	PhasePending     = "Pending"
	PhaseRunning     = "Running"
	PhaseSucceeded   = "Succeeded"
	PhaseFailed      = "Failed"
	PhaseTerminating = "Terminating"

	// Metrics
	MetricsPort = "8080"
	ProbePort   = "8081"
)
