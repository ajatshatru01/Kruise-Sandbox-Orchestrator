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

package k8s

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// Client wraps Kubernetes client for sandbox operations
type Client struct {
	CtrlClient ctrlclient.Client
	K8sClient  kubernetes.Interface
}

// NewClient creates a new Kubernetes client wrapper
func NewClient(ctrlClient ctrlclient.Client, k8sClient kubernetes.Interface) *Client {
	return &Client{
		CtrlClient: ctrlClient,
		K8sClient:  k8sClient,
	}
}

// GetPod retrieves a pod by namespace and name.
func (c *Client) GetPod(ctx context.Context, namespace, name string) (*corev1.Pod, error) {
	log := log.FromContext(ctx)
	log.V(1).Info("getting pod", "namespace", namespace, "name", name)

	pod := &corev1.Pod{}
	if err := c.CtrlClient.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, pod); err != nil {
		return nil, err
	}
	return pod, nil
}

// ListPods lists all pods in a namespace matching the given label selector.
func (c *Client) ListPods(ctx context.Context, namespace string, labelSelector map[string]string) ([]*corev1.Pod, error) {
	log := log.FromContext(ctx)
	log.V(1).Info("listing pods", "namespace", namespace, "labels", labelSelector)

	podList := &corev1.PodList{}
	opts := []ctrlclient.ListOption{ctrlclient.InNamespace(namespace)}
	if len(labelSelector) > 0 {
		opts = append(opts, ctrlclient.MatchingLabelsSelector{
			Selector: labels.SelectorFromSet(labelSelector),
		})
	}
	if err := c.CtrlClient.List(ctx, podList, opts...); err != nil {
		return nil, err
	}

	pods := make([]*corev1.Pod, len(podList.Items))
	for i := range podList.Items {
		pods[i] = &podList.Items[i]
	}
	return pods, nil
}

// DeletePod deletes a pod by namespace and name.
func (c *Client) DeletePod(ctx context.Context, namespace, name string) error {
	log := log.FromContext(ctx)
	log.Info("deleting pod", "namespace", namespace, "name", name)

	pod := &corev1.Pod{}
	if err := c.CtrlClient.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, pod); err != nil {
		return ctrlclient.IgnoreNotFound(err)
	}
	return c.CtrlClient.Delete(ctx, pod)
}

// WatchPod is a no-op in the controller pattern — controller-runtime handles watches
// via the reconcile loop. Kept for API compatibility.
func (c *Client) WatchPod(ctx context.Context, namespace, name string) error {
	log := log.FromContext(ctx)
	log.V(1).Info("watch delegated to controller-runtime informer cache", "namespace", namespace, "name", name)
	return nil
}

// IsPodReady checks if a pod is in Running phase with all containers ready.
func (c *Client) IsPodReady(ctx context.Context, namespace, name string) (bool, error) {
	log := log.FromContext(ctx)
	log.V(1).Info("checking pod readiness", "namespace", namespace, "name", name)

	pod, err := c.GetPod(ctx, namespace, name)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}

	if pod.Status.Phase != corev1.PodRunning {
		return false, nil
	}
	for _, cond := range pod.Status.Conditions {
		if cond.Type == corev1.PodReady && cond.Status == corev1.ConditionTrue {
			return true, nil
		}
	}
	return false, nil
}
