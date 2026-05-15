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
	"context"

	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// FinalizerManager handles finalizer logic for sandboxes
type FinalizerManager struct{}

// AddFinalizer adds the cleanup finalizer to a sandbox
func (fm *FinalizerManager) AddFinalizer(sandbox *sandboxv1alpha1.Sandbox) bool {
	for _, finalizer := range sandbox.ObjectMeta.Finalizers {
		if finalizer == finalizerName {
			return false
		}
	}
	sandbox.ObjectMeta.Finalizers = append(sandbox.ObjectMeta.Finalizers, finalizerName)
	return true
}

// RemoveFinalizer removes the cleanup finalizer from a sandbox
func (fm *FinalizerManager) RemoveFinalizer(sandbox *sandboxv1alpha1.Sandbox) bool {
	finalizers := sandbox.ObjectMeta.Finalizers
	for i, f := range finalizers {
		if f == finalizerName {
			sandbox.ObjectMeta.Finalizers = append(finalizers[:i], finalizers[i+1:]...)
			return true
		}
	}
	return false
}

// HasFinalizer checks if the sandbox has the cleanup finalizer
func (fm *FinalizerManager) HasFinalizer(sandbox *sandboxv1alpha1.Sandbox) bool {
	for _, f := range sandbox.ObjectMeta.Finalizers {
		if f == finalizerName {
			return true
		}
	}
	return false
}

// Cleanup performs cleanup operations for a sandbox
func (fm *FinalizerManager) Cleanup(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) error {
	log := log.FromContext(ctx)
	log.Info("performing cleanup for sandbox", "sandbox", sandbox.Name)

	// TODO: Implement cleanup logic:
	// 1. Delete associated pods
	// 2. Delete PVCs
	// 3. Delete network policies
	// 4. Delete RBAC resources
	// 5. Clean up metrics
	// 6. Clean up sidecars

	return nil
}
