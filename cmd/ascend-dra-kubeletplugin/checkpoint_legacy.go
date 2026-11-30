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

// Deprecated: legacy kubelet checkpointmanager format, remove in HAMi 2.13.
//
// Parts of this file are adapted from k8s.io/kubernetes
// pkg/kubelet/checkpointmanager/checksum (Copyright The Kubernetes Authors,
// Apache-2.0).

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"os"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/dump"
	klog "k8s.io/klog/v2"
	drapbv1 "k8s.io/kubelet/pkg/apis/dra/v1"
	cdiapi "tags.cncf.io/container-device-interface/pkg/cdi"
)

// legacyCheckpoint is the checksum-wrapped JSON written through the kubelet
// checkpointmanager. Field order and tags must stay as they were: the checksum
// is computed over the re-marshalled struct.
type legacyCheckpoint struct {
	Checksum uint64              `json:"checksum"`
	V1       *legacyCheckpointV1 `json:"v1,omitempty"`
}

type legacyCheckpointV1 struct {
	PreparedClaims map[string][]*legacyPreparedDevice `json:"preparedClaims,omitempty"`
}

type legacyPreparedDevice struct {
	drapbv1.Device
	ContainerEdits *cdiapi.ContainerEdits
}

// migrateLegacyCheckpoint rewrites a checkpoint at path that is still in the
// legacy format in the current format. Missing files and files in the current
// format are left alone. A legacy file with a bad checksum is an error and is
// not modified.
func migrateLegacyCheckpoint(path string, encoder runtime.Encoder) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var probe struct {
		APIVersion string           `json:"apiVersion"`
		Checksum   *json.RawMessage `json:"checksum"`
	}
	if err := json.Unmarshal(data, &probe); err != nil || probe.APIVersion != "" || probe.Checksum == nil {
		return nil
	}

	state, err := readLegacyCheckpoint(data)
	if err != nil {
		return fmt.Errorf("read legacy checkpoint %s: %w", path, err)
	}
	klog.Warningf("Checkpoint %s uses the legacy kubelet checkpointmanager format, which is deprecated; support will be removed in HAMi 2.13. Migrating it to the versioned checkpoint format.", path)
	return writeCheckpoint(path, encoder, checkpointStateToAPI(state))
}

func readLegacyCheckpoint(data []byte) (*CheckpointState, error) {
	var cp legacyCheckpoint
	if err := json.Unmarshal(data, &cp); err != nil {
		return nil, err
	}
	expected := cp.Checksum
	cp.Checksum = 0
	out, err := json.Marshal(cp)
	if err != nil {
		return nil, err
	}
	if actual := legacyChecksum(out); actual != expected {
		return nil, fmt.Errorf("checkpoint is corrupted: checksum %d, expected %d", actual, expected)
	}

	if cp.V1 == nil {
		return nil, fmt.Errorf("checkpoint has no prepared claim state")
	}
	state := newCheckpointState()
	for uid, devices := range cp.V1.PreparedClaims {
		prepared := make(PreparedDevices, 0, len(devices))
		for _, d := range devices {
			prepared = append(prepared, &PreparedDevice{
				Device: drapbv1.Device{
					RequestNames: d.RequestNames,
					PoolName:     d.PoolName,
					DeviceName:   d.DeviceName,
					CDIDeviceIDs: d.CDIDeviceIDs,
				},
				ContainerEdits: d.ContainerEdits,
			})
		}
		state.PreparedClaims[uid] = prepared
	}
	return state, nil
}

// legacyChecksum matches checkpointmanager/checksum.New: FNV-32a over the
// spew dump (hashutil.DeepHashObject) of the marshalled checkpoint.
func legacyChecksum(data []byte) uint64 {
	hash := fnv.New32a()
	_, _ = fmt.Fprintf(hash, "%v", dump.ForHash(data)) // hash.Hash.Write never fails
	return uint64(hash.Sum32())
}
