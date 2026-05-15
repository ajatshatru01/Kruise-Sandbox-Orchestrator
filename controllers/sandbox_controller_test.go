package controllers

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	kruisev1alpha1 "github.com/openkruise/kruise-api/apps/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"

	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
	"sandbox.io/internal/kruise"
)

var _ = Describe("SandboxReconciler", func() {
	ctx := context.Background()

	It("creates a CloneSet and reflects running status", func() {
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()

		sandbox := &sandboxv1alpha1.Sandbox{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "demo-sandbox",
				Namespace: "default",
			},
			Spec: sandboxv1alpha1.SandboxSpec{
				Image: "nginx:1.25",
				Labels: map[string]string{
					"app": "demo-sandbox",
				},
				Annotations: map[string]string{
					"team": "sandbox",
				},
			},
		}
		Expect(k8sClient.Create(ctx, sandbox)).To(Succeed())

		reconciler := &SandboxReconciler{
			Client:   k8sClient,
			Scheme:   k8sClient.Scheme(),
			CloneSet: kruise.NewCloneSetClient(k8sClient, k8sClient.Scheme()),
		}

		_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "default", Name: "demo-sandbox"}})
		Expect(err).NotTo(HaveOccurred())

		Eventually(func(g Gomega) {
			cloneSet := &kruisev1alpha1.CloneSet{}
			g.Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: "default", Name: "demo-sandbox-cs"}, cloneSet)).To(Succeed())
			g.Expect(cloneSet.Spec.Template.Spec.Containers).To(HaveLen(1))
			g.Expect(cloneSet.Spec.Template.Spec.Containers[0].Image).To(Equal("nginx:1.25"))
			g.Expect(cloneSet.Labels).To(HaveKeyWithValue("app", "demo-sandbox"))
		}).Should(Succeed())

		cloneSet := &kruisev1alpha1.CloneSet{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: "default", Name: "demo-sandbox-cs"}, cloneSet)).To(Succeed())
		cloneSet.Status.LabelSelector = "app=demo-sandbox"
		cloneSet.Status.Replicas = 1
		cloneSet.Status.ReadyReplicas = 1
		cloneSet.Status.AvailableReplicas = 1
		Expect(k8sClient.Status().Update(ctx, cloneSet)).To(Succeed())

		pod := &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "demo-sandbox-pod",
				Namespace: "default",
				Labels: map[string]string{
					"app": "demo-sandbox",
				},
			},
			Status: corev1.PodStatus{Phase: corev1.PodRunning},
		}
		Expect(k8sClient.Create(ctx, pod)).To(Succeed())

		_, err = reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "default", Name: "demo-sandbox"}})
		Expect(err).NotTo(HaveOccurred())

		Eventually(func(g Gomega) {
			updated := &sandboxv1alpha1.Sandbox{}
			g.Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: "default", Name: "demo-sandbox"}, updated)).To(Succeed())
			g.Expect(updated.Status.Phase).To(Equal(sandboxv1alpha1.SandboxPhaseRunning))
			g.Expect(updated.Status.PodName).To(Equal("demo-sandbox-pod"))
			g.Expect(updated.Status.Conditions).NotTo(BeEmpty())
		}).Should(Succeed())
	})

	It("removes the CloneSet when the Sandbox is deleted", func() {
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()

		sandbox := &sandboxv1alpha1.Sandbox{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "cleanup-sandbox",
				Namespace: "default",
			},
			Spec: sandboxv1alpha1.SandboxSpec{Image: "busybox:1.36"},
		}
		Expect(k8sClient.Create(ctx, sandbox)).To(Succeed())

		reconciler := &SandboxReconciler{
			Client:   k8sClient,
			Scheme:   k8sClient.Scheme(),
			CloneSet: kruise.NewCloneSetClient(k8sClient, k8sClient.Scheme()),
		}
		_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "default", Name: "cleanup-sandbox"}})
		Expect(err).NotTo(HaveOccurred())

		cloneSet := &kruisev1alpha1.CloneSet{}
		Eventually(func() error {
			return k8sClient.Get(ctx, types.NamespacedName{Namespace: "default", Name: "cleanup-sandbox-cs"}, cloneSet)
		}).Should(Succeed())

		Expect(k8sClient.Delete(ctx, sandbox)).To(Succeed())
		Eventually(func() error {
			fresh := &sandboxv1alpha1.Sandbox{}
			if err := k8sClient.Get(ctx, types.NamespacedName{Namespace: "default", Name: "cleanup-sandbox"}, fresh); err != nil {
				return err
			}
			_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "default", Name: "cleanup-sandbox"}})
			return err
		}).Should(Succeed())

		Consistently(func() error {
			return k8sClient.Get(ctx, types.NamespacedName{Namespace: "default", Name: "cleanup-sandbox-cs"}, &kruisev1alpha1.CloneSet{})
		}, 5*time.Second, 500*time.Millisecond).ShouldNot(Succeed())
	})
})
