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

package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// SandboxSpec defines the desired state of Sandbox
type SandboxSpec struct {
	// Image is the container image to run in the sandbox
	Image string `json:"image"`

	// CPU resource request
	CPU string `json:"cpu,omitempty"`

	// Command specifies the entrypoint array for the sandbox container
	Command []string `json:"command,omitempty"`

	// Args specifies the arguments to the entrypoint
	Args []string `json:"args,omitempty"`

	// Memory resource request
	Memory string `json:"memory,omitempty"`

	// TTL specifies how long the sandbox should live
	TTL *metav1.Duration `json:"ttl,omitempty"`

	// Environment variables for the sandbox
	Env []corev1.EnvVar `json:"env,omitempty"`

	// Volume mounts for the sandbox
	VolumeMounts []corev1.VolumeMount `json:"volumeMounts,omitempty"`

	// Volumes for the sandbox
	Volumes []corev1.Volume `json:"volumes,omitempty"`

	// Runtime class for the sandbox (e.g., gVisor, Kata)
	RuntimeClassName string `json:"runtimeClassName,omitempty"`

	// SecurityContext for the sandbox
	SecurityContext *corev1.SecurityContext `json:"securityContext,omitempty"`

	// NodeSelector for pod placement
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// Affinity for pod placement
	Affinity *corev1.Affinity `json:"affinity,omitempty"`

	// Tolerations for pod placement
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`

	// Labels to apply to sandbox pods
	Labels map[string]string `json:"labels,omitempty"`

	// Annotations to apply to sandbox pods
	Annotations map[string]string `json:"annotations,omitempty"`
}

// SandboxStatus defines the observed state of Sandbox
type SandboxStatus struct {
	// Phase represents the current phase of the sandbox
	Phase SandboxPhase `json:"phase,omitempty"`

	// Message provides detailed information about the sandbox state
	Message string `json:"message,omitempty"`

	// PodName is the name of the pod created for this sandbox
	PodName string `json:"podName,omitempty"`

	// CreationTime is when the sandbox was created
	CreationTime *metav1.Time `json:"creationTime,omitempty"`

	// ExpirationTime is when the sandbox will expire
	ExpirationTime *metav1.Time `json:"expirationTime,omitempty"`

	// ResourceUsage contains current resource usage metrics
	ResourceUsage *ResourceUsage `json:"resourceUsage,omitempty"`

	// Conditions represent the latest available observations
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// SandboxPhase defines the phase of a sandbox
type SandboxPhase string

const (
	SandboxPhasePending     SandboxPhase = "Pending"
	SandboxPhaseRunning     SandboxPhase = "Running"
	SandboxPhaseSucceeded   SandboxPhase = "Succeeded"
	SandboxPhaseFailed      SandboxPhase = "Failed"
	SandboxPhaseTerminating SandboxPhase = "Terminating"
)

// ResourceUsage represents current resource usage
type ResourceUsage struct {
	CPUUsage    string `json:"cpuUsage,omitempty"`
	MemoryUsage string `json:"memoryUsage,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=sandbox;sandboxes
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Pod",type=string,JSONPath=`.status.podName`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// Sandbox is the Schema for the sandboxes API
type Sandbox struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SandboxSpec   `json:"spec,omitempty"`
	Status SandboxStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// SandboxList contains a list of Sandbox
type SandboxList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Sandbox `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Sandbox{}, &SandboxList{})
}



