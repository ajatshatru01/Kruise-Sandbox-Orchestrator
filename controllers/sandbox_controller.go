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

package controllers

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
	"sandbox.io/internal/kruise"
	"sandbox.io/internal/security"
	"sandbox.io/internal/storage"
)

const finalizerName = "sandbox.io/cleanup"

// SandboxReconciler reconciles a Sandbox object.
type SandboxReconciler struct {
	client.Client
	Scheme     *runtime.Scheme
	CloneSet   *kruise.CloneSetClient
	SidecarSet *kruise.SidecarSetClient
}

//+kubebuilder:rbac:groups=sandbox.io,resources=sandboxes,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=sandbox.io,resources=sandboxes/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=sandbox.io,resources=sandboxes/finalizers,verbs=update
//+kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups="",resources=persistentvolumeclaims,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups="",resources=serviceaccounts,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=rbac.authorization.k8s.io,resources=roles;rolebindings,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=networking.k8s.io,resources=networkpolicies,verbs=get;list;watch;create;update;patch;delete

// Reconcile implements the reconciliation loop for Sandbox resources.
func (r *SandboxReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)
	reconcileStart := time.Now()

	// Fetch the Sandbox instance.
	sandbox := &sandboxv1alpha1.Sandbox{}
	if err := r.Get(ctx, req.NamespacedName, sandbox); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// Handle deletion with finalizer.
	if sandbox.ObjectMeta.DeletionTimestamp != nil {
		return r.handleDeletion(ctx, sandbox)
	}

	// Add finalizer if not present.
	if !controllerutil.ContainsFinalizer(sandbox, finalizerName) {
		controllerutil.AddFinalizer(sandbox, finalizerName)
		if err := r.Update(ctx, sandbox); err != nil {
			return ctrl.Result{}, err
		}
	}

	// --- CloneSet ---
	if err := r.reconcileCloneSet(ctx, sandbox); err != nil {
		log.Error(err, "failed to reconcile CloneSet")
		ReconciliationErrors.WithLabelValues("cloneset", "reconcile_error").Inc()
		sandbox.Status.Phase = sandboxv1alpha1.SandboxPhaseFailed
		sandbox.Status.Message = fmt.Sprintf("Failed to reconcile CloneSet: %v", err)
		_ = r.Status().Update(ctx, sandbox)
		return ctrl.Result{RequeueAfter: 10 * time.Second}, err
	}

	// --- SidecarSet (non-fatal: log but continue) ---
	if err := r.reconcileSidecarSet(ctx, sandbox); err != nil {
		log.Error(err, "failed to reconcile SidecarSet — continuing")
		ReconciliationErrors.WithLabelValues("sidecarset", "reconcile_error").Inc()
	}

	// --- PVC ---
	if err := r.reconcilePVC(ctx, sandbox); err != nil {
		log.Error(err, "failed to reconcile PVC — continuing")
		ReconciliationErrors.WithLabelValues("pvc", "reconcile_error").Inc()
	}

	// --- Security (NetworkPolicy, RBAC) — non-fatal ---
	if err := r.reconcileSecurity(ctx, sandbox); err != nil {
		log.Error(err, "failed to reconcile security — continuing")
		ReconciliationErrors.WithLabelValues("security", "reconcile_error").Inc()
	}

	// --- Expiration ---
	if err := r.cleanupExpiredSandbox(ctx, sandbox); err != nil {
		log.Error(err, "failed to cleanup expired sandbox")
		return ctrl.Result{RequeueAfter: 10 * time.Second}, err
	}

	// --- Status ---
	if err := r.updateSandboxStatus(ctx, sandbox); err != nil {
		log.Error(err, "failed to update sandbox status")
		return ctrl.Result{RequeueAfter: 10 * time.Second}, err
	}

	// --- Emit Prometheus metrics ---
	r.emitMetrics(ctx, sandbox, time.Since(reconcileStart))

	// Persist status.
	if err := r.Status().Update(ctx, sandbox); err != nil {
		return ctrl.Result{}, err
	}

	// Requeue before TTL expiry for cleanup.
	if sandbox.Spec.TTL != nil {
		remaining := time.Until(sandbox.Status.CreationTime.Time.Add(sandbox.Spec.TTL.Duration))
		if remaining > 0 {
			return ctrl.Result{RequeueAfter: remaining}, nil
		}
	}

	return ctrl.Result{RequeueAfter: 5 * time.Minute}, nil
}

// reconcileCloneSet creates or updates the backing CloneSet for this sandbox.
func (r *SandboxReconciler) reconcileCloneSet(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) error {
	log := log.FromContext(ctx)
	log.V(1).Info("reconciling CloneSet", "sandbox", sandbox.Name)
	if r.CloneSet == nil {
		return nil
	}
	return r.CloneSet.CreateCloneSet(ctx, sandbox)
}

// reconcileSidecarSet injects a logging/telemetry sidecar via OpenKruise SidecarSet
// when the sandbox has SidecarSet support enabled.
func (r *SandboxReconciler) reconcileSidecarSet(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) error {
	log := log.FromContext(ctx)
	if r.SidecarSet == nil {
		return nil
	}
	log.V(1).Info("reconciling SidecarSet", "sandbox", sandbox.Name)
	return r.SidecarSet.CreateSidecarSet(ctx, sandbox)
}

// reconcilePVC ensures a PVC exists for sandboxes that declare VolumeMounts.
func (r *SandboxReconciler) reconcilePVC(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) error {
	log := log.FromContext(ctx)

	// Only create a PVC if the sandbox uses volume mounts.
	if len(sandbox.Spec.VolumeMounts) == 0 {
		return nil
	}

	pvcMgr := &PVCManager{}
	pvcName := pvcMgr.GetPVCName(sandbox)

	// Check if PVC already exists.
	existing := &corev1.PersistentVolumeClaim{}
	err := r.Get(ctx, types.NamespacedName{Namespace: sandbox.Namespace, Name: pvcName}, existing)
	if err == nil {
		return nil // already exists
	}

	log.Info("creating PVC for sandbox", "sandbox", sandbox.Name, "pvc", pvcName)
	pvc := pvcMgr.CreatePVCSpec(sandbox)

	// Set owner reference so the PVC is cleaned up with the sandbox.
	if err := controllerutil.SetControllerReference(sandbox, pvc, r.Scheme); err != nil {
		return err
	}

	// Delegate actual creation to the storage package.
	storageMgr := storage.NewPVCManager(r.Client)
	return storageMgr.CreatePVC(ctx, sandbox.Namespace, pvcName, "10Gi")
}

// reconcileSecurity ensures NetworkPolicy and RBAC resources exist for the sandbox.
func (r *SandboxReconciler) reconcileSecurity(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) error {
	netpolMgr := security.NewNetworkPolicyManager(r.Client)
	if err := netpolMgr.EnsureNetworkPolicy(ctx, sandbox); err != nil {
		return fmt.Errorf("networkpolicy: %w", err)
	}

	rbacMgr := security.NewRBACManager(r.Client)
	if err := rbacMgr.EnsureRBAC(ctx, sandbox); err != nil {
		return fmt.Errorf("rbac: %w", err)
	}

	return nil
}

// emitMetrics updates Prometheus metrics after each successful reconciliation.
func (r *SandboxReconciler) emitMetrics(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox, duration time.Duration) {
	phase := string(sandbox.Status.Phase)
	if phase == "" {
		phase = "unknown"
	}

	// Phase gauge — one label value per phase.
	SandboxCount.WithLabelValues(phase).Set(1)

	// Reconciliation duration histogram.
	ReconciliationDuration.WithLabelValues("sandbox").Observe(duration.Seconds())

	// Active sessions: count Running sandboxes.
	if sandbox.Status.Phase == sandboxv1alpha1.SandboxPhaseRunning {
		ActiveSessions.Set(1)
	}

	// TTL remaining (exposed as a gauge via ResourceUsage labels).
	if sandbox.Spec.TTL != nil && sandbox.Status.CreationTime != nil {
		remaining := time.Until(sandbox.Status.CreationTime.Time.Add(sandbox.Spec.TTL.Duration))
		if remaining < 0 {
			remaining = 0
		}
		ResourceUsage.WithLabelValues(sandbox.Name, "ttl_remaining_seconds").Set(remaining.Seconds())
	}
}

// updateSandboxStatus reflects the observed CloneSet and pod state into sandbox status.
func (r *SandboxReconciler) updateSandboxStatus(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) error {
	if sandbox.Status.CreationTime == nil {
		sandbox.Status.CreationTime = sandbox.CreationTimestamp.DeepCopy()
	}
	if sandbox.Spec.TTL != nil && sandbox.Status.CreationTime != nil {
		expirationTime := sandbox.Status.CreationTime.Time.Add(sandbox.Spec.TTL.Duration)
		if sandbox.Status.ExpirationTime == nil || !sandbox.Status.ExpirationTime.Time.Equal(expirationTime) {
			expired := metav1.Time{Time: expirationTime}
			sandbox.Status.ExpirationTime = &expired
		}
	}

	if r.CloneSet == nil {
		sandbox.Status.Phase = sandboxv1alpha1.SandboxPhasePending
		sandbox.Status.Message = "waiting for CloneSet manager"
		return nil
	}

	cloneSet, err := r.CloneSet.GetCloneSet(ctx, sandbox.Namespace, sandbox.Name+"-cs")
	if err != nil {
		if client.IgnoreNotFound(err) != nil {
			return err
		}
		sandbox.Status.Phase = sandboxv1alpha1.SandboxPhasePending
		sandbox.Status.Message = "waiting for CloneSet"
		return nil
	}

	selector, err := labels.Parse(cloneSet.Status.LabelSelector)
	if err != nil || cloneSet.Status.LabelSelector == "" {
		selector = labels.SelectorFromSet(cloneSet.Spec.Template.Labels)
	}

	podList := &corev1.PodList{}
	if err := r.List(ctx, podList,
		client.InNamespace(sandbox.Namespace),
		client.MatchingLabelsSelector{Selector: selector},
	); err != nil {
		return err
	}

	var readyPodName string
	phase := sandboxv1alpha1.SandboxPhasePending
	message := fmt.Sprintf("CloneSet replicas=%d ready=%d available=%d",
		cloneSet.Status.Replicas, cloneSet.Status.ReadyReplicas, cloneSet.Status.AvailableReplicas)

	for _, pod := range podList.Items {
		switch pod.Status.Phase {
		case corev1.PodRunning:
			phase = sandboxv1alpha1.SandboxPhaseRunning
			if readyPodName == "" {
				readyPodName = pod.Name
			}
		case corev1.PodFailed:
			phase = sandboxv1alpha1.SandboxPhaseFailed
			message = fmt.Sprintf("pod %s failed", pod.Name)
			readyPodName = pod.Name
		case corev1.PodSucceeded:
			phase = sandboxv1alpha1.SandboxPhaseSucceeded
			readyPodName = pod.Name
		}
	}

	if readyPodName == "" && len(podList.Items) > 0 {
		readyPodName = podList.Items[0].Name
	}

	condStatus := metav1.ConditionFalse
	condReason := "Pending"
	if cloneSet.Status.ReadyReplicas > 0 {
		condStatus = metav1.ConditionTrue
		condReason = "Ready"
	}

	sandbox.Status.Phase = phase
	sandbox.Status.Message = message
	sandbox.Status.PodName = readyPodName
	sandbox.Status.Conditions = []metav1.Condition{{
		Type:               "CloneSetReady",
		Status:             condStatus,
		Reason:             condReason,
		Message:            message,
		ObservedGeneration: sandbox.Generation,
		LastTransitionTime: metav1.Now(),
	}}

	return nil
}

// cleanupExpiredSandbox deletes the sandbox if its TTL has elapsed.
func (r *SandboxReconciler) cleanupExpiredSandbox(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) error {
	log := log.FromContext(ctx)

	if sandbox.Spec.TTL == nil || sandbox.Status.CreationTime == nil {
		return nil
	}

	expirationTime := sandbox.Status.CreationTime.Time.Add(sandbox.Spec.TTL.Duration)
	if time.Now().After(expirationTime) {
		log.Info("sandbox TTL expired, deleting", "sandbox", sandbox.Name)
		ExpiredSandboxes.Inc()
		return r.Delete(ctx, sandbox)
	}
	return nil
}

// handleDeletion runs finalizer cleanup and removes the finalizer.
func (r *SandboxReconciler) handleDeletion(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) (ctrl.Result, error) {
	log := log.FromContext(ctx)
	start := time.Now()

	if !controllerutil.ContainsFinalizer(sandbox, finalizerName) {
		return ctrl.Result{}, nil
	}

	log.Info("running finalizer cleanup", "sandbox", sandbox.Name)

	// Delete CloneSet.
	if r.CloneSet != nil {
		if err := r.CloneSet.DeleteCloneSet(ctx, sandbox.Namespace, sandbox.Name); err != nil {
			if client.IgnoreNotFound(err) != nil {
				return ctrl.Result{}, err
			}
		}
	}

	// Delete SidecarSet.
	if r.SidecarSet != nil {
		sidecarName := sandbox.Name + "-generic-sidecarset"
		if err := r.SidecarSet.DeleteSidecarSet(ctx, sandbox.Namespace, sidecarName); err != nil {
			log.Error(err, "failed to delete SidecarSet during cleanup")
		}
	}

	// Delete NetworkPolicy.
	netpolMgr := security.NewNetworkPolicyManager(r.Client)
	if err := netpolMgr.DeleteNetworkPolicy(ctx, sandbox.Namespace, sandbox.Name+"-netpol"); err != nil {
		log.Error(err, "failed to delete NetworkPolicy during cleanup")
	}

	// Delete RBAC resources.
	rbacMgr := security.NewRBACManager(r.Client)
	if err := rbacMgr.DeleteRBAC(ctx, sandbox); err != nil {
		log.Error(err, "failed to delete RBAC during cleanup")
	}

	// Emit deletion duration metric.
	SandboxDeletionDuration.WithLabelValues().Observe(time.Since(start).Seconds())
	SandboxCount.WithLabelValues(string(sandbox.Status.Phase)).Dec()

	// Remove finalizer.
	controllerutil.RemoveFinalizer(sandbox, finalizerName)
	return ctrl.Result{}, r.Update(ctx, sandbox)
}

// SetupWithManager sets up the controller with the Manager.
func (r *SandboxReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&sandboxv1alpha1.Sandbox{}).
		Owns(&corev1.Pod{}).
		Owns(&corev1.PersistentVolumeClaim{}).
		Complete(r)
}
