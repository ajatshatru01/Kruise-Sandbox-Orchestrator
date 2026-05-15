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
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
)

// CloneSetClient handles interactions with OpenKruise CloneSets
type CloneSetClient struct {
	Client ctrlclient.Client
	Scheme *runtime.Scheme
}

// NewCloneSetClient constructs a CloneSetClient
func NewCloneSetClient(c ctrlclient.Client, scheme *runtime.Scheme) *CloneSetClient {
	return &CloneSetClient{Client: c, Scheme: scheme}
}

// CreateCloneSet creates or updates a CloneSet representing the provided Sandbox
func (c *CloneSetClient) CreateCloneSet(ctx context.Context, sb *sandboxv1alpha1.Sandbox) error {
	logger := log.FromContext(ctx)

	name := sb.Name + "-cs"
	cs := &kruisev1alpha1.CloneSet{}
	err := c.Client.Get(ctx, ctrlclient.ObjectKey{Namespace: sb.Namespace, Name: name}, cs)
	if err == nil {
		// already exists; update
		logger.Info("cloneset exists, updating", "name", name)
		return c.UpdateCloneSet(ctx, sb)
	}

	// Build CloneSet spec from Sandbox.
	// CloneSet requires spec.selector to be a non-null matchLabels object.
	// We always inject sandbox.io/name as the canonical selector label and
	// merge any user-supplied labels on top.
	replicas := int32(1)
	selectorLabel := map[string]string{
		"sandbox.io/name": sb.Name,
	}
	podLabels := map[string]string{
		"sandbox.io/name": sb.Name,
	}
	for k, v := range sb.Spec.Labels {
		podLabels[k] = v
	}
	csLabels := map[string]string{
		"sandbox.io/name": sb.Name,
	}
	for k, v := range sb.Spec.Labels {
		csLabels[k] = v
	}

	cs = &kruisev1alpha1.CloneSet{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: sb.Namespace,
			Labels:    csLabels,
		},
		Spec: kruisev1alpha1.CloneSetSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: selectorLabel,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels:      podLabels,
					Annotations: sb.Spec.Annotations,
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:            "sandbox",
							Image:           sb.Spec.Image,
							Command:         sb.Spec.Command,
							Args:            sb.Spec.Args,
							Env:             sb.Spec.Env,
							VolumeMounts:    sb.Spec.VolumeMounts,
							SecurityContext: sb.Spec.SecurityContext,
						},
					},
					Volumes:      sb.Spec.Volumes,
					NodeSelector: sb.Spec.NodeSelector,
					Affinity:     sb.Spec.Affinity,
					Tolerations:  sb.Spec.Tolerations,
					RuntimeClassName: func() *string {
						if sb.Spec.RuntimeClassName == "" {
							return nil
						}
						s := sb.Spec.RuntimeClassName
						return &s
					}(),
				},
			},
		},
	}

	// set resources if provided
	if sb.Spec.CPU != "" || sb.Spec.Memory != "" {
		res := corev1.ResourceList{}
		if sb.Spec.CPU != "" {
			res[corev1.ResourceCPU] = resource.MustParse(sb.Spec.CPU)
		}
		if sb.Spec.Memory != "" {
			res[corev1.ResourceMemory] = resource.MustParse(sb.Spec.Memory)
		}
		cs.Spec.Template.Spec.Containers[0].Resources.Requests = res
		cs.Spec.Template.Spec.Containers[0].Resources.Limits = res
	}

	// set owner reference
	if err := controllerutil.SetControllerReference(sb, cs, c.Scheme); err != nil {
		return err
	}

	logger.Info("creating CloneSet", "namespace", cs.Namespace, "name", cs.Name)
	return c.Client.Create(ctx, cs)
}

// UpdateCloneSet updates an existing CloneSet to match the Sandbox
func (c *CloneSetClient) UpdateCloneSet(ctx context.Context, sb *sandboxv1alpha1.Sandbox) error {
	logger := log.FromContext(ctx)
	name := sb.Name + "-cs"
	cs := &kruisev1alpha1.CloneSet{}
	if err := c.Client.Get(ctx, ctrlclient.ObjectKey{Namespace: sb.Namespace, Name: name}, cs); err != nil {
		return err
	}

	// update fields we manage — preserve the immutable selector, just refresh labels
	podLabels := map[string]string{
		"sandbox.io/name": sb.Name,
	}
	for k, v := range sb.Spec.Labels {
		podLabels[k] = v
	}
	csLabels := map[string]string{
		"sandbox.io/name": sb.Name,
	}
	for k, v := range sb.Spec.Labels {
		csLabels[k] = v
	}

	cs.Labels = csLabels
	cs.Spec.Template.ObjectMeta.Labels = podLabels
	cs.Spec.Template.ObjectMeta.Annotations = sb.Spec.Annotations
	cs.Spec.Template.Spec.Containers = []corev1.Container{{
		Name:            "sandbox",
		Image:           sb.Spec.Image,
		Command:         sb.Spec.Command,
		Args:            sb.Spec.Args,
		Env:             sb.Spec.Env,
		VolumeMounts:    sb.Spec.VolumeMounts,
		SecurityContext: sb.Spec.SecurityContext,
	}}
	cs.Spec.Template.Spec.Volumes = sb.Spec.Volumes
	cs.Spec.Template.Spec.NodeSelector = sb.Spec.NodeSelector
	cs.Spec.Template.Spec.Affinity = sb.Spec.Affinity
	cs.Spec.Template.Spec.Tolerations = sb.Spec.Tolerations
	if sb.Spec.CPU != "" || sb.Spec.Memory != "" {
		res := corev1.ResourceList{}
		if sb.Spec.CPU != "" {
			res[corev1.ResourceCPU] = resource.MustParse(sb.Spec.CPU)
		}
		if sb.Spec.Memory != "" {
			res[corev1.ResourceMemory] = resource.MustParse(sb.Spec.Memory)
		}
		cs.Spec.Template.Spec.Containers[0].Resources.Requests = res
		cs.Spec.Template.Spec.Containers[0].Resources.Limits = res
	}

	logger.Info("updating CloneSet", "namespace", cs.Namespace, "name", cs.Name)
	return c.Client.Update(ctx, cs)
}

// DeleteCloneSet deletes the CloneSet for the given Sandbox
func (c *CloneSetClient) DeleteCloneSet(ctx context.Context, namespace, sandboxName string) error {
	name := sandboxName + "-cs"
	cs := &kruisev1alpha1.CloneSet{}
	if err := c.Client.Get(ctx, ctrlclient.ObjectKey{Namespace: namespace, Name: name}, cs); err != nil {
		return err
	}
	return c.Client.Delete(ctx, cs)
}

// GetCloneSet retrieves a CloneSet by name
func (c *CloneSetClient) GetCloneSet(ctx context.Context, namespace, name string) (*kruisev1alpha1.CloneSet, error) {
	cs := &kruisev1alpha1.CloneSet{}
	if err := c.Client.Get(ctx, ctrlclient.ObjectKey{Namespace: namespace, Name: name}, cs); err != nil {
		return nil, err
	}
	return cs, nil
}

// ListCloneSets lists CloneSets in a namespace
func (c *CloneSetClient) ListCloneSets(ctx context.Context, namespace string) (*kruisev1alpha1.CloneSetList, error) {
	list := &kruisev1alpha1.CloneSetList{}
	if err := c.Client.List(ctx, list, ctrlclient.InNamespace(namespace)); err != nil {
		return nil, err
	}
	return list, nil
}
