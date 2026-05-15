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

package k8s

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
)

// LabelManager handles Kubernetes label operations
type LabelManager struct{}

// GetSandboxLabels returns labels for a sandbox
func (lm *LabelManager) GetSandboxLabels(sandbox *sandboxv1alpha1.Sandbox) map[string]string {
	labels := map[string]string{
		"app.kubernetes.io/name":       "sandbox",
		"app.kubernetes.io/instance":   sandbox.Name,
		"app.kubernetes.io/managed-by": "sandbox-orchestrator",
		"sandbox.io/name":              sandbox.Name,
		"sandbox.io/namespace":         sandbox.Namespace,
	}

	// Merge custom labels from sandbox spec
	if sandbox.Spec.Labels != nil {
		for k, v := range sandbox.Spec.Labels {
			labels[k] = v
		}
	}

	return labels
}

// GetSandboxAnnotations returns annotations for a sandbox
func (lm *LabelManager) GetSandboxAnnotations(sandbox *sandboxv1alpha1.Sandbox) map[string]string {
	annotations := map[string]string{
		"sandbox.io/created-at": metav1.Now().String(),
	}

	// Merge custom annotations from sandbox spec
	if sandbox.Spec.Annotations != nil {
		for k, v := range sandbox.Spec.Annotations {
			annotations[k] = v
		}
	}

	return annotations
}

// AddLabel adds a label to a map
func (lm *LabelManager) AddLabel(labels map[string]string, key, value string) map[string]string {
	labels[key] = value
	return labels
}

// RemoveLabel removes a label from a map
func (lm *LabelManager) RemoveLabel(labels map[string]string, key string) map[string]string {
	delete(labels, key)
	return labels
}

// HasLabel checks if a label exists
func (lm *LabelManager) HasLabel(labels map[string]string, key string) bool {
	_, ok := labels[key]
	return ok
}

// GetLabel gets a label value
func (lm *LabelManager) GetLabel(labels map[string]string, key string) (string, bool) {
	value, ok := labels[key]
	return value, ok
}
