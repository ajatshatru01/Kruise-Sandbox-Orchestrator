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

package integration_test

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
)

// Integration tests use envtest (an in-process API server + etcd) — no real cluster needed.
// Run with: go test -v ./test/integration/...
var _ = Describe("SandboxReconciler Integration", func() {
	ctx := context.Background()

	Describe("Finalizer management", func() {
		It("should add a finalizer when a Sandbox is created", func() {
			sandbox := &sandboxv1alpha1.Sandbox{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "integration-sandbox",
					Namespace: "default",
				},
				Spec: sandboxv1alpha1.SandboxSpec{
					Image:  "busybox:1.36",
					CPU:    "100m",
					Memory: "128Mi",
				},
			}
			Expect(k8sClient.Create(ctx, sandbox)).To(Succeed())

			Eventually(func() []string {
				got := &sandboxv1alpha1.Sandbox{}
				if err := k8sClient.Get(ctx, types.NamespacedName{
					Name:      "integration-sandbox",
					Namespace: "default",
				}, got); err != nil {
					return nil
				}
				return got.Finalizers
			}, 30*time.Second, time.Second).Should(ContainElement("sandbox.io/cleanup"))

			Expect(k8sClient.Delete(ctx, sandbox)).To(Succeed())
		})
	})

	Describe("Status updates", func() {
		It("should set CreationTime in status", func() {
			sandbox := &sandboxv1alpha1.Sandbox{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "integration-status-sandbox",
					Namespace: "default",
				},
				Spec: sandboxv1alpha1.SandboxSpec{
					Image: "busybox:1.36",
				},
			}
			Expect(k8sClient.Create(ctx, sandbox)).To(Succeed())

			Eventually(func() bool {
				got := &sandboxv1alpha1.Sandbox{}
				if err := k8sClient.Get(ctx, types.NamespacedName{
					Name:      "integration-status-sandbox",
					Namespace: "default",
				}, got); err != nil {
					return false
				}
				return got.Status.CreationTime != nil
			}, 30*time.Second, time.Second).Should(BeTrue())

			Expect(k8sClient.Delete(ctx, sandbox)).To(Succeed())
		})
	})
})
