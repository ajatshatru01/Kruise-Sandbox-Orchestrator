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
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// OwnerRefManager handles Kubernetes owner references
type OwnerRefManager struct{}

// SetOwnerReference sets the Sandbox as the owner of another resource
func (orm *OwnerRefManager) SetOwnerReference(ctx context.Context, owner *sandboxv1alpha1.Sandbox, obj metav1.Object) error {
	log := log.FromContext(ctx)

	ownerRef := metav1.OwnerReference{
		APIVersion: sandboxv1alpha1.SchemeGroupVersion.String(),
		Kind:       "Sandbox",
		Name:       owner.Name,
		UID:        owner.UID,
	}

	ownerRefs := obj.GetOwnerReferences()
	obj.SetOwnerReferences(append(ownerRefs, ownerRef))

	log.Info("set owner reference", "object", obj.GetName(), "owner", owner.Name)
	return nil
}

// GetOwnerSandbox retrieves the owner Sandbox from a resource
func (orm *OwnerRefManager) GetOwnerSandbox(obj metav1.Object) *metav1.OwnerReference {
	ownerRefs := obj.GetOwnerReferences()
	for _, ref := range ownerRefs {
		if ref.Kind == "Sandbox" && ref.APIVersion == sandboxv1alpha1.SchemeGroupVersion.String() {
			return &ref
		}
	}
	return nil
}

// IsOwnedBy checks if a resource is owned by a specific Sandbox
func (orm *OwnerRefManager) IsOwnedBy(obj metav1.Object, sandbox *sandboxv1alpha1.Sandbox) bool {
	ownerRef := orm.GetOwnerSandbox(obj)
	return ownerRef != nil && ownerRef.UID == sandbox.UID
}

// RemoveOwnerReference removes the Sandbox owner reference
func (orm *OwnerRefManager) RemoveOwnerReference(obj metav1.Object, sandbox *sandboxv1alpha1.Sandbox) {
	ownerRefs := obj.GetOwnerReferences()
	newOwnerRefs := []metav1.OwnerReference{}

	for _, ref := range ownerRefs {
		if !(ref.Kind == "Sandbox" && ref.UID == sandbox.UID) {
			newOwnerRefs = append(newOwnerRefs, ref)
		}
	}

	obj.SetOwnerReferences(newOwnerRefs)
}

// GetAllOwners returns all owner references
func (orm *OwnerRefManager) GetAllOwners(obj metav1.Object) []metav1.OwnerReference {
	return obj.GetOwnerReferences()
}
