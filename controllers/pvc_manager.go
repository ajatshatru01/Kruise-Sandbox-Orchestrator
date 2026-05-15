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

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// PVCManager handles PersistentVolumeClaim management for sandboxes
type PVCManager struct{}

// CreatePVC creates a PersistentVolumeClaim for a sandbox
func (pm *PVCManager) CreatePVC(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) error {
	log := log.FromContext(ctx)
	log.Info("creating PVC for sandbox", "sandbox", sandbox.Name)

	// TODO: Implement PVC creation
	// 1. Determine storage size from sandbox spec
	// 2. Create PVC with appropriate access modes
	// 3. Set owner references
	// 4. Apply labels and annotations

	return nil
}

// DeletePVC deletes the PersistentVolumeClaim associated with a sandbox
func (pm *PVCManager) DeletePVC(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) error {
	log := log.FromContext(ctx)
	log.Info("deleting PVC for sandbox", "sandbox", sandbox.Name)

	// TODO: Implement PVC deletion

	return nil
}

// GetPVCStatus retrieves the status of a PVC
func (pm *PVCManager) GetPVCStatus(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) (status map[string]interface{}, err error) {
	log := log.FromContext(ctx)
	log.Info("getting PVC status for sandbox", "sandbox", sandbox.Name)

	// TODO: Implement PVC status retrieval

	return map[string]interface{}{}, nil
}

// GetPVCName returns the PVC name for a sandbox
func (pm *PVCManager) GetPVCName(sandbox *sandboxv1alpha1.Sandbox) string {
	return sandbox.Name + "-pvc"
}

// CreatePVCSpec creates a PersistentVolumeClaim spec
func (pm *PVCManager) CreatePVCSpec(sandbox *sandboxv1alpha1.Sandbox) *corev1.PersistentVolumeClaim {
	pvc := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      pm.GetPVCName(sandbox),
			Namespace: sandbox.Namespace,
			Labels: map[string]string{
				"sandbox.io/name": sandbox.Name,
			},
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: []corev1.PersistentVolumeAccessMode{
				corev1.ReadWriteOnce,
			},
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: *resource.NewQuantity(10*1024*1024*1024, resource.BinarySI), // 10Gi default
				},
			},
		},
	}

	return pvc
}

// IsPVCReady checks if a PVC is ready for use
func (pm *PVCManager) IsPVCReady(pvc *corev1.PersistentVolumeClaim) bool {
	return pvc.Status.Phase == corev1.ClaimBound
}

// SupportSharedStorage checks if the sandbox requires shared storage
func (pm *PVCManager) SupportSharedStorage(sandbox *sandboxv1alpha1.Sandbox) bool {
	for _, vm := range sandbox.Spec.VolumeMounts {
		if vm.MountPath == "/shared" {
			return true
		}
	}
	return false
}
