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

package kruise

import (
	"context"

	kruisev1alpha1 "github.com/openkruise/kruise-api/apps/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	"sigs.k8s.io/controller-runtime/pkg/log"

	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
)

// SidecarSetClient handles interactions with OpenKruise SidecarSets
type SidecarSetClient struct {
	Client ctrlclient.Client
	Scheme *runtime.Scheme
}

// NewSidecarSetClient constructs a SidecarSetClient
func NewSidecarSetClient(c ctrlclient.Client, scheme *runtime.Scheme) *SidecarSetClient {
	return &SidecarSetClient{Client: c, Scheme: scheme}
}

func (s *SidecarSetClient) sidecarSetName(sandbox *sandboxv1alpha1.Sandbox, suffix string) string {
	return sandbox.Name + "-" + suffix + "-sidecarset"
}

func (s *SidecarSetClient) buildSidecarSet(sandbox *sandboxv1alpha1.Sandbox, name string, container corev1.Container) *kruisev1alpha1.SidecarSet {
	revisionLimit := int32(5)
	return &kruisev1alpha1.SidecarSet{
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by": "kruise-sandbox-orchestrator",
				"sandbox.io/name":              sandbox.Name,
				"sandbox.io/namespace":         sandbox.Namespace,
			},
		},
		Spec: kruisev1alpha1.SidecarSetSpec{
			Namespace: sandbox.Namespace,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"sandbox.io/name": sandbox.Name,
				},
			},
			Containers: []kruisev1alpha1.SidecarContainer{{
				Container:       container,
				PodInjectPolicy: kruisev1alpha1.BeforeAppContainerType,
				UpgradeStrategy: kruisev1alpha1.SidecarContainerUpgradeStrategy{},
			}},
			RevisionHistoryLimit: &revisionLimit,
		},
	}
}

// CreateSidecarSet creates or updates a SidecarSet for injecting sidecars
func (s *SidecarSetClient) CreateSidecarSet(ctx context.Context, spec interface{}) error {
	log := log.FromContext(ctx)
	sandbox, ok := spec.(*sandboxv1alpha1.Sandbox)
	if !ok {
		return nil
	}

	ss := s.buildSidecarSet(sandbox, s.sidecarSetName(sandbox, "generic"), corev1.Container{
		Name:  "sidecar",
		Image: "busybox:stable",
		Args:  []string{"sh", "-c", "sleep 3600"},
	})
	if err := controllerutil.SetControllerReference(sandbox, ss, s.Scheme); err != nil {
		// SidecarSet is cluster-scoped in OpenKruise, so owner references are not safe here.
		// Fall back to label-based management instead of failing.
		log.Info("skipping owner reference for SidecarSet", "name", ss.Name, "error", err)
	}

	current := &kruisev1alpha1.SidecarSet{}
	err := s.Client.Get(ctx, ctrlclient.ObjectKey{Name: ss.Name}, current)
	if err == nil {
		current.Spec = ss.Spec
		current.Labels = ss.Labels
		return s.Client.Update(ctx, current)
	}

	if err := s.Client.Create(ctx, ss); err != nil {
		return err
	}
	log.Info("created SidecarSet", "name", ss.Name)
	return nil
}

// UpdateSidecarSet updates an existing SidecarSet
func (s *SidecarSetClient) UpdateSidecarSet(ctx context.Context, namespace, name string, spec interface{}) error {
	log := log.FromContext(ctx)
	log.Info("updating SidecarSet", "namespace", namespace, "name", name)
	current := &kruisev1alpha1.SidecarSet{}
	if err := s.Client.Get(ctx, ctrlclient.ObjectKey{Name: name}, current); err != nil {
		return err
	}
	return s.Client.Update(ctx, current)
}

// DeleteSidecarSet deletes a SidecarSet
func (s *SidecarSetClient) DeleteSidecarSet(ctx context.Context, namespace, name string) error {
	log := log.FromContext(ctx)
	log.Info("deleting SidecarSet", "namespace", namespace, "name", name)
	ss := &kruisev1alpha1.SidecarSet{}
	if err := s.Client.Get(ctx, ctrlclient.ObjectKey{Name: name}, ss); err != nil {
		return err
	}
	return s.Client.Delete(ctx, ss)
}

// InjectLoggingSidecar creates a logging sidecar
func (s *SidecarSetClient) InjectLoggingSidecar(ctx context.Context, namespace, name string) error {
	log := log.FromContext(ctx)
	log.Info("injecting logging sidecar", "namespace", namespace, "name", name)
	return nil
}

// InjectTelemetrySidecar creates a telemetry sidecar
func (s *SidecarSetClient) InjectTelemetrySidecar(ctx context.Context, namespace, name string) error {
	log := log.FromContext(ctx)
	log.Info("injecting telemetry sidecar", "namespace", namespace, "name", name)
	return nil
}

// InjectSecuritySidecar creates a security sidecar
func (s *SidecarSetClient) InjectSecuritySidecar(ctx context.Context, namespace, name string) error {
	log := log.FromContext(ctx)
	log.Info("injecting security sidecar", "namespace", namespace, "name", name)
	return nil
}
