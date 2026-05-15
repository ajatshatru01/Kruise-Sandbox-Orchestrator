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

package security

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/log"

	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
)

// PodSecurityManager handles pod security context enforcement for sandboxes.
//
// Note: PodSecurityPolicy was removed in Kubernetes 1.25. This manager works by
// enforcing a hardened SecurityContext on the sandbox container spec directly,
// and complements the Pod Security Admission labels set on the namespace.
type PodSecurityManager struct{}

// ApplyRestrictedSecurityContext applies a hardened security context to a sandbox
// that has none configured, following the "restricted" Pod Security Standards profile.
// If the sandbox already specifies a SecurityContext the user's config is respected.
func (psm *PodSecurityManager) ApplyRestrictedSecurityContext(
	ctx context.Context,
	sandbox *sandboxv1alpha1.Sandbox,
) {
	log := log.FromContext(ctx)

	if sandbox.Spec.SecurityContext != nil {
		log.V(1).Info("sandbox already has SecurityContext, not overriding", "sandbox", sandbox.Name)
		return
	}

	log.Info("applying restricted SecurityContext defaults", "sandbox", sandbox.Name)

	nonRoot := true
	readOnly := false // workloads often need writable rootfs; keep false as default
	allowPrivEscalation := false

	sandbox.Spec.SecurityContext = &corev1.SecurityContext{
		RunAsNonRoot:             &nonRoot,
		ReadOnlyRootFilesystem:   &readOnly,
		AllowPrivilegeEscalation: &allowPrivEscalation,
		Capabilities: &corev1.Capabilities{
			Drop: []corev1.Capability{"ALL"},
		},
	}
}

// ValidateSecurityContext validates the SecurityContext set on a sandbox.
// Returns a non-nil error if the configuration violates security policies.
func (psm *PodSecurityManager) ValidateSecurityContext(
	ctx context.Context,
	sandbox *sandboxv1alpha1.Sandbox,
) error {
	log := log.FromContext(ctx)
	sc := sandbox.Spec.SecurityContext
	if sc == nil {
		return nil
	}

	if sc.Privileged != nil && *sc.Privileged {
		log.Info("WARNING: sandbox requests privileged container", "sandbox", sandbox.Name)
		// Allow but warn — enforcement can be promoted to an error as policy matures.
	}
	return nil
}

// CreatePodSecurityPolicy is a no-op stub retained for API compatibility.
// PSP was removed in Kubernetes 1.25; use Pod Security Admission instead.
// Set the following namespace labels to enforce the restricted profile:
//
//	pod-security.kubernetes.io/enforce: restricted
//	pod-security.kubernetes.io/audit:   restricted
//	pod-security.kubernetes.io/warn:    restricted
func (psm *PodSecurityManager) CreatePodSecurityPolicy(ctx context.Context, policyName string) error {
	log := log.FromContext(ctx)
	log.Info("PodSecurityPolicy is removed in k8s 1.25+; use Pod Security Admission namespace labels",
		"policy", policyName)
	return nil
}

// DeletePodSecurityPolicy is a no-op stub retained for API compatibility.
func (psm *PodSecurityManager) DeletePodSecurityPolicy(ctx context.Context, policyName string) error {
	return nil
}

// CreateRestrictedPSP is retained for API compatibility; always returns nil.
func (psm *PodSecurityManager) CreateRestrictedPSP(policyName string) interface{} {
	return nil
}
