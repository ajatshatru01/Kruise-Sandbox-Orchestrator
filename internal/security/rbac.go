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

package security

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
)

// RBACManager handles Role-Based Access Control for sandboxes.
type RBACManager struct {
	Client ctrlclient.Client
}

// NewRBACManager creates an RBACManager backed by the given client.
func NewRBACManager(c ctrlclient.Client) *RBACManager {
	return &RBACManager{Client: c}
}

// EnsureRBAC creates the ServiceAccount, Role, and RoleBinding for a sandbox if they don't exist.
func (rm *RBACManager) EnsureRBAC(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) error {
	saName := sandbox.Name + "-sa"
	roleName := sandbox.Name + "-role"
	bindingName := sandbox.Name + "-rolebinding"

	if err := rm.CreateServiceAccount(ctx, sandbox.Namespace, saName); err != nil {
		return err
	}
	if err := rm.CreateRole(ctx, sandbox.Namespace, roleName); err != nil {
		return err
	}
	return rm.CreateRoleBinding(ctx, sandbox.Namespace, bindingName, roleName, saName)
}

// DeleteRBAC removes the ServiceAccount, Role, and RoleBinding for a sandbox.
func (rm *RBACManager) DeleteRBAC(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) error {
	if err := rm.DeleteServiceAccount(ctx, sandbox.Namespace, sandbox.Name+"-sa"); err != nil {
		return err
	}
	if err := rm.deleteRole(ctx, sandbox.Namespace, sandbox.Name+"-role"); err != nil {
		return err
	}
	return rm.deleteRoleBinding(ctx, sandbox.Namespace, sandbox.Name+"-rolebinding")
}

// CreateServiceAccount creates a ServiceAccount for a sandbox (idempotent).
func (rm *RBACManager) CreateServiceAccount(ctx context.Context, namespace, name string) error {
	log := log.FromContext(ctx)

	existing := &corev1.ServiceAccount{}
	if err := rm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, existing); err == nil {
		return nil // already exists
	}

	sa := &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by": "kruise-sandbox-orchestrator",
			},
		},
	}
	log.Info("creating ServiceAccount", "namespace", namespace, "name", name)
	return rm.Client.Create(ctx, sa)
}

// CreateRole creates a minimal Role for sandbox pod inspection (idempotent).
func (rm *RBACManager) CreateRole(ctx context.Context, namespace, roleName string) error {
	log := log.FromContext(ctx)

	existing := &rbacv1.Role{}
	if err := rm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: roleName}, existing); err == nil {
		return nil
	}

	role := rm.CreateRestrictedRole(ctx, namespace, roleName)
	log.Info("creating Role", "namespace", namespace, "role", roleName)
	return rm.Client.Create(ctx, role)
}

// CreateRoleBinding binds a Role to a ServiceAccount (idempotent).
func (rm *RBACManager) CreateRoleBinding(ctx context.Context, namespace, bindingName, roleName, saName string) error {
	log := log.FromContext(ctx)

	existing := &rbacv1.RoleBinding{}
	if err := rm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: bindingName}, existing); err == nil {
		return nil
	}

	binding := &rbacv1.RoleBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name:      bindingName,
			Namespace: namespace,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by": "kruise-sandbox-orchestrator",
			},
		},
		RoleRef: rbacv1.RoleRef{
			APIGroup: rbacv1.GroupName,
			Kind:     "Role",
			Name:     roleName,
		},
		Subjects: []rbacv1.Subject{{
			Kind:      rbacv1.ServiceAccountKind,
			Name:      saName,
			Namespace: namespace,
		}},
	}
	log.Info("creating RoleBinding", "namespace", namespace, "binding", bindingName)
	return rm.Client.Create(ctx, binding)
}

// DeleteServiceAccount deletes a ServiceAccount (NotFound-safe).
func (rm *RBACManager) DeleteServiceAccount(ctx context.Context, namespace, name string) error {
	log := log.FromContext(ctx)
	log.Info("deleting ServiceAccount", "namespace", namespace, "name", name)

	sa := &corev1.ServiceAccount{}
	if err := rm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, sa); err != nil {
		return ctrlclient.IgnoreNotFound(err)
	}
	return rm.Client.Delete(ctx, sa)
}

func (rm *RBACManager) deleteRole(ctx context.Context, namespace, roleName string) error {
	role := &rbacv1.Role{}
	if err := rm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: roleName}, role); err != nil {
		return ctrlclient.IgnoreNotFound(err)
	}
	return rm.Client.Delete(ctx, role)
}

func (rm *RBACManager) deleteRoleBinding(ctx context.Context, namespace, bindingName string) error {
	binding := &rbacv1.RoleBinding{}
	if err := rm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: bindingName}, binding); err != nil {
		return ctrlclient.IgnoreNotFound(err)
	}
	return rm.Client.Delete(ctx, binding)
}

// CreateRestrictedRole returns a Role with minimal pod-read permissions for the sandbox.
func (rm *RBACManager) CreateRestrictedRole(ctx context.Context, namespace, roleName string) *rbacv1.Role {
	return &rbacv1.Role{
		ObjectMeta: metav1.ObjectMeta{
			Name:      roleName,
			Namespace: namespace,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by": "kruise-sandbox-orchestrator",
			},
		},
		Rules: []rbacv1.PolicyRule{
			{
				APIGroups: []string{""},
				Resources: []string{"pods", "pods/log"},
				Verbs:     []string{"get", "list", "watch"},
			},
			{
				APIGroups: []string{""},
				Resources: []string{"configmaps"},
				Verbs:     []string{"get", "list"},
			},
		},
	}
}
