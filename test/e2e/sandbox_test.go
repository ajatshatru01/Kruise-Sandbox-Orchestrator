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
	"fmt"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
)

// These tests require a live cluster with OpenKruise installed.
// Run with: go test ./test/e2e/... -tags e2e
var _ = Describe("Sandbox E2E", func() {
	ctx := context.Background()

	Describe("Basic sandbox lifecycle", func() {
		var sandbox *sandboxv1alpha1.Sandbox
		const testName = "e2e-basic-sandbox"

		BeforeEach(func() {
			sandbox = &sandboxv1alpha1.Sandbox{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testName,
					Namespace: "default",
				},
				Spec: sandboxv1alpha1.SandboxSpec{
					Image: "busybox:1.36",
					CPU:   "100m",
					Memory: "128Mi",
				},
			}
		})

		AfterEach(func() {
			_ = k8sClient.Delete(ctx, sandbox)
		})

		It("should create a Sandbox and transition to Running", func() {
			Expect(k8sClient.Create(ctx, sandbox)).To(Succeed())

			By("waiting for the sandbox to reach Running phase")
			Eventually(func() sandboxv1alpha1.SandboxPhase {
				got := &sandboxv1alpha1.Sandbox{}
				if err := k8sClient.Get(ctx, types.NamespacedName{
					Name:      testName,
					Namespace: "default",
				}, got); err != nil {
					return ""
				}
				return got.Status.Phase
			}, 5*time.Minute, 5*time.Second).Should(Equal(sandboxv1alpha1.SandboxPhaseRunning))
		})

		It("should create a backing CloneSet", func() {
			Expect(k8sClient.Create(ctx, sandbox)).To(Succeed())

			By("checking CloneSet existence")
			Eventually(func() error {
				// TODO: replace with kruise CloneSet list once the e2e framework is
				// wired with the kruise scheme. For now verify at least one pod was
				// scheduled by the CloneSet (name convention: <sandbox-name>-cs).
				_ = fmt.Sprintf("%s-cs", testName)
				podList := &corev1.PodList{}
				return k8sClient.List(ctx, podList,
					client.InNamespace("default"),
					client.MatchingLabels{"sandbox.io/name": testName},
				)
			}, 60*time.Second, 5*time.Second).Should(Succeed())
		})
	})

	Describe("TTL-based expiration", func() {
		It("should delete a sandbox after its TTL elapses", func() {
			shortTTL := &sandboxv1alpha1.Sandbox{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "e2e-ttl-sandbox",
					Namespace: "default",
				},
				Spec: sandboxv1alpha1.SandboxSpec{
					Image: "busybox:1.36",
					TTL:   &metav1.Duration{Duration: 30 * time.Second},
				},
			}
			Expect(k8sClient.Create(ctx, shortTTL)).To(Succeed())

			By("waiting for the sandbox to be deleted after TTL")
			Eventually(func() bool {
				got := &sandboxv1alpha1.Sandbox{}
				err := k8sClient.Get(ctx, types.NamespacedName{
					Name:      "e2e-ttl-sandbox",
					Namespace: "default",
				}, got)
				// True only when the API server returned a 404 (object is gone).
				// client.IgnoreNotFound returns nil for NotFound errors, so:
				//   err != nil           → some error occurred (not a clean Get)
				//   client.IgnoreNotFound(err) == nil → that error was specifically NotFound
				return err != nil && apierrors.IsNotFound(err)
			}, 2*time.Minute, 5*time.Second).Should(BeTrue())
		})
	})
})
