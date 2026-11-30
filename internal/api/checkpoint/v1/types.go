/*
 * Copyright The Kubernetes Authors.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package v1

import (
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	cdispec "tags.cncf.io/container-device-interface/specs-go"
)

// Checkpoint is the persisted driver state: the devices prepared for each
// ResourceClaim and the node-level partition configuration the driver applied.
//
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
type Checkpoint struct {
	metav1.TypeMeta `json:",inline"`

	// +optional
	Partitioning *NodePartitioning `json:"partitioning,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=uid
	PreparedClaims []PreparedClaim `json:"preparedClaims,omitempty"`
}

type PreparedClaim struct {
	UID types.UID `json:"uid"`
	// +optional
	// +listType=atomic
	Devices []PreparedDevice `json:"devices,omitempty"`
}

type PreparedDevice struct {
	Device Device `json:"device"`
	// +optional
	ContainerEdits *ContainerEdits `json:"containerEdits,omitempty"`
	// +optional
	Partition *Partition `json:"partition,omitempty"`
}

// Device references the device in the kubelet DRA API.
type Device struct {
	// +optional
	// +listType=atomic
	Requests   []string `json:"requests,omitempty"`
	PoolName   string   `json:"poolName"`
	DeviceName string   `json:"deviceName"`
	// +optional
	// +listType=atomic
	CDIDeviceIDs []string `json:"cdiDeviceIDs,omitempty"`
}

// +k8s:deepcopy-gen=false
type ContainerEdits struct {
	cdispec.ContainerEdits `json:",inline"`
}

type PartitionType string

const (
	// PartitionTypeSoft is a share enforced by software limits (HAMi-core,
	// libvnpu): memory and core percent of the parent device.
	PartitionTypeSoft PartitionType = "Soft"
	// PartitionTypeHard is a partition created by the device itself (NVIDIA
	// MIG, AMD compute/memory partition, Ascend vNPU template).
	PartitionTypeHard PartitionType = "Hard"
)

// Partition describes the part of a parent device a prepared device represents.
type Partition struct {
	Type PartitionType `json:"type"`
	// +optional
	Profile string `json:"profile,omitempty"`
	// +optional
	ParentDevice string `json:"parentDevice,omitempty"`
	// +optional
	Memory *resource.Quantity `json:"memory,omitempty"`
	// Cores is the percentage of the parent device's cores.
	// +optional
	Cores *int32 `json:"cores,omitempty"`
}

type PartitionModeKind string

const (
	PartitionModeKindCompute PartitionModeKind = "compute"
	PartitionModeKindMemory  PartitionModeKind = "memory"
	PartitionModeKindMIG     PartitionModeKind = "mig"
)

type NodePartitioning struct {
	// +optional
	// +listType=map
	// +listMapKey=device
	// +listMapKey=kind
	Modes []PartitionMode `json:"modes,omitempty"`
}

type PartitionMode struct {
	// Device is the parent device ID; empty means node-wide.
	// +optional
	Device string            `json:"device,omitempty"`
	Kind   PartitionModeKind `json:"kind"`
	Mode   string            `json:"mode"`
}
