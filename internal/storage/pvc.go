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

package storage

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// PVCManager handles PersistentVolumeClaim creation and management.
type PVCManager struct {
	Client ctrlclient.Client
}

// NewPVCManager creates a PVCManager backed by the given client.
func NewPVCManager(c ctrlclient.Client) *PVCManager {
	return &PVCManager{Client: c}
}

// CreatePVC creates a new PVC in the cluster if one does not already exist.
func (pm *PVCManager) CreatePVC(ctx context.Context, namespace, name string, size string) error {
	log := log.FromContext(ctx)

	qty, err := resource.ParseQuantity(size)
	if err != nil {
		return err
	}

	pvc := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by": "kruise-sandbox-orchestrator",
				"sandbox.io/component":         "storage",
			},
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: qty,
				},
			},
		},
	}

	existing := &corev1.PersistentVolumeClaim{}
	err = pm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, existing)
	if err == nil {
		log.V(1).Info("PVC already exists, skipping creation", "namespace", namespace, "name", name)
		return nil
	}

	log.Info("creating PVC", "namespace", namespace, "name", name, "size", size)
	return pm.Client.Create(ctx, pvc)
}

// DeletePVC deletes a PVC, ignoring NotFound errors.
func (pm *PVCManager) DeletePVC(ctx context.Context, namespace, name string) error {
	log := log.FromContext(ctx)
	log.Info("deleting PVC", "namespace", namespace, "name", name)

	pvc := &corev1.PersistentVolumeClaim{}
	if err := pm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, pvc); err != nil {
		return ctrlclient.IgnoreNotFound(err)
	}
	return pm.Client.Delete(ctx, pvc)
}

// IsPVCBound returns true if the PVC has been bound to a PersistentVolume.
func (pm *PVCManager) IsPVCBound(ctx context.Context, namespace, name string) (bool, error) {
	log := log.FromContext(ctx)
	log.V(1).Info("checking PVC binding", "namespace", namespace, "name", name)

	pvc := &corev1.PersistentVolumeClaim{}
	if err := pm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, pvc); err != nil {
		return false, ctrlclient.IgnoreNotFound(err)
	}
	return pvc.Status.Phase == corev1.ClaimBound, nil
}

// GetPVCCapacity returns the storage capacity of a PVC as a string.
func (pm *PVCManager) GetPVCCapacity(ctx context.Context, namespace, name string) (string, error) {
	log := log.FromContext(ctx)
	log.V(1).Info("getting PVC capacity", "namespace", namespace, "name", name)

	pvc := &corev1.PersistentVolumeClaim{}
	if err := pm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, pvc); err != nil {
		return "", err
	}
	if cap, ok := pvc.Status.Capacity[corev1.ResourceStorage]; ok {
		return cap.String(), nil
	}
	if req, ok := pvc.Spec.Resources.Requests[corev1.ResourceStorage]; ok {
		return req.String(), nil
	}
	return "", nil
}

// ResizePVC updates the storage request on an existing PVC (requires cluster to support volume expansion).
func (pm *PVCManager) ResizePVC(ctx context.Context, namespace, name, newSize string) error {
	log := log.FromContext(ctx)
	log.Info("resizing PVC", "namespace", namespace, "name", name, "newSize", newSize)

	qty, err := resource.ParseQuantity(newSize)
	if err != nil {
		return err
	}

	pvc := &corev1.PersistentVolumeClaim{}
	if err := pm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, pvc); err != nil {
		return err
	}
	pvc.Spec.Resources.Requests[corev1.ResourceStorage] = qty
	return pm.Client.Update(ctx, pvc)
}
