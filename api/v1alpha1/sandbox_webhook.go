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
package v1alpha1

import (
	"context"
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation/field"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

var sandboxlog = logf.Log.WithName("sandbox-webhook")

// SandboxValidator implements the admission.Validator interface for Sandbox.
type SandboxValidator struct{}

var _ admission.Validator[*Sandbox] = &SandboxValidator{}

// SetupWebhookWithManager registers the validating webhook with the controller-runtime manager.
func (r *Sandbox) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, r).
		WithValidator(&SandboxValidator{}).
		Complete()
}

// ValidateCreate validates a new Sandbox on creation.
func (v *SandboxValidator) ValidateCreate(ctx context.Context, obj *Sandbox) (admission.Warnings, error) {
	sandboxlog.Info("validate create", "name", obj.Name)
	return nil, validateSandbox(obj)
}

// ValidateUpdate validates a Sandbox on update.
func (v *SandboxValidator) ValidateUpdate(ctx context.Context, oldObj, newObj *Sandbox) (admission.Warnings, error) {
	sandboxlog.Info("validate update", "name", newObj.Name)
	return nil, validateSandbox(newObj)
}

// ValidateDelete validates a Sandbox on deletion (always allowed).
func (v *SandboxValidator) ValidateDelete(ctx context.Context, obj *Sandbox) (admission.Warnings, error) {
	sandboxlog.Info("validate delete", "name", obj.Name)
	return nil, nil
}

// validateSandbox contains the shared validation logic for create and update.
func validateSandbox(r *Sandbox) error {
	var allErrs field.ErrorList
	specPath := field.NewPath("spec")

	// 1. Image is required and must not be empty or whitespace-only.
	image := strings.TrimSpace(r.Spec.Image)
	if image == "" {
		allErrs = append(allErrs, field.Required(specPath.Child("image"), "image must not be empty"))
	} else if strings.Contains(image, " ") {
		allErrs = append(allErrs, field.Invalid(specPath.Child("image"), r.Spec.Image, "image must not contain spaces"))
	}

	// 2. CPU, if provided, must be a valid Kubernetes resource quantity.
	if r.Spec.CPU != "" {
		if _, err := resource.ParseQuantity(r.Spec.CPU); err != nil {
			allErrs = append(allErrs, field.Invalid(
				specPath.Child("cpu"), r.Spec.CPU,
				fmt.Sprintf("invalid CPU quantity: %v", err),
			))
		}
	}

	// 3. Memory, if provided, must be a valid Kubernetes resource quantity.
	if r.Spec.Memory != "" {
		if _, err := resource.ParseQuantity(r.Spec.Memory); err != nil {
			allErrs = append(allErrs, field.Invalid(
				specPath.Child("memory"), r.Spec.Memory,
				fmt.Sprintf("invalid memory quantity: %v", err),
			))
		}
	}

	// 4. TTL, if provided, must be positive.
	if r.Spec.TTL != nil && r.Spec.TTL.Duration <= 0 {
		allErrs = append(allErrs, field.Invalid(
			specPath.Child("ttl"), r.Spec.TTL.Duration.String(),
			"TTL must be a positive duration",
		))
	}

	// 5. RuntimeClassName, if provided, must be one of the known classes.
	if r.Spec.RuntimeClassName != "" {
		allowed := map[string]bool{"gvisor": true, "kata": true, "runc": true}
		if !allowed[r.Spec.RuntimeClassName] {
			allErrs = append(allErrs, field.NotSupported(
				specPath.Child("runtimeClassName"),
				r.Spec.RuntimeClassName,
				[]string{"gvisor", "kata", "runc"},
			))
		}
	}

	if len(allErrs) > 0 {
		return allErrs.ToAggregate()
	}
	return nil
}

// Ensure unused import is not flagged.
var _ = runtime.Object((*Sandbox)(nil))
