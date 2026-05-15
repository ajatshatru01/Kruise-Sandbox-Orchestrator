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

package e2e_test

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
)

var _ = Describe("Sandbox Storage E2E", func() {
	ctx := context.Background()

	Describe("Sandbox with volume mounts", func() {
		It("should create a sandbox with a PVC", func() {
			sandbox := &sandboxv1alpha1.Sandbox{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "e2e-storage-sandbox",
					Namespace: "default",
				},
				Spec: sandboxv1alpha1.SandboxSpec{
					Image:  "busybox:1.36",
					CPU:    "100m",
					Memory: "128Mi",
					Volumes: []corev1.Volume{
						{
							Name: "data",
							VolumeSource: corev1.VolumeSource{
								PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
									ClaimName: "e2e-storage-sandbox-pvc",
								},
							},
						},
					},
					VolumeMounts: []corev1.VolumeMount{
						{
							Name:      "data",
							MountPath: "/data",
						},
					},
				},
			}

			// Pre-create a PVC for the sandbox
			pvc := &corev1.PersistentVolumeClaim{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "e2e-storage-sandbox-pvc",
					Namespace: "default",
				},
				Spec: corev1.PersistentVolumeClaimSpec{
					AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
					Resources: corev1.VolumeResourceRequirements{
						Requests: corev1.ResourceList{
							corev1.ResourceStorage: resource.MustParse("1Gi"),
						},
					},
				},
			}
			_ = k8sClient.Create(ctx, pvc)
			Expect(k8sClient.Create(ctx, sandbox)).To(Succeed())

			By("verifying sandbox reaches Running phase")
			Eventually(func() sandboxv1alpha1.SandboxPhase {
				got := &sandboxv1alpha1.Sandbox{}
				if err := k8sClient.Get(ctx, types.NamespacedName{
					Name:      "e2e-storage-sandbox",
					Namespace: "default",
				}, got); err != nil {
					return ""
				}
				return got.Status.Phase
			}, 5*time.Minute, 5*time.Second).Should(Equal(sandboxv1alpha1.SandboxPhaseRunning))

			// Cleanup
			_ = k8sClient.Delete(ctx, sandbox)
			_ = k8sClient.Delete(ctx, pvc)
		})
	})
})
