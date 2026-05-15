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

// TolerationManager handles Pod toleration configuration
type TolerationManager struct{}

// SetTolerations sets tolerations for a sandbox
func (tm *TolerationManager) SetTolerations(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox, tolerations []corev1.Toleration) error {
	log := log.FromContext(ctx)
	log.Info("setting tolerations", "sandbox", sandbox.Name)

	sandbox.Spec.Tolerations = tolerations

	// TODO: Implement toleration configuration

	return nil
}

// AddToleration adds a toleration to a sandbox
func (tm *TolerationManager) AddToleration(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox, toleration corev1.Toleration) error {
	log := log.FromContext(ctx)
	log.Info("adding toleration", "sandbox", sandbox.Name)

	sandbox.Spec.Tolerations = append(sandbox.Spec.Tolerations, toleration)

	return nil
}

// RemoveToleration removes a toleration from a sandbox
func (tm *TolerationManager) RemoveToleration(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox, key string) error {
	log := log.FromContext(ctx)
	log.Info("removing toleration", "sandbox", sandbox.Name, "key", key)

	var newTolerations []corev1.Toleration
	for _, tol := range sandbox.Spec.Tolerations {
		if tol.Key != key {
			newTolerations = append(newTolerations, tol)
		}
	}
	sandbox.Spec.Tolerations = newTolerations

	return nil
}

// GetTolerations returns the current tolerations
func (tm *TolerationManager) GetTolerations(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) []corev1.Toleration {
	log := log.FromContext(ctx)
	log.Info("getting tolerations", "sandbox", sandbox.Name)

	return sandbox.Spec.Tolerations
}

// CreateToleration creates a new toleration spec
func (tm *TolerationManager) CreateToleration(key, operator, value, effect string) corev1.Toleration {
	return corev1.Toleration{
		Key:      key,
		Operator: corev1.TolerationOperator(operator),
		Value:    value,
		Effect:   corev1.TaintEffect(effect),
	}
}
