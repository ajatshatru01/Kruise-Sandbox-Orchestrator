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

package scheduler

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	sandboxv1alpha1 "sandbox.io/api/v1alpha1"
)

// PlacementManager handles pod placement strategy.
type PlacementManager struct {
	Client ctrlclient.Client
}

// NewPlacementManager creates a PlacementManager backed by the given client.
func NewPlacementManager(c ctrlclient.Client) *PlacementManager {
	return &PlacementManager{Client: c}
}

// nodeInfo is a lightweight snapshot of a node's available resources.
type nodeInfo struct {
	Name             string
	AllocatableCPU   int64  // millicores
	AllocatableMem   int64  // bytes
	PodCount         int
	ReadyForSchedule bool
}

// CalculatePlacement returns placement info (node name) for the given sandbox.
func (pm *PlacementManager) CalculatePlacement(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) (map[string]interface{}, error) {
	log := log.FromContext(ctx)
	log.V(1).Info("calculating placement", "sandbox", sandbox.Name)

	// If the sandbox already pins a NodeSelector, respect it.
	if len(sandbox.Spec.NodeSelector) > 0 {
		return map[string]interface{}{"nodeSelector": sandbox.Spec.NodeSelector}, nil
	}

	best, err := pm.FindBestNode(ctx, sandbox)
	if err != nil || best == "" {
		return map[string]interface{}{}, err
	}
	return map[string]interface{}{"node": best}, nil
}

// ScorePlacement returns a score (higher = better) for scheduling sandbox on node.
func (pm *PlacementManager) ScorePlacement(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox, nodeName string) (int, error) {
	infos, err := pm.listNodeInfos(ctx)
	if err != nil {
		return 0, err
	}
	for _, info := range infos {
		if info.Name == nodeName && info.ReadyForSchedule {
			// Simple score: more allocatable CPU = better, fewer existing pods = better.
			score := int(info.AllocatableCPU/100) - info.PodCount*10
			return score, nil
		}
	}
	return 0, nil
}

// FindBestNode returns the name of the node with the most available resources.
func (pm *PlacementManager) FindBestNode(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) (string, error) {
	log := log.FromContext(ctx)
	infos, err := pm.listNodeInfos(ctx)
	if err != nil {
		return "", err
	}

	bestScore := -1
	bestNode := ""
	for _, info := range infos {
		if !info.ReadyForSchedule {
			continue
		}
		score, _ := pm.ScorePlacement(ctx, sandbox, info.Name)
		if score > bestScore {
			bestScore = score
			bestNode = info.Name
		}
	}

	log.V(1).Info("best node selected", "sandbox", sandbox.Name, "node", bestNode, "score", bestScore)
	return bestNode, nil
}

// SetNodeSelector patches the sandbox spec with the given node selector.
func (pm *PlacementManager) SetNodeSelector(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox, selector map[string]string) error {
	log := log.FromContext(ctx)
	log.Info("setting node selector", "sandbox", sandbox.Name, "selector", selector)
	sandbox.Spec.NodeSelector = selector
	return nil
}

// GetRecommendedPlacement returns an Affinity rule that prefers nodes with available resources
// and a nodeSelector derived from any RuntimeClass requirements.
func (pm *PlacementManager) GetRecommendedPlacement(ctx context.Context, sandbox *sandboxv1alpha1.Sandbox) (*corev1.Affinity, map[string]string, error) {
	nodeSelector := map[string]string{}

	// For gVisor/Kata, add the runtime-specific node label.
	switch sandbox.Spec.RuntimeClassName {
	case "gvisor":
		nodeSelector["sandbox.gke.io/runtime"] = "gvisor"
	case "kata":
		nodeSelector["katacontainers.io/kata-runtime"] = "true"
	}

	// Prefer nodes that are not tainted for system workloads.
	affinity := &corev1.Affinity{
		NodeAffinity: &corev1.NodeAffinity{
			PreferredDuringSchedulingIgnoredDuringExecution: []corev1.PreferredSchedulingTerm{
				{
					Weight: 50,
					Preference: corev1.NodeSelectorTerm{
						MatchExpressions: []corev1.NodeSelectorRequirement{
							{
								Key:      "node-role.kubernetes.io/control-plane",
								Operator: corev1.NodeSelectorOpDoesNotExist,
							},
						},
					},
				},
			},
		},
	}

	return affinity, nodeSelector, nil
}

// listNodeInfos lists all schedulable nodes with their resource info.
func (pm *PlacementManager) listNodeInfos(ctx context.Context) ([]nodeInfo, error) {
	nodeList := &corev1.NodeList{}
	if err := pm.Client.List(ctx, nodeList); err != nil {
		return nil, err
	}

	podList := &corev1.PodList{}
	if err := pm.Client.List(ctx, podList, ctrlclient.MatchingLabelsSelector{
		Selector: labels.Everything(),
	}); err != nil {
		return nil, err
	}

	// Count pods per node.
	podCounts := map[string]int{}
	for _, pod := range podList.Items {
		if pod.Spec.NodeName != "" && pod.Status.Phase == corev1.PodRunning {
			podCounts[pod.Spec.NodeName]++
		}
	}

	var infos []nodeInfo
	for _, node := range nodeList.Items {
		ready := false
		for _, cond := range node.Status.Conditions {
			if cond.Type == corev1.NodeReady && cond.Status == corev1.ConditionTrue {
				ready = true
				break
			}
		}
		if node.Spec.Unschedulable {
			ready = false
		}

		cpuQty := node.Status.Allocatable[corev1.ResourceCPU]
		memQty := node.Status.Allocatable[corev1.ResourceMemory]

		infos = append(infos, nodeInfo{
			Name:             node.Name,
			AllocatableCPU:   cpuQty.MilliValue(),
			AllocatableMem:   memQty.Value(),
			PodCount:         podCounts[node.Name],
			ReadyForSchedule: ready,
		})
	}
	return infos, nil
}
