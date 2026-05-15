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
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	intstr "k8s.io/apimachinery/pkg/util/intstr"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	"sigs.k8s.io/controller-runtime/pkg/log"

	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
)

// BroadcastJobClient handles interactions with OpenKruise BroadcastJobs
type BroadcastJobClient struct {
	Client ctrlclient.Client
	Scheme *runtime.Scheme
}

// NewBroadcastJobClient constructs a BroadcastJobClient
func NewBroadcastJobClient(c ctrlclient.Client, scheme *runtime.Scheme) *BroadcastJobClient {
	return &BroadcastJobClient{Client: c, Scheme: scheme}
}

func (b *BroadcastJobClient) jobName(namespace string) string {
	return namespace + "-broadcast-cleanup"
}

func (b *BroadcastJobClient) buildCleanupJob(namespace string) *kruisev1alpha1.BroadcastJob {
	parallelism := intstr.FromInt(1)
	return &kruisev1alpha1.BroadcastJob{
		ObjectMeta: v1.ObjectMeta{
			Name:      b.jobName(namespace),
			Namespace: namespace,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by": "kruise-sandbox-orchestrator",
				"sandbox.io/component":         "broadcast-cleanup",
			},
		},
		Spec: kruisev1alpha1.BroadcastJobSpec{
			Parallelism: &parallelism,
			Template: corev1.PodTemplateSpec{
				ObjectMeta: v1.ObjectMeta{
					Labels: map[string]string{
						"sandbox.io/component": "broadcast-cleanup",
					},
				},
				Spec: corev1.PodSpec{
					RestartPolicy: corev1.RestartPolicyNever,
					Containers: []corev1.Container{{
						Name:    "cleanup",
						Image:   "busybox:stable",
						Command: []string{"sh", "-c"},
						Args:    []string{"echo cleaning up sandbox nodes && sleep 1"},
					}},
				},
			},
			Paused: false,
		},
	}
}

// CreateBroadcastJob creates a new BroadcastJob for node-wide operations
func (b *BroadcastJobClient) CreateBroadcastJob(ctx context.Context, spec interface{}) error {
	log := log.FromContext(ctx)
	namespace, ok := spec.(string)
	if !ok || namespace == "" {
		return nil
	}

	job := b.buildCleanupJob(namespace)
	if err := controllerutil.SetControllerReference(&sandboxv1alpha1.Sandbox{}, job, b.Scheme); err != nil {
		// BroadcastJob is namespaced, but it's driven by namespace-level orchestration here.
		// Keep the job unowned if we cannot set a valid owner.
		log.Info("skipping owner reference for BroadcastJob", "name", job.Name, "error", err)
	}

	current := &kruisev1alpha1.BroadcastJob{}
	if err := b.Client.Get(ctx, ctrlclient.ObjectKey{Namespace: namespace, Name: job.Name}, current); err == nil {
		current.Spec = job.Spec
		current.Labels = job.Labels
		return b.Client.Update(ctx, current)
	}

	if err := b.Client.Create(ctx, job); err != nil {
		return err
	}
	log.Info("created BroadcastJob", "namespace", namespace, "name", job.Name)
	return nil
}

// UpdateBroadcastJob updates an existing BroadcastJob
func (b *BroadcastJobClient) UpdateBroadcastJob(ctx context.Context, namespace, name string, spec interface{}) error {
	log := log.FromContext(ctx)
	log.Info("updating BroadcastJob", "namespace", namespace, "name", name)
	current := &kruisev1alpha1.BroadcastJob{}
	if err := b.Client.Get(ctx, ctrlclient.ObjectKey{Namespace: namespace, Name: name}, current); err != nil {
		return err
	}
	return b.Client.Update(ctx, current)
}

// DeleteBroadcastJob deletes a BroadcastJob
func (b *BroadcastJobClient) DeleteBroadcastJob(ctx context.Context, namespace, name string) error {
	log := log.FromContext(ctx)
	log.Info("deleting BroadcastJob", "namespace", namespace, "name", name)
	job := &kruisev1alpha1.BroadcastJob{}
	if err := b.Client.Get(ctx, ctrlclient.ObjectKey{Namespace: namespace, Name: name}, job); err != nil {
		return err
	}
	return b.Client.Delete(ctx, job)
}

// CreateCleanupJob creates a BroadcastJob for cleanup
func (b *BroadcastJobClient) CreateCleanupJob(ctx context.Context, namespace string) error {
	log := log.FromContext(ctx)
	log.Info("creating cleanup BroadcastJob", "namespace", namespace)
	return b.CreateBroadcastJob(ctx, namespace)
}

// GetJobStatus retrieves the status of a BroadcastJob
func (b *BroadcastJobClient) GetJobStatus(ctx context.Context, namespace, name string) (map[string]interface{}, error) {
	log := log.FromContext(ctx)
	log.Info("getting BroadcastJob status", "namespace", namespace, "name", name)
	job := &kruisev1alpha1.BroadcastJob{}
	if err := b.Client.Get(ctx, ctrlclient.ObjectKey{Namespace: namespace, Name: name}, job); err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"phase":          job.Status.Phase,
		"active":         job.Status.Active,
		"succeeded":      job.Status.Succeeded,
		"failed":         job.Status.Failed,
		"desired":        job.Status.Desired,
		"startTime":      job.Status.StartTime,
		"completionTime": job.Status.CompletionTime,
	}, nil
}
