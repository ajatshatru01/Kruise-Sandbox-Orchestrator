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
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	intstrutil "k8s.io/apimachinery/pkg/util/intstr"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
)

// NetworkPolicyManager handles NetworkPolicy creation and management.
type NetworkPolicyManager struct {
	Client ctrlclient.Client
}

// NewNetworkPolicyManager creates a NetworkPolicyManager backed by the given client.
func NewNetworkPolicyManager(c ctrlclient.Client) *NetworkPolicyManager {
	return &NetworkPolicyManager{Client: c}
}

// EnsureNetworkPolicy creates or updates a deny-all-ingress / allow-same-namespace NetworkPolicy for a sandbox.
func (npm *NetworkPolicyManager) EnsureNetworkPolicy(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) error {
	log := log.FromContext(ctx)
	policyName := sandbox.Name + "-netpol"

	desired := npm.buildPolicy(sandbox.Namespace, policyName, sandbox.Name)

	existing := &networkingv1.NetworkPolicy{}
	err := npm.Client.Get(ctx, types.NamespacedName{Namespace: sandbox.Namespace, Name: policyName}, existing)
	if err == nil {
		existing.Spec = desired.Spec
		existing.Labels = desired.Labels
		log.V(1).Info("updating NetworkPolicy", "namespace", sandbox.Namespace, "name", policyName)
		return npm.Client.Update(ctx, existing)
	}

	log.Info("creating NetworkPolicy", "namespace", sandbox.Namespace, "name", policyName)
	return npm.Client.Create(ctx, desired)
}

// DeleteNetworkPolicy deletes the NetworkPolicy for a sandbox. NotFound is silently ignored.
func (npm *NetworkPolicyManager) DeleteNetworkPolicy(ctx context.Context, namespace, policyName string) error {
	log := log.FromContext(ctx)
	log.Info("deleting NetworkPolicy", "namespace", namespace, "policy", policyName)

	np := &networkingv1.NetworkPolicy{}
	if err := npm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: policyName}, np); err != nil {
		return ctrlclient.IgnoreNotFound(err)
	}
	return npm.Client.Delete(ctx, np)
}

// CreateDefaultDenyPolicy creates a stand-alone deny-all ingress policy for a namespace.
func (npm *NetworkPolicyManager) CreateDefaultDenyPolicy(ctx context.Context, namespace string) error {
	log := log.FromContext(ctx)
	policyName := "default-deny-ingress"

	policy := &networkingv1.NetworkPolicy{
		ObjectMeta: metav1.ObjectMeta{
			Name:      policyName,
			Namespace: namespace,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by": "kruise-sandbox-orchestrator",
			},
		},
		Spec: networkingv1.NetworkPolicySpec{
			PodSelector: metav1.LabelSelector{}, // applies to all pods
			PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeIngress},
			// empty Ingress slice = deny all ingress
		},
	}

	existing := &networkingv1.NetworkPolicy{}
	if err := npm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: policyName}, existing); err == nil {
		return nil // already exists
	}

	log.Info("creating default-deny-ingress NetworkPolicy", "namespace", namespace)
	return npm.Client.Create(ctx, policy)
}

// AllowEgressToAPI creates a NetworkPolicy allowing egress to the Kubernetes API server (port 443).
func (npm *NetworkPolicyManager) AllowEgressToAPI(ctx context.Context, namespace string) error {
	log := log.FromContext(ctx)
	policyName := "allow-egress-kube-api"

	port443 := intstrutil.FromInt32(443)
	tcpProto := corev1.ProtocolTCP

	policy := &networkingv1.NetworkPolicy{
		ObjectMeta: metav1.ObjectMeta{
			Name:      policyName,
			Namespace: namespace,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by": "kruise-sandbox-orchestrator",
			},
		},
		Spec: networkingv1.NetworkPolicySpec{
			PodSelector: metav1.LabelSelector{},
			PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeEgress},
			Egress: []networkingv1.NetworkPolicyEgressRule{
				{
					Ports: []networkingv1.NetworkPolicyPort{
						{Protocol: &tcpProto, Port: &port443},
					},
				},
			},
		},
	}

	existing := &networkingv1.NetworkPolicy{}
	if err := npm.Client.Get(ctx, types.NamespacedName{Namespace: namespace, Name: policyName}, existing); err == nil {
		return nil
	}

	log.Info("creating allow-egress-kube-api NetworkPolicy", "namespace", namespace)
	return npm.Client.Create(ctx, policy)
}

// CreateNetworkPolicySpec returns a NetworkPolicy spec for a sandbox (allow same-namespace ingress only).
func (npm *NetworkPolicyManager) CreateNetworkPolicySpec(namespace, policyName string) *networkingv1.NetworkPolicy {
	return npm.buildPolicy(namespace, policyName, "")
}

// buildPolicy returns the desired NetworkPolicy: deny all ingress except from same namespace.
func (npm *NetworkPolicyManager) buildPolicy(namespace, policyName, sandboxName string) *networkingv1.NetworkPolicy {
	lbls := map[string]string{
		"app.kubernetes.io/managed-by": "kruise-sandbox-orchestrator",
	}
	podSelector := metav1.LabelSelector{}
	if sandboxName != "" {
		lbls["sandbox.io/name"] = sandboxName
		podSelector = metav1.LabelSelector{
			MatchLabels: map[string]string{"sandbox.io/name": sandboxName},
		}
	}

	return &networkingv1.NetworkPolicy{
		ObjectMeta: metav1.ObjectMeta{
			Name:      policyName,
			Namespace: namespace,
			Labels:    lbls,
		},
		Spec: networkingv1.NetworkPolicySpec{
			PodSelector: podSelector,
			PolicyTypes: []networkingv1.PolicyType{
				networkingv1.PolicyTypeIngress,
				networkingv1.PolicyTypeEgress,
			},
			// Allow ingress only from pods in the same namespace
			Ingress: []networkingv1.NetworkPolicyIngressRule{
				{
					From: []networkingv1.NetworkPolicyPeer{
						{
							PodSelector: &metav1.LabelSelector{},
						},
					},
				},
			},
			// Allow all egress (pods need to reach the internet for tooling)
			Egress: []networkingv1.NetworkPolicyEgressRule{{}},
		},
	}
}


