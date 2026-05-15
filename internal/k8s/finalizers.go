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
	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
)

// FinalizerManager handles finalizers for Kubernetes resources
type FinalizerManager struct{}

const (
	// SandboxFinalizerName is the finalizer used for sandbox cleanup
	SandboxFinalizerName = "sandbox.io/cleanup"
)

// AddFinalizer adds a finalizer to a sandbox
func (fm *FinalizerManager) AddFinalizer(sandbox *sandboxv1alpha1.Sandbox, finalizer string) bool {
	if fm.HasFinalizer(sandbox, finalizer) {
		return false
	}
	sandbox.ObjectMeta.Finalizers = append(sandbox.ObjectMeta.Finalizers, finalizer)
	return true
}

// RemoveFinalizer removes a finalizer from a sandbox
func (fm *FinalizerManager) RemoveFinalizer(sandbox *sandboxv1alpha1.Sandbox, finalizer string) bool {
	finalizers := sandbox.ObjectMeta.Finalizers
	newFinalizers := []string{}

	found := false
	for _, f := range finalizers {
		if f != finalizer {
			newFinalizers = append(newFinalizers, f)
		} else {
			found = true
		}
	}

	sandbox.ObjectMeta.Finalizers = newFinalizers
	return found
}

// HasFinalizer checks if a sandbox has a specific finalizer
func (fm *FinalizerManager) HasFinalizer(sandbox *sandboxv1alpha1.Sandbox, finalizer string) bool {
	for _, f := range sandbox.ObjectMeta.Finalizers {
		if f == finalizer {
			return true
		}
	}
	return false
}

// GetFinalizers returns all finalizers
func (fm *FinalizerManager) GetFinalizers(sandbox *sandboxv1alpha1.Sandbox) []string {
	return sandbox.ObjectMeta.Finalizers
}

// ClearFinalizers removes all finalizers
func (fm *FinalizerManager) ClearFinalizers(sandbox *sandboxv1alpha1.Sandbox) {
	sandbox.ObjectMeta.Finalizers = []string{}
}
