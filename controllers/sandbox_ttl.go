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
	"time"

	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// TTLManager handles TTL-based expiration of sandboxes
type TTLManager struct{}

// IsExpired checks if a sandbox has expired based on its TTL
func (tm *TTLManager) IsExpired(sandbox *sandboxv1alpha1.Sandbox) bool {
	if sandbox.Spec.TTL == nil {
		return false
	}

	if sandbox.Status.CreationTime == nil {
		return false
	}

	expirationTime := sandbox.Status.CreationTime.Time.Add(sandbox.Spec.TTL.Duration)
	return time.Now().After(expirationTime)
}

// GetTimeToExpiration returns the duration until the sandbox expires
func (tm *TTLManager) GetTimeToExpiration(sandbox *sandboxv1alpha1.Sandbox) time.Duration {
	if sandbox.Spec.TTL == nil {
		return 0
	}

	if sandbox.Status.CreationTime == nil {
		return 0
	}

	expirationTime := sandbox.Status.CreationTime.Time.Add(sandbox.Spec.TTL.Duration)
	duration := time.Until(expirationTime)
	if duration < 0 {
		return 0
	}
	return duration
}

// MarkExpired marks a sandbox as expired
func (tm *TTLManager) MarkExpired(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) {
	log := log.FromContext(ctx)
	sandbox.Status.Phase = sandboxv1alpha1.SandboxPhaseTerminating
	sandbox.Status.Message = "Sandbox has expired and will be cleaned up"
	log.Info("sandbox marked as expired", "sandbox", sandbox.Name)
}

// ShouldDelete determines if a sandbox should be deleted based on its TTL
func (tm *TTLManager) ShouldDelete(sandbox *sandboxv1alpha1.Sandbox) bool {
	return tm.IsExpired(sandbox)
}
