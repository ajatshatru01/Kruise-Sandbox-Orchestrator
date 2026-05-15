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

package scheduler

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// AffinityManager handles Pod affinity configuration
type AffinityManager struct{}

// SetNodeAffinity sets node affinity for a sandbox
func (am *AffinityManager) SetNodeAffinity(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox, affinity *corev1.NodeAffinity) error {
	log := log.FromContext(ctx)
	log.Info("setting node affinity", "sandbox", sandbox.Name)

	if sandbox.Spec.Affinity == nil {
		sandbox.Spec.Affinity = &corev1.Affinity{}
	}

	sandbox.Spec.Affinity.NodeAffinity = affinity

	// TODO: Implement node affinity configuration

	return nil
}

// SetPodAffinity sets pod affinity for a sandbox
func (am *AffinityManager) SetPodAffinity(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox, affinity *corev1.PodAffinity) error {
	log := log.FromContext(ctx)
	log.Info("setting pod affinity", "sandbox", sandbox.Name)

	if sandbox.Spec.Affinity == nil {
		sandbox.Spec.Affinity = &corev1.Affinity{}
	}

	sandbox.Spec.Affinity.PodAffinity = affinity

	// TODO: Implement pod affinity configuration

	return nil
}

// SetPodAntiAffinity sets pod anti-affinity for a sandbox
func (am *AffinityManager) SetPodAntiAffinity(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox, antiAffinity *corev1.PodAntiAffinity) error {
	log := log.FromContext(ctx)
	log.Info("setting pod anti-affinity", "sandbox", sandbox.Name)

	if sandbox.Spec.Affinity == nil {
		sandbox.Spec.Affinity = &corev1.Affinity{}
	}

	sandbox.Spec.Affinity.PodAntiAffinity = antiAffinity

	// TODO: Implement pod anti-affinity configuration

	return nil
}

// GetAffinity returns the current affinity rules
func (am *AffinityManager) GetAffinity(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) *corev1.Affinity {
	log := log.FromContext(ctx)
	log.Info("getting affinity", "sandbox", sandbox.Name)

	return sandbox.Spec.Affinity
}
